package p33

import (
	base "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/p32"
	"math"
	"unsafe"
)

func Fn22(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, aZ, b, Y, Z, aa, ab, ac, k, i, ad, a0, w, n, J, x int32
	var y, a1, a2, a3, a4, ae, af, a5, a6, ag, K, L, z, ah, a7, a8 int32
	var ai, a9, aj, ba, ak, al, e, c, f, g, am, bb, bc, bd, be, an int32
	var bf, bg, bh, bi, N, ao, d, bj, O, bk, bl, bm, ap, bn, aq, ar int32
	var bo, bp, bq, br, as, bs, at, au, bt, bu, bv, bw, av, E, aw, j int32
	var bx, by, bz, bA, bB, P, r, u, bC, bD, bE, ax, bF, bG, bH, A int32
	var bI, o, p, bJ, bK, bL, ay, az, Q, aA, aB, bM, R, bN, bO, bP int32
	var bQ, bR, bS, bT, bU int32
	var aC, S, F, aD, h, bV, bW, aE, bX, s, aF, T, aG, B, aH, bY float64
	var aI, C, aJ, bZ, l, aK, b0, aL, b1, U, b2, aM, b3 float64
	var v, b4, b5, G, b6, b7, b8, b9, ca, cb, H, cc, cd, ce, cf, aN int64
	var aO, aP, aQ, aR, cg, ch, aS, I, aT, V, ci, cj, ck, aU, cl, cm int64
	var cn, co, cp, cq, D, cr, cs, ct, cu, aV, aW, cv, cw, cx, cy, cz int64
	var cA, cB, cC, cD, cE, t, cF, W, aX, cG, cH, X, cI, cJ, cK, cL int64
	var cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, aY int64
	_, _, _ = a6, a7, bd
	q = 0
	aZ = m.G0
	b = aZ - 864
	m.G0 = b
	Y = -1
	Z = q
	aa = q
	ab = q
	ac = q
	aC = float64(0)
	k = q
	i = q
	ad = q
u:
	if Y == 1 {
		e = Z
		c = aa
		f = ab
		g = ac
		h = aC
		am = ad
		goto g
	}
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = a0
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = v
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	n = w + l1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(n)+992)))
	S = *(*float64)(unsafe.Add(a, uint32(n)+984))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = base.I64_extend_i32_u(J) & 255
	x = n + 992
	y = n + 984
	F = base.F64_convert_i32_u(l1)
	if 1 < uint32((J+-1)&255) {
		goto v
	}
	aD = float64(0)
	if base.F64_gt(S, aD)|base.F64_lt(S, aD) == 1 {
		goto h
	}
i:
	a3 = 2
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(a3)
	*(*int64)(unsafe.Add(a, uint32(y))) = 4607182418800017408
	a4 = 0
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	af = ae + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = af
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = a4
	a5 = *(*int32)(unsafe.Add(a, _consts[2]))
	if ae < a5 {
		aj = af
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+836)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+832)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+840)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+844)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+848)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+852)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+856)) = F
	a6 = 0
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	K = *(*int32)(unsafe.Add(a, _consts[2]))
	if ag <= K {
		ah = K
		goto w
	}
	L = K
x:
	if L != 0 {
		goto y
	}
	z = 8
z:
	if z < ag {
		L = z
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = z
	ah = z
w:
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[3]))
	ai = Fn906(m, a8, ah*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[3])) = ai
	if ai != 0 {
		goto A
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = b + 864
	return
C:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+668))
	if bU != 2 {
		goto D
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c0
	goto d
a:
	bL = int32(m.ExcTag)
	cY = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bL == 0 {
		goto E
	}
	m.ExcPending = 1
F:
	return
g:
	if am != 0 {
		goto G
	}
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+832)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+836)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+840)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+844)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+852)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+856)) = h
	cc = *(*int64)(unsafe.Add(a, uint32(l2)))
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = H
	ce = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cf
	Fn1682(m, b+584, b+320, b+304, b+288)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = 2
	bc = *(*int32)(unsafe.Add(a, _consts[1]))
	an = bc
H:
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = an + -1
	bf = 2
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bf)
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1008)))
	if bg != 7 {
		goto e
	}
	bV = *(*float64)(unsafe.Add(a, uint32(c)+1000))
	if base.I32_trunc_sat_f64_u(bV) != 0 {
		goto e
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1024)))
	if bh != 7 {
		goto e
	}
	bW = *(*float64)(unsafe.Add(a, uint32(c)+1016))
	if base.I32_trunc_sat_f64_u(bW) == 0 {
		o = k
		p = i
		goto b
	}
e:
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2544)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aR
	aE = *(*float64)(unsafe.Add(a, uint32(c)+2536))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = aE
	if aR == 1 {
		s = aE
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+836)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+832)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+840)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+844)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+852)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+856)) = h
	cg = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ch
	Fn1001(m, b+736, b+272)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bX = *(*float64)(unsafe.Add(a, uint32(b)+736))
	s = bX
I:
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) == 0 {
		goto J
	}
	ao = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
	d = k
K:
	if ao&6 != 0 {
		goto L
	}
	aS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aS
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = I
	aT = 2
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+832)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+836)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+840)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+844)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+852)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+856)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aT
	Fn91(m, b+688, l1, b+256, b+240)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
L:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1008)))
	B = *(*float64)(unsafe.Add(a, uint32(c)+1000))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = B
	V = base.I64_extend_i32_u(O) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = V
	if 1 < uint32((O+-1)&255) {
		goto M
	}
	aH = float64(0)
	if base.F64_gt(B, aH)|base.F64_lt(B, aH) == 1 {
		goto k
	}
	C = B
	D = V
l:
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = D
	if 1 < uint64(D+-1) {
		goto N
	}
	aJ = float64(0)
	if base.F64_gt(C, aJ)|base.F64_lt(C, aJ) == 1 {
		goto m
	}
	o = d
	p = i
b:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+668))
	if bJ != 1 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+836)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+832)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+840)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+844)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+852)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+856)) = h
	cW = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b))) = cX
	Fn2499(m, b)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto B
h:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+832)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+836)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+840)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+844)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+848)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+852)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+856)) = F
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b6
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cb
	Fn1689(m, l0, b+384, b+368, b+352, b+336)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto d
v:
	if J&255 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+836)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+832)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+840)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+844)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+848)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+852)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+856)) = F
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b5
	a1 = Fn2487(m, b+400)
	a = m.M
	if a1 == 0 {
		goto i
	}
	goto h
j:
	ba = *(*int32)(unsafe.Add(a, _consts[3]))
	ak = ba + aj*164 + -164
	al = b + 420
	if al == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	e = w
	c = n
	f = x
	g = y
	h = F
	am = 0
	goto g
A:
	a9 = *(*int32)(unsafe.Add(a, _consts[1]))
	aj = a9
	goto j
y:
	z = L << 1
	goto z
O:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[1]))
	aP = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aP
	aQ = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = 1
	an = be
	goto H
J:
	*(*int32)(unsafe.Add(a, uint32(b)+836)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+832)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+840)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+844)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+852)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+856)) = h
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		N = 0
		goto P
	}
	aF = float64(4.294967296e+09)
	T = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), aF)), s)
	if base.F64_lt(T, float64(0)) != 0 {
		goto Q
	}
	aG = T
R:
	N = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aG))
P:
	ao = N
	d = N
	goto K
Q:
	aG = base.F64_add(T, aF)
	goto R
k:
	ck = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1008)))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ck
	bY = *(*float64)(unsafe.Add(a, uint32(c)+1000))
	*(*float64)(unsafe.Add(a, uint32(l3))) = bY
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1024)))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aU
	aI = *(*float64)(unsafe.Add(a, uint32(c)+1016))
	*(*float64)(unsafe.Add(a, uint32(l2))) = aI
	bl = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+1008)) = uint8(bl)
	*(*int64)(unsafe.Add(a, uint32(c)+1000)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+616)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+832)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+836)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+840)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+844)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+852)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+856)) = h
	bm = 0
	ap = *(*int32)(unsafe.Add(a, _consts[6]))
	if ap == bm {
		goto n
	}
	if uint32(l1) < uint32(ap) {
		goto S
	}
	bn = *(*int32)(unsafe.Add(a, _consts[7]))
	aq = int32(uint32(l1) >> 5)
	ar = bn + aq&134217472 + aq&224
	cl = *(*int64)(unsafe.Add(a, uint32(ar)))
	cm = *(*int64)(unsafe.Add(a, uint32(ar)+16))
	if cl&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(cm^-1) == 0 {
		goto n
	}
S:
	bo = *(*int32)(unsafe.Add(a, _consts[8]))
	bp = 1
	*(*uint8)(unsafe.Add(a, uint32(bo+int32(uint32(l1)>>9)))) = uint8(bp)
n:
	bq = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+1024)) = uint8(bq)
	*(*int64)(unsafe.Add(a, uint32(c)+1016)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+832)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+836)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+840)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+844)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+852)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+856)) = h
	br = 0
	as = *(*int32)(unsafe.Add(a, _consts[6]))
	if as == br {
		goto o
	}
	if uint32(l1) < uint32(as) {
		goto T
	}
	bs = *(*int32)(unsafe.Add(a, _consts[7]))
	at = int32(uint32(l1) >> 5)
	au = bs + at&134217472 + at&224
	cn = *(*int64)(unsafe.Add(a, uint32(au)))
	co = *(*int64)(unsafe.Add(a, uint32(au)+16))
	if cn&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(co^-1) == 0 {
		goto o
	}
T:
	bt = *(*int32)(unsafe.Add(a, _consts[8]))
	bu = 1
	*(*uint8)(unsafe.Add(a, uint32(bt+int32(uint32(l1)>>9)))) = uint8(bu)
o:
	*(*int32)(unsafe.Add(a, uint32(b)+832)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+836)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+840)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+844)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+852)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+856)) = h
	cp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cq
	Fn157(m, b+536, l1, b+208)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	C = aI
	D = aU
	goto l
M:
	if O&255 == 0 {
		o = d
		p = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+836)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+832)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+840)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+844)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+852)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+856)) = h
	ci = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cj
	bk = Fn2487(m, b+224)
	a = m.M
	if bk == 0 {
		C = B
		D = V
		goto l
	}
	goto k
m:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
	bZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	av = base.I32_trunc_sat_f64_u(bZ)
	E = e + av
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	l = float64(0)
	j = i
U:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	if aw == 72 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+832)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+836)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+840)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+844)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+852)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+856)) = h
	ct = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cu
	Fn1690(m, b+520, b+176)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+520))
	aV = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aV
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = aK
	aW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aW
	if aV != aW {
		goto W
	}
	if base.F64_lt(l, aK) == 0 {
		o = d
		p = j
		goto b
	}
X:
	if aw&-129 != 67 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+832)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+836)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+840)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+844)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+852)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+856)) = h
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cC
	Fn1086(m, b+456, b+96, b+80)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cE
	A = j
f:
	*(*int32)(unsafe.Add(a, uint32(b)+832)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+836)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+840)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+844)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+852)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+856)) = h
	cS = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cT
	Fn157(m, b+424, l1, b+16)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cU
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+616))
	aM = base.F64_add(b2, float64(1))
	*(*float64)(unsafe.Add(a, uint32(l3))) = aM
	cV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cV
	l = aM
	j = A
	goto U
N:
	if D == 0 {
		o = d
		p = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+836)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+832)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+840)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+844)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+852)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+856)) = h
	cr = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cs
	bw = Fn2487(m, b+192)
	a = m.M
	if bw == 0 {
		o = d
		p = i
		goto b
	}
	goto m
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+832)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+836)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+840)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+844)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+852)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+856)) = h
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cP
	Fn1683(m, b+440, b+128, b+112)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cR
	A = j
	goto f
p:
	if 2147483646 < uint32(r) {
		goto q
	}
	if base.F64_ne(l, base.F64_convert_i32_u(r)) != 0 {
		goto q
	}
	bC = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(bC) <= uint32(r) {
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(bD) <= uint32(r) {
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(E)+4))
	t = *(*int64)(unsafe.Add(a, uint32(e+bE+r<<3)))
	if t == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(t) {
		goto Z
	}
	U = base.F64_reinterpret_i64(t)
	X = 1
r:
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = X
	*(*float64)(unsafe.Add(a, uint32(b)+616)) = U
	A = u
	goto f
s:
	*(*int32)(unsafe.Add(a, uint32(b)+836)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+832)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+840)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+844)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+852)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+856)) = h
	if base.F64_gt(l, float64(0)) != 0 {
		goto aa
	}
	P = 0
ab:
	r = P
	u = P
	goto p
W:
	*(*int32)(unsafe.Add(a, uint32(b)+836)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+832)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+840)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+844)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+852)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+856)) = h
	cv = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cy
	bz = Fn2606(m, b+160, b+144)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz != -1 {
		o = d
		p = j
		goto b
	}
	goto X
V:
	by = *(*int32)(unsafe.Add(a, uint32(E)))
	if base.F64_lt(l, base.F64_convert_i32_u(by)) == 0 {
		o = d
		p = j
		goto b
	}
	if base.F64_gt(l, float64(-1)) == 0 {
		goto s
	}
	if base.F64_lt(l, float64(4.294967296e+09)) == 0 {
		goto s
	}
	r = base.I32_trunc_sat_f64_u(l)
	u = j
	goto p
aa:
	P = -1
	goto ab
q:
	*(*int32)(unsafe.Add(a, uint32(b)+836)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+832)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+840)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+844)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+852)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+856)) = h
	cI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cL
	Fn1683(m, b+616, b+64, b+48)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	A = u
	goto f
c:
	aX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aX
	*(*float64)(unsafe.Add(a, uint32(b)+472)) = base.F64_convert_i32_u(av)
	*(*int32)(unsafe.Add(a, uint32(b)+832)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+836)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+840)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+844)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+852)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+856)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aX
	cG = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cG
	Fn1583(m, b+488, b+32, r)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+496))
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+488))
	U = b1
	X = cH
	goto r
Z:
	if t&4398046511104 == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b)+836)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+832)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+840)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+844)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+852)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+856)) = h
	ax = b + 504
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ax))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
	cF = *(*int64)(unsafe.Add(a, uint32(b)+512))
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+504))
	aL = b0
	W = cF
ad:
	if base.I32_wrap_i64(W) != 0 {
		U = aL
		X = W
		goto r
	}
	goto c
ac:
	aL = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	W = int64(uint64(t)>>43) & 255
	goto ad
E:
	ay = int32(cY)
	m.G0 = b
	az = *(*int32)(unsafe.Add(a, uint32(ay+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = b + 420
	aB = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if aB == 0 {
		goto t
	}
	if aA == 0 {
		goto t
	}
	bM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bM == aA {
		goto ae
	}
	R = 0
af:
	if R != 0 {
		b3 = *(*float64)(unsafe.Add(a, uint32(b)+856))
		bN = *(*int32)(unsafe.Add(a, uint32(b)+852))
		bO = *(*int32)(unsafe.Add(a, uint32(b)+848))
		bP = *(*int32)(unsafe.Add(a, uint32(b)+844))
		bQ = *(*int32)(unsafe.Add(a, uint32(b)+840))
		bR = *(*int32)(unsafe.Add(a, uint32(b)+836))
		bS = *(*int32)(unsafe.Add(a, uint32(b)+832))
		Y = R
		Z = bN
		aa = bO
		ab = bQ
		ac = bP
		aC = b3
		k = bR
		i = bS
		ad = az
		goto u
	}
	Fn20(m, Q, az)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	R = aB
	goto af
D:
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aY
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
	goto d
}
func Fn124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, aQ, aR, aS, aT, aU, aV, aW, aX, y, aY, aZ, a0, a1, a2, a3 int64
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, z, A, B int64
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int64
	var bx, by, bz, bA, bB, bC, bD, bE, q, bF, C, bG, bH, bI, bJ, bK int64
	var bL, D, bM, bN, bO, E, F, bP, bQ, G, H, bR, bS, bT, bU, bV int64
	var bW, bX, bY, I, bZ, b0, b1, b2, b3, b4, J, b5, b6, K, b7, b8 int64
	var b9, L, N, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, O int64
	var cm, P, cn, co, cp, cq, Q, R, cr, cs, ct, cu, cv, cw, S, T int64
	var U, V, e, W, X, Y, cx, Z, aa, d, cy, cz int64
	var cA, b, cB, cC, cD, cE, ab, n, cF, cG, ac, ad, cH, ae, af, ag int32
	var cI, cJ, cK, ah, ai, aj, cL, ak, al, am, cM, cN, cO, an, ao, ap int32
	var cP, aq, ar, as, cQ, cR, at, au, cS, cT, cU, cV, cW, cX, cY, cZ int32
	var c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, av int32
	var aw, ax, r, o, df, dg, dh, l, p, ay, di, dj, dk, dl int32
	var dm, az, dn, f, aA, s, aB, g, aC, t, aD, aE, h, aF, u, aG float64
	var i, aH, v, aI, aJ, j, aK, w, aL, k, aM, x, aN, aO, aP, do float64
	var dp float64
	c = 0
	cA = m.G0
	b = cA - 1136
	m.G0 = b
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
	cB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cB == 7 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = 4607182418800017408
h:
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aT
	Fn2612(m, b+1088, b+800, 87920, 1402640)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)+1112))
	if cD == 0 {
		goto i
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aX
	Fn1531(m, b+1072, b+784, 87920, b+768, 1402712, 1)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
j:
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(l1)
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	n = ab + l1
	y = int64(*(*uint8)(unsafe.Add(a, uint32(n)+2608)))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = y
	az = *(*float64)(unsafe.Add(a, uint32(n)+2600))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = az
	aY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aZ
	Fn2612(m, b+1008, b+752, 88040, 1402784)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = a1
	if y == 1 {
		f = az
		goto k
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a3
	Fn1001(m, b+1008, b+736)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	dn = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	f = dn
k:
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto l
	}
	ad = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
m:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if a4 == 1 {
		ae = b + 1088
		goto n
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a6
	Fn1001(m, b+992, b+720)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	ae = b + 992
n:
	g = *(*float64)(unsafe.Add(a, uint32(ae)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto o
	}
	ag = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
p:
	aE = base.F64_convert_i32_s(ag | ad)
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 1
	cI = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+2608)) = uint8(cI)
	*(*float64)(unsafe.Add(a, uint32(n)+2600)) = aE
	a7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ba
	Fn2612(m, b+1104, b+704, 88024, 1402856)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	if bb == 1 {
		ah = b + 1120
		goto q
	}
	bc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bd
	Fn1001(m, b+1008, b+688)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	ah = b + 1008
q:
	h = *(*float64)(unsafe.Add(a, uint32(ah)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto r
	}
	aj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
s:
	be = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if be == 1 {
		ak = b + 1104
		goto t
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bg
	Fn1001(m, b+992, b+672)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	ak = b + 992
t:
	i = *(*float64)(unsafe.Add(a, uint32(ak)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto u
	}
	am = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
v:
	z = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	aJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	if am&aj != 0 {
		goto d
	}
	if z != 7 {
		goto w
	}
	if base.I32_trunc_sat_f64_u(aJ) == 0 {
		goto x
	}
w:
	A = 2
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = A
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = B
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = B
	Fn101(m, b+1008, l1, b+656, b+640, b+624, b+608)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bq
	Fn2612(m, b+1008, b+592, 88024, 1402928)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if bt == 1 {
		an = b + 1088
		goto y
	}
	bu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bv
	Fn1001(m, b+1008, b+576)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	an = b + 1008
y:
	j = *(*float64)(unsafe.Add(a, uint32(an)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto z
	}
	ap = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
A:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if bw == 1 {
		aq = b + 1072
		goto B
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = by
	Fn1001(m, b+992, b+560)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	aq = b + 992
B:
	k = *(*float64)(unsafe.Add(a, uint32(aq)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto C
	}
	as = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
D:
	if as&ap != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
e:
	m.G0 = b + 1136
	return
b:
	av = 72
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(aw<<1)+uint32(_consts[10]))))
	r = aw * 12
	o = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[11])))
	df = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[12])))
	if uint32(df) <= uint32(o) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[11]))) = o + ax
	dg = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*uint8)(unsafe.Add(a, uint32(dg+int32(uint32(o)>>4)))) = uint8(av)
	l = o
F:
	p = ab + l
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = l + 16
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = ay
	U = 4639587225493831680
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = U
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = U
	Fn2574(m, l, ay, b+480)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = e
	W = 4639587225493831680
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = W
	X = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = X
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(l)
	Y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Y
	cx = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cx
	Fn776(m, b+1008, b+464, b+448, b+432, b+416)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = aa
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	Fn984(m, b+880, b+400, b+384, b+368, b+352)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cz
	Fn2499(m, b+336)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn2501(m, 42, 67560)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn2501(m, 42, 67560)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn2501(m, 42, 67560)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn2501(m, 42, 67560)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn2501(m, 42, 67560)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn2501(m, 42, 67560)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 2
	dm = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(dm) == 0 {
		goto j
	}
	goto h
a:
	return
l:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		ac = 0
		goto L
	}
	aA = float64(4.294967296e+09)
	s = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), aA)), f)
	if base.F64_lt(s, float64(0)) != 0 {
		goto M
	}
	aB = s
N:
	ac = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aB))
L:
	ad = ac
	goto m
M:
	aB = base.F64_add(s, aA)
	goto N
o:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		af = 0
		goto O
	}
	aC = float64(4.294967296e+09)
	t = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), aC)), g)
	if base.F64_lt(t, float64(0)) != 0 {
		goto P
	}
	aD = t
Q:
	af = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aD))
O:
	ag = af
	goto p
P:
	aD = base.F64_add(t, aC)
	goto Q
r:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		ai = 0
		goto R
	}
	aF = float64(4.294967296e+09)
	u = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), aF)), h)
	if base.F64_lt(u, float64(0)) != 0 {
		goto S
	}
	aG = u
T:
	ai = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aG))
R:
	aj = ai
	goto s
S:
	aG = base.F64_add(u, aF)
	goto T
u:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		al = 0
		goto U
	}
	aH = float64(4.294967296e+09)
	v = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), aH)), i)
	if base.F64_lt(v, float64(0)) != 0 {
		goto V
	}
	aI = v
W:
	al = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aI))
U:
	am = al
	goto v
V:
	aI = base.F64_add(v, aH)
	goto W
d:
	if z != 7 {
		goto X
	}
	if base.I32_trunc_sat_f64_u(aJ) == 0 {
		goto c
	}
X:
	bz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bA
	Fn2612(m, b+1120, b+544, 87840, 1403000)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bE
	Fn2612(m, b+1008, b+528, 87840, 1403072)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = q
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bF
	aO = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	aP = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	C = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	if C != 1 {
		goto Y
	}
	if q != 1 {
		goto b
	}
	if base.F64_ne(aO, aP) != 0 {
		goto b
	}
c:
	bK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bL
	Fn2612(m, b+1008, b+320, 87840, 1403144)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = D
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bM
	if base.I32_wrap_i64(D) != 7 {
		goto Z
	}
	do = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	if base.I32_trunc_sat_f64_u(do) == 0 {
		goto f
	}
Z:
	bN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bO
	Fn2612(m, b+1008, b+304, 87840, 1403216)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = F
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l2))) = F
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bQ
	Fn2612(m, b+1008, b+288, 87904, 1403288)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = H
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = G
	Fn100(m, l4, l1, b+272, b+256)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cX == 0 {
		goto K
	}
	bT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bW
	Fn1531(m, b+1008, b+240, 87840, b+224, 1403360, 1)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bY
	I = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if I == 0 {
		goto J
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b2
	Fn1531(m, b+1008, b+208, 4488, b+192, 1403432, 1)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = b4
	J = I
aa:
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b6
	Fn2612(m, b+1008, b+176, 87808, 1403504)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = K
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = b7
	if base.I32_wrap_i64(K) != 7 {
		goto ab
	}
	dp = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	if base.I32_trunc_sat_f64_u(dp) == 0 {
		goto ac
	}
ab:
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b9
	Fn2612(m, b+1008, b+160, 87808, 1403576)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = N
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(l2))) = N
	ca = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cd
	Fn2612(m, b+1056, b+144, 87904, 1403648)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ch
	Fn100(m, b+1040, l1, b+128, b+112)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	if c4 == 0 {
		goto I
	}
	ci = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cl
	Fn1531(m, b+1024, b+96, 87808, b+80, 1403720, 1)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = O
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(l4))) = cm
	P = O & 4294967295
	if P == 0 {
		goto H
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cq
	Fn1531(m, b+1008, b+64, 4488, b+48, 1403792, 1)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	J = P
	goto aa
x:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto e
z:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		ao = 0
		goto ad
	}
	aK = float64(4.294967296e+09)
	w = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), aK)), j)
	if base.F64_lt(w, float64(0)) != 0 {
		goto ae
	}
	aL = w
af:
	ao = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aL))
ad:
	ap = ao
	goto A
ae:
	aL = base.F64_add(w, aK)
	goto af
C:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		ar = 0
		goto ag
	}
	aM = float64(4.294967296e+09)
	x = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), aM)), k)
	if base.F64_lt(x, float64(0)) != 0 {
		goto ah
	}
	aN = x
ai:
	ar = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aN))
ag:
	as = ar
	goto D
ah:
	aN = base.F64_add(x, aM)
	goto ai
Y:
	at = base.I32_wrap_i64(q)
	au = base.I32_wrap_i64(C)
	if au&-129 != 67 {
		goto aj
	}
	if at&-129 == 67 {
		goto ak
	}
aj:
	if au != at {
		goto b
	}
	if base.I32_trunc_sat_f64_u(aO) == base.I32_trunc_sat_f64_u(aP) {
		goto c
	}
	goto b
ak:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bJ
	cS = Fn2594(m, b+512, b+496)
	a = m.M
	if cS == 0 {
		goto b
	}
	goto c
f:
	cv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cw
	Fn2612(m, b+1008, b, 87840, 1403936)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = T
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	goto e
ac:
	if base.I32_wrap_i64(J) == 0 {
		goto G
	}
	Q = 7
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = Q
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = R
	cr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cr
	Fn1531(m, b+1008, b+32, 87808, b+16, 1403864, 1)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cu
	goto f
E:
	dh = Fn2503(m, ax, av)
	a = m.M
	l = dh
	goto F
}
func Fn187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, S, T, bu, bv, bw, bx, by, e, bz, bA, U, bB, bC, bD, bE int64
	var bF, V, W, X, y, Y, bG, bH, bI, bJ, bK, bL, bM, w, f, bN int64
	var bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int64
	var b4, Z, aa, b5, ab, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, g int64
	var cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, ac, cr, cs, ct, cu int64
	var cv, cw, cx, ad, ae, cy, cz, af, cA, cB, cC, cD, cE, ag, cF, cG int64
	var cH, cI, cJ, ah, ai, cK, cL, cM, cN, cO, aj, cP, cQ, cR, ak int64
	var cS, b, cT, cU, cV, al, am, an, cW, ao, ap, aq, cX, ar, as, A int32
	var cY, x, at, B, cZ, c0, au, av, aw, c1, c2, ax, ay, az, z, aA int32
	var h, aB, C, c3, c4, c5, aC, c6, c7, c8, c9, da, aD, aE, aF, aG int32
	var db, aH, aI, aJ, aK, dc, aL, i, D, E, dd, de, df, aM, dg, dh int32
	var di, aN, aO, aP, dj, aQ, aR, aS, dk, dl, dm, dn, aT, aU, aV, do int32
	var aW, aX, aY, dp, dq, dr, ds, aZ, a0, a1, dt, a2, a3, a4, du, a5 int32
	var dv int32
	var j, a6, F, a7, k, a8, G, a9, l, dw, dx, c, ba, H, bb, n float64
	var bc, I, bd, dy, o, be, J, bf, p, bg, K, bh, dz, q, bi, L float64
	var bj, r, bk, N, bl, dA, s, bm, O, bn, t, bo, P, bp, u, bq float64
	var Q, br, v, bs, R, bt float64
	_ = c1
	d = 0
	cS = m.G0
	b = cS - 912
	m.G0 = b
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
	cT = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cT == 0 {
		goto p
	}
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = S
	T = 4680962947558670336
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = T
	bu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = S
	Fn1139(m, b+880, b+624, b+608, -30831259)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if bw == 1 {
		al = b + 880
		goto q
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = by
	Fn1001(m, b+752, b+592)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	al = b + 752
q:
	j = *(*float64)(unsafe.Add(a, uint32(al)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto r
	}
	an = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
s:
	e = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if e == 1 {
		ao = l3
		goto t
	}
	bz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bA
	Fn1001(m, b+736, b+576)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	ao = b + 736
t:
	k = *(*float64)(unsafe.Add(a, uint32(ao)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto u
	}
	aq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
v:
	U = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_s(aq | an)
	bB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = U
	Fn1531(m, b+896, b+560, 90608, b+544, 1262384, 1)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto h
	}
	A = base.I32_trunc_sat_f64_s(l)
w:
	bE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bF
	Fn2612(m, b+752, b+528, 90632, 1262456)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = W
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(l2))) = W
	if A == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	at = x + l1
	B = A
x:
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_s(B)
	X = int64(*(*uint8)(unsafe.Add(a, uint32(at)+640)))
	dw = *(*float64)(unsafe.Add(a, uint32(at)+632))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = dw
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = y
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Y
	bG = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bH
	Fn1682(m, b+864, b+512, b+496, b+480)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if bI == 1 {
		au = b + 864
		goto y
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bK
	Fn1001(m, b+752, b+464)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	au = b + 752
y:
	dx = *(*float64)(unsafe.Add(a, uint32(au)))
	c = base.F64_sub(float64(31), dx)
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto z
	}
	aw = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
A:
	c1 = base.B2i32(e == 1)
	if e == 1 {
		ax = l3
		goto B
	}
	bL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bM
	Fn1001(m, b+752, b+448)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	ax = b + 752
B:
	n = *(*float64)(unsafe.Add(a, uint32(ax)))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto C
	}
	az = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
D:
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = c
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	z = base.I32_wrap_i64(w)
	if z != 72 {
		goto E
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto j
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto j
	}
	h = base.I32_trunc_sat_f64_u(c)
F:
	if 2147483646 < uint32(h) {
		goto k
	}
	if base.F64_ne(c, base.F64_convert_i32_u(h)) != 0 {
		goto k
	}
	dy = *(*float64)(unsafe.Add(a, uint32(l2)))
	aB = base.I32_trunc_sat_f64_u(dy)
	C = x + aB
	c3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(c3) <= uint32(h) {
		goto d
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(c4) <= uint32(h) {
		goto d
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	f = *(*int64)(unsafe.Add(a, uint32(x+c5+h<<3)))
	if f == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(f) {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = f
e:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aa
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = b5
	if base.I32_wrap_i64(aa) != 0 {
		goto H
	}
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(aB)
	ab = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ab
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b6
	Fn1583(m, b+752, b+336, h)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = b8
H:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ca
f:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if cb == 1 {
		aD = b + 880
		goto I
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cd
	Fn1001(m, b+752, b+320)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	aD = b + 752
I:
	o = *(*float64)(unsafe.Add(a, uint32(aD)))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto J
	}
	aF = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
K:
	aG = int32(1) << (uint(aw) % 32)
	if e == 1 {
		aH = l3
		goto L
	}
	ce = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cf
	Fn1001(m, b+736, b+304)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	aH = b + 736
L:
	p = *(*float64)(unsafe.Add(a, uint32(aH)))
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) == 0 {
		goto M
	}
	aJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
N:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	aK = aJ&aF | az&aG
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_s(aK)
	if aK == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = c
	if z == 72 {
		goto O
	}
	if z != 0 {
		goto P
	}
	Fn2501(m, 42, 67560)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn2501(m, 42, 67560)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
r:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		am = 0
		goto Q
	}
	a6 = float64(4.294967296e+09)
	F = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), a6)), j)
	if base.F64_lt(F, float64(0)) != 0 {
		goto R
	}
	a7 = F
S:
	am = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a7))
Q:
	an = am
	goto s
R:
	a7 = base.F64_add(F, a6)
	goto S
u:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		ap = 0
		goto T
	}
	a8 = float64(4.294967296e+09)
	G = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), a8)), k)
	if base.F64_lt(G, float64(0)) != 0 {
		goto U
	}
	a9 = G
V:
	ap = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a9))
T:
	aq = ap
	goto v
U:
	a9 = base.F64_add(G, a8)
	goto V
h:
	if base.F64_lt(l, float64(0)) != 0 {
		goto W
	}
	ar = 2147483647
X:
	if base.F64_ne(l, l) != 0 {
		goto Y
	}
	as = ar
Z:
	A = as
	goto w
W:
	ar = -2147483648
	goto X
Y:
	as = 0
	goto Z
i:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
	m.G0 = b + 912
	return
z:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		av = 0
		goto aa
	}
	ba = float64(4.294967296e+09)
	H = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), ba)), c)
	if base.F64_lt(H, float64(0)) != 0 {
		goto ab
	}
	bb = H
ac:
	av = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bb))
aa:
	aw = av
	goto A
ab:
	bb = base.F64_add(H, ba)
	goto ac
C:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		ay = 0
		goto ad
	}
	bc = float64(4.294967296e+09)
	I = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), bc)), n)
	if base.F64_lt(I, float64(0)) != 0 {
		goto ae
	}
	bd = I
af:
	ay = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bd))
ad:
	az = ay
	goto D
ae:
	bd = base.F64_add(I, bc)
	goto af
d:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = Z
	goto e
E:
	if z&-129 != 67 {
		goto ag
	}
	bT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bW
	Fn1086(m, b+752, b+400, b+384)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bY
	goto f
j:
	if base.F64_gt(c, float64(0)) != 0 {
		goto ah
	}
	aA = 0
ai:
	h = aA
	goto F
ah:
	aA = -1
	goto ai
k:
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bQ
	Fn1683(m, b+752, b+368, b+352)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bS
	goto f
G:
	if f&4398046511104 != 0 {
		aC = b + 752
		*(*int64)(unsafe.Add(a, uint32(aC)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aC))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto e
ag:
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b2
	Fn1683(m, b+752, b+432, b+416)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = b4
	goto f
J:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		aE = 0
		goto aj
	}
	be = float64(4.294967296e+09)
	J = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), be)), o)
	if base.F64_lt(J, float64(0)) != 0 {
		goto ak
	}
	bf = J
al:
	aE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bf))
aj:
	aF = aE
	goto K
ak:
	bf = base.F64_add(J, be)
	goto al
M:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		aI = 0
		goto am
	}
	bg = float64(4.294967296e+09)
	K = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), bg)), p)
	if base.F64_lt(K, float64(0)) != 0 {
		goto an
	}
	bh = K
ao:
	aI = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bh))
am:
	aJ = aI
	goto N
an:
	bh = base.F64_add(K, bg)
	goto ao
b:
	a5 = B & int32(int64(aG)^int64(int32(-1)))
	if a5 != 0 {
		B = a5
		goto x
	}
	goto i
c:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ai
	cK = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cK
	if ai == 1 {
		aZ = b + 816
		goto ap
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cM
	Fn1001(m, b+752, b+160)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	aZ = b + 752
ap:
	u = *(*float64)(unsafe.Add(a, uint32(aZ)))
	if base.F64_lt(base.F64_abs(u), float64(9.223372036854776e+18)) == 0 {
		goto aq
	}
	a1 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
ar:
	if e == 1 {
		a2 = l3
		goto as
	}
	cN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cO
	Fn1001(m, b+736, b+144)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	a2 = b + 736
as:
	v = *(*float64)(unsafe.Add(a, uint32(a2)))
	if base.F64_lt(base.F64_abs(v), float64(9.223372036854776e+18)) == 0 {
		goto at
	}
	a4 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
au:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(a4 | a1)
	aj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	cP = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cP
	Fn2578(m, D, i, b+128)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cR
	goto b
g:
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ah
	goto c
l:
	Fn2501(m, 42, 96544)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn2501(m, 42, 96544)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	if w == 0 {
		goto l
	}
	if w != 7 {
		goto av
	}
	dA = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(dA) == 0 {
		goto l
	}
av:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cx
	Fn1041(m, b+752, b+112)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ae
	cy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ad
	Fn1121(m, b+752, b+96, b+80)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = af
	cA = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cA
	if af == 1 {
		aT = b + 816
		goto aw
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cC
	Fn1001(m, b+736, b+64)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	aT = b + 736
aw:
	s = *(*float64)(unsafe.Add(a, uint32(aT)))
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) == 0 {
		goto ax
	}
	aV = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
ay:
	if e == 1 {
		aW = l3
		goto az
	}
	cD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cE
	Fn1001(m, b+640, b+48)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	aW = b + 640
az:
	t = *(*float64)(unsafe.Add(a, uint32(aW)))
	if base.F64_lt(base.F64_abs(t), float64(9.223372036854776e+18)) == 0 {
		goto aA
	}
	aY = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(t))
aB:
	ag = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ag
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_s(aY | aV)
	cF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b))) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	Fn1126(m, b+752, b+32, b+16, b)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto b
O:
	dz = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(c, float64(-1)) == 0 {
		goto n
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto n
	}
	i = base.I32_trunc_sat_f64_u(c)
aC:
	D = base.I32_trunc_sat_f64_u(dz)
	if 2147483646 < uint32(i) {
		goto o
	}
	if base.F64_ne(c, base.F64_convert_i32_u(i)) != 0 {
		goto o
	}
	E = x + D
	dd = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(dd) <= uint32(i) {
		goto g
	}
	de = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(de) <= uint32(i) {
		goto g
	}
	df = *(*int32)(unsafe.Add(a, uint32(E)+4))
	g = *(*int64)(unsafe.Add(a, uint32(x+df+i<<3)))
	if g == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(g) {
		goto aD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = g
	goto c
n:
	if base.F64_gt(c, float64(0)) != 0 {
		goto aE
	}
	aL = 0
aF:
	i = aL
	goto aC
aE:
	aL = -1
	goto aF
o:
	if w == 0 {
		goto m
	}
	if w != 7 {
		goto aG
	}
	if D == 0 {
		goto m
	}
aG:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ch
	Fn1041(m, b+816, b+288)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cl
	Fn1121(m, b+800, b+272, b+256)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if cm == 1 {
		aN = b + 800
		goto aH
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = co
	Fn1001(m, b+752, b+240)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	aN = b + 752
aH:
	q = *(*float64)(unsafe.Add(a, uint32(aN)))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto aI
	}
	aP = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
aJ:
	if e == 1 {
		aQ = l3
		goto aK
	}
	cp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cq
	Fn1001(m, b+736, b+224)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	aQ = b + 736
aK:
	r = *(*float64)(unsafe.Add(a, uint32(aQ)))
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) == 0 {
		goto aL
	}
	aS = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
aM:
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_s(aS | aP)
	cr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ac
	Fn1126(m, b+832, b+208, b+192, b+176)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto b
aD:
	if g&4398046511104 != 0 {
		aM = b + 752
		*(*int64)(unsafe.Add(a, uint32(aM)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aM))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto c
aI:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		aO = 0
		goto aN
	}
	bi = float64(4.294967296e+09)
	L = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), bi)), q)
	if base.F64_lt(L, float64(0)) != 0 {
		goto aO
	}
	bj = L
aP:
	aO = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bj))
aN:
	aP = aO
	goto aJ
aO:
	bj = base.F64_add(L, bi)
	goto aP
aL:
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		aR = 0
		goto aQ
	}
	bk = float64(4.294967296e+09)
	N = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), bk)), r)
	if base.F64_lt(N, float64(0)) != 0 {
		goto aR
	}
	bl = N
aS:
	aR = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bl))
aQ:
	aS = aR
	goto aM
aR:
	bl = base.F64_add(N, bk)
	goto aS
ax:
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		aU = 0
		goto aT
	}
	bm = float64(4.294967296e+09)
	O = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), bm)), s)
	if base.F64_lt(O, float64(0)) != 0 {
		goto aU
	}
	bn = O
aV:
	aU = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bn))
aT:
	aV = aU
	goto ay
aU:
	bn = base.F64_add(O, bm)
	goto aV
aA:
	if 9218868437227405311 < base.I64_reinterpret_f64(t)&9223372036854775807 {
		aX = 0
		goto aW
	}
	bo = float64(4.294967296e+09)
	P = base.F64_copysign(base.F64_sub(t, base.F64_mul(base.F64_trunc(base.F64_mul(t, float64(2.3283064365386963e-10))), bo)), t)
	if base.F64_lt(P, float64(0)) != 0 {
		goto aX
	}
	bp = P
aY:
	aX = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bp))
aW:
	aY = aX
	goto aB
aX:
	bp = base.F64_add(P, bo)
	goto aY
aq:
	if 9218868437227405311 < base.I64_reinterpret_f64(u)&9223372036854775807 {
		a0 = 0
		goto aZ
	}
	bq = float64(4.294967296e+09)
	Q = base.F64_copysign(base.F64_sub(u, base.F64_mul(base.F64_trunc(base.F64_mul(u, float64(2.3283064365386963e-10))), bq)), u)
	if base.F64_lt(Q, float64(0)) != 0 {
		goto a0
	}
	br = Q
a1:
	a0 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(br))
aZ:
	a1 = a0
	goto ar
a0:
	br = base.F64_add(Q, bq)
	goto a1
at:
	if 9218868437227405311 < base.I64_reinterpret_f64(v)&9223372036854775807 {
		a3 = 0
		goto a2
	}
	bs = float64(4.294967296e+09)
	R = base.F64_copysign(base.F64_sub(v, base.F64_mul(base.F64_trunc(base.F64_mul(v, float64(2.3283064365386963e-10))), bs)), v)
	if base.F64_lt(R, float64(0)) != 0 {
		goto a3
	}
	bt = R
a4:
	a3 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bt))
a2:
	a4 = a3
	goto au
a3:
	bt = base.F64_add(R, bs)
	goto a4
}
func Fn563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, aa, l, ab, ac, s, f, t, u, ad, ae, af, ag, ah, ai, aj int64
	var v, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, w, aw, ax int64
	var x, ay, y, z, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int64
	var aL, aM, aN, A, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, B int64
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, C int64
	var ba, b, h, g, bb, bc, c, D, n, bd, be, bf, E, bg, bh, bi int32
	var bj, bk, bl, bm, F, G, o, bn, p, H, bo, bp, bq, br, bs, I int32
	var bt, bu, bv, J, bw, bx, by, K, L, bz, N, O, q, i, bA, bB int32
	var bC, bD, j, bE, bF, k, P, Q, R, d, bG, S, bH, bI, bJ, bK int32
	var bL, T, bM, bN, bO, bP int32
	var bQ, bR, U, bS, bT, bU, V, r, bV, bW, W, X, bX, Y, bY, Z float64
	var bZ, b0, b1 float64
	e = 0
	ba = m.G0
	b = ba - 576
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e
	aa = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if aa&4294967167 != 67 {
		goto b
	}
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	h = base.I32_wrap_i64(l)
	if h != 33 {
		goto i
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ac
	g = b + 480
	bb = 0
	bc = m.G0
	c = bc - 48
	m.G0 = c
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	bQ = *(*float64)(unsafe.Add(a, uint32(b+432)))
	n = D + base.I32_trunc_sat_f64_u(bQ)
	bd = *(*int32)(unsafe.Add(a, uint32(n)))
	if bd == bb {
		goto j
	}
	be = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if be != 0 {
		goto k
	}
j:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = s
c:
	u = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = u
	ad = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ad
	E = base.I32_wrap_i64(u)
	if E == 33 {
		goto l
	}
	if E != 6 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(g))) = 4665034322607079424
d:
	m.G0 = c + 48
	ag = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ah
	bg = Fn2593(m, b+416, 7576, 6)
	a = m.M
	U = base.F64_convert_i32_s(bg)
n:
	if base.F64_eq(U, float64(0)) != 0 {
		goto o
	}
	if h != 7 {
		goto p
	}
	bS = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(bS) == 0 {
		goto e
	}
p:
	ai = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aj
	Fn2612(m, b+544, b+400, 72896, 1097288)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if v == 0 {
		goto f
	}
	if v != 7 {
		goto q
	}
	bT = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.I32_trunc_sat_f64_u(bT) == 0 {
		goto f
	}
q:
	ak = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = al
	Fn2612(m, b+560, b+384, 72896, 1097360)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = an
	bj = Fn2593(m, b+368, 73024, 6)
	a = m.M
	if bj == 0 {
		goto b
	}
f:
	ao = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ap
	Fn2612(m, b+544, b+352, 72896, 1097432)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = at
	Fn2612(m, b+528, b+336, 72824, 1097504)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = av
	w = *(*int64)(unsafe.Add(a, uint32(b)+536))
	bU = *(*float64)(unsafe.Add(a, uint32(b)+528))
	bm = Fn2593(m, b+320, 72904, 4)
	a = m.M
	if bm == 0 {
		goto r
	}
	o = 195
	r = float64(0)
g:
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 37
	bn = 0
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	H = p + l1
	bV = *(*float64)(unsafe.Add(a, uint32(H)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bV
	x = int64(*(*uint8)(unsafe.Add(a, uint32(H)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = x
	ay = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ay
	Fn2612(m, b+464, b+288, 72408, 1097576)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = y
	Fn2612(m, b+512, b+272, 72312, 1097648)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aA
	Fn2612(m, b+464, b+256, 72912, 1097720)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if aB&4294967167 != 67 {
		I = 0
		W = float64(0)
		goto s
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aD
	Fn2612(m, b+464, b+240, 72912, 1097792)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+472)))
	bW = *(*float64)(unsafe.Add(a, uint32(b)+464))
	I = bs
	W = bW
s:
	aE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aF
	Fn2612(m, b+464, b+224, 73040, 1097864)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	X = float64(0)
	aG = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if aG&4294967167 != 67 {
		J = bn
		Y = X
		goto t
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aI
	Fn2612(m, b+464, b+208, 73040, 1097936)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+472)))
	bX = *(*float64)(unsafe.Add(a, uint32(b)+464))
	J = bv
	Y = bX
t:
	aJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aK
	Fn2612(m, b+464, b+192, 72928, 1098008)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if aL&4294967167 != 67 {
		Z = X
		K = 0
		goto u
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aN
	Fn2612(m, b+464, b+176, 72928, 1098080)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(b)+472)))
	bY = *(*float64)(unsafe.Add(a, uint32(b)+464))
	Z = bY
	K = by
u:
	L = b + 496
	bz = 4
	N = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[10]))))
	q = N * 12
	i = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[11])))
	bA = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[12])))
	if uint32(bA) <= uint32(i) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[11]))) = i + O
	bB = *(*int32)(unsafe.Add(a, _consts[13]))
	bC = 7
	*(*uint8)(unsafe.Add(a, uint32(bB+int32(uint32(i)>>4)))) = uint8(bC)
	j = i
w:
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(L))) = base.F64_convert_i32_u(j)
	bE = 0
	bF = *(*int32)(unsafe.Add(a, _consts[0]))
	k = bF + j
	*(*uint16)(unsafe.Add(a, uint32(k)+2)) = uint16(bz)
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(bE)
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = 65536
	P = j + 16
	Q = 2147483647
	if uint32(P) < uint32(Q) {
		goto x
	}
	R = Q
y:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = R
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+496))
	d = p + base.I32_trunc_sat_f64_u(bZ)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(J)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(K)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = W
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = r
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = Y
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = Z
	bG = 4
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(bG)
	S = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[15])))
	if S != 0 {
		goto z
	}
	bH = Fn2581(m, 73128)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(bH)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = A
	aO = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aQ
	Fn1456(m, b+464, b+160, 1055240, b+144)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
A:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aW = *(*int64)(unsafe.Add(a, uint32(l4)))
	aX = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aV
	Fn1689(m, b+464, b+128, b+112, b+96, b+80)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
b:
	bP = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bP == 0 {
		goto B
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a9
C:
	m.G0 = b + 576
	return
i:
	U = base.F64_convert_i32_u(base.B2i32(2 < uint32(h&-5)) & base.B2i32(h&-129 != 67))
	goto n
k:
	bf = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f = *(*int64)(unsafe.Add(a, uint32(D+bf)))
	if f == 0 {
		t = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = t
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = t
		goto c
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
		goto c
	}
	if f&4398046511104 != 0 {
		Fn2482(m, c+32, f)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto c
m:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(g))) = 4665051914793123840
	goto d
l:
	ae = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = af
	Fn1283(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	bR = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bR))
	goto d
h:
	bL = *(*int32)(unsafe.Add(a, _consts[0]))
	T = bL + l1
	b1 = *(*float64)(unsafe.Add(a, uint32(T)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = b1
	B = int64(*(*uint8)(unsafe.Add(a, uint32(T)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aZ
	Fn2612(m, b+528, b+64, 72408, 1098152)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a1
	Fn2612(m, b+512, b+48, 72312, 1098224)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a7
	Fn1682(m, b+464, b+32, b+16, b)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto b
e:
	if l != 7 {
		goto b
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(b0) != 0 {
		goto b
	}
	goto h
o:
	if l == 0 {
		goto h
	}
	goto e
a:
	return
r:
	if w&4294967167 != 67 {
		o = 0
		r = float64(0)
		goto g
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ax
	F = Fn2593(m, b+304, 72840, 15)
	a = m.M
	if F != 0 {
		goto D
	}
	G = -61
E:
	if F != 0 {
		goto F
	}
	V = float64(0)
G:
	o = G
	r = V
	goto g
D:
	G = base.I32_wrap_i64(w)
	goto E
F:
	V = bU
	goto G
v:
	bD = Fn2503(m, O, 7)
	a = m.M
	j = bD
	goto w
x:
	R = P
	goto y
z:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(S)
	goto A
B:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	goto C
}
func Fn586(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var c, av, aw, ax, ay, z, A, B, az, aA, aB, aC, aD, C, D, aE int64
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, E, F, e, G int64
	var H, aR, I, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int64
	var a5, f, J, a6, a7, a8, o, a9, ba, bb, bc, bd, g, be, bf, bg int64
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, K, L, bu int64
	var N, bv, bw, bx, by, bz, O, P, Q, R, p, bA, bB, bC, bD, bE int64
	var bF, bG, S, bH, bI, bJ, bK, T, bL, bM, bN, bO, U, bP, V, W int64
	var bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5 int64
	var b6, b7, b8, q, r, X, Y, b9, ca, cb, cc, cd, ce, cf, cg, ch int64
	var ci, Z int64
	var cj, a, ck, cl, h, cm, cn, co, cp, cq, cr, aa, cs, ct, cu, cv int32
	var ab, i, ac, ad, s, cw, cx, cy, ae, cz, cA, cB, t, cC, af, u int32
	var v, ag, cD, cE, cF, cG, ah, j, ai, w, cH, cI, cJ, aj, cK, cL int32
	var cM, cN, cO, cP, ak, cQ, al, cR, cS, cT, cU, cV, cW, cX, cY, n int32
	var cZ, c0, c1 int32
	var c2, c3, x, am, an, c4, c5, ao, ap, l, c6, c7, k, aq, d, c8 float64
	var c9, y, da, db, ar, as, at, au, dc, dd float64
	_ = cC
	c = 0
	cj = m.G0
	a = cj - 976
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = c
	av = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = ay
	Fn2612(m, a+960, a+736, 94168, 1208744)
	b = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	c2 = *(*float64)(unsafe.Add(b, uint32(a)+960))
	*(*float64)(unsafe.Add(b, uint32(a)+912)) = c2
	z = 4681479168267911168
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = z
	A = 195
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = B
	az = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	aB = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = aA
	Fn1682(m, a+944, a+720, a+704, a+688)
	b = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(a)+952))
	if h != 72 {
		goto w
	}
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = 1
	cm = *(*int32)(unsafe.Add(b, _consts[0]))
	c3 = *(*float64)(unsafe.Add(b, uint32(a)+944))
	cn = *(*int32)(unsafe.Add(b, uint32(cm+base.I32_trunc_sat_f64_u(c3))))
	*(*float64)(unsafe.Add(b, uint32(a)+928)) = base.F64_convert_i32_u(cn)
x:
	C = *(*int64)(unsafe.Add(b, uint32(a)+936))
	if 1 < uint64(C+-1) {
		goto y
	}
	x = float64(0)
	am = *(*float64)(unsafe.Add(b, uint32(a)+928))
	if base.F64_gt(am, x)|base.F64_lt(am, x) == 1 {
		goto k
	}
	k = x
	f = 7
e:
	J = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = f
	t = *(*int32)(unsafe.Add(b, _consts[0]))
	aq = *(*float64)(unsafe.Add(b, uint32(l2)))
	*(*float64)(unsafe.Add(b, uint32(a)+848)) = k
	cC = base.B2i32(h != 72)
	af = base.I32_wrap_i64(f)
	u = -129
	v = 67
	ag = base.I32_wrap_i64(J)
	d = float64(0)
l:
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+928)) = d
	if h != 72 {
		goto z
	}
	c8 = *(*float64)(unsafe.Add(b, uint32(a)+944))
	cD = *(*int32)(unsafe.Add(b, uint32(t+base.I32_trunc_sat_f64_u(c8))))
	o = 1
	y = base.F64_convert_i32_u(cD)
A:
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = o
	*(*float64)(unsafe.Add(b, uint32(a)+960)) = y
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+936))
	if a9 != 1 {
		goto m
	}
	if o != 1 {
		goto m
	}
	da = *(*float64)(unsafe.Add(b, uint32(a)+928))
	if base.F64_lt(da, y) != 0 {
		goto n
	}
b:
	T = *(*int64)(unsafe.Add(b, uint32(a)+856))
	if 1 < uint64(T+-1) {
		goto B
	}
	at = *(*float64)(unsafe.Add(b, uint32(a)+848))
	au = float64(0)
	if base.F64_gt(at, au)|base.F64_lt(at, au) == 1 {
		goto f
	}
o:
	b2 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = b3
	Fn2612(m, a+960, a+112, 72672, 1209176)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+968))
	if b4 != 1 {
		n = l3
		goto p
	}
	dd = *(*float64)(unsafe.Add(b, uint32(a)+960))
	if base.F64_ne(dd, float64(9)) != 0 {
		n = l3
		goto p
	}
	b5 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = b6
	Fn2612(m, a+960, a+96, 88264, 1209248)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = b8
	n = a + 896
p:
	q = *(*int64)(unsafe.Add(b, uint32(n)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = q
	r = *(*int64)(unsafe.Add(b, uint32(n)))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = q
	Fn2612(m, a+960, a+80, 97272, 1209320)
	b = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = X
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ca
	Fn2612(m, a+800, a+64, 93304, 1209392)
	b = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	cg = *(*int64)(unsafe.Add(b, uint32(l1)))
	ch = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a))) = ci
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = cg
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = cf
	Fn1689(m, a+960, a+48, a+32, a+16, a)
	b = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
C:
	Z = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = Z
	*(*int64)(unsafe.Add(b, uint32(l0))) = Z
	m.G0 = a + 976
	return
a:
	return
w:
	aC = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = aD
	Fn1690(m, a+928, a+672)
	b = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto x
k:
	if h == 72 {
		goto D
	}
	aG = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = aH
	Fn1690(m, a+912, a+640)
	b = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(b, uint32(a)+920))
	if aI == 1 {
		aa = a + 912
		goto E
	}
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = aK
	Fn1001(m, a+960, a+624)
	b = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	aa = a + 960
E:
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = 1
	c4 = *(*float64)(unsafe.Add(b, uint32(aa)))
	*(*float64)(unsafe.Add(b, uint32(a)+896)) = base.F64_add(c4, float64(-1))
	if h&-129 != 67 {
		goto F
	}
	aL = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aO
	Fn1086(m, a+960, a+576, a+560)
	b = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = aQ
g:
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+888))
	c7 = *(*float64)(unsafe.Add(b, uint32(a)+880))
	k = c7
	f = a5
	goto e
y:
	an = float64(0)
	D = 7
	if C == 0 {
		k = an
		f = D
		goto e
	}
	aE = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = aF
	cp = Fn2487(m, a+656)
	b = m.M
	if cp == 0 {
		k = an
		f = D
		goto e
	}
	goto k
F:
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = a2
	Fn1683(m, a+960, a+608, a+592)
	b = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = a4
	goto g
D:
	E = 1
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = E
	ct = 0
	cu = *(*int32)(unsafe.Add(b, _consts[0]))
	c5 = *(*float64)(unsafe.Add(b, uint32(a)+944))
	cv = *(*int32)(unsafe.Add(b, uint32(cu+base.I32_trunc_sat_f64_u(c5))))
	ao = base.F64_convert_i32_u(cv)
	*(*float64)(unsafe.Add(b, uint32(a)+912)) = ao
	ap = float64(-1)
	l = base.F64_add(ao, ap)
	*(*float64)(unsafe.Add(b, uint32(a)+896)) = l
	if base.F64_gt(l, ap) == ct {
		goto q
	}
	if base.F64_lt(l, float64(4.294967296e+09)) == 0 {
		goto q
	}
	i = base.I32_trunc_sat_f64_u(l)
G:
	if 2147483646 < uint32(i) {
		goto r
	}
	if base.F64_ne(l, base.F64_convert_i32_u(i)) != 0 {
		goto r
	}
	ac = *(*int32)(unsafe.Add(b, _consts[0]))
	c6 = *(*float64)(unsafe.Add(b, uint32(a)+944))
	ad = base.I32_trunc_sat_f64_u(c6)
	s = ac + ad
	cw = *(*int32)(unsafe.Add(b, uint32(s)))
	if uint32(cw) <= uint32(i) {
		goto H
	}
	cx = *(*int32)(unsafe.Add(b, uint32(s)+8))
	if uint32(i) < uint32(cx) {
		goto I
	}
H:
	F = 0
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = F
d:
	H = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = H
	aR = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = aR
	if base.I32_wrap_i64(H) != 0 {
		goto J
	}
	*(*float64)(unsafe.Add(b, uint32(a)+768)) = base.F64_convert_i32_u(ad)
	I = 72
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = I
	aS = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aS
	Fn1583(m, a+864, a+512, i)
	b = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
J:
	aT = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = aU
	goto g
q:
	if base.F64_gt(l, float64(0)) != 0 {
		goto K
	}
	ab = 0
L:
	i = ab
	goto G
K:
	ab = -1
	goto L
r:
	aV = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = aY
	Fn1683(m, a+880, a+544, a+528)
	b = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto g
I:
	cy = *(*int32)(unsafe.Add(b, uint32(s)+4))
	e = *(*int64)(unsafe.Add(b, uint32(ac+cy+i<<3)))
	if e == 0 {
		G = 0
		*(*int64)(unsafe.Add(b, uint32(a)+968)) = G
		*(*int64)(unsafe.Add(b, uint32(a)+960)) = G
		goto d
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(b, uint32(a)+968)) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+960)) = e
		goto d
	}
	if e&4398046511104 != 0 {
		ae = a + 960
		*(*int64)(unsafe.Add(b, uint32(ae)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ae))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+960)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto d
z:
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = a7
	Fn1690(m, a+960, a+496)
	b = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+968))
	c9 = *(*float64)(unsafe.Add(b, uint32(a)+960))
	o = a8
	y = c9
	goto A
n:
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+912)) = d
	if h != 72 {
		goto M
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto s
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto s
	}
	j = base.I32_trunc_sat_f64_u(d)
N:
	if 2147483646 < uint32(j) {
		goto t
	}
	if base.F64_ne(d, base.F64_convert_i32_u(j)) != 0 {
		goto t
	}
	db = *(*float64)(unsafe.Add(b, uint32(a)+944))
	ai = base.I32_trunc_sat_f64_u(db)
	w = t + ai
	cH = *(*int32)(unsafe.Add(b, uint32(w)))
	if uint32(cH) <= uint32(j) {
		goto h
	}
	cI = *(*int32)(unsafe.Add(b, uint32(w)+8))
	if uint32(cI) <= uint32(j) {
		goto h
	}
	cJ = *(*int32)(unsafe.Add(b, uint32(w)+4))
	g = *(*int64)(unsafe.Add(b, uint32(t+cJ+j<<3)))
	if g == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(g) {
		goto O
	}
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = g
i:
	L = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = L
	bu = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = bu
	if base.I32_wrap_i64(L) != 0 {
		goto P
	}
	*(*float64)(unsafe.Add(b, uint32(a)+752)) = base.F64_convert_i32_u(ai)
	N = 72
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = N
	bv = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bv
	Fn1583(m, a+960, a+352, j)
	b = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = bx
P:
	by = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = bz
j:
	O = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = O
	Fn2612(m, a+960, a+336, 98192, 1208816)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = Q
	Fn2612(m, a+960, a+320, 72968, 1208888)
	b = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = p
	bA = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = bA
	ar = *(*float64)(unsafe.Add(b, uint32(a)+896))
	if p != 1 {
		goto Q
	}
	if J != 1 {
		goto c
	}
	if base.F64_ne(ar, aq) != 0 {
		goto c
	}
u:
	bF = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = bG
	d = base.F64_add(d, float64(1))
	goto l
m:
	ba = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bd
	cF = Fn2606(m, a+480, a+464)
	b = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if cF != -1 {
		goto b
	}
	goto n
h:
	K = 0
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = K
	goto i
M:
	if h&u != v {
		goto R
	}
	bi = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = bl
	Fn1086(m, a+960, a+416, a+400)
	b = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = bn
	goto j
s:
	if base.F64_gt(d, float64(0)) != 0 {
		goto S
	}
	ah = 0
T:
	j = ah
	goto N
S:
	ah = -1
	goto T
t:
	be = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bh
	Fn1683(m, a+896, a+384, a+368)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto j
O:
	if g&4398046511104 != 0 {
		aj = a + 960
		*(*int64)(unsafe.Add(b, uint32(aj)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aj))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+960)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto i
R:
	bo = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = br
	Fn1683(m, a+960, a+448, a+432)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = bt
	goto j
c:
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = f
	*(*float64)(unsafe.Add(b, uint32(a)+960)) = k
	as = *(*float64)(unsafe.Add(b, uint32(a)+848))
	S = *(*int64)(unsafe.Add(b, uint32(a)+856))
	if S != 1 {
		goto U
	}
	if f != 1 {
		goto b
	}
	if base.F64_ne(as, k) != 0 {
		goto b
	}
v:
	d = base.F64_add(d, float64(1))
	goto l
Q:
	ak = base.I32_wrap_i64(p)
	if ak&-129 != 67 {
		goto V
	}
	if ag&u == v {
		goto W
	}
V:
	if ak != ag {
		goto c
	}
	if base.I32_trunc_sat_f64_u(ar) == base.I32_trunc_sat_f64_u(aq) {
		goto u
	}
	goto c
W:
	bB = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bE
	cQ = Fn2594(m, a+304, a+288)
	b = m.M
	if cQ == 0 {
		goto c
	}
	goto u
U:
	al = base.I32_wrap_i64(S)
	if al&-129 != 67 {
		goto X
	}
	if af&u == v {
		goto Y
	}
X:
	if al != af {
		goto b
	}
	if base.I32_trunc_sat_f64_u(as) != base.I32_trunc_sat_f64_u(k) {
		goto b
	}
	goto v
Y:
	bH = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bK
	cR = Fn2594(m, a+272, a+256)
	b = m.M
	if cR == 0 {
		goto b
	}
	goto v
f:
	bN = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bO
	Fn2612(m, a+960, a+224, 91752, 1208960)
	b = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	dc = *(*float64)(unsafe.Add(b, uint32(a)+960))
	*(*float64)(unsafe.Add(b, uint32(a)+912)) = dc
	U = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = U
	bP = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bP
	Fn2612(m, a+960, a+208, 97272, 1209032)
	b = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = V
	bQ = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	bR = *(*int64)(unsafe.Add(b, uint32(l1)))
	bS = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bR
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bQ
	Fn2612(m, a+816, a+192, 97008, 1209104)
	b = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	bZ = *(*int64)(unsafe.Add(b, uint32(l1)))
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = b1
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bY
	Fn1689(m, a+960, a+176, a+160, a+144, a+128)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto C
B:
	if T == 0 {
		goto o
	}
	bL = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bM
	cS = Fn2487(m, a+240)
	b = m.M
	if cS == 0 {
		goto o
	}
	goto f
	goto f
}
func Fn751(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c, bz, bA, bB, an, bC, bD, s, t, e, ao, bE, bF, bG, bH, bI int64
	var bJ, U, bK, bL, V, bM, bN, bO, ap, bP, bQ, bR, bS, aq, bT, bU int64
	var bV, bW, bX, bY, W, ar, bZ, b0, b1, b2, b3, b4, b5, as, b6, b7 int64
	var b8, b9, ca, X, cb, cc, cd, ce, cf, cg, ch, Y, at, ci, cj, ck int64
	var cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, au, cx, cy, cz int64
	var cA, cB, av, aw, cC, cD, cE, cF, l, Z, i, cG, cH, cI, cJ, cK int64
	var cL, cM, cN, cO, ax, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ int64
	var c0, ay, c1, c2, c3, c4, c5, az, c6, c7, c8, c9, da, db, aA, dc int64
	var dd, de, df, dg, dh, di, dj, dk, aB int64
	var dl, b, dm, dn, d, aC, aD, aa, u, do, dp, dq, dr, r, ds, aE int32
	var v, aF, ab, ac, aG, aH, dt, du, dv, dw, aI, ad, aJ, dx, dy, dz int32
	var aK, aL, dA, aM, aN, ae, w, dB, dC, dD, dE, x, dF, dG, y, aO int32
	var aP, aQ, f, dH, aR, dI, dJ, dK, z, dL, A, aS, dM, dN, dO, dP int32
	var aT, aU, dQ, aV, aW, af, B, dR, dS, dT, dU, C, dV, dW, D, aX int32
	var aY, aZ, g, dX, a0, dY, dZ, d0, d1, d2, d3, E, d4, F, a1, d5 int32
	var d6, d7, d8, d9, ea, eb, a2, ec, a3, a4, ag, G, ed, ee, ef, eg int32
	var H, eh, ei, I, a5, a6, a7, n, ej, a8, ek, el, em, en, a9, eo int32
	var ba, bb, ah, J, ep, eq, er, es, K, et, eu, L, bc, bd, be, o int32
	var ev, ew, bf, ex, ey, ez, N, eA, O, bg, eB, eC, eD, bh, eE, bi int32
	var bj, ai, P, eF, eG, eH, eI, Q, eJ, eK, R, bk, bl, bm, p, eL int32
	var eM, bn, eN, eO, eP, eQ int32
	var eR, aj, bo, eS, eT, S, T, h, bp, ak, al, am, bq, br, j, bs float64
	var bt, bu, bv, eU, bw, bx, by, eV, q, k, eW, eX, eY, eZ, e0, e1 float64
	var e2, e3, e4 float64
	c = 0
	dl = m.G0
	b = dl - 1056
	m.G0 = b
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
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c
	bz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bA
	Fn2612(m, b+1040, b+720, 82304, 1169000)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bB
	eR = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = eR
	dn = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(aC<<1)+uint32(_consts[10]))))
	aa = aC * 12
	u = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[11])))
	do = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[12])))
	if uint32(do) <= uint32(u) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[11]))) = u + aD
	dp = *(*int32)(unsafe.Add(a, _consts[13]))
	dq = 72
	*(*uint8)(unsafe.Add(a, uint32(dp+int32(uint32(u)>>4)))) = uint8(dq)
	r = u
n:
	ds = 0
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	v = aE + r
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ds
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 4
	aF = r + 16
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(v))) = dn
	base.MemoryFill(m, aE+aF, int32(0), int32(32))
	ab = d + r
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 72
	aj = base.F64_convert_i32_u(r)
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = aj
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	bo = *(*float64)(unsafe.Add(a, uint32(l4)))
	an = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if an != 7 {
		goto o
	}
	if base.I32_trunc_sat_f64_u(bo) == 0 {
		goto p
	}
o:
	bC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	eS = *(*float64)(unsafe.Add(a, uint32(l4)))
	bD = *(*int64)(unsafe.Add(a, uint32(b)+984))
	eT = *(*float64)(unsafe.Add(a, uint32(b)+976))
	S = bo
	s = an
	t = bC
	T = eS
	e = bD
	h = eT
h:
	ao = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	bp = *(*float64)(unsafe.Add(a, uint32(l5)))
	if t != 1 {
		goto q
	}
	if ao != 1 {
		goto e
	}
	if base.F64_ne(T, bp) != 0 {
		goto e
	}
	i = e
	k = h
b:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = k
p:
	d8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if d8 == 0 {
		goto f
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d9 != 72 {
		goto r
	}
	eW = *(*float64)(unsafe.Add(a, uint32(l2)))
	ea = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(eW))+12))
	if ea == 0 {
		goto s
	}
	cG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cH
	Fn2612(m, b+1040, b+160, 68512, 1169432)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cI
	eX = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = eX
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cM
	a2 = b + 912
	ec = 2
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(a3<<1)+uint32(_consts[10]))))
	ag = a3 * 12
	G = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[11])))
	ed = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[12])))
	if uint32(ed) <= uint32(G) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[11]))) = G + a4
	ee = *(*int32)(unsafe.Add(a, _consts[13]))
	ef = 7
	*(*uint8)(unsafe.Add(a, uint32(ee+int32(uint32(G)>>4)))) = uint8(ef)
	H = G
u:
	*(*int64)(unsafe.Add(a, uint32(a2)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(a2))) = base.F64_convert_i32_u(H)
	eh = 0
	ei = *(*int32)(unsafe.Add(a, _consts[0]))
	I = ei + H
	*(*uint16)(unsafe.Add(a, uint32(I)+2)) = uint16(ec)
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(eh)
	*(*int64)(unsafe.Add(a, uint32(I)+4)) = 65536
	a5 = H + 16
	a6 = 2147483647
	if uint32(a5) < uint32(a6) {
		goto v
	}
	a7 = a6
w:
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = a7
	eY = *(*float64)(unsafe.Add(a, uint32(b)+912))
	n = d + base.I32_trunc_sat_f64_u(eY)
	eZ = *(*float64)(unsafe.Add(a, uint32(b)+944))
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = eZ
	cN = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(cN)
	e0 = *(*float64)(unsafe.Add(a, uint32(b)+928))
	*(*float64)(unsafe.Add(a, uint32(n)+32)) = e0
	cO = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*uint8)(unsafe.Add(a, uint32(n)+17)) = uint8(cO)
	ej = 2
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(ej)
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[18])))
	if a8 != 0 {
		goto x
	}
	ek = Fn2581(m, 95000)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(ek)
	ax = 72
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ax
	cP = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cR
	Fn1456(m, b+1040, b+144, 1060784, b+128)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
y:
	cS = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cV = *(*int64)(unsafe.Add(a, uint32(l2)))
	cW = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cU
	Fn1682(m, b+1040, b+112, b+96, b+80)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
f:
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(l0))) = aB
	m.G0 = b + 1056
	return
a:
	return
m:
	dr = Fn2503(m, aD, 72)
	a = m.M
	r = dr
	goto n
z:
	i = Z
	k = j
	goto b
e:
	bI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bJ
	Fn2612(m, b+1040, b+672, 87824, 1169072)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	U = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	bK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bL
	Fn2612(m, b+1040, b+656, 87856, 1169144)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	V = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1048)))
	al = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	bM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bN
	Fn2612(m, b+1040, b+640, 87784, 1169216)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	am = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	aI = base.I32_trunc_sat_f64_u(ak)
	ad = base.I32_wrap_i64(U)
	if ad != 7 {
		goto A
	}
	if aI == 0 {
		goto c
	}
A:
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = U
	ap = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	bq = *(*float64)(unsafe.Add(a, uint32(l5)))
	if U != 1 {
		goto B
	}
	if ap != 1 {
		goto c
	}
	if base.F64_ne(ak, bq) != 0 {
		goto c
	}
	i = e
	k = h
	goto b
q:
	aG = base.I32_wrap_i64(ao)
	aH = base.I32_wrap_i64(t)
	if aH&-129 != 67 {
		goto C
	}
	if aG&-129 == 67 {
		goto D
	}
C:
	if aH != aG {
		goto e
	}
	if base.I32_trunc_sat_f64_u(T) != base.I32_trunc_sat_f64_u(bp) {
		goto e
	}
	i = e
	k = h
	goto b
D:
	bE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bH
	dt = Fn2594(m, b+704, b+688)
	a = m.M
	if dt != 0 {
		i = e
		k = h
		goto b
	}
	goto e
c:
	br = float64(1)
	if bO != 1 {
		j = br
		goto i
	}
	if base.F64_ne(am, float64(5))&base.F64_ne(am, float64(26))&base.F64_ne(am, float64(27)) != 0 {
		j = br
		goto i
	}
	j = base.F64_convert_i32_u(base.B2i32(V == 7) & base.B2i32(base.I32_trunc_sat_f64_u(al) == 0))
i:
	bs = float64(0)
	if base.F64_gt(j, bs)|base.F64_lt(j, bs) != 0 {
		goto d
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(aq+-1) {
		goto E
	}
	bt = *(*float64)(unsafe.Add(a, uint32(l6)))
	bu = float64(0)
	if base.F64_gt(bt, bu)|base.F64_lt(bt, bu) == 1 {
		goto j
	}
k:
	X = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = X
	cb = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cb
	if 1 < uint64(X+-1) {
		goto F
	}
	bw = *(*float64)(unsafe.Add(a, uint32(l6)))
	bx = float64(0)
	if base.F64_gt(bw, bx)|base.F64_lt(bw, bx) != 1 {
		goto g
	}
d:
	cE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cF
	Fn2612(m, b+1040, b+272, 4488, 1169360)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	l = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = l
	*(*float64)(unsafe.Add(a, uint32(l4))) = q
	Z = 2
	if base.I32_wrap_i64(l) != 7 {
		S = q
		s = l
		t = l
		T = q
		e = Z
		h = j
		goto h
	}
	if base.I32_trunc_sat_f64_u(q) != 0 {
		S = q
		s = l
		t = l
		T = q
		e = Z
		h = j
		goto h
	}
	goto z
B:
	aJ = base.I32_wrap_i64(ap)
	if ad&-129 != 67 {
		goto G
	}
	if aJ&-129 == 67 {
		goto H
	}
G:
	if ad != aJ {
		goto c
	}
	if aI != base.I32_trunc_sat_f64_u(bq) {
		goto c
	}
	i = e
	k = h
	goto b
H:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bS
	dx = Fn2594(m, b+624, b+608)
	a = m.M
	if dx != 0 {
		i = e
		k = h
		goto b
	}
	goto c
j:
	bV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bY
	Fn447(m, b+1040, l1, b+576, b+560)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if W != 0 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = 0
	goto d
E:
	if aq == 0 {
		goto k
	}
	bT = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bU
	dy = Fn2487(m, b+592)
	a = m.M
	if dy == 0 {
		goto k
	}
	goto j
I:
	bv = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 2
	aK = base.B2i32(W != 7) | base.B2i32(base.I32_trunc_sat_f64_u(bv) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(aK)
	if aK != 1 {
		goto d
	}
	aL = b + 832
	dA = 3
	aM = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(aM<<1)+uint32(_consts[10]))))
	ae = aM * 12
	w = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[11])))
	dB = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[12])))
	if uint32(dB) <= uint32(w) {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[11]))) = w + aN
	dC = *(*int32)(unsafe.Add(a, _consts[13]))
	dD = 7
	*(*uint8)(unsafe.Add(a, uint32(dC+int32(uint32(w)>>4)))) = uint8(dD)
	x = w
K:
	*(*int64)(unsafe.Add(a, uint32(aL)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aL))) = base.F64_convert_i32_u(x)
	dF = 0
	dG = *(*int32)(unsafe.Add(a, _consts[0]))
	y = dG + x
	*(*uint16)(unsafe.Add(a, uint32(y)+2)) = uint16(dA)
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(dF)
	*(*int64)(unsafe.Add(a, uint32(y)+4)) = 65536
	aO = x + 16
	aP = 2147483647
	if uint32(aO) < uint32(aP) {
		goto L
	}
	aQ = aP
M:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aQ
	eU = *(*float64)(unsafe.Add(a, uint32(b)+832))
	f = d + base.I32_trunc_sat_f64_u(eU)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(W)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(V)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = S
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = bv
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = al
	dH = 3
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(dH)
	aR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[19])))
	if aR != 0 {
		goto N
	}
	dI = Fn2581(m, 94696)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(dI)
	ar = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ar
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b1
	Fn1456(m, b+1024, b+544, 1060568, b+528)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
O:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = b3
	z = Fn2481(m, ac, 72)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	A = d + z
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = z + 16
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = aS
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b5
	Fn2575(m, z, aS, b+512)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(z)
	as = 72
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = as
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b8
	Fn1236(m, b+928, b+496, b+480)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ca
	goto d
J:
	dE = Fn2503(m, aN, 7)
	a = m.M
	x = dE
	goto K
L:
	aQ = aO
	goto M
N:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(aR)
	goto O
g:
	ce = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ch
	Fn447(m, b+1040, l1, b+448, b+432)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if Y != 0 {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = 0
l:
	cC = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cD
	goto d
F:
	if X == 0 {
		goto g
	}
	cc = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cd
	dO = Fn2487(m, b+464)
	a = m.M
	if dO != 0 {
		goto d
	}
	goto g
P:
	by = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 2
	aT = base.B2i32(Y != 7) | base.B2i32(base.I32_trunc_sat_f64_u(by) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(aT)
	if aT != 1 {
		goto l
	}
	aU = b + 832
	dQ = 3
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(aV<<1)+uint32(_consts[10]))))
	af = aV * 12
	B = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[11])))
	dR = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[12])))
	if uint32(dR) <= uint32(B) {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[11]))) = B + aW
	dS = *(*int32)(unsafe.Add(a, _consts[13]))
	dT = 7
	*(*uint8)(unsafe.Add(a, uint32(dS+int32(uint32(B)>>4)))) = uint8(dT)
	C = B
R:
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aU))) = base.F64_convert_i32_u(C)
	dV = 0
	dW = *(*int32)(unsafe.Add(a, _consts[0]))
	D = dW + C
	*(*uint16)(unsafe.Add(a, uint32(D)+2)) = uint16(dQ)
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(dV)
	*(*int64)(unsafe.Add(a, uint32(D)+4)) = 65536
	aX = C + 16
	aY = 2147483647
	if uint32(aX) < uint32(aY) {
		goto S
	}
	aZ = aY
T:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aZ
	eV = *(*float64)(unsafe.Add(a, uint32(b)+832))
	g = d + base.I32_trunc_sat_f64_u(eV)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(V)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = S
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = by
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = al
	dX = 3
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(dX)
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[19])))
	if a0 != 0 {
		goto U
	}
	dY = Fn2581(m, 94696)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(dY)
	at = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = at
	ci = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ck
	Fn1456(m, b+1024, b+416, 1060568, b+400)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
V:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cm
	d1 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if d1 == 0 {
		goto W
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = co
	Fn2612(m, b+880, b+384, 68512, 1169288)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cu
	Fn1682(m, b+896, b+368, b+352, b+336)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
X:
	av = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = av
	goto l
Q:
	dU = Fn2503(m, aW, 7)
	a = m.M
	C = dU
	goto R
S:
	aZ = aX
	goto T
U:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(a0)
	goto V
W:
	E = Fn2481(m, ac, 72)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	F = d + E
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = E + 16
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = a1
	cv = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cw
	Fn2575(m, E, a1, b+320)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(E)
	au = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = au
	cx = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cz
	Fn1136(m, b+1040, b+304, b+288)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cB
	goto X
r:
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = da
	Fn2612(m, b+864, b+256, 68512, 1470032)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	e3 = *(*float64)(unsafe.Add(a, uint32(l3)))
	db = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bh = b + 848
	eE = 2
	bi = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(bi<<1)+uint32(_consts[10]))))
	ai = bi * 12
	P = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[11])))
	eF = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[12])))
	if uint32(eF) <= uint32(P) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[11]))) = P + bj
	eG = *(*int32)(unsafe.Add(a, _consts[13]))
	eH = 7
	*(*uint8)(unsafe.Add(a, uint32(eG+int32(uint32(P)>>4)))) = uint8(eH)
	Q = P
Z:
	*(*int64)(unsafe.Add(a, uint32(bh)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bh))) = base.F64_convert_i32_u(Q)
	eJ = 0
	eK = *(*int32)(unsafe.Add(a, _consts[0]))
	R = eK + Q
	*(*uint16)(unsafe.Add(a, uint32(R)+2)) = uint16(eE)
	*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(eJ)
	*(*int64)(unsafe.Add(a, uint32(R)+4)) = 65536
	bk = Q + 16
	bl = 2147483647
	if uint32(bk) < uint32(bl) {
		goto aa
	}
	bm = bl
ab:
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = bm
	e4 = *(*float64)(unsafe.Add(a, uint32(b)+848))
	p = d + base.I32_trunc_sat_f64_u(e4)
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(db)
	eL = 72
	*(*uint8)(unsafe.Add(a, uint32(p)+17)) = uint8(eL)
	*(*float64)(unsafe.Add(a, uint32(p)+32)) = aj
	*(*float64)(unsafe.Add(a, uint32(p)+24)) = e3
	eM = 2
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(eM)
	bn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[20])))
	if bn != 0 {
		goto ac
	}
	eN = Fn2581(m, 112024)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(eN)
	aA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aA
	dc = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = de
	Fn1456(m, b+1040, b+240, 1169504, b+224)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
ad:
	df = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	di = *(*int64)(unsafe.Add(a, uint32(l2)))
	dj = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dh
	Fn1682(m, b+1040, b+208, b+192, b+176)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	goto f
s:
	cY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cZ
	a9 = b + 960
	eo = 2
	ba = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(ba<<1)+uint32(_consts[10]))))
	ah = ba * 12
	J = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[11])))
	ep = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[12])))
	if uint32(ep) <= uint32(J) {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[11]))) = J + bb
	eq = *(*int32)(unsafe.Add(a, _consts[13]))
	er = 7
	*(*uint8)(unsafe.Add(a, uint32(eq+int32(uint32(J)>>4)))) = uint8(er)
	K = J
af:
	*(*int64)(unsafe.Add(a, uint32(a9)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(a9))) = base.F64_convert_i32_u(K)
	et = 0
	eu = *(*int32)(unsafe.Add(a, _consts[0]))
	L = eu + K
	*(*uint16)(unsafe.Add(a, uint32(L)+2)) = uint16(eo)
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(et)
	*(*int64)(unsafe.Add(a, uint32(L)+4)) = 65536
	bc = K + 16
	bd = 2147483647
	if uint32(bc) < uint32(bd) {
		goto ag
	}
	be = bd
ah:
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = be
	e1 = *(*float64)(unsafe.Add(a, uint32(b)+960))
	o = d + base.I32_trunc_sat_f64_u(e1)
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(c0)
	ev = 72
	*(*uint8)(unsafe.Add(a, uint32(o)+17)) = uint8(ev)
	e2 = *(*float64)(unsafe.Add(a, uint32(b)+976))
	*(*float64)(unsafe.Add(a, uint32(o)+24)) = e2
	*(*float64)(unsafe.Add(a, uint32(o)+32)) = aj
	ew = 2
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(ew)
	bf = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[21])))
	if bf != 0 {
		goto ai
	}
	ex = Fn2581(m, 95032)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(ex)
	ay = 72
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c3
	Fn1456(m, b+1040, b+64, 1060856, b+48)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
aj:
	N = Fn2481(m, ac, 72)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	O = d + N
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = N + 16
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(O))) = bg
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c5
	Fn2575(m, N, bg, b+32)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = 1
	az = 72
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = az
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(N)
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b))) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c6
	Fn1136(m, b+1040, b+16, b)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	goto f
t:
	eg = Fn2503(m, a4, 7)
	a = m.M
	H = eg
	goto u
v:
	a7 = a5
	goto w
x:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(a8)
	goto y
ae:
	es = Fn2503(m, bb, 7)
	a = m.M
	K = es
	goto af
ag:
	be = bc
	goto ah
ai:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(bf)
	goto aj
Y:
	eI = Fn2503(m, bj, 7)
	a = m.M
	Q = eI
	goto Z
aa:
	bm = bk
	goto ab
ac:
	*(*uint16)(unsafe.Add(a, uint32(p)+6)) = uint16(bn)
	goto ad
}
func Fn765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, aj, ak, n, al, am, an, o, e, p, q, ao, ap, aq, ar, as int64
	var at, au, r, av, aw, ax, ay, az, aA, s, aB, t, u, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int64
	var aV, aW, aX, aY, aZ, a0, a1, v, a2, a3, a4, a5, w, x, a6, a7 int64
	var i, y, a8, a9, h, ba, bb, bc, bd, be, z, bf, bg, bh, bi, bj int64
	var bk, bl, bm, A, B, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, C int64
	var D, bx, by, bz, bA, bB, E, bC, bD, bE, bF, bG, bH, bI, bJ, bK int64
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int64
	var b1, b2, b3, b4, F, G, b5, b6, H, I, b7, b8, b9, ca, J, K int64
	var cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq int64
	var cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, L, N int64
	var cF, b, cG, cH, O, f, cI, cJ, c, P, j, cK, cL, cM, Q, cN int32
	var cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, R int32
	var c3, c4, c5, c6, S, T, c7, c8, c9, da, db, dc, U, V, W, X int32
	var dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds int32
	var dt, du, dv, dw, dx, dy, dz, dA int32
	var dB, dC, dD, Y, k, Z, aa, dE, dF, ab, ac, dG, dH, ad, ae, af float64
	var ag, g, ah, l, ai float64
	d = 0
	cF = m.G0
	b = cF - 1296
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = d
	cG = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cG != 7 {
		goto h
	}
	dB = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(dB) != 0 {
		goto h
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ak
	Fn2612(m, b+1248, b+480, 68448, 1441448)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = n
	al = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = al
	O = base.I32_wrap_i64(n)
	if O != 33 {
		goto l
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = an
	f = b + 1136
	cI = 0
	cJ = m.G0
	c = cJ - 48
	m.G0 = c
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	dC = *(*float64)(unsafe.Add(a, uint32(b+464)))
	j = P + base.I32_trunc_sat_f64_u(dC)
	cK = *(*int32)(unsafe.Add(a, uint32(j)))
	if cK == cI {
		goto m
	}
	cL = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if cL != 0 {
		goto n
	}
m:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = o
d:
	q = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = q
	ao = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ao
	Q = base.I32_wrap_i64(q)
	if Q == 33 {
		goto o
	}
	if Q != 6 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(f))) = 4665034322607079424
i:
	m.G0 = c + 48
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = as
	cN = Fn2593(m, b+448, 7560, 8)
	a = m.M
	k = base.F64_convert_i32_s(cN)
q:
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = k
	if base.F64_eq(k, float64(0)) != 0 {
		goto c
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = au
	Fn756(m, b+1280, b+432)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if 1 < uint64(r+-1) {
		goto r
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	aa = float64(0)
	if base.F64_gt(Z, aa)|base.F64_lt(Z, aa) != 1 {
		goto e
	}
c:
	b5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b6
	Fn2612(m, b+1280, b+368, 68448, 1442312)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = H
	b7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ca
	Fn2612(m, b+1184, b+352, 88000, 1442384)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	J = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = J
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = K
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ck
	Fn757(m, l2, l1, b+336, b+320, b+304, b+288, b+272, b+256)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = co
	Fn2612(m, b+1280, b+240, 68440, 1442456)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cq
	ds = *(*int32)(unsafe.Add(a, uint32(b)+1256))
	if ds == 0 {
		goto s
	}
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cu
	Fn1531(m, b+1216, b+224, 68440, b+208, 1442528, 1)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if du == 0 {
		goto t
	}
	cv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cy
	Fn1531(m, b+1280, b+192, 4488, b+176, 1442600, 1)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cA
	dw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dw == 0 {
		goto u
	}
	cB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cE
	Fn1531(m, b+1280, b+160, 87840, b+144, 1442672, 1)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = N
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
f:
	m.G0 = b + 1296
	return
u:
	Fn2501(m, 42, 67560)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn2501(m, 42, 67560)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn2501(m, 42, 67560)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	da = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if da == 0 {
		goto v
	}
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = C
	D = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = D
	bx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = C
	Fn1139(m, b+1152, b+704, b+688, -1554927784)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	if bz == 1 {
		U = b + 1152
		goto w
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bB
	Fn1001(m, b+1008, b+672)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	U = b + 1008
w:
	g = *(*float64)(unsafe.Add(a, uint32(U)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto x
	}
	W = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
y:
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = E
	X = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_s(W | X)
	bC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = E
	Fn1531(m, b+1280, b+656, 32800, b+640, 1443104, X)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bK
	Fn100(m, l2, l1, b+624, b+608)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bO
	Fn2612(m, b+1280, b+592, 68440, 1443176)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bQ
	dg = *(*int32)(unsafe.Add(a, uint32(b)+1256))
	if dg == 0 {
		goto z
	}
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bU
	Fn1531(m, b+1216, b+576, 68440, b+560, 1443248, 1)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if di == 0 {
		goto A
	}
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bY
	Fn1531(m, b+1280, b+544, 4488, b+528, 1443320, 1)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b4
	Fn1531(m, b+1280, b+512, 87840, b+496, 1443392, 1)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = G
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	goto f
B:
	Fn2501(m, 42, 67560)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aV
	Fn2612(m, b+1248, b+992, 87840, 1442744)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = a1
	Fn123(m, b+1088, l1, b+976, b+960)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if 1 < uint64(v+-1) {
		goto C
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	ac = float64(0)
	if base.F64_gt(ab, ac)|base.F64_lt(ab, ac) != 1 {
		goto g
	}
	goto b
a:
	return
l:
	if O == 6 {
		goto D
	}
	Y = float64(0)
E:
	k = Y
	goto q
n:
	cM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = *(*int64)(unsafe.Add(a, uint32(P+cM)))
	if e == 0 {
		p = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = p
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = p
		goto d
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
		goto d
	}
	if e&4398046511104 != 0 {
		Fn2482(m, c+32, e)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto d
p:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(f))) = 4665051914793123840
	goto i
o:
	ap = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aq
	Fn1283(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	dD = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dD))
	goto i
D:
	Y = float64(1)
	goto E
e:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ay
	Fn2612(m, b+1232, b+400, 69760, 1441520)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(b)+1240))
	if cR != 0 {
		goto c
	}
	dE = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	if base.I32_trunc_sat_f64_u(dE) != 0 {
		goto c
	}
	az = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aA
	Fn2612(m, b+1280, b+384, 70040, 1441592)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = s
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aB
	if base.I32_wrap_i64(s) != 7 {
		goto c
	}
	dF = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	if base.I32_trunc_sat_f64_u(dF) != 0 {
		goto c
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cT == 0 {
		goto B
	}
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = t
	u = 4624633867356078080
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = u
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aC
	Fn1531(m, b+1280, b+128, 87784, b+112, 1441664, 1)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aJ
	Fn1531(m, b+1216, b+96, 68448, b+80, 1441736, 1)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aM
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	Fn122(m, l0, l1, b+64, b+48, b+32, b+16, b)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto f
r:
	if r == 0 {
		goto e
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aw
	cP = Fn2487(m, b+416)
	a = m.M
	if cP != 0 {
		goto c
	}
	goto e
g:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a5
	Fn2612(m, b+1280, b+928, 87976, 1442816)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = w
	a6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = a7
	Fn2612(m, b+1280, b+912, 70040, 1442888)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = i
	y = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = y
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l4))) = y
	if base.I32_wrap_i64(i) != 7 {
		goto j
	}
	dG = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(dG) != 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(l1)
	c2 = *(*int32)(unsafe.Add(a, _consts[0]))
	R = c2 + l1
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(R)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = a8
	dH = *(*float64)(unsafe.Add(a, uint32(R)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = dH
j:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = a9
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = h
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = h
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = be
	Fn1689(m, b+1072, b+896, b+880, b+864, b+848)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if 1 < uint64(z+-1) {
		goto F
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	ae = float64(0)
	if base.F64_gt(ad, ae)|base.F64_lt(ad, ae) != 1 {
		goto b
	}
G:
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bi
	Fn2612(m, b+1232, b+816, 68440, 1442960)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bm
	Fn2612(m, b+1200, b+800, 68440, 1443032)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	A = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	ag = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	B = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	if B != 1 {
		goto H
	}
	if A != 1 {
		goto b
	}
	if base.F64_ne(af, ag) != 0 {
		goto b
	}
k:
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bw
	Fn124(m, l0, l1, b+752, b+736, b+720)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto f
C:
	if v == 0 {
		goto g
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = a3
	cZ = Fn2487(m, b+944)
	a = m.M
	if cZ != 0 {
		goto b
	}
	goto g
F:
	if z == 0 {
		goto b
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bg
	c4 = Fn2487(m, b+832)
	a = m.M
	if c4 == 0 {
		goto b
	}
	goto G
H:
	S = base.I32_wrap_i64(A)
	T = base.I32_wrap_i64(B)
	if T&-129 != 67 {
		goto I
	}
	if S&-129 == 67 {
		goto J
	}
I:
	if T != S {
		goto b
	}
	if base.I32_trunc_sat_f64_u(af) != base.I32_trunc_sat_f64_u(ag) {
		goto b
	}
	goto k
J:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bq
	c7 = Fn2594(m, b+784, b+768)
	a = m.M
	if c7 == 0 {
		goto b
	}
	goto k
A:
	Fn2501(m, 42, 67560)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn2501(m, 42, 67560)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn2501(m, 42, 67560)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		V = 0
		goto K
	}
	ah = float64(4.294967296e+09)
	l = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), ah)), g)
	if base.F64_lt(l, float64(0)) != 0 {
		goto L
	}
	ai = l
M:
	V = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ai))
K:
	W = V
	goto y
L:
	ai = base.F64_add(l, ah)
	goto M
}
func Fn775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, aJ, aK, aL, C, D, aM, aN, aO, v, aP, aQ, aR, aS, aT, i int64
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int64
	var E, F, ba, G, bb, bc, bd, be, bf, bg, bh, bi, bj, H, bk, bl int64
	var bm, k, bn, bo, I, J, K, bp, bq, br, bs, L, N, bt, bu, O int64
	var bv, bw, bx, by, bz, bA, P, bB, bC, bD, bE, bF, bG, bH, bI, bJ int64
	var bK, bL, bM, w, Q, R, S, T, bN, bO, bP, bQ, U, V, bR, bS int64
	var bT, bU, W, X, h, Y, Z, aa, bV, ab, ac, e, bW, bX, bY, bZ int64
	var b0, b1, b2, b3, ad, b4, b5, b6, b7, b8, ae, b9, ca, cb, cc, cd int64
	var ce, cf, cg, af, ag int64
	var ch, b, ci, x, p, q, d, r, cj, ck, cl, cm, cn, ah, j, co int32
	var cp, cq, ai, cr, cs, ct, cu, y, cv, s, cw, cx, cy, cz, aj, cA int32
	var ak, al, cB, cC, cD, cE, cF, cG, am, cH, an, ao, cI, cJ, cK, cL int32
	var ap, cM, aq, ar, cN, cO, cP, cQ, cR, cS, cT, as, cU, at, au, cV int32
	var cW, cX, cY, av, cZ, c0, c1, aw, ax, ay, z, t, c2, c3, c4, n int32
	var u, az, c5, c6, c7, c8, c9, da, db, dc, dd, aA, aB, aC, de, df int32
	var dg int32
	var dh, f, g, di, A, dj, dk, o, dl, dm, dn, aD, do, dp, aE, l float64
	var aF, B, aG, aH, aI float64
	_, _ = cj, cw
	c = 0
	ch = m.G0
	b = ch - 1056
	m.G0 = b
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
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aK
	Fn2612(m, b+1008, b+688, 87792, 1144952)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aL
	C = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = C
	dh = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	x = base.I32_trunc_sat_f64_u(dh)
	D = C & 4294967295
	if D != 7 {
		goto x
	}
	if x == 0 {
		goto k
	}
x:
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	q = p + x
	d = p + l1
	f = base.F64_convert_i32_u(l1)
	r = base.I32_wrap_i64(D)
	cj = base.B2i32(r != 72)
	g = float64(0)
y:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = g
	if r != 72 {
		goto z
	}
	ck = *(*int32)(unsafe.Add(a, uint32(q)))
	v = 1
	A = base.F64_convert_i32_u(ck)
A:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = A
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if aP != 1 {
		goto l
	}
	if v != 1 {
		goto l
	}
	dj = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	if base.F64_lt(dj, A) != 0 {
		goto m
	}
k:
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b3
	Fn2612(m, b+1040, b+624, 88008, 1191968)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ad
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = b4
	if ad == 1 {
		aA = b + 1008
		goto B
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = b6
	Fn1001(m, b+1040, b+608)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	aA = b + 1040
B:
	l = *(*float64)(unsafe.Add(a, uint32(aA)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto C
	}
	aC = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
D:
	if aC&13886 == 0 {
		goto n
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b8
	Fn2612(m, b+1040, b+592, 87840, 1192040)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ae
	*(*float64)(unsafe.Add(a, uint32(l3))) = aH
	if base.I32_wrap_i64(ae) != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(aH) == 0 {
		goto n
	}
c:
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ce
	Fn381(m, b+1040, l1, b+576, b+560, b+544)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cg
	Fn2612(m, b+1040, b+528, 87808, 1192112)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	af = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = af
	*(*float64)(unsafe.Add(a, uint32(l3))) = aI
	if base.I32_wrap_i64(af) != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(aI) != 0 {
		goto c
	}
n:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
	m.G0 = b + 1056
	return
a:
	return
z:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aN
	Fn1690(m, b+1040, b+672)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	di = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	v = aO
	A = di
	goto A
m:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = g
	if r != 72 {
		goto E
	}
	if base.F64_gt(g, float64(-1)) == 0 {
		goto o
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto o
	}
	j = base.I32_trunc_sat_f64_u(g)
F:
	if 2147483646 < uint32(j) {
		goto p
	}
	if base.F64_ne(g, base.F64_convert_i32_u(j)) != 0 {
		goto p
	}
	co = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(co) <= uint32(j) {
		goto d
	}
	cp = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(cp) <= uint32(j) {
		goto d
	}
	cq = *(*int32)(unsafe.Add(a, uint32(q)+4))
	i = *(*int64)(unsafe.Add(a, uint32(p+cq+j<<3)))
	if i == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(i) {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = i
e:
	F = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = F
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ba
	if base.I32_wrap_i64(F) != 0 {
		goto H
	}
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(x)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = G
	bb = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bb
	Fn1583(m, b+944, b+416, j)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
H:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bd
f:
	be = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bj
	y = l3
I:
	H = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = H
	bk = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bk
	if base.I32_wrap_i64(H) != 7 {
		goto J
	}
	dk = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if base.I32_trunc_sat_f64_u(dk) == 0 {
		goto q
	}
J:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bm
	Fn2612(m, b+976, b+400, 87784, 1145024)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+976))
	k = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if k != 1 {
		goto K
	}
	if base.F64_eq(o, float64(27)) != 0 {
		goto r
	}
	if base.F64_eq(o, float64(5)) != 0 {
		goto s
	}
	if base.F64_eq(o, float64(3)) != 0 {
		goto b
	}
	if base.F64_eq(o, float64(4)) != 0 {
		goto b
	}
g:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bZ
	Fn2612(m, b+1040, b+288, 4488, 1145456)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = b1
	y = b + 976
	goto I
l:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aT
	cm = Fn2606(m, b+656, b+640)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm != -1 {
		goto k
	}
	goto m
d:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = E
	goto e
E:
	if r&-129 != 67 {
		goto L
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a1
	Fn1086(m, b+1040, b+480, b+464)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = a3
	goto f
o:
	if base.F64_gt(g, float64(0)) != 0 {
		goto M
	}
	ah = 0
N:
	j = ah
	goto F
M:
	ah = -1
	goto N
p:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aX
	Fn1683(m, b+960, b+448, b+432)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto f
G:
	if i&4398046511104 != 0 {
		ai = b + 1040
		*(*int64)(unsafe.Add(a, uint32(ai)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ai))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto e
L:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a7
	Fn1683(m, b+1040, b+512, b+496)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = a9
	goto f
q:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = f
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4080)))
	if cQ != 7 {
		goto O
	}
	do = *(*float64)(unsafe.Add(a, uint32(d)+4072))
	if base.I32_trunc_sat_f64_u(do) == 0 {
		goto P
	}
O:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bI
	Fn774(m, b+1040, l1, b+272, b+256, b+240)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = f
	cS = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+4080)) = uint8(cS)
	*(*int64)(unsafe.Add(a, uint32(d)+4072)) = 0
	cT = 0
	as = *(*int32)(unsafe.Add(a, _consts[6]))
	if as == cT {
		goto t
	}
	if uint32(l1) < uint32(as) {
		goto Q
	}
	cU = *(*int32)(unsafe.Add(a, _consts[7]))
	at = int32(uint32(l1) >> 5)
	au = cU + at&134217472 + at&224
	bJ = *(*int64)(unsafe.Add(a, uint32(au)))
	bK = *(*int64)(unsafe.Add(a, uint32(au)+16))
	if bJ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bK^-1) == 0 {
		goto t
	}
Q:
	cV = *(*int32)(unsafe.Add(a, _consts[8]))
	cW = 1
	*(*uint8)(unsafe.Add(a, uint32(cV+int32(uint32(l1)>>9)))) = uint8(cW)
t:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = f
	cX = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[22]))) = uint8(cX)
	*(*int64)(unsafe.Add(a, uint32(d)+4088)) = 0
	bL = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bM
	Fn2612(m, b+1040, b+224, 87824, 1191752)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = w
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = Q
	R = w & 4294967295
	if R != 7 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 2
	dp = *(*float64)(unsafe.Add(a, uint32(b)+928))
	av = base.I32_trunc_sat_f64_u(dp)
	if av != 0 {
		goto S
	}
	aE = float64(0)
T:
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = aE
	if av != 0 {
		goto u
	}
U:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+1000))
	if c0 == 0 {
		goto V
	}
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = U
	V = 7
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = V
	bR = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = V
	Fn1531(m, b+1040, b+176, 4488, b+160, 1191896, 1)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bU
	g = base.F64_add(g, float64(1))
	goto y
v:
	cP = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[22]))) = uint8(cP)
	*(*float64)(unsafe.Add(a, uint32(d)+4088)) = aD
	goto q
w:
	aD = float64(0)
	goto v
s:
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = f
	bx = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = by
	Fn2612(m, b+1040, b+352, 87856, 1145240)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bA
	dn = *(*float64)(unsafe.Add(a, uint32(b)+944))
	*(*float64)(unsafe.Add(a, uint32(d)+4072)) = dn
	P = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*uint8)(unsafe.Add(a, uint32(d)+4080)) = uint8(P)
	if uint32(base.I32_wrap_i64(P)) < 3 {
		goto h
	}
	cL = 0
	ap = *(*int32)(unsafe.Add(a, _consts[6]))
	if ap == cL {
		goto h
	}
	if uint32(l1) < uint32(ap) {
		goto W
	}
	cM = *(*int32)(unsafe.Add(a, _consts[7]))
	aq = int32(uint32(l1) >> 5)
	ar = cM + aq&134217472 + aq&224
	bB = *(*int64)(unsafe.Add(a, uint32(ar)))
	bC = *(*int64)(unsafe.Add(a, uint32(ar)+16))
	if bB&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bC^-1) == 0 {
		goto h
	}
W:
	cN = *(*int32)(unsafe.Add(a, _consts[8]))
	cO = 1
	*(*uint8)(unsafe.Add(a, uint32(cN+int32(uint32(l1)>>9)))) = uint8(cO)
h:
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = f
	goto w
r:
	br = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bs
	Fn2612(m, b+1040, b+336, 68448, 1145096)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = L
	cE = Fn2593(m, b+320, 88264, 4)
	a = m.M
	if cE == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = f
	bt = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bu
	Fn2612(m, b+1040, b+304, 87856, 1145168)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	dm = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	O = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*uint8)(unsafe.Add(a, uint32(d)+4080)) = uint8(O)
	*(*float64)(unsafe.Add(a, uint32(d)+4072)) = dm
	if uint32(base.I32_wrap_i64(O)) < 3 {
		goto i
	}
	cG = 0
	am = *(*int32)(unsafe.Add(a, _consts[6]))
	if am == cG {
		goto i
	}
	if uint32(l1) < uint32(am) {
		goto X
	}
	cH = *(*int32)(unsafe.Add(a, _consts[7]))
	an = int32(uint32(l1) >> 5)
	ao = cH + an&134217472 + an&224
	bv = *(*int64)(unsafe.Add(a, uint32(ao)))
	bw = *(*int64)(unsafe.Add(a, uint32(ao)+16))
	if bv&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bw^-1) == 0 {
		goto i
	}
X:
	cI = *(*int32)(unsafe.Add(a, _consts[8]))
	cJ = 1
	*(*uint8)(unsafe.Add(a, uint32(cI+int32(uint32(l1)>>9)))) = uint8(cJ)
i:
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = f
	goto w
b:
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = f
	bn = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bo
	Fn2612(m, b+1040, b+384, 87856, 1145312)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = I
	Fn2612(m, b+1040, b+368, 72688, 1145384)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	dl = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	K = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*uint8)(unsafe.Add(a, uint32(d)+4080)) = uint8(K)
	*(*float64)(unsafe.Add(a, uint32(d)+4072)) = dl
	if uint32(base.I32_wrap_i64(K)) < 3 {
		goto j
	}
	cz = 0
	aj = *(*int32)(unsafe.Add(a, _consts[6]))
	if aj == cz {
		goto j
	}
	if uint32(l1) < uint32(aj) {
		goto Y
	}
	cA = *(*int32)(unsafe.Add(a, _consts[7]))
	ak = int32(uint32(l1) >> 5)
	al = cA + ak&134217472 + ak&224
	bp = *(*int64)(unsafe.Add(a, uint32(al)))
	bq = *(*int64)(unsafe.Add(a, uint32(al)+16))
	if bp&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bq^-1) == 0 {
		goto j
	}
Y:
	cB = *(*int32)(unsafe.Add(a, _consts[8]))
	cC = 1
	*(*uint8)(unsafe.Add(a, uint32(cB+int32(uint32(l1)>>9)))) = uint8(cC)
j:
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = f
	aD = float64(1)
	goto v
K:
	s = base.I32_trunc_sat_f64_u(o)
	cw = base.B2i32(base.I32_wrap_i64(k) != 1)
	if base.I32_wrap_i64(k) != 1 {
		goto Z
	}
	if s == 27 {
		goto r
	}
Z:
	if base.I32_wrap_i64(k) != 1 {
		goto aa
	}
	if s == 5 {
		goto s
	}
aa:
	if base.I32_wrap_i64(k) != 1 {
		goto ab
	}
	if s == 3 {
		goto b
	}
ab:
	if base.I32_wrap_i64(k) != 1 {
		goto g
	}
	if s != 4 {
		goto g
	}
	goto b
V:
	Fn2501(m, 42, 67560)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	Fn2501(m, 42, 67560)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	aw = 72
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(ax<<1)+uint32(_consts[10]))))
	z = ax * 12
	t = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[11])))
	c2 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[12])))
	if uint32(c2) <= uint32(t) {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[11]))) = t + ay
	c3 = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*uint8)(unsafe.Add(a, uint32(c3+int32(uint32(t)>>4)))) = uint8(aw)
	n = t
ae:
	u = p + n
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = n + 16
	az = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	W = 4639833516098453504
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = W
	X = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = W
	Fn2574(m, n, az, b+144)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = h
	Y = 4639833516098453504
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = Y
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(n)
	aa = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	bV = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bV
	Fn776(m, b+1040, b+128, b+112, b+96, b+80)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ac
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	Fn984(m, b+784, b+64, b+48, b+32, b+16)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b))) = bX
	Fn2499(m, b)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = S
	T = 7
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = T
	bN = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = T
	Fn1531(m, b+1040, b+208, 4488, b+192, 1191824, 1)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bQ
	goto U
R:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = 4607182418800017408
	if R == 0 {
		goto ac
	}
	goto u
S:
	aE = float64(1)
	goto T
ad:
	c4 = Fn2503(m, ay, aw)
	a = m.M
	n = c4
	goto ae
C:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		aB = 0
		goto af
	}
	aF = float64(4.294967296e+09)
	B = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), aF)), l)
	if base.F64_lt(B, float64(0)) != 0 {
		goto ag
	}
	aG = B
ah:
	aB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aG))
af:
	aC = aB
	goto D
ag:
	aG = base.F64_add(B, aF)
	goto ah
}
func Fn789(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var br, b, ae, af, bs, ag, ah, bt, bu, ai, S, T, w, aj, bv, bw int32
	var ak, bx, al, by, am, an, ao, bz, U, bA, ap, bB, x, p, bC, g int32
	var aq, ar, bD, F, y, q, bE, h, as, at, bF, G, z, r, bG, i int32
	var au, av, bH, H, bI, A, s, bJ, j, aw, ax, bK, I, bL, J, B int32
	var V, bM, e, ay, bN, az, W, bO, bP, bQ, bR, bS, bT, bU, bV, bW int32
	var bX, C, t, bY, k, aA, aB, bZ, K, b0, b1, D, u, b2, l, aC int32
	var aD, b3, L, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, aE, cf int32
	var aF, aG, X, N, cg, ch, ci, cj, O, ck, cl, P, aH, aI, aJ, cm int32
	var cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, v, cA, cB int32
	var d, aK, Y, cC, cD, cE, aL, cF, cG, cH, cI, cJ, cK, cL, cM, aM int32
	var aN, Z, aO, aP, cN, aa, cO, cP, cQ int32
	var c, cR, cS, aQ, cT, cU, E, ab, aR, cV, cW, aS, cX, cY, cZ, c0 int64
	var c1, ac, aT, c2, c3, aU, c4, c5, c6, c7, c8, ad, aV, c9, da, aW int64
	var db, dc, dd, de, df, dg, dh, aX, aY, di, dj, aZ, dk, dl, dm, dn int64
	var do, a0, dp, a1, n, a2, a3, a4, a5, dq, dr, ds, dt, du, dv, a6 int64
	var a7, dw, dx, dy, dz, a8, a9, ba, bb, bc, dA, dB, dC, dD, dE, dF int64
	var dG, dH, dI, dJ, dK, dL, dM, bd, dN, dO, dP, dQ, dR, dS, dT, dU int64
	var dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea int64
	var eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, be, bf, en, eo int64
	var ep, eq, er, es, et, f, bg, eu, ev, ew, ex, ey, ez, eA, eB, eC int64
	var eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, bh int64
	var o, bi, bj, eS, eT, eU, eV, eW, bk, bl, eX, eY, Q, eZ, e0, e1 int64
	var e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, bm int64
	var bn, R, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp float64
	var fq, fr, bo, fs, ft, fu, bp, bq, fv, fw, fx, fy, fz, fA, fB, fC float64
	var fD, fE, fF float64
	_, _, _, _, _, _, _ = bs, bu, bv, bB, cc, cs, cP
	br = m.G0
	b = br - 1616
	m.G0 = b
	ae = -1
	af = 0
z:
	if ae == 1 {
		ao = af
		goto q
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = c
	bs = 0
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = ag + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = c
	bt = *(*int32)(unsafe.Add(a, _consts[2]))
	if ag < bt {
		al = ah
		goto r
	}
	bu = 0
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	S = *(*int32)(unsafe.Add(a, _consts[2]))
	if ai <= S {
		aj = S
		goto A
	}
	T = S
B:
	if T != 0 {
		goto C
	}
	w = 8
D:
	if w < ai {
		T = w
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = w
	aj = w
A:
	bv = 0
	bw = *(*int32)(unsafe.Add(a, _consts[3]))
	ak = Fn906(m, bw, aj*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[3])) = ak
	if ak != 0 {
		goto E
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bm
	*(*int64)(unsafe.Add(a, uint32(l0))) = bm
	m.G0 = b + 1616
	return
F:
	cP = 0
	cQ = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = cQ + -1
	goto s
f:
	goto F
a:
	cM = int32(m.ExcTag)
	fb = int64(m.ExcVals[0])
	m.ExcPending = 0
	if cM == 0 {
		goto G
	}
	m.ExcPending = 1
H:
	return
q:
	if ao != 0 {
		goto I
	}
	cR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cS
	Fn2612(m, b+1408, b+928, 68440, 1233512)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aQ
	bn = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = bn
	U = base.I32_wrap_i64(aQ)
	if U != 7 {
		goto J
	}
	if base.I32_trunc_sat_f64_u(bn) == 0 {
		goto f
	}
J:
	cT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cU
	Fn2612(m, b+1392, b+912, 87784, 1233584)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = E
	R = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = R
	if E != 1 {
		goto K
	}
	if base.F64_eq(R, float64(26)) != 0 {
		goto c
	}
	if base.F64_ne(R, float64(27)) != 0 {
		goto g
	}
c:
	eM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eN
	Fn2612(m, b+1552, b+144, 87856, 1233656)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
h:
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = eP
	switch U {
	case 0:
		goto L
	case 1, 2, 3, 4, 5:
		goto i
	case 6:
		goto M
	default:
	}
	if U != 33 {
		goto i
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eR
	v = b + 1080
	cA = 0
	cB = m.G0
	d = cB - 48
	m.G0 = d
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	fE = *(*float64)(unsafe.Add(a, uint32(b+128)))
	Y = aK + base.I32_trunc_sat_f64_u(fE)
	cC = *(*int32)(unsafe.Add(a, uint32(Y)))
	if cC == cA {
		goto N
	}
	cD = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if cD != 0 {
		goto O
	}
N:
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bh
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bh
d:
	bj = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bj
	eS = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = eS
	aL = base.I32_wrap_i64(bj)
	if aL == 33 {
		goto P
	}
	if aL != 6 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(v))) = 4665034322607079424
t:
	m.G0 = d + 48
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eW
	cF = Fn2593(m, b+112, 7560, 8)
	a = m.M
	if cF == 0 {
		goto i
	}
M:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bl
	eX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = eY
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Q
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e0
	Fn1682(m, b+1064, b+96, b+80, b+64)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = e2
	cH = *(*int32)(unsafe.Add(a, uint32(b)+1512))
	if cH != 0 {
		goto R
	}
	Fn2501(m, 42, 67560)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto b
r:
	by = *(*int32)(unsafe.Add(a, _consts[3]))
	am = by + al*164 + -164
	an = b + 996
	if an == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(am))) = an
	ao = 0
	goto q
E:
	bx = *(*int32)(unsafe.Add(a, _consts[1]))
	al = bx
	goto r
C:
	w = T << 1
	goto D
S:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	eI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eJ
	Fn2612(m, b+1096, b+176, 87856, 1236680)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = eL
	goto h
v:
	aE = b + 1472
	cf = 2
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(aF<<1)+uint32(_consts[10]))))
	X = aF * 12
	N = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[11])))
	cg = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[12])))
	if uint32(cg) <= uint32(N) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[11]))) = N + aG
	ch = *(*int32)(unsafe.Add(a, _consts[13]))
	ci = 7
	*(*uint8)(unsafe.Add(a, uint32(ch+int32(uint32(N)>>4)))) = uint8(ci)
	O = N
U:
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aE))) = base.F64_convert_i32_u(O)
	ck = 0
	cl = *(*int32)(unsafe.Add(a, _consts[0]))
	P = cl + O
	*(*uint16)(unsafe.Add(a, uint32(P)+2)) = uint16(cf)
	*(*uint16)(unsafe.Add(a, uint32(P))) = uint16(ck)
	*(*int64)(unsafe.Add(a, uint32(P)+4)) = 65536
	aH = O + 16
	aI = 2147483647
	if uint32(aH) < uint32(aI) {
		goto V
	}
	aJ = aI
W:
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aJ
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ef
	Fn2612(m, b+1440, b+480, 328, 1235528)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ej
	Fn1148(m, b+1232, b+464, b+448)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	ek = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = el
	em = Fn2480(m, b+432)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = em
	be = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bf
	en = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = be
	Fn1718(m, b+1456, b+416, b+400, b+384, 1, b+1224)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eq
	Fn2612(m, b+1504, b+368, 87840, 1236248)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 37
	er = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = es
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = bo
	et = int64(*(*uint8)(unsafe.Add(a, uint32(J)+3584)))
	fD = *(*float64)(unsafe.Add(a, uint32(J)+3576))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = fD
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = et
	cr = *(*int32)(unsafe.Add(a, _consts[23]))
	cs = Fn2579(m, cr+136, l1)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = f
	bg = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = f
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	Fn778(m, b+1128, b+352, l1, b+336, b+320, b+304, b+288, b+272, b+256, b+240, b+224)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cv != 0 {
		goto X
	}
	Fn2501(m, 42, 67560)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto b
I:
	cc = 0
	cd = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = cd + -1
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	eb = *(*int64)(unsafe.Add(a, uint32(l3)))
	ec = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ea
	ed = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ed
	Fn711(m, b+1000, l1, b+976, b+960, b+944)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto s
g:
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ab
	aR = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = aR
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ab
	x = b + 896
	p = b + 880
	bC = m.G0
	g = bC - 32
	m.G0 = g
	aS = *(*int64)(unsafe.Add(a, uint32(x)+8))
	if aS != ab {
		goto Y
	}
	cX = *(*int64)(unsafe.Add(a, uint32(p)+8))
	fc = *(*float64)(unsafe.Add(a, uint32(x)))
	fd = *(*float64)(unsafe.Add(a, uint32(p)))
	F = base.B2i32(cX == 1) & base.F64_eq(fc, fd)
j:
	m.G0 = g + 32
	if F != 0 {
		goto c
	}
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ac
	aT = 4629137466983448576
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aT
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ac
	y = b + 864
	q = b + 848
	bE = m.G0
	h = bE - 32
	m.G0 = h
	aU = *(*int64)(unsafe.Add(a, uint32(y)+8))
	if aU != ac {
		goto Z
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(q)+8))
	fg = *(*float64)(unsafe.Add(a, uint32(y)))
	fh = *(*float64)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(c4 == 1) & base.F64_eq(fg, fh)
k:
	m.G0 = h + 32
	if G != 0 {
		goto aa
	}
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ad
	aV = 4619567317775286272
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aV
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ad
	z = b + 592
	r = b + 576
	bG = m.G0
	i = bG - 32
	m.G0 = i
	aW = *(*int64)(unsafe.Add(a, uint32(z)+8))
	if aW != ad {
		goto ab
	}
	db = *(*int64)(unsafe.Add(a, uint32(r)+8))
	fk = *(*float64)(unsafe.Add(a, uint32(z)))
	fl = *(*float64)(unsafe.Add(a, uint32(r)))
	H = base.B2i32(db == 1) & base.F64_eq(fk, fl)
l:
	m.G0 = i + 32
	if H == 0 {
		goto ac
	}
	dg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dh
	Fn2612(m, b+1552, b+560, 87856, 1235240)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aX = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aX
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aY
	di = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dj
	A = b + 544
	s = b + 528
	bJ = m.G0
	j = bJ - 32
	m.G0 = j
	aZ = *(*int64)(unsafe.Add(a, uint32(A)+8))
	if aZ != 1 {
		goto ad
	}
	dk = *(*int64)(unsafe.Add(a, uint32(s)+8))
	fo = *(*float64)(unsafe.Add(a, uint32(A)))
	fp = *(*float64)(unsafe.Add(a, uint32(s)))
	I = base.B2i32(dk == 1) & base.F64_eq(fo, fp)
m:
	m.G0 = j + 32
	if I == 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = 37
	bo = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = bo
	bL = *(*int32)(unsafe.Add(a, _consts[0]))
	J = bL + l1
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(J)+3568)))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = a0
	fs = *(*float64)(unsafe.Add(a, uint32(J)+3560))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a0
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dp
	B = b + 1248
	V = b + 512
	bM = m.G0
	e = bM - 48
	m.G0 = e
	ay = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if ay == 6 {
		goto ae
	}
	if ay != 33 {
		goto af
	}
	bN = 0
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	ft = *(*float64)(unsafe.Add(a, uint32(V)))
	W = az + base.I32_trunc_sat_f64_u(ft)
	bO = *(*int32)(unsafe.Add(a, uint32(W)))
	if bO == bN {
		goto ag
	}
	bP = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if bP != 0 {
		goto ah
	}
ag:
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = a1
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = a1
e:
	a3 = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = a4
	*(*int64)(unsafe.Add(a, uint32(e))) = a4
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = a3
	Fn1221(m, B, e)
	a = m.M
w:
	m.G0 = e + 48
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	if 1 < uint64(a5+-1) {
		goto ai
	}
	bp = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	bq = float64(0)
	if base.F64_gt(bp, bq)|base.F64_lt(bp, bq) != 1 {
		goto n
	}
	goto v
K:
	ap = base.I32_trunc_sat_f64_u(R)
	bB = base.B2i32(base.I32_wrap_i64(E) != 1)
	if base.I32_wrap_i64(E) != 1 {
		goto aj
	}
	if ap == 26 {
		goto c
	}
aj:
	if base.I32_wrap_i64(E) != 1 {
		goto g
	}
	if ap == 27 {
		goto c
	}
	goto g
Y:
	aq = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ar = base.I32_wrap_i64(aS)
	if ar&-129 != 67 {
		goto ak
	}
	if aq&-129 == 67 {
		cY = *(*int64)(unsafe.Add(a, uint32(x)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+24)) = cY
		cZ = *(*int64)(unsafe.Add(a, uint32(x)))
		*(*int64)(unsafe.Add(a, uint32(g)+16)) = cZ
		c0 = *(*int64)(unsafe.Add(a, uint32(p)))
		*(*int64)(unsafe.Add(a, uint32(g))) = c0
		c1 = *(*int64)(unsafe.Add(a, uint32(p)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = c1
		bD = Fn2594(m, g+16, g)
		a = m.M
		F = bD
		goto j
	}
ak:
	if ar != aq {
		F = 0
		goto j
	}
	fe = *(*float64)(unsafe.Add(a, uint32(x)))
	ff = *(*float64)(unsafe.Add(a, uint32(p)))
	F = base.B2i32(base.I32_trunc_sat_f64_u(fe) == base.I32_trunc_sat_f64_u(ff))
	goto j
Z:
	as = *(*int32)(unsafe.Add(a, uint32(q)+8))
	at = base.I32_wrap_i64(aU)
	if at&-129 != 67 {
		goto al
	}
	if as&-129 == 67 {
		c5 = *(*int64)(unsafe.Add(a, uint32(y)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+24)) = c5
		c6 = *(*int64)(unsafe.Add(a, uint32(y)))
		*(*int64)(unsafe.Add(a, uint32(h)+16)) = c6
		c7 = *(*int64)(unsafe.Add(a, uint32(q)))
		*(*int64)(unsafe.Add(a, uint32(h))) = c7
		c8 = *(*int64)(unsafe.Add(a, uint32(q)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = c8
		bF = Fn2594(m, h+16, h)
		a = m.M
		G = bF
		goto k
	}
al:
	if at != as {
		G = 0
		goto k
	}
	fi = *(*float64)(unsafe.Add(a, uint32(y)))
	fj = *(*float64)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(base.I32_trunc_sat_f64_u(fi) == base.I32_trunc_sat_f64_u(fj))
	goto k
ac:
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d7
	Fn2612(m, b+1552, b+160, 87856, 1236752)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto h
n:
	Fn2501(m, 42, 68104)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto b
ai:
	if a5 == 0 {
		goto n
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d5
	b9 = Fn2487(m, b+496)
	a = m.M
	if b9 != 0 {
		goto v
	}
	goto n
aa:
	dq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dr
	Fn2612(m, b+1552, b+832, 87856, 1233728)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dv
	Fn2612(m, b+1328, b+816, 87976, 1234304)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = a7
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dx
	Fn785(m, b+1520, l1, b+800, b+784)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dz
	Fn2612(m, b+1312, b+768, 68440, 1234376)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = a9
	ba = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ba
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = a8
	C = b + 752
	t = b + 736
	bY = m.G0
	k = bY - 32
	m.G0 = k
	bc = *(*int64)(unsafe.Add(a, uint32(C)+8))
	if bc != 1 {
		goto am
	}
	dA = *(*int64)(unsafe.Add(a, uint32(t)+8))
	fv = *(*float64)(unsafe.Add(a, uint32(C)))
	fw = *(*float64)(unsafe.Add(a, uint32(t)))
	K = base.B2i32(dA == 1) & base.F64_eq(fv, fw)
o:
	m.G0 = k + 32
	if K != 0 {
		goto an
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dG
	Fn2612(m, b+1504, b+720, 68440, 1234448)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dI
	Fn2612(m, b+1488, b+704, 320, 1234520)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dM
	D = b + 688
	u = b + 672
	b2 = m.G0
	l = b2 - 32
	m.G0 = l
	bd = *(*int64)(unsafe.Add(a, uint32(D)+8))
	if bd != 1 {
		goto ao
	}
	dN = *(*int64)(unsafe.Add(a, uint32(u)+8))
	fz = *(*float64)(unsafe.Add(a, uint32(D)))
	fA = *(*float64)(unsafe.Add(a, uint32(u)))
	L = base.B2i32(dN == 1) & base.F64_eq(fz, fA)
p:
	m.G0 = l + 32
	if L != 0 {
		goto x
	}
an:
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dV
	Fn790(m, b+1488, l1, b+656)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+1512))
	if b5 != 0 {
		goto ap
	}
	Fn2501(m, 42, 67560)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto b
ab:
	au = *(*int32)(unsafe.Add(a, uint32(r)+8))
	av = base.I32_wrap_i64(aW)
	if av&-129 != 67 {
		goto aq
	}
	if au&-129 == 67 {
		dc = *(*int64)(unsafe.Add(a, uint32(z)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+24)) = dc
		dd = *(*int64)(unsafe.Add(a, uint32(z)))
		*(*int64)(unsafe.Add(a, uint32(i)+16)) = dd
		de = *(*int64)(unsafe.Add(a, uint32(r)))
		*(*int64)(unsafe.Add(a, uint32(i))) = de
		df = *(*int64)(unsafe.Add(a, uint32(r)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = df
		bH = Fn2594(m, i+16, i)
		a = m.M
		H = bH
		goto l
	}
aq:
	if av != au {
		H = 0
		goto l
	}
	fm = *(*float64)(unsafe.Add(a, uint32(z)))
	fn = *(*float64)(unsafe.Add(a, uint32(r)))
	H = base.B2i32(base.I32_trunc_sat_f64_u(fm) == base.I32_trunc_sat_f64_u(fn))
	goto l
ad:
	aw = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ax = base.I32_wrap_i64(aZ)
	if ax&-129 != 67 {
		goto ar
	}
	if aw&-129 == 67 {
		dl = *(*int64)(unsafe.Add(a, uint32(A)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+24)) = dl
		dm = *(*int64)(unsafe.Add(a, uint32(A)))
		*(*int64)(unsafe.Add(a, uint32(j)+16)) = dm
		dn = *(*int64)(unsafe.Add(a, uint32(s)))
		*(*int64)(unsafe.Add(a, uint32(j))) = dn
		do = *(*int64)(unsafe.Add(a, uint32(s)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = do
		bK = Fn2594(m, j+16, j)
		a = m.M
		I = bK
		goto m
	}
ar:
	if ax != aw {
		I = 0
		goto m
	}
	fq = *(*float64)(unsafe.Add(a, uint32(A)))
	fr = *(*float64)(unsafe.Add(a, uint32(s)))
	I = base.B2i32(base.I32_trunc_sat_f64_u(fq) == base.I32_trunc_sat_f64_u(fr))
	goto m
ae:
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 2
	bR = *(*int32)(unsafe.Add(a, _consts[0]))
	fu = *(*float64)(unsafe.Add(a, uint32(V)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR+base.I32_trunc_sat_f64_u(fu))))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+uint32(_consts[24]))))
	*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_convert_i32_u(int32(uint32(bT)>>4) & 1)
	goto w
af:
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(B))) = 0
	goto w
ah:
	bQ = *(*int32)(unsafe.Add(a, uint32(W)+4))
	n = *(*int64)(unsafe.Add(a, uint32(az+bQ)))
	if n == 0 {
		a2 = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = a2
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = a2
		goto e
	}
	if !(18444492273895866367 < uint64(n)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = n
		goto e
	}
	if n&4398046511104 != 0 {
		Fn2482(m, e+32, n)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto e
am:
	aA = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aB = base.I32_wrap_i64(bc)
	if aB&-129 != 67 {
		goto as
	}
	if aA&-129 == 67 {
		dB = *(*int64)(unsafe.Add(a, uint32(C)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+24)) = dB
		dC = *(*int64)(unsafe.Add(a, uint32(C)))
		*(*int64)(unsafe.Add(a, uint32(k)+16)) = dC
		dD = *(*int64)(unsafe.Add(a, uint32(t)))
		*(*int64)(unsafe.Add(a, uint32(k))) = dD
		dE = *(*int64)(unsafe.Add(a, uint32(t)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = dE
		bZ = Fn2594(m, k+16, k)
		a = m.M
		K = bZ
		goto o
	}
as:
	if aB != aA {
		K = 0
		goto o
	}
	fx = *(*float64)(unsafe.Add(a, uint32(C)))
	fy = *(*float64)(unsafe.Add(a, uint32(t)))
	K = base.B2i32(base.I32_trunc_sat_f64_u(fx) == base.I32_trunc_sat_f64_u(fy))
	goto o
x:
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d1
	Fn2612(m, b+1280, b+608, 68440, 1235168)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = d3
	goto h
ao:
	aC = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aD = base.I32_wrap_i64(bd)
	if aD&-129 != 67 {
		goto at
	}
	if aC&-129 == 67 {
		dO = *(*int64)(unsafe.Add(a, uint32(D)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+24)) = dO
		dP = *(*int64)(unsafe.Add(a, uint32(D)))
		*(*int64)(unsafe.Add(a, uint32(l)+16)) = dP
		dQ = *(*int64)(unsafe.Add(a, uint32(u)))
		*(*int64)(unsafe.Add(a, uint32(l))) = dQ
		dR = *(*int64)(unsafe.Add(a, uint32(u)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = dR
		b3 = Fn2594(m, l+16, l)
		a = m.M
		L = b3
		goto p
	}
at:
	if aD != aC {
		L = 0
		goto p
	}
	fB = *(*float64)(unsafe.Add(a, uint32(D)))
	fC = *(*float64)(unsafe.Add(a, uint32(u)))
	L = base.B2i32(base.I32_trunc_sat_f64_u(fB) == base.I32_trunc_sat_f64_u(fC))
	goto p
ap:
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dZ
	Fn1531(m, b+1472, b+640, 68440, b+624, 1235096, 1)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto x
T:
	cj = Fn2503(m, aG, 7)
	a = m.M
	O = cj
	goto U
V:
	aJ = aH
	goto W
X:
	eC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eF
	Fn1531(m, b+1112, b+208, 87856, b+192, 1236608, 1)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = eH
	goto u
i:
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b))) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fa
	Fn1531(m, b+1016, b+16, 69792, b, 1236896, 1)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto f
L:
	Fn2501(m, 42, 67560)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto b
O:
	cE = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	o = *(*int64)(unsafe.Add(a, uint32(aK+cE)))
	if o == 0 {
		bi = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = bi
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = bi
		goto d
	}
	if !(18444492273895866367 < uint64(o)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = o
		goto d
	}
	if o&4398046511104 != 0 {
		Fn2482(m, d+32, o)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto d
Q:
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(v))) = 4665051914793123840
	goto t
P:
	eT = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = eU
	Fn1283(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 195
	fF = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(v))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(fF))
	goto t
R:
	e3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e6
	Fn1531(m, b+1032, b+48, 87888, b+32, 1236824, 1)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto f
G:
	aM = int32(fb)
	m.G0 = b
	aN = *(*int32)(unsafe.Add(a, uint32(aM+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = b + 996
	aP = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if aP == 0 {
		goto y
	}
	if aO == 0 {
		goto y
	}
	cN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if cN == aO {
		goto au
	}
	aa = 0
av:
	if aa != 0 {
		goto aw
	}
	Fn20(m, Z, aN)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	ae = aa
	af = aN
	goto z
y:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	aa = aP
	goto av
}
func Fn852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, aQ, aR, aS, aT, aU, aV, aW, H, I, J, t, o, e, aX, aY int64
	var aZ, a0, a1, i, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int64
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, K, L, bo, bp, bq, br int64
	var u, v, w, bs, bt, bu, N, O, bv, bw, P, Q, bx, by, R, S int64
	var bz, bA, T, U, bB, bC, bD, bE, x, bF, bG, bH, V, bI, bJ, W int64
	var y, bK, z, A, bL, bM, X, j, bN, bO, bP, bQ, bR, bS, bT, bU int64
	var bV, bW, bX, B, bY, bZ, b0, b1, b2, b3, b4, f, Y, b5, b6, b7 int64
	var b8, Z, g, h, b9, ca, aa, C, cb, cc, ab, ac, ad, k, ae, af int64
	var ag, cd, ah, ai, d, ce, cf int64
	var cg, b, ch, ci, aj, ak, al, cj, ck, D, am, an, cl, cm, cn, co int32
	var cp, cq, cr, cs, ct, cu, ao, ap, aq, cv, cw, cx, cy, cz, cA, cB int32
	var cC, cD, cE, cF, cG, ar, as, at, cH, cI, cJ, cK, cL, cM, cN, cO int32
	var cP, cQ, cR, cS, au, av, aw, E, r, cT, cU, cV, p, s, ax, cW int32
	var cX, cY, cZ int32
	var l, ay, F, az, aA, c0, c1, aB, c2, n, aC, G, aD, aE, q, aF float64
	var aG, aH, c3, aI, c4, aJ, aK, aL, aM, aN, aO, aP float64
	_, _, _ = ck, co, cO
	c = 0
	cg = m.G0
	b = cg - 1360
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = c
	aQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aR
	Fn2612(m, b+1248, b+864, 88008, 1350656)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	if aS == 1 {
		aj = b + 1248
		goto k
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aU
	Fn1001(m, b+1344, b+848)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aj = b + 1344
k:
	l = *(*float64)(unsafe.Add(a, uint32(aj)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto l
	}
	al = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
m:
	if al&18874368 == 0 {
		goto e
	}
	aV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aW
	Fn2612(m, b+1344, b+832, 87840, 1350728)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	H = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = H
	*(*float64)(unsafe.Add(a, uint32(l5))) = aA
	I = H & 4294967295
	if I != 7 {
		goto n
	}
	if base.I32_trunc_sat_f64_u(aA) == 0 {
		goto e
	}
n:
	ck = 0
	D = *(*int32)(unsafe.Add(a, _consts[23]))
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	an = am + l2
	J = 0
	t = I
	o = J
	e = J
f:
	aX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aY
	Fn2612(m, b+1344, b+816, 87784, 1350800)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	if aZ != 1 {
		goto g
	}
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	if base.F64_ne(c0, float64(22)) != 0 {
		goto g
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = a1
	Fn2612(m, b+1344, b+800, 87936, 1350872)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+1352))
	if cn != 7 {
		g = o
		h = e
		goto b
	}
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	if base.I32_trunc_sat_f64_u(c1) != 0 {
		g = o
		h = e
		goto b
	}
g:
	if o == 6 {
		goto o
	}
	co = Fn2579(m, D+581, l2)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
o:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = i
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = i
	a4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a5
	Fn852(m, b+1344, b+784, l2, b+768, b+752, b+736)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a7
	Fn2612(m, b+1344, b+720, 87784, 1350944)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	aB = float64(0)
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	if a8 != 1 {
		q = aB
		goto h
	}
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	if base.F64_ne(c2, float64(30)) != 0 {
		q = aB
		goto h
	}
	if t != 9 {
		goto p
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ba
	Fn1099(m, b+1216, b+688)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
q:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if bf == 1 {
		ao = b + 1216
		goto r
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bh
	Fn1001(m, b+1344, b+672)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	ao = b + 1344
r:
	n = *(*float64)(unsafe.Add(a, uint32(ao)))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto s
	}
	aq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
t:
	if aq&18874368 != 0 {
		goto u
	}
	aE = float64(0)
v:
	q = aE
h:
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = q
	aF = float64(0)
	if base.F64_gt(q, aF)|base.F64_lt(q, aF) != 1 {
		goto w
	}
	bi = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bj
	Fn2612(m, b+1200, b+656, 87856, 1351088)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bl
	Fn2612(m, b+1184, b+640, 88296, 1351160)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bn
w:
	K = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if 1 < uint64(K+-1) {
		goto x
	}
	aG = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	aH = float64(0)
	if base.F64_gt(aG, aH)|base.F64_lt(aG, aH) == 1 {
		goto i
	}
	Z = e
y:
	g = 6
	h = Z
b:
	b9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ca
	Fn2612(m, b+1344, b, 87808, 1351736)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = aa
	*(*float64)(unsafe.Add(a, uint32(l5))) = aP
	C = aa & 4294967295
	if C != 7 {
		t = C
		o = g
		e = h
		goto f
	}
	if base.I32_trunc_sat_f64_u(aP) != 0 {
		t = C
		o = g
		e = h
		goto f
	}
e:
	cS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cS == 0 {
		goto z
	}
	cb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cc
A:
	m.G0 = b + 1360
	return
a:
	return
l:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		ak = 0
		goto B
	}
	ay = float64(4.294967296e+09)
	F = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), ay)), l)
	if base.F64_lt(F, float64(0)) != 0 {
		goto C
	}
	az = F
D:
	ak = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(az))
B:
	al = ak
	goto m
C:
	az = base.F64_add(F, ay)
	goto D
c:
	au = 72
	av = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(av<<1)+uint32(_consts[10]))))
	E = av * 12
	r = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[11])))
	cT = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[12])))
	if uint32(cT) <= uint32(r) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[11]))) = r + aw
	cU = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*uint8)(unsafe.Add(a, uint32(cU+int32(uint32(r)>>4)))) = uint8(au)
	p = r
F:
	s = am + p
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = p + 16
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = ax
	ac = 4647996290423062528
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ac
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ac
	Fn2574(m, p, ax, b+160)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = k
	ae = 4647996290423062528
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ae
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(p)
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cd
	Fn776(m, b+1344, b+144, b+128, b+112, b+96)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ai
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	Fn984(m, b+992, b+80, b+64, b+48, b+32)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cf
	Fn2499(m, b+16)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bc
	Fn2612(m, b+1344, b+704, 32800, 1351016)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = be
	goto q
s:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		ap = 0
		goto G
	}
	aC = float64(4.294967296e+09)
	G = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), aC)), n)
	if base.F64_lt(G, float64(0)) != 0 {
		goto H
	}
	aD = G
I:
	ap = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aD))
G:
	aq = ap
	goto t
H:
	aD = base.F64_add(G, aC)
	goto I
u:
	aE = float64(1)
	goto v
i:
	bq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = br
	Fn2612(m, b+1344, b+608, 87976, 1351232)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = u
	Fn2612(m, b+1344, b+592, 320, 1351304)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = w
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bs
	if w == 0 {
		goto c
	}
	if w != 7 {
		goto J
	}
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	if base.I32_trunc_sat_f64_u(c3) == 0 {
		goto c
	}
J:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bu
	Fn2612(m, b+1344, b+576, 320, 1351376)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = N
	cB = Fn2593(m, b+560, 98520, 4)
	a = m.M
	if cB != 0 {
		goto c
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bw
	Fn2612(m, b+1344, b+544, 320, 1351448)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = P
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = by
	Fn2612(m, b+1344, b+528, 30496, 1351520)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = R
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bA
	Fn2612(m, b+1136, b+512, 107552, 1351592)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = U
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bC
	Fn414(m, b+1328, l2, b+496)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bE
	Fn414(m, b+1344, l2, b+480)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	if x == 0 {
		goto K
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	if x != 7 {
		goto j
	}
	if base.I32_trunc_sat_f64_u(aI) != 0 {
		goto j
	}
K:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bG
	ar = Fn2593(m, b+448, 98520, 4)
	a = m.M
	c4 = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	if ar != 0 {
		goto L
	}
	aJ = c4
M:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	if ar != 0 {
		goto N
	}
	V = bH
O:
	aL = aJ
	y = V
P:
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = y
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bK
	at = Fn2593(m, b+432, 98440, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 2
	if at != 0 {
		goto Q
	}
	aM = float64(1)
R:
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = aM
	z = 6
	if at != 0 {
		g = z
		h = e
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 7
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(l2)
	cH = 1
	*(*uint8)(unsafe.Add(a, uint32(an)+3664)) = uint8(cH)
	*(*int64)(unsafe.Add(a, uint32(an)+3656)) = A
	bL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bM
	Fn2612(m, b+1344, b+416, 87840, 1338632)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = Fn2579(m, D+579, l2)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(cJ)
	X = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = X
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = j
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bX
	Fn460(m, b+928, b+400, l2, b+384, b+368, b+352, b+336, b+320, b+304, b+288)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = B
	bY = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bY
	if 1 < uint64(B+-1) {
		goto S
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	aO = float64(0)
	if base.F64_gt(aN, aO)|base.F64_lt(aN, aO) != 1 {
		goto d
	}
	g = z
	h = e
	goto b
x:
	L = 6
	if K == 0 {
		g = L
		h = e
		goto b
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bp
	cx = Fn2487(m, b+624)
	a = m.M
	if cx == 0 {
		g = L
		h = e
		goto b
	}
	goto i
j:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bJ
	as = Fn2593(m, b+464, 98520, 4)
	a = m.M
	if as != 0 {
		goto T
	}
	aK = aI
U:
	if as != 0 {
		goto V
	}
	W = x
W:
	aL = aK
	y = W
	goto P
L:
	aJ = float64(0)
	goto M
N:
	V = 7
	goto O
T:
	aK = float64(0)
	goto U
V:
	W = 7
	goto W
Q:
	aM = float64(0)
	goto R
d:
	b1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b2
	Fn2612(m, b+1344, b+256, 87840, 1351664)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = b4
	if e == 6 {
		goto X
	}
	cO = Fn2579(m, D+580, l2)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
X:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = f
	Y = 2
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = Y
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	Fn851(m, b+1344, b+240, l2, b+224, b+208, b+192, b+176)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	Z = 6
	goto y
S:
	if B == 0 {
		goto d
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b0
	cM = Fn2487(m, b+272)
	a = m.M
	if cM != 0 {
		g = z
		h = e
		goto b
	}
	goto d
z:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	goto A
E:
	cV = Fn2503(m, aw, au)
	a = m.M
	p = cV
	goto F
}
func Fn853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c, ak, al, am, an, ao, ap, aq, ar, as, n, o, at, au, av, aw int64
	var v, w, ax, ay, x, az, aA, aB, aC, aD, aE, y, aF, aG, aH, aI int64
	var aJ, z, aK, e, aL, aM, aN, aO, aP, aQ, aR, aS, A, B, f, aT int64
	var aU, aV, aW, aX, aY, aZ, a0, C, D, g, a1, a2, a3, a4, a5, a6 int64
	var E, F, G, H, a7, a8, p, a9, ba, bb, I, bc, bd, J, q, be int64
	var r, bf, bg, K, h, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br int64
	var L, bs, bt, i, bu, bv, bw, bx, by, bz, l, N, bA, bB, bC, bD int64
	var s, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, j, bP, bQ, bR int64
	var bS, bT, bU, bV, bW, d, O, bX, bY, bZ, b0, b1, b2, P int64
	var b3, b, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, Q, R, S, ce int32
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, T int32
	var U, cu, cv, V, cw, cx, t, cy, cz, cA, cB, cC, cD, cE, cF, cG int32
	var cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS int32
	var cT, W, X, k, Y, u, Z, cU, cV, aa, cW, ab, ac, ad, ae, af float64
	var ag, ah, ai, aj float64
	_, _, _, _, _ = cg, co, cC, cL, cP
	c = 0
	b3 = m.G0
	b = b3 - 1520
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c
	ak = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = al
	Fn2612(m, b+1504, b+1008, 87784, 1350152)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	if am != 1 {
		goto e
	}
	cT = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	if base.F64_ne(cT, float64(30)) != 0 {
		goto e
	}
	an = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ao
	Fn2612(m, b+1392, b+992, 87856, 1350224)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = as
	Fn2612(m, b+1504, b+976, 87976, 1350296)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = n
	at = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = au
	Fn785(m, b+1360, l2, b+960, b+944)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aw
	Fn2612(m, b+1504, b+928, 30496, 1350368)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = v
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ay
	Fn2612(m, b+1312, b+912, 88296, 1350440)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	if 1 < uint64(x+-1) {
		goto l
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) == 1 {
		goto f
	}
g:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = a6
	Fn2612(m, b+1280, b+864, 94984, 1350584)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
m:
	E = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = F
	Fn414(m, b+1488, l2, b+848)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = a8
	Fn414(m, b+1504, l2, b+832)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	if p == 0 {
		goto n
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	if p != 7 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(aa) != 0 {
		goto h
	}
n:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ba
	T = Fn2593(m, b+800, 98520, 4)
	a = m.M
	cW = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	if T != 0 {
		goto o
	}
	ab = cW
p:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	if T != 0 {
		goto q
	}
	I = bb
r:
	q = I
	ad = ab
s:
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = q
	be = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = be
	cu = Fn2593(m, b+784, 98440, 4)
	a = m.M
	if cu != 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = 7
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = base.F64_convert_i32_u(l2)
	cv = *(*int32)(unsafe.Add(a, _consts[0]))
	V = cv + l2
	cw = 1
	*(*uint8)(unsafe.Add(a, uint32(V)+3664)) = uint8(cw)
	*(*int64)(unsafe.Add(a, uint32(V)+3656)) = r
	bf = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bg
	Fn2612(m, b+1504, b+704, 87840, 1338632)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[23]))
	cy = Fn2579(m, t+579, l2)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = base.F64_convert_i32_u(cy)
	K = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = K
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = h
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = br
	Fn460(m, b+1200, b+688, l2, b+672, b+656, b+640, b+624, b+608, b+592, b+576)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	if 1 < uint64(L+-1) {
		goto u
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	af = float64(0)
	if base.F64_gt(ae, af)|base.F64_lt(ae, af) == 1 {
		goto i
	}
j:
	bT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bU
	Fn2612(m, b+1504, b+384, 87840, 1351952)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bW
	cP = Fn2579(m, t+580, l2)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = d
	O = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	Fn851(m, b+1328, b+368, l2, b+352, b+336, b+320, b+304)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
b:
	cS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cS == 0 {
		goto v
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b2
w:
	m.G0 = b + 1520
	return
a:
	return
e:
	aD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aE
	Fn2612(m, b+1504, b+288, 88008, 1352024)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = y
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aF
	if y == 1 {
		Q = b + 1392
		goto x
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aH
	Fn1001(m, b+1504, b+272)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	Q = b + 1504
x:
	k = *(*float64)(unsafe.Add(a, uint32(Q)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto y
	}
	S = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
z:
	if S&33554432 == 0 {
		goto A
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aJ
	Fn2612(m, b+1328, b+256, 87840, 1352096)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = z
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(l5))) = aK
	if base.I32_wrap_i64(z) != 7 {
		goto B
	}
	cU = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(cU) == 0 {
		goto b
	}
B:
	cf = *(*int32)(unsafe.Add(a, _consts[23]))
	cg = Fn2579(m, cf+582, l2)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aQ
	Fn853(m, b+1504, b+240, l2, b+224, b+208, b+192, b+176)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aS
	Fn2612(m, b+1504, b+160, 87808, 1352168)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = B
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(l5))) = B
C:
	ck = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if ck != 7 {
		goto D
	}
	cV = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(cV) == 0 {
		goto b
	}
D:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = f
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	aV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aY
	Fn853(m, b+1504, b+144, l2, b+128, b+112, b+96, b+80)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a0
	Fn2612(m, b+1504, b+64, 87808, 1352168)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = D
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l5))) = D
	goto C
f:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aC
	Fn2612(m, b+1280, b+880, 107552, 1350512)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto m
l:
	if x == 0 {
		goto g
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aA
	ca = Fn2487(m, b+896)
	a = m.M
	if ca == 0 {
		goto g
	}
	goto f
y:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		R = 0
		goto E
	}
	Y = float64(4.294967296e+09)
	u = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), Y)), k)
	if base.F64_lt(u, float64(0)) != 0 {
		goto F
	}
	Z = u
G:
	R = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Z))
E:
	S = R
	goto z
F:
	Z = base.F64_add(u, Y)
	goto G
A:
	cn = *(*int32)(unsafe.Add(a, _consts[23]))
	co = Fn2579(m, cn+581, l2)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a4
	Fn852(m, b+1504, b+48, l2, b+32, b+16, b)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto b
h:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bd
	U = Fn2593(m, b+816, 98520, 4)
	a = m.M
	if U != 0 {
		goto H
	}
	ac = aa
I:
	if U != 0 {
		goto J
	}
	J = p
K:
	q = J
	ad = ac
	goto s
o:
	ab = float64(0)
	goto p
q:
	I = 7
	goto r
H:
	ac = float64(0)
	goto I
J:
	J = 7
	goto K
t:
	cK = *(*int32)(unsafe.Add(a, _consts[23]))
	cL = Fn2579(m, cK+581, l2)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = j
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bS
	Fn852(m, b+1392, b+768, l2, b+752, b+736, b+720)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto b
i:
	cC = Fn2579(m, t+581, l2)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = i
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bx
	Fn852(m, b+1504, b+544, l2, b+528, b+512, b+496)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bz
	Fn2612(m, b+1504, b+480, 88296, 1351808)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = l
	N = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = l
	if 1 < uint64(l+-1) {
		goto L
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	ah = float64(0)
	if base.F64_gt(ag, ah)|base.F64_lt(ag, ah) != 1 {
		goto c
	}
k:
	s = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = s
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bE
	if 1 < uint64(s+-1) {
		goto M
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	aj = float64(0)
	if base.F64_gt(ai, aj)|base.F64_lt(ai, aj) != 1 {
		goto d
	}
	goto b
u:
	if L == 0 {
		goto j
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bt
	cB = Fn2487(m, b+560)
	a = m.M
	if cB == 0 {
		goto j
	}
	goto i
c:
	bC = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bD
	goto k
L:
	if l == 0 {
		goto c
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bB
	cG = Fn2487(m, b+464)
	a = m.M
	if cG != 0 {
		goto k
	}
	goto c
d:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bI
	Fn2612(m, b+1248, b+432, 108544, 1351880)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bM
	Fn791(m, b+1504, l2, b+416, b+400)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bO
	goto b
M:
	if s == 0 {
		goto d
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bG
	cH = Fn2487(m, b+448)
	a = m.M
	if cH != 0 {
		goto b
	}
	goto d
v:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	goto w
}
func Fn855(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, ah, ai, aj, ak, al, am, an, ao, ap, v, w, aq, ar, l, as int64
	var at, au, av, n, aw, ax, o, ay, p, az, aA, aB, aC, x, y, aD int64
	var aE, aF, aG, aH, q, aI, aJ, aK, z, aL, aM, A, r, aN, s, aO int64
	var aP, B, e, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, C, a1 int64
	var a2, a3, a4, D, E, a5, a6, a7, a8, a9, ba, bb, bc, F, bd, be int64
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int64
	var bv, G, bw, bx, by, bz, bA, H, f, bB, bC, bD, bE, bF, bG, I int64
	var g, bH, bI, bJ, bK, bL, bM, d, J, bN, bO, bP, bQ, h, bR, bS int64
	var bT, bU, bV, bW, K int64
	var bX, b, bY, bZ, b0, b1, b2, i, b3, b4, L, b5, b6, b7, b8, N int32
	var O, P, b9, ca, Q, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl int32
	var cm, cn, co, cp, cq, R, S, T, cr, cs, ct, cu, cv, cw, cx, U int32
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN int32
	var cO int32
	var cP, k, V, cQ, t, cR, W, cS, X, Y, Z, aa, ab, ac, cT, j float64
	var ad, u, ae, af, ag, cU, cV float64
	_, _, _, _ = ct, cA, cG, cL
	c = 0
	bX = m.G0
	b = bX - 1424
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = c
	ah = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ai
	Fn2612(m, b+1408, b+944, 87784, 1335104)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	if aj != 1 {
		goto d
	}
	cP = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	if base.F64_ne(cP, float64(30)) != 0 {
		goto d
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = al
	Fn2612(m, b+1296, b+928, 87976, 1335176)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ap
	Fn2612(m, b+1408, b+912, 87856, 1335248)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = w
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = v
	Fn785(m, b+1280, l2, b+896, b+880)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 37
	k = base.F64_convert_i32_u(l2)
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = k
	b2 = *(*int32)(unsafe.Add(a, _consts[0]))
	i = b2 + l2
	V = *(*float64)(unsafe.Add(a, uint32(i)+3736))
	l = int64(*(*uint8)(unsafe.Add(a, uint32(i)+3744)))
	if l != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(V) != 0 {
		goto e
	}
	n = 0
	t = float64(0)
j:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ax
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = n
	Fn2612(m, b+1408, b+832, 30496, 1335320)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = o
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ay
	L = base.I32_trunc_sat_f64_u(t)
	cR = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	p = n & 4294967295
	if p != 0 {
		goto k
	}
	if L == 0 {
		goto l
	}
k:
	az = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aA
	Fn2612(m, b+1232, b+816, 107552, 1335392)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
m:
	x = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = o
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aD
	Fn414(m, b+1408, l2, b+784)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aH
	Fn414(m, b+1392, l2, b+768)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	if q == 0 {
		goto n
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	if q != 7 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(W) != 0 {
		goto f
	}
n:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aJ
	N = Fn2593(m, b+736, 98520, 4)
	a = m.M
	cS = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	if N != 0 {
		goto o
	}
	X = cS
p:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	if N != 0 {
		goto q
	}
	z = aK
r:
	r = z
	Z = X
s:
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = r
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aN
	P = Fn2593(m, b+720, 98440, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 2
	if P != 0 {
		goto t
	}
	aa = float64(1)
u:
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = aa
	if P != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 7
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = k
	b9 = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+3664)) = uint8(b9)
	*(*int64)(unsafe.Add(a, uint32(i)+3656)) = s
	aO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aP
	Fn2612(m, b+1408, b+704, 87840, 1338632)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, _consts[23]))
	cb = Fn2579(m, Q+579, l2)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(cb)
	B = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = B
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = e
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a0
	Fn460(m, b+1104, b+688, l2, b+672, b+656, b+640, b+624, b+608, b+592, b+576)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if 1 < uint64(C+-1) {
		goto v
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	ac = float64(0)
	if base.F64_gt(ab, ac)|base.F64_lt(ab, ac) == 1 {
		goto g
	}
h:
	bL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bM
	Fn2612(m, b+1248, b+336, 87840, 1339496)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	cG = Fn2579(m, Q+580, l2)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d
	J = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	Fn851(m, b+1408, b+320, l2, b+304, b+288, b+272, b+256)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = k
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3744)))
	if cJ != 7 {
		goto w
	}
	cV = *(*float64)(unsafe.Add(a, uint32(i)+3736))
	if base.I32_trunc_sat_f64_u(cV) == 0 {
		goto b
	}
w:
	cK = *(*int32)(unsafe.Add(a, _consts[23]))
	cL = Fn2579(m, cK+583, l2)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bU
	Fn854(m, b+1408, b+240, l2, b+224, b+208, b+192)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
b:
	cO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cO == 0 {
		goto x
	}
	bV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bW
y:
	m.G0 = b + 1424
	return
a:
	return
z:
	Fn2501(m, 42, 67560)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn2501(m, 42, 67560)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bu = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bv
	Fn2612(m, b+1408, b+176, 88008, 1340864)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = G
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bw
	if G == 1 {
		R = b + 1296
		goto B
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = by
	Fn1001(m, b+1408, b+160)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	R = b + 1408
B:
	j = *(*float64)(unsafe.Add(a, uint32(R)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto C
	}
	T = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
D:
	if T&33554432 == 0 {
		goto E
	}
	bz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bA
	Fn2612(m, b+1408, b+144, 87840, 1340936)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	H = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = H
	*(*float64)(unsafe.Add(a, uint32(l5))) = af
	if base.I32_wrap_i64(H) != 7 {
		goto F
	}
	if base.I32_trunc_sat_f64_u(af) == 0 {
		goto b
	}
F:
	cs = *(*int32)(unsafe.Add(a, _consts[23]))
	ct = Fn2579(m, cs+584, l2)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
i:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = f
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	bD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bE
	Fn855(m, b+1408, b+128, l2, b+112, b+96, b+80)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bG
	Fn2612(m, b+1408, b+64, 87808, 1341008)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	I = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = I
	*(*float64)(unsafe.Add(a, uint32(l5))) = ag
	if base.I32_wrap_i64(I) != 7 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(ag) != 0 {
		goto i
	}
	goto b
e:
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = l
	as = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = au
	Fn1680(m, b+1408, b+864, b+848)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	n = av
	t = cQ
	goto j
l:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aC
	Fn2612(m, b+1232, b+800, 107568, 1335464)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto m
f:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aM
	O = Fn2593(m, b+752, 98520, 4)
	a = m.M
	if O != 0 {
		goto G
	}
	Y = W
H:
	if O != 0 {
		goto I
	}
	A = q
J:
	r = A
	Z = Y
	goto s
o:
	X = float64(0)
	goto p
q:
	z = 7
	goto r
G:
	Y = float64(0)
	goto H
I:
	A = 7
	goto J
t:
	aa = float64(0)
	goto u
g:
	cf = base.B2i32(p != 0)
	if p != 0 {
		goto K
	}
	if L == 0 {
		goto L
	}
K:
	a3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a4
	Fn2612(m, b+1408, b+544, 87856, 1338704)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = D
	if cf == 0 {
		goto A
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a8
	Fn1531(m, b+1200, b+528, 88296, b+512, 1338776, 1)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)+1224))
	if ci == 0 {
		goto z
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bc
	Fn1531(m, b+1408, b+496, 88296, b+480, 1338848, 1)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	cT = *(*float64)(unsafe.Add(a, uint32(i)+3736))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = cT
	F = int64(*(*uint8)(unsafe.Add(a, uint32(i)+3744)))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = F
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bf
	Fn1701(m, b+1408, b+464, b+448)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bh
	Fn2612(m, b+1168, b+432, 107912, 1339352)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bl
	Fn791(m, b+1248, l2, b+416, b+400)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto c
v:
	if C == 0 {
		goto h
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a2
	ce = Fn2487(m, b+560)
	a = m.M
	if ce == 0 {
		goto h
	}
	goto g
L:
	bm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bp
	Fn2612(m, b+1200, b+384, 107928, 1339424)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bt
	Fn791(m, b+1248, l2, b+368, b+352)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto c
C:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		S = 0
		goto M
	}
	ad = float64(4.294967296e+09)
	u = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), ad)), j)
	if base.F64_lt(u, float64(0)) != 0 {
		goto N
	}
	ae = u
O:
	S = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ae))
M:
	T = S
	goto D
N:
	ae = base.F64_add(u, ad)
	goto O
E:
	cx = *(*int32)(unsafe.Add(a, _consts[0]))
	U = cx + l2
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(U)+3744)))
	if cy != 7 {
		goto P
	}
	cU = *(*float64)(unsafe.Add(a, uint32(U)+3736))
	if base.I32_trunc_sat_f64_u(cU) == 0 {
		goto b
	}
P:
	cz = *(*int32)(unsafe.Add(a, _consts[23]))
	cA = Fn2579(m, cz+583, l2)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bK
	Fn854(m, b+1408, b+48, l2, b+32, b+16, b)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto b
x:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	goto y
}
func Fn994(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aX, b9, ca, cb, cc, j, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm int64
	var cn, co, cp, Z, aY, cq, cr, cs, ct, aZ, a0, cu, cv, cw, a1, a2 int64
	var cx, aa, cy, cz, cA, cB, B, cC, cD, cE, cF, a3, cG, cH, cI, cJ int64
	var cK, cL, cM, cN, cO, a4, cP, cQ, cR, C, cS, cT, cU, cV, a5, cW int64
	var D, cX, cY, cZ, c0, a6, c1, c2, c3, a7, a8, c4, c5, c6, c7, k int64
	var a9, c8, c9, ba, da, db, dc, E, dd, de, df, dg, bb, dh, F, di int64
	var dj, dk, dl, bc, dm int64
	var dn, b, l, bd, do, be, dp, bf, dq, bg, bh, ab, G, dr, ds, dt int32
	var du, c, dv, bi, H, bj, bk, dw, I, J, ac, ad, ae, bl, bm, dx int32
	var bn, dy, af, K, L, ag, ah, ai, bo, bp, dz, dA, aj, dB, bq, dC int32
	var dD, N, O, ak, al, am, br, bs, dE, bt, dF, an, P, ao, g, h int32
	var bu, dG, Q, R, t, bv, bw, u, ap, bx, by, aq, bz, bA, bB, e int32
	var bC, bD, ar, as, at, dH, dI, bE, au, bF, dJ, dK, dL, dM, dN, bG int32
	var bH, bI, av, v, aw, w, dO, dP, bJ, n, S, ax, ay, az, bK, bL int32
	var dQ, dR, aA, dS, dT, aB, aC, bM, aD, dU, dV, dW, aE, aF, bN, bO int32
	var bP, bQ, bR, x, y, z, o, dX, dY, dZ, d0, bS, bT, bU, d1, bV int32
	var bW, aG, d2, bX, p, T, aH, aI, aJ, bY, bZ, d3, d4, aK, d5, d6 int32
	var b0, aL, b1, aM, U, aN, d7, d8, f, b2, q, V, aO, aP, aQ, b3 int32
	var b4, d9, ea, aR, eb int32
	var ec, aS, aT, aU, b5, aV, b6, aW, b7, W, A, r, ed, ee, X, s float64
	var d, ef, eg, eh, i, ei, ej, b8, ek, el, em, en, Y, eo, ep, eq float64
	var er float64
	aX = 0
	dn = m.G0
	b = dn - 960
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aX
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l&-129 == 67 {
		goto c
	}
	if l < 6 {
		goto c
	}
	ec = *(*float64)(unsafe.Add(a, uint32(l2)))
	bd = 0
	if base.B2i32(l != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ec) != bd) == bd {
		goto c
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ca
	cb = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cb
	cc = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cc
	Fn1164(m, b+944, b+688, b+672)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+944))
	j = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if j == 1 {
		goto g
	}
	if base.I32_wrap_i64(j) != 6 {
		goto E
	}
	be = base.I32_trunc_sat_f64_u(aS)
	if be != 62856 {
		bf = be
		goto n
	}
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ci
	Fn1212(m, l0, b+96, b+80, b+64)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
h:
	m.G0 = b + 960
	return
F:
	Fn2501(m, 42, 33864)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bg = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(bg<<1)+uint32(_consts[10]))))
	ab = bg * 12
	G = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[11])))
	dr = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[12])))
	if uint32(dr) <= uint32(G) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[11]))) = G + bh
	ds = *(*int32)(unsafe.Add(a, _consts[13]))
	dt = 72
	*(*uint8)(unsafe.Add(a, uint32(ds+int32(uint32(G)>>4)))) = uint8(dt)
	c = G
H:
	dv = 0
	bi = *(*int32)(unsafe.Add(a, _consts[0]))
	H = bi + c
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = dv
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 4
	bj = c + 16
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	base.MemoryFill(m, bi+bj, int32(0), int32(32))
	aT = base.F64_convert_i32_u(c)
	aU = *(*float64)(unsafe.Add(a, uint32(l3)))
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aY = Z & 4294967295
	if aY != 0 {
		goto I
	}
	bk = base.I32_trunc_sat_f64_u(aU)
	if bk == 0 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = aU
	if bk == 0 {
		goto K
	}
L:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ct
	Fn989(m, b+944, b+656)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
M:
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+944))
	if 9218868437227405311 < base.I64_reinterpret_f64(b5)&9223372036854775807 {
		W = float64(0)
		goto N
	}
	aV = base.F64_trunc(b5)
	b6 = float64(4.294967296e+09)
	aW = base.F64_copysign(base.F64_sub(aV, base.F64_mul(base.F64_trunc(base.F64_mul(aV, float64(2.3283064365386963e-10))), b6)), aV)
	if base.F64_lt(aW, float64(0)) != 0 {
		goto O
	}
	b7 = aW
P:
	W = b7
N:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l3))) = W
	if l != 0 {
		r = W
		goto o
	}
	if base.F64_ne(W, float64(0)) != 0 {
		goto i
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = J + c
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if uint32(ad) <= uint32(I) {
		af = J
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if uint32(ae) <= uint32(I) {
		af = J
		goto p
	}
	if uint32(ad) < uint32(ae) {
		goto Q
	}
	bl = ae
R:
	bm = (bl - I) << 3
	if bm == 0 {
		goto S
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bn = 0
	base.MemoryFill(m, J+dx+bn, bn, bm)
S:
	dy = *(*int32)(unsafe.Add(a, _consts[0]))
	af = dy
p:
	*(*int32)(unsafe.Add(a, uint32(af+c))) = I
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
d:
	*(*float64)(unsafe.Add(a, uint32(l0))) = aT
	goto h
a:
	return
g:
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = j
	cj = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cp
	Fn1689(m, l0, b+48, b+32, b+16, b)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto h
n:
	if j != 7 {
		goto g
	}
	if bf == 0 {
		goto c
	}
	goto g
E:
	if j == 0 {
		goto c
	}
	bf = base.I32_trunc_sat_f64_u(aS)
	goto n
G:
	du = Fn2503(m, bh, 72)
	a = m.M
	c = du
	goto H
q:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(l2))) = cB
	if base.F64_ne(r, float64(0)) != 0 {
		goto T
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	ak = O + c
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if uint32(al) <= uint32(N) {
		an = O
		goto r
	}
	am = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if uint32(am) <= uint32(N) {
		an = O
		goto r
	}
	if uint32(al) < uint32(am) {
		goto U
	}
	br = am
V:
	bs = (br - N) << 3
	if bs == 0 {
		goto W
	}
	dE = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bt = 0
	base.MemoryFill(m, O+dE+bt, bt, bs)
W:
	dF = *(*int32)(unsafe.Add(a, _consts[0]))
	an = dF
r:
	*(*int32)(unsafe.Add(a, uint32(an+c))) = N
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto d
X:
	cy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cz
	Fn982(m, b+944, b+640)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	goto q
j:
	bq = *(*int32)(unsafe.Add(a, _consts[0]))
	dC = *(*int32)(unsafe.Add(a, uint32(bq+c)+4))
	*(*int64)(unsafe.Add(a, uint32(bq+dC))) = aa
	*(*float64)(unsafe.Add(a, uint32(l0))) = aT
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto h
k:
	aa = aZ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(A)) | -2251799813685248
	goto j
Y:
	if base.F64_ge(A, float64(0)) == 0 {
		goto Z
	}
	if base.F64_lt(A, float64(4.294967296e+09)) != 0 {
		goto k
	}
Z:
	cx = Fn2603(m, A)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	aa = cx
	goto j
aa:
	a1 = base.I64_reinterpret_f64(A)
	if 18444492273895866367 < uint64(a1) {
		goto ab
	}
	a2 = a1
ac:
	aa = a2
	goto j
o:
	cu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cu&4294967167 != 67 {
		goto X
	}
	cv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cw
	goto q
i:
	K = 1
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	ag = L + c
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if uint32(ah) <= uint32(K) {
		aj = L
		goto s
	}
	ai = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if uint32(ai) <= uint32(K) {
		aj = L
		goto s
	}
	if uint32(ah) < uint32(ai) {
		goto ad
	}
	bo = ai
ae:
	bp = (bo - K) << 3
	if bp == 0 {
		goto af
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	base.MemoryFill(m, L+dz+8, int32(0), bp)
af:
	dA = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = dA
s:
	*(*int32)(unsafe.Add(a, uint32(aj+c))) = K
	A = *(*float64)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	a0 = aZ + -1
	if 3 < uint64(a0) {
		goto k
	}
	switch base.I32_wrap_i64(a0) {
	default:
		goto aa
	case 1, 2:
		goto k
	case 3:
		goto Y
	}
t:
	r = float64(4.294967295e+09)
	goto o
J:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4751297606873776128
	if l == 0 {
		goto i
	}
	goto t
K:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4751297606873776128
	if l != 0 {
		goto t
	}
	goto i
I:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = aU
	if aY != 1 {
		goto L
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cr
	goto M
O:
	b7 = base.F64_add(aW, b6)
	goto P
Q:
	bl = ad
	goto R
ad:
	bo = ah
	goto ae
ab:
	a2 = 9221120237041090560
	goto ac
T:
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	ed = *(*float64)(unsafe.Add(a, uint32(l1)))
	ao = P + base.I32_trunc_sat_f64_u(ed)
	g = *(*int32)(unsafe.Add(a, uint32(ao)))
	ee = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = P + base.I32_trunc_sat_f64_u(ee)
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	if bu != -1 {
		e = bu
		goto u
	}
	X = float64(0)
	dG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	R = *(*int32)(unsafe.Add(a, uint32(P+(dG-Q)+-4)))
	if R < 0 {
		d = X
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 83 <= t {
		goto ag
	}
	u = 1
l:
	ap = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if -1 < ap {
		goto ah
	}
	if R < Q {
		d = X
		goto e
	}
	s = base.F64_floor(base.F64_div(base.F64_convert_i32_s(R-Q), base.F64_convert_i32_u(u)))
	if base.F64_gt(s, float64(-2.147483649e+09)) == 0 {
		goto v
	}
	if base.F64_lt(s, float64(2.147483648e+09)) == 0 {
		goto v
	}
	aq = base.I32_trunc_sat_f64_s(s)
ai:
	if aq < 0 {
		d = X
		goto e
	}
	bz = aq
aj:
	d = base.F64_convert_i32_u(bz)
e:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto w
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto w
	}
	e = base.I32_trunc_sat_f64_s(d)
u:
	switch e {
	case 0:
		goto ak
	case 1:
		goto al
	default:
	}
	if e <= g {
		goto am
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c3
	Fn2586(m, b+944, c, b+112)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	em = *(*float64)(unsafe.Add(a, uint32(b)+944))
	f = base.I32_trunc_sat_f64_s(em)
b:
	b2 = 0
	if b2 < f {
		goto an
	}
	q = b2
ao:
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	aO = V + c
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if uint32(aP) <= uint32(q) {
		aR = V
		goto x
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	if uint32(aQ) <= uint32(q) {
		aR = V
		goto x
	}
	if uint32(aP) < uint32(aQ) {
		goto ap
	}
	b3 = aQ
aq:
	b4 = (b3 - q) << 3
	if b4 == 0 {
		goto ar
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	base.MemoryFill(m, V+d9+q<<3, int32(0), b4)
ar:
	ea = *(*int32)(unsafe.Add(a, _consts[0]))
	aR = ea
x:
	*(*int32)(unsafe.Add(a, uint32(aR+c))) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto d
U:
	br = al
	goto V
ag:
	if !(85 <= uint32(t)) {
		u = 2
		goto l
	}
	if !(87 <= uint32(t)) {
		u = 4
		goto l
	}
	if t == 90 {
		goto as
	}
	bv = 8
at:
	if t == 89 {
		goto au
	}
	bw = bv
av:
	u = bw
	goto l
as:
	bv = 4
	goto at
au:
	bw = 2
	goto av
v:
	if base.F64_lt(s, float64(0)) != 0 {
		goto aw
	}
	bx = 2147483647
ax:
	if base.F64_ne(s, s) != 0 {
		goto ay
	}
	by = bx
az:
	aq = by
	goto ai
ah:
	if ap*u+Q <= R {
		bz = ap
		goto aj
	}
	d = X
	goto e
aw:
	bx = -2147483648
	goto ax
ay:
	by = 0
	goto az
w:
	if base.F64_lt(d, float64(0)) != 0 {
		goto aA
	}
	bA = 2147483647
aB:
	if base.F64_ne(d, d) != 0 {
		goto aC
	}
	bB = bA
aD:
	e = bB
	goto u
aA:
	bA = -2147483648
	goto aB
aC:
	bB = 0
	goto aD
al:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = 0
	bF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bF == 67 {
		goto aE
	}
	if bF != 195 {
		goto aF
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if dJ < 1 {
		goto aG
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	i = base.F64_convert_i32_u(dK)
aH:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto y
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto y
	}
	bI = base.I32_trunc_sat_f64_s(i)
aI:
	if 1 <= g {
		goto aJ
	}
	b8 = float64(0)
	aD = 0
aK:
	if base.F64_gt(r, base.F64_convert_i32_s(aD)) == 0 {
		f = aD
		goto b
	}
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(g)
	cX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cY = *(*int64)(unsafe.Add(a, uint32(l1)))
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = D
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cX
	Fn1562(m, b+944, b+400, b+384, b+368)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	ek = *(*float64)(unsafe.Add(a, uint32(b)+944))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a6
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c1
	Fn2586(m, b+944, c, b+352)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	el = *(*float64)(unsafe.Add(a, uint32(b)+944))
	f = base.I32_trunc_sat_f64_s(el)
	goto b
ak:
	bC = 0
	if g < 1 {
		f = bC
		goto b
	}
	if base.F64_gt(r, float64(0)) == 0 {
		f = bC
		goto b
	}
	bD = 0
	ar = bD
	as = bD
aL:
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(as)
	at = as + 1
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(at)
	cC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = B
	cF = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = B
	Fn1562(m, b+944, b+624, b+608, b+592)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	ef = *(*float64)(unsafe.Add(a, uint32(b)+944))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a3
	cG = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cG
	Fn2586(m, b+944, c, b+576)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	if g <= at {
		goto aM
	}
	bE = ar + 1
	if bE < ar {
		goto aN
	}
	au = bE
aO:
	if base.F64_gt(r, base.F64_convert_i32_s(au)) != 0 {
		ar = au
		as = at
		goto aL
	}
aM:
	eg = *(*float64)(unsafe.Add(a, uint32(b)+944))
	f = base.I32_trunc_sat_f64_s(eg)
	goto b
aN:
	au = 2147483647
	goto aO
z:
	eh = *(*float64)(unsafe.Add(a, uint32(b)+944))
	i = eh
	goto aH
aE:
	cL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cO
	Fn1063(m, b+944, b+560, b+544)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto z
aF:
	Fn2501(m, 42, 33864)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	cH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cK
	Fn1559(m, b+944, b+528, b+512)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto z
y:
	if base.F64_lt(i, float64(0)) != 0 {
		goto aP
	}
	bG = 2147483647
aQ:
	if base.F64_ne(i, i) != 0 {
		goto aR
	}
	bH = bG
aS:
	bI = bH
	goto aI
aP:
	bG = -2147483648
	goto aQ
aR:
	bH = 0
	goto aS
aJ:
	av = 0
	v = av
	aw = av
	w = av
aT:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(ao+4+v))))
	if bI != dO {
		aB = aw
		aC = w
		goto A
	}
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_s(w)
	a4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a4
	cP = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cR
	dP = Fn2605(m, b+496, b+480)
	a = m.M
	if 1 < uint32(dP) {
		goto aU
	}
	bJ = 0
	if bJ < w {
		goto aV
	}
	n = bJ
aW:
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = S + c
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if uint32(ay) <= uint32(n) {
		aA = S
		goto B
	}
	az = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if uint32(az) <= uint32(n) {
		aA = S
		goto B
	}
	if uint32(ay) < uint32(az) {
		goto aX
	}
	bK = az
aY:
	bL = (bK - n) << 3
	if bL == 0 {
		goto aZ
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	base.MemoryFill(m, S+dQ+n<<3, int32(0), bL)
aZ:
	dR = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = dR
B:
	*(*int32)(unsafe.Add(a, uint32(aA+c))) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto d
a0:
	b8 = base.F64_convert_i32_s(aB)
	aD = aC
	goto aK
A:
	bM = v + 1
	if bM < g {
		v = bM
		aw = aB
		w = aC
		goto aT
	}
	goto a0
aU:
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_s(aw)
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(v)
	cS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cT = *(*int64)(unsafe.Add(a, uint32(l1)))
	cU = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = C
	cV = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cS
	Fn1562(m, b+944, b+464, b+448, b+432)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	ei = *(*float64)(unsafe.Add(a, uint32(b)+944))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a5
	cW = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cW
	Fn2586(m, b+944, c, b+416)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	ej = *(*float64)(unsafe.Add(a, uint32(b)+944))
	aB = v + 1
	aC = base.I32_trunc_sat_f64_s(ej)
	goto A
aV:
	n = w
	goto aW
aX:
	bK = ay
	goto aY
am:
	aE = 0
	aF = g - e
	if aF < aE {
		U = aE
		aN = aE
		goto m
	}
	bN = 1
	if bN < e {
		goto a1
	}
	bO = bN
a2:
	bP = 4
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = bQ
	y = bQ
a3:
	z = y
a4:
	if 1 <= e {
		goto a5
	}
	aG = y
a6:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_s(x)
	ba = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ba
	da = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dc
	d2 = Fn2605(m, b+272, b+256)
	a = m.M
	if 1 < uint32(d2) {
		goto a7
	}
	bX = 0
	if bX < x {
		goto a8
	}
	p = bX
a9:
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = T + c
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if uint32(aI) <= uint32(p) {
		aK = T
		goto C
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if uint32(aJ) <= uint32(p) {
		aK = T
		goto C
	}
	if uint32(aI) < uint32(aJ) {
		goto ba
	}
	bY = aJ
bb:
	bZ = (bY - p) << 3
	if bZ == 0 {
		goto bc
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	base.MemoryFill(m, T+d3+p<<3, int32(0), bZ)
bc:
	d4 = *(*int32)(unsafe.Add(a, _consts[0]))
	aK = d4
C:
	*(*int32)(unsafe.Add(a, uint32(aK+c))) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto d
m:
	if base.F64_gt(r, base.F64_convert_i32_s(U)) == 0 {
		f = U
		goto b
	}
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_s(aN)
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_s(g)
	di = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	dj = *(*int64)(unsafe.Add(a, uint32(l1)))
	dk = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = F
	dl = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = di
	Fn1562(m, b+944, b+176, b+160, b+144)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+952))
	eq = *(*float64)(unsafe.Add(a, uint32(b)+944))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bc
	dm = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dm
	Fn2586(m, b+944, c, b+128)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	er = *(*float64)(unsafe.Add(a, uint32(b)+944))
	f = base.I32_trunc_sat_f64_s(er)
	goto b
a1:
	bO = e
	goto a2
bd:
	U = x
	aN = y
	goto m
f:
	b1 = z + 1
	if b1 < z {
		goto be
	}
	aM = b1
bf:
	if aM <= aF {
		z = aM
		goto a4
	}
	goto bd
a5:
	if base.B2i32(bR|128 == 195) == 0 {
		goto F
	}
	o = 0
bg:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(ao+bP+z+o))))
	if bR != 195 {
		goto bh
	}
	a7 = 1
	dY = *(*int32)(unsafe.Add(a, uint32(h)))
	if dY <= o {
		Y = math.Float64frombits(uint64(0x7ff8000000000000))
		k = a7
		goto D
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(h+bP+o))))
	Y = base.F64_convert_i32_u(dZ)
	k = a7
D:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = Y
	bS = dX & 255
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(bS)
	a9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = a9
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c9
	bT = Fn2607(m, b+304, b+288)
	a = m.M
	if bT != 2 {
		bV = bT
		goto bi
	}
	if base.I32_wrap_i64(k) == 2 {
		goto f
	}
	if k&4294967167 != 67 {
		goto f
	}
	if bS != 0 {
		goto f
	}
	bU = base.I32_trunc_sat_f64_u(Y)
	if bU == 0 {
		goto bj
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(P+bU)))
	bV = base.B2i32(d1 == 0)
bi:
	if bV == 0 {
		goto f
	}
bj:
	bW = o + 1
	if bO != bW {
		o = bW
		goto bg
	}
	aG = z
	goto a6
bh:
	a8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = a8
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(o)
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c4
	Fn1063(m, b+944, b+336, b+320)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	en = *(*float64)(unsafe.Add(a, uint32(b)+944))
	Y = en
	k = c7
	goto D
a7:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = aT
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_s(y)
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_s(aG)
	dd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	dg = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	Fn1562(m, b+944, b+240, b+224, b+208)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+952))
	eo = *(*float64)(unsafe.Add(a, uint32(b)+944))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bb
	dh = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dh
	Fn2586(m, b+944, c, b+192)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	ep = *(*float64)(unsafe.Add(a, uint32(b)+944))
	b0 = base.I32_trunc_sat_f64_s(ep)
	aL = aG + e
	if aL <= aF {
		x = b0
		y = aL
		goto a3
	}
	U = b0
	aN = aL
	goto m
a8:
	p = x
	goto a9
ba:
	bY = aI
	goto bb
be:
	aM = 2147483647
	goto bf
an:
	q = f
	goto ao
ap:
	b3 = aP
	goto aq
}
func Fn1415(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, a5, b, aa, A, B, C, d, f, e, ab, a6, ac, ad, ae, a7 int32
	var a8, a9, af, ag, ba, bb, ah, O, P, u, ai, bc, bd, aj, be, ak int32
	var bf, al, am, h, i, an, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp int32
	var bq, br, bs, bt, l, n, bu, bv, ao, ap, Q, bw, bx, aq, R, S int32
	var v, ar, by, bz, as, bA, at, bB, au, av, q, D, aw, w, bC, bD int32
	var bE, bF, bG, T, bH, bI, bJ, ax, bK, bL, ay, az, bM, bN, aA, U int32
	var V, x, aB, bO, bP, aC, bQ, aD, bR, aE, aF, E, F, aG, bS, bT int32
	var bU, bV, bW, j, g, bX, aH, y, k, aI, W, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, b7, b8, aJ, aK, X, aL, aM, b9, Y, ca, cb, cc int32
	var cd int32
	var c, r, ce, cf, s, cg, ch, t, ci, cj, ck, cl, cm, aN, cn, aO int64
	var G, co, cp, H, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, I, cA int64
	var cB, cC, cD, cE, cF, cG, cH, o, cI, cJ, aP, aQ, aR, J, cK, cL int64
	var cM, cN, aS, aT, aU, aV, aW, p, aX, cO, cP, cQ, cR, cS, cT, cU int64
	var cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, K int64
	var da, db, dc, dd, aY, aZ, a0, L, de, df, dg, a1 int64
	var dh, a2, di, a3, dj, Z, dk, dl, a4, N, dm float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a9, bb, bc, bh, bk, br, bv, bx, by, bD, bF, bL, bN, bO, bT, bV
	z = 0
	a5 = m.G0
	b = a5 - 1072
	m.G0 = b
	aa = -1
	A = z
	B = z
	C = z
	d = z
u:
	switch aa + -1 {
	case 0:
		h = A
		i = B
		an = C
		goto h
	case 1:
		q = A
		D = B
		aw = C
		w = d
		goto i
	case 2:
		E = A
		F = B
		aG = C
		goto j
	default:
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	e = f + l1
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	if ab != 11 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = f
	Fn2486(m, l1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
b:
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a1
	*(*int64)(unsafe.Add(a, uint32(l0))) = a1
	m.G0 = b + 1072
	return
a:
	b8 = int32(m.ExcTag)
	dg = int64(m.ExcVals[0])
	m.ExcPending = 0
	if b8 == 0 {
		goto w
	}
	m.ExcPending = 1
x:
	return
e:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = a0
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	de = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = df
	Fn1682(m, b+640, b+104, b+88, b+72)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto b
f:
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aY
	goto e
g:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(g)+33)))
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+904))
	if bX != 1 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 1
	if base.F64_ne(a4, float64(0)) != 0 {
		goto z
	}
	N = float64(2)
A:
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = N
	aH = *(*int32)(unsafe.Add(a, uint32(b)+1016))
	switch aH + -67 {
	case 0:
		goto k
	case 1, 2, 3, 4:
		goto B
	case 5:
		goto C
	default:
	}
	if aH == 195 {
		goto k
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = j
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cX
	Fn1121(m, b+864, b+328, b+312)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
l:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = j
	da = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = K
	dc = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dd
	Fn1682(m, b+560, b+296, b+280, b+264)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto b
j:
	if aG != 0 {
		goto D
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aR
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = J
	cK = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cL
	Fn1682(m, b+624, b+504, b+488, b+472)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = 0
	bU = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = bU + -1
	cM = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = 4607182418800017408
	aS = 2
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aS
	dk = *(*float64)(unsafe.Add(a, uint32(b)+624))
	*(*float64)(unsafe.Add(a, uint32(b)+904)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aS
	j = E
	g = F
	goto g
E:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cJ
	if ab != 0 {
		goto F
	}
	Z = float64(1)
G:
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = Z
	aP = 2
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aP
	*(*float64)(unsafe.Add(a, uint32(b)+904)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aP
	bK = *(*int32)(unsafe.Add(a, uint32(b)+1032))
	if bK != 6 {
		j = f
		g = e
		goto g
	}
	bL = 0
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	az = ay + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = az
	bM = *(*int32)(unsafe.Add(a, _consts[2]))
	if ay < bM {
		aD = az
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = f
	bN = 0
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	U = *(*int32)(unsafe.Add(a, _consts[2]))
	if aA <= U {
		aB = U
		goto H
	}
	V = U
I:
	if V != 0 {
		goto J
	}
	x = 8
K:
	if x < aA {
		V = x
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = x
	aB = x
H:
	bO = 0
	bP = *(*int32)(unsafe.Add(a, _consts[3]))
	aC = Fn906(m, bP, aB*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[3])) = aC
	if aC != 0 {
		goto L
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if aw != 0 {
		goto M
	}
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = q
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	cE = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cF
	Fn2446(m, b+688, b+56, b+40, b+24, b+8)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = 0
	bE = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = bE + -1
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = l
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cz
	Fn1367(m, b+720, b+120)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = 0
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	ap = ao + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 72
	dj = *(*float64)(unsafe.Add(a, uint32(b)+720))
	Q = base.I32_trunc_sat_f64_u(dj)
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(Q)
	bw = *(*int32)(unsafe.Add(a, _consts[2]))
	if ao < bw {
		at = ap
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = l
	bx = 0
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	if aq <= R {
		ar = R
		goto N
	}
	S = R
O:
	if S != 0 {
		goto P
	}
	v = 8
Q:
	if v < aq {
		S = v
		goto O
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = v
	ar = v
N:
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[3]))
	as = Fn906(m, bz, ar*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[3])) = as
	if as != 0 {
		goto R
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if an != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = h
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cm
	Fn1278(m, b+784, b+216)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = 0
	bi = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = bi + -1
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+784))
	*(*float64)(unsafe.Add(a, uint32(b)+984)) = a2
	aN = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aN
	bj = *(*int32)(unsafe.Add(a, _consts[27]))
	if bj != 0 {
		aO = aN
		a3 = a2
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = h
	bk = Fn1329(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cn = int64(*(*uint32)(unsafe.Add(a, uint32(b)+976)))
	di = *(*float64)(unsafe.Add(a, uint32(b)+984))
	aO = cn
	a3 = di
T:
	if base.I32_wrap_i64(aO) != 6 {
		l = h
		n = i
		goto c
	}
	if base.I32_trunc_sat_f64_u(a3) != 57624 {
		l = h
		n = i
		goto c
	}
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = G
	co = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cp
	bm = Fn1217(m, b+200, b+184, 0)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = H
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cr
	bo = Fn1217(m, b+168, b+152, 1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = h
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ct
	Fn1032(m, b+736, b+136, bm, bo)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto b
v:
	r = *(*int64)(unsafe.Add(a, uint32(e)))
	if 18444492273895866367 < uint64(r) {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = r
o:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cf
	s = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if 18444492273895866367 < uint64(s) {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = s
p:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ch
	t = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if 18444492273895866367 < uint64(t) {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = t
q:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cj
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if a7 != 1 {
		goto E
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+1032))
	if a8 != 6 {
		l = f
		n = e
		goto c
	}
	dh = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	if base.I32_trunc_sat_f64_u(dh) != 62552 {
		l = f
		n = e
		goto c
	}
	ck = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1000)))
	if ck != 32 {
		l = f
		n = e
		goto c
	}
	a9 = 0
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = af + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = ag
	ba = *(*int32)(unsafe.Add(a, _consts[2]))
	if af < ba {
		ak = ag
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = f
	bb = 0
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	O = *(*int32)(unsafe.Add(a, _consts[2]))
	if ah <= O {
		ai = O
		goto X
	}
	P = O
Y:
	if P != 0 {
		goto Z
	}
	u = 8
aa:
	if u < ah {
		P = u
		goto Y
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = u
	ai = u
X:
	bc = 0
	bd = *(*int32)(unsafe.Add(a, _consts[3]))
	aj = Fn906(m, bd, ai*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[3])) = aj
	if aj != 0 {
		goto ab
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	if r&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+1064)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+1060)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+1068)) = f
		ac = b + 832
		*(*int64)(unsafe.Add(a, uint32(ac)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ac))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto o
V:
	if s&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+1064)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+1060)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+1068)) = f
		ad = b + 816
		*(*int64)(unsafe.Add(a, uint32(ad)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ad))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto p
W:
	if t&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+1064)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+1060)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+1068)) = f
		ae = b + 800
		*(*int64)(unsafe.Add(a, uint32(ae)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ae))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto q
r:
	bf = *(*int32)(unsafe.Add(a, _consts[3]))
	al = bf + ak*164 + -164
	am = b + 524
	if am == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	h = f
	i = e
	an = 0
	goto h
ab:
	be = *(*int32)(unsafe.Add(a, _consts[1]))
	ak = be
	goto r
Z:
	u = P << 1
	goto aa
ac:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	br = 0
	bs = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = bs + -1
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = h
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cv
	cw = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cw
	cx = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cx
	Fn1039(m, b+1040, b+248, b+232)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto b
n:
	bB = *(*int32)(unsafe.Add(a, _consts[3]))
	au = bB + at*164 + -164
	av = b + 524
	if av == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	q = l
	D = n
	aw = 0
	w = Q
	goto i
R:
	bA = *(*int32)(unsafe.Add(a, _consts[1]))
	at = bA
	goto n
P:
	v = S << 1
	goto Q
ad:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bF = 0
	bG = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = bG + -1
	cG = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cG
	cH = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cH
	T = q + w
	bH = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(bH) < 2 {
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if uint32(bI) <= 1 {
		goto f
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	o = *(*int64)(unsafe.Add(a, uint32(q+bJ)+8))
	if o == 0 {
		goto f
	}
	if !(18444492273895866367 < uint64(o)) {
		*(*int64)(unsafe.Add(a, uint32(b)+680)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+672)) = o
		goto e
	}
	if o&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+1064)) = D
		*(*int32)(unsafe.Add(a, uint32(b)+1060)) = w
		*(*int32)(unsafe.Add(a, uint32(b)+1068)) = q
		ax = b + 672
		*(*int64)(unsafe.Add(a, uint32(ax)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ax))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto e
F:
	Z = float64(0)
	goto G
m:
	bR = *(*int32)(unsafe.Add(a, _consts[3]))
	aE = bR + aD*164 + -164
	aF = b + 524
	if aF == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF
	E = f
	F = e
	aG = 0
	goto j
L:
	bQ = *(*int32)(unsafe.Add(a, _consts[1]))
	aD = bQ
	goto m
J:
	x = V << 1
	goto K
ae:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = bW + -1
	aT = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aT
	aU = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 0
	aV = 2
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aV
	dl = *(*float64)(unsafe.Add(a, uint32(b)+600))
	*(*float64)(unsafe.Add(a, uint32(b)+904)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aV
	j = E
	g = F
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = j
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c9
	Fn1086(m, b+864, b+392, b+376)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto l
y:
	if base.F64_eq(a4, float64(0)) != 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = j
	cY = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c1
	Fn1216(m, b+544, b+424, b+408)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto b
z:
	N = float64(1)
	goto A
C:
	y = base.I32_trunc_sat_f64_u(N)
	if 2147483646 < uint32(y) {
		goto s
	}
	if base.F64_ne(N, base.F64_convert_i32_u(y)) != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = j
	k = b + 848
	dm = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	W = aI + base.I32_trunc_sat_f64_u(dm)
	bY = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bY) <= uint32(y) {
		goto ag
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if uint32(y) < uint32(bZ) {
		goto ah
	}
ag:
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = aW
	*(*int64)(unsafe.Add(a, uint32(k))) = aW
d:
	cS = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cT
	goto l
s:
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = j
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cR
	Fn1121(m, b+848, b+360, b+344)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto d
ah:
	b0 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	p = *(*int64)(unsafe.Add(a, uint32(aI+b0+y<<3)))
	if p == 0 {
		aX = 0
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = aX
		*(*int64)(unsafe.Add(a, uint32(k))) = aX
		goto d
	}
	if !(18444492273895866367 < uint64(p)) {
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(k))) = p
		goto d
	}
	if p&4398046511104 != 0 {
		Fn2482(m, k, p)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto d
af:
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = j
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c5
	Fn1039(m, b+528, b+456, b+440)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto b
w:
	aJ = int32(dg)
	m.G0 = b
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	X = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = b + 524
	aM = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if aM == 0 {
		goto t
	}
	if aL == 0 {
		goto t
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if b9 == aL {
		goto ai
	}
	Y = 0
aj:
	if Y != 0 {
		ca = *(*int32)(unsafe.Add(a, uint32(b)+1068))
		cb = *(*int32)(unsafe.Add(a, uint32(b)+1064))
		cc = *(*int32)(unsafe.Add(a, uint32(b)+1060))
		aa = Y
		A = ca
		B = cb
		C = aK
		d = cc
		goto u
	}
	Fn20(m, X, aK)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Y = aM
	goto aj
}
func Fn1496(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, bP, b, aS, x, Z, aa, ab, aE, bQ, bR, d, g, c, bS, bT int32
	var bU, aT, aU, aF, y, aV, bV, ac, bW, bX, aW, bY, ad, bZ, b0, aX int32
	var b1, aY, aZ, b2, b3, a0, aG, aH, R, a1, b4, b5, a2, b6, a3, b7 int32
	var a4, a5, o, e, h, i, a6, b8, b9, ca, a7, cb, cc, a8, a9, cd int32
	var ce, ba, aI, aJ, S, bb, cf, cg, bc, ch, bd, ci, be, bf, E, F int32
	var G, H, bg, cj, ck, cl, ae, af, ag, ah, cm, cn, co, T, I, cp int32
	var t, bh, bi, cq, ai, cr, cs, ct, cu, cv, cw, aj, ak, al, U, cx int32
	var cy, cz, am, an, ao, ap, bj, cA, bk, bl, aK, aq, cB, cC, cD, cE int32
	var ar, cF, cG, as, bm, bn, bo, cH, cI, cJ, bp, bq, aL, br, bs, cK int32
	var aM, cL, cM, cN, cO, cP int32
	var bt, j, p, aN, cQ, cR, bu, f, bv, aO, cS, z, cT, u, k, q float64
	var aP, cU, V, J, K, at, W, cV, cW, cX, cY, au, av, aw, ax, cZ float64
	var bw, c0, c1 float64
	var bx, l, r, v, c2, c3, A, by, c4, aQ, B, c5, C, D, c6, w int64
	var n, s, aR, L, c7, X, bz, N, c8, c9, O, P, da, db, ay, Y int64
	var dc, dd, bA, bB, az, de, df, bC, dg, dh, di, dj, dk, dl, dm, dn int64
	var do, bD, bE, bF, bG, dp, dq, aA, aB, bH, bI, aC, aD, bJ, bK, bL int64
	var bM, dr, ds, dt, bN, bO, du, dv, dw, dx, dy, dz, dA int64
	_, _, _, _, _, _, _, _ = b1, b3, b4, cc, ce, cf, ck, cn
	Q = 0
	bt = float64(0)
	bx = 0
	bP = m.G0
	b = bP - 832
	m.G0 = b
	aS = -1
	j = bt
	l = bx
	p = bt
	r = bx
	x = Q
	Z = Q
	aa = Q
	ab = Q
	aE = Q
s:
	switch aS + -1 {
	case 0:
		k = j
		n = l
		q = p
		s = r
		o = x
		e = Z
		h = aa
		i = ab
		a6 = aE
		goto i
	case 1:
		J = j
		O = l
		K = p
		P = r
		E = x
		F = Z
		G = aa
		H = ab
		bg = aE
		goto j
	default:
	}
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = ab
	c2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c3
	Fn1495(m, b+576, b+312)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	aN = float64(0)
	bR = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+576))
	g = base.I32_trunc_sat_f64_u(cQ)
	c = d + g
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if bS == bR {
		f = aN
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bT == 0 {
		f = aN
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = *(*int64)(unsafe.Add(a, uint32(d+bU)))
	if A == 0 {
		f = aN
		goto b
	}
	if 18444492273895866367 < uint64(A) {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = A
	f = base.F64_reinterpret_i64(A)
b:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto k
	}
	y = x
	aV = base.I32_trunc_sat_f64_s(f)
u:
	switch aV {
	case 0:
		bv = float64(3)
		goto v
	default:
	case 3:
		aw = j
		aC = l
		ax = p
		aD = r
		am = y
		an = c
		ao = d
		ap = g
		goto l
	}
	bv = float64(2)
v:
	by = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = by
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = bv
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = by
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c4
	Fn2578(m, g, 0, b+296)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	aO = float64(0)
	aQ = 0
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(ac) < 3 {
		goto e
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(bW) < 3 {
		goto e
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int64)(unsafe.Add(a, uint32(d+bX)+16))
	if B == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(B) {
		goto w
	}
	z = base.F64_reinterpret_i64(B)
	C = 1
	ad = ac
f:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = z
	if uint32(ad) < 6 {
		u = aO
		w = aQ
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(bZ) < 6 {
		u = aO
		w = aQ
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int64)(unsafe.Add(a, uint32(d+b0)+40))
	if D == 0 {
		u = aO
		w = aQ
		goto c
	}
	if 18444492273895866367 < uint64(D) {
		goto x
	}
	u = base.F64_reinterpret_i64(D)
	w = 1
c:
	b1 = 0
	aY = *(*int32)(unsafe.Add(a, _consts[1]))
	aZ = aY + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = u
	b2 = *(*int32)(unsafe.Add(a, _consts[2]))
	if aY < b2 {
		a3 = aZ
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = g
	b3 = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[1]))
	aG = *(*int32)(unsafe.Add(a, _consts[2]))
	if a0 <= aG {
		a1 = aG
		goto y
	}
	aH = aG
z:
	if aH != 0 {
		goto A
	}
	R = 8
B:
	if R < a0 {
		aH = R
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = R
	a1 = R
y:
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[3]))
	a2 = Fn906(m, b5, a1*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[3])) = a2
	if a2 != 0 {
		goto C
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = bw
	m.G0 = b + 832
	return
a:
	cJ = int32(m.ExcTag)
	dy = int64(m.ExcVals[0])
	m.ExcPending = 0
	if cJ == 0 {
		goto E
	}
	m.ExcPending = 1
F:
	return
l:
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aC
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = ap
	bj = b + 752
	cA = 2
	bk = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(bk<<1)+uint32(_consts[10]))))
	aK = bk * 12
	aq = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[11])))
	cB = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[12])))
	if uint32(cB) <= uint32(aq) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[11]))) = aq + bl
	cC = *(*int32)(unsafe.Add(a, _consts[13]))
	cD = 7
	*(*uint8)(unsafe.Add(a, uint32(cC+int32(uint32(aq)>>4)))) = uint8(cD)
	ar = aq
H:
	*(*int64)(unsafe.Add(a, uint32(bj)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bj))) = base.F64_convert_i32_u(ar)
	cF = 0
	cG = *(*int32)(unsafe.Add(a, _consts[0]))
	as = cG + ar
	*(*uint16)(unsafe.Add(a, uint32(as)+2)) = uint16(cA)
	*(*uint16)(unsafe.Add(a, uint32(as))) = uint16(cF)
	*(*int64)(unsafe.Add(a, uint32(as)+4)) = 65536
	bm = ar + 16
	bn = 2147483647
	if uint32(bm) < uint32(bn) {
		goto I
	}
	bo = bn
J:
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = bo
	bK = 7
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bK
	bL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bL
	bM = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bM
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+752))
	bw = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(cZ))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = bw
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aC
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bK
	dr = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bL
	ds = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dt
	Fn1142(m, b+720, b+88, b+72, b+56, 344506837)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	bN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bN
	bO = 4661542273677262848
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bO
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aC
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = ap
	du = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bN
	dw = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dx
	Fn1142(m, b+688, b+40, b+24, b+8, 931225541)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto D
g:
	cx = 0
	cy = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = cy + -1
	bH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bH
	bI = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bI
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bI
	Fn2578(m, U, cx, b+104)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	aw = au
	aC = aA
	ax = av
	aD = aB
	am = aj
	an = ak
	ao = al
	ap = U
	goto l
n:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	ct = 0
	cu = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = cu + -1
	bD = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bD
	bE = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bE
	bF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bF
	bG = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bG
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bG
	Fn2578(m, i, ct, b+280)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = i
	dp = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dq
	Fn2499(m, b+264)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto n
L:
	cn = 0
	co = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = co + -1
	bA = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bA
	bB = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bB
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = az
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = H
	de = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = az
	T = b + 200
	I = b + 184
	cp = m.G0
	t = cp - 32
	m.G0 = t
	bC = *(*int64)(unsafe.Add(a, uint32(T)+8))
	if bC != 1 {
		goto M
	}
	dg = *(*int64)(unsafe.Add(a, uint32(I)+8))
	cV = *(*float64)(unsafe.Add(a, uint32(T)))
	cW = *(*float64)(unsafe.Add(a, uint32(I)))
	ai = base.B2i32(dg == 1) & base.F64_eq(cV, cW)
h:
	m.G0 = t + 32
	if ai != 0 {
		goto N
	}
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = H
	dl = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dm
	Fn1469(m, b+400, b+168)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
N:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = H
	dn = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = do
	Fn2499(m, b+152)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto n
o:
	if base.I32_wrap_i64(Y) != 0 {
		goto O
	}
	if base.I32_trunc_sat_f64_u(W) == 0 {
		au = at
		aA = ay
		av = W
		aB = Y
		aj = ae
		ak = af
		al = ag
		U = ah
		goto g
	}
O:
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ay
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = ah
	dc = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dd
	Fn983(m, b+384, b+120)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	au = at
	aA = ay
	av = W
	aB = Y
	aj = ae
	ak = af
	al = ag
	U = ah
	goto g
j:
	if bg != 0 {
		goto L
	}
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = H
	da = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = db
	Fn983(m, b+448, b+136)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = 0
	cl = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = cl + -1
	at = J
	ay = O
	W = K
	Y = P
	ae = E
	af = F
	ag = G
	ah = H
	goto o
i:
	if a6 != 0 {
		goto K
	}
	aP = float64(0)
	aR = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(b8) < 7 {
		V = aP
		X = aR
		goto d
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(b9) < 7 {
		V = aP
		X = aR
		goto d
	}
	ca = *(*int32)(unsafe.Add(a, uint32(e)+4))
	L = *(*int64)(unsafe.Add(a, uint32(h+ca)+48))
	if L == 0 {
		V = aP
		X = aR
		goto d
	}
	if uint64(L) <= 18444492273895866367 {
		goto p
	}
	if L&4398046511104 == 0 {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = i
	a7 = b + 512
	*(*int64)(unsafe.Add(a, uint32(a7)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(a7))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(L)), float64(2.251799813685248e+15))
	c7 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+520)))
	cU = *(*float64)(unsafe.Add(a, uint32(b)+512))
	V = cU
	X = c7
d:
	if X != 0 {
		goto p
	}
	if base.I32_trunc_sat_f64_u(V) == 0 {
		goto Q
	}
p:
	bz = 2
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bz
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = i
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = N
	Fn1497(m, b+464, b+248, b+232, b+216)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	au = k
	aA = n
	av = q
	aB = s
	aj = o
	ak = e
	al = h
	U = i
	goto g
t:
	if A&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+792)) = l
		*(*float64)(unsafe.Add(a, uint32(b)+784)) = j
		*(*float64)(unsafe.Add(a, uint32(b)+800)) = p
		*(*int64)(unsafe.Add(a, uint32(b)+808)) = r
		*(*int32)(unsafe.Add(a, uint32(b)+816)) = x
		*(*int32)(unsafe.Add(a, uint32(b)+820)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+824)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+828)) = g
		aT = b + 560
		*(*int64)(unsafe.Add(a, uint32(aT)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aT))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(A)), float64(2.251799813685248e+15))
		cR = *(*float64)(unsafe.Add(a, uint32(b)+560))
		f = cR
		goto b
	}
	bu = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bu
	f = bu
	goto b
k:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = g
	if base.F64_lt(f, float64(0)) != 0 {
		goto R
	}
	aU = 2147483647
S:
	if base.F64_ne(f, f) != 0 {
		goto T
	}
	aF = aU
U:
	y = aF
	aV = aF
	goto u
R:
	aU = -2147483648
	goto S
T:
	aF = 0
	goto U
e:
	z = float64(0)
	C = 0
	ad = ac
	goto f
w:
	if B&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+792)) = l
		*(*float64)(unsafe.Add(a, uint32(b)+784)) = j
		*(*float64)(unsafe.Add(a, uint32(b)+800)) = p
		*(*int64)(unsafe.Add(a, uint32(b)+808)) = r
		*(*int32)(unsafe.Add(a, uint32(b)+816)) = y
		*(*int32)(unsafe.Add(a, uint32(b)+820)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+824)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+828)) = g
		aW = b + 544
		*(*int64)(unsafe.Add(a, uint32(aW)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aW))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(B)), float64(2.251799813685248e+15))
		bY = *(*int32)(unsafe.Add(a, uint32(c)))
		c5 = *(*int64)(unsafe.Add(a, uint32(b)+552))
		cS = *(*float64)(unsafe.Add(a, uint32(b)+544))
		z = cS
		C = c5
		ad = bY
		goto f
	}
	z = base.F64_convert_i32_u(base.I32_wrap_i64(B))
	C = int64(uint64(B)>>43) & 255
	ad = ac
	goto f
x:
	if D&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+792)) = l
		*(*float64)(unsafe.Add(a, uint32(b)+784)) = j
		*(*float64)(unsafe.Add(a, uint32(b)+800)) = z
		*(*int64)(unsafe.Add(a, uint32(b)+808)) = C
		*(*int32)(unsafe.Add(a, uint32(b)+816)) = y
		*(*int32)(unsafe.Add(a, uint32(b)+820)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+824)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+828)) = g
		aX = b + 528
		*(*int64)(unsafe.Add(a, uint32(aX)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aX))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(D)), float64(2.251799813685248e+15))
		c6 = *(*int64)(unsafe.Add(a, uint32(b)+536))
		cT = *(*float64)(unsafe.Add(a, uint32(b)+528))
		u = cT
		w = c6
		goto c
	}
	u = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	w = int64(uint64(D)>>43) & 255
	goto c
m:
	b7 = *(*int32)(unsafe.Add(a, _consts[3]))
	a4 = b7 + a3*164 + -164
	a5 = b + 332
	if a5 == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(a4))) = a5
	k = u
	n = w
	q = z
	s = C
	o = y
	e = c
	h = d
	i = g
	a6 = 0
	goto i
C:
	b6 = *(*int32)(unsafe.Add(a, _consts[1]))
	a3 = b6
	goto m
A:
	R = aH << 1
	goto B
V:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	if base.I32_wrap_i64(n) != 0 {
		goto W
	}
	if base.I32_trunc_sat_f64_u(k) == 0 {
		at = k
		ay = n
		W = q
		Y = s
		ae = o
		af = e
		ag = h
		ah = i
		goto o
	}
W:
	cc = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[1]))
	a9 = a8 + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = a9
	cd = *(*int32)(unsafe.Add(a, _consts[2]))
	if a8 < cd {
		bd = a9
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = i
	ce = 0
	ba = *(*int32)(unsafe.Add(a, _consts[1]))
	aI = *(*int32)(unsafe.Add(a, _consts[2]))
	if ba <= aI {
		bb = aI
		goto X
	}
	aJ = aI
Y:
	if aJ != 0 {
		goto Z
	}
	S = 8
aa:
	if S < ba {
		aJ = S
		goto Y
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = S
	bb = S
X:
	cf = 0
	cg = *(*int32)(unsafe.Add(a, _consts[3]))
	bc = Fn906(m, cg, bb*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[3])) = bc
	if bc != 0 {
		goto ab
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	V = base.F64_convert_i32_u(base.I32_wrap_i64(L))
	X = int64(uint64(L)>>43) & 255
	goto d
q:
	ci = *(*int32)(unsafe.Add(a, _consts[3]))
	be = ci + bd*164 + -164
	bf = b + 332
	if bf == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(be))) = bf
	J = k
	O = n
	K = q
	P = s
	E = o
	F = e
	G = h
	H = i
	bg = 0
	goto j
ab:
	ch = *(*int32)(unsafe.Add(a, _consts[1]))
	bd = ch
	goto q
Z:
	S = aJ << 1
	goto aa
ac:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bh = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bi = base.I32_wrap_i64(bC)
	if bi&-129 != 67 {
		goto ad
	}
	if bh&-129 == 67 {
		dh = *(*int64)(unsafe.Add(a, uint32(T)+8))
		*(*int64)(unsafe.Add(a, uint32(t)+24)) = dh
		di = *(*int64)(unsafe.Add(a, uint32(T)))
		*(*int64)(unsafe.Add(a, uint32(t)+16)) = di
		dj = *(*int64)(unsafe.Add(a, uint32(I)))
		*(*int64)(unsafe.Add(a, uint32(t))) = dj
		dk = *(*int64)(unsafe.Add(a, uint32(I)+8))
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = dk
		cq = Fn2594(m, t+16, t)
		a = m.M
		ai = cq
		goto h
	}
ad:
	if bi != bh {
		ai = 0
		goto h
	}
	cX = *(*float64)(unsafe.Add(a, uint32(T)))
	cY = *(*float64)(unsafe.Add(a, uint32(I)))
	ai = base.B2i32(base.I32_trunc_sat_f64_u(cX) == base.I32_trunc_sat_f64_u(cY))
	goto h
G:
	cE = Fn2503(m, bl, 7)
	a = m.M
	ar = cE
	goto H
I:
	bo = bm
	goto J
E:
	bp = int32(dy)
	m.G0 = b
	bq = *(*int32)(unsafe.Add(a, uint32(bp+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = b + 332
	bs = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	if bs == 0 {
		goto r
	}
	if br == 0 {
		goto r
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aL)))
	if cK == br {
		goto ae
	}
	aM = 0
af:
	if aM != 0 {
		cL = *(*int32)(unsafe.Add(a, uint32(b)+828))
		cM = *(*int32)(unsafe.Add(a, uint32(b)+824))
		cN = *(*int32)(unsafe.Add(a, uint32(b)+820))
		cO = *(*int32)(unsafe.Add(a, uint32(b)+816))
		dz = *(*int64)(unsafe.Add(a, uint32(b)+808))
		c0 = *(*float64)(unsafe.Add(a, uint32(b)+800))
		dA = *(*int64)(unsafe.Add(a, uint32(b)+792))
		c1 = *(*float64)(unsafe.Add(a, uint32(b)+784))
		aS = aM
		j = c1
		l = dA
		p = c0
		r = dz
		x = cO
		Z = cN
		aa = cM
		ab = cL
		aE = bq
		goto s
	}
	Fn20(m, aL, bq)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	aM = bs
	goto af
}
func Fn1673(m *base.Module) {
	a := m.M
	var ub, b, uc, dE, rA, ud, hW, hX, c, ue, uf, ug, hY, uh, rB, hZ int32
	var ui, h0, uj, uk, h1, h2, d, ul, um, un, h3, uo, e, up, dF, rC int32
	var uq, h4, h5, f, ur, us, ut, h6, uu, g, uv, dG, rD, uw, h7, h8 int32
	var h, ux, uy, uz, h9, uA, i, uB, dH, rE, uC, ia, ib, j, uD, uE int32
	var uF, ic, uG, rF, id, uH, ie, uI, uJ, ig, ih, k, uK, uL, uM, ii int32
	var uN, l, uO, dI, rG, uP, ij, ik, n, uQ, uR, uS, il, uT, o, uU int32
	var dJ, rH, uV, im, in, p, uW, uX, uY, io, uZ, q, u0, dK, rI, u1 int32
	var ip, iq, r, u2, u3, u4, ir, u5, s, u6, dL, rJ, u7, is, it, t int32
	var u8, u9, va, iu, vb, u, vc, dM, rK, vd, iv, iw, v, ve, vf, vg int32
	var ix, vh, w, vi, dN, rL, vj, iy, iz, x, vk, vl, vm, iA, vn, y int32
	var vo, dO, rM, vp, iB, iC, z, vq, vr, vs, iD, vt, A, vu, dP, rN int32
	var vv, iE, iF, B, vw, vx, vy, iG, vz, C, vA, dQ, rO, vB, iH, iI int32
	var D, vC, vD, vE, iJ, vF, E, vG, dR, rP, vH, iK, iL, F, vI, vJ int32
	var vK, iM, vL, G, vM, dS, rQ, vN, iN, iO, H, vO, vP, vQ, iP, vR int32
	var I, vS, dT, rR, vT, iQ, iR, J, vU, vV, vW, iS, vX, K, vY, dU int32
	var rS, vZ, iT, iU, L, v0, v1, v2, iV, v3, N, v4, dV, rT, v5, iW int32
	var iX, O, v6, v7, v8, iY, v9, P, wa, dW, rU, wb, iZ, i0, Q, wc int32
	var wd, we, i1, wf, R, wg, dX, rV, wh, i2, i3, S, wi, wj, wk, i4 int32
	var wl, T, wm, dY, rW, wn, i5, i6, U, wo, wp, wq, i7, wr, V, ws int32
	var dZ, rX, wt, i8, i9, W, wu, wv, ww, ja, wx, X, wy, d0, rY, wz int32
	var jb, jc, Y, wA, wB, wC, jd, wD, Z, wE, d1, rZ, wF, je, jf, aa int32
	var wG, wH, wI, jg, wJ, ab, wK, d2, r0, wL, jh, ji, ac, wM, wN, wO int32
	var jj, wP, ad, wQ, d3, r1, wR, jk, jl, ae, wS, wT, wU, jm, wV, af int32
	var wW, d4, r2, wX, jn, jo, ag, wY, wZ, w0, jp, w1, ah, w2, d5, r3 int32
	var w3, jq, jr, ai, w4, w5, w6, js, w7, aj, w8, d6, r4, w9, jt, ju int32
	var ak, xa, xb, xc, jv, xd, al, xe, d7, r5, xf, jw, jx, am, xg, xh int32
	var xi, jy, xj, an, xk, d8, r6, xl, jz, jA, ao, xm, xn, xo, jB, xp int32
	var ap, xq, d9, r7, xr, jC, jD, aq, xs, xt, xu, jE, xv, ar, xw, ea int32
	var r8, xx, jF, jG, as, xy, xz, xA, jH, xB, at, xC, eb, r9, xD, jI int32
	var jJ, au, xE, xF, xG, jK, xH, av, xI, ec, sa, xJ, jL, jM, aw, xK int32
	var xL, xM, jN, xN, ax, xO, ed, sb, xP, jO, jP, ay, xQ, xR, xS, jQ int32
	var xT, az, xU, ee, sc, xV, jR, jS, aA, xW, xX, xY, jT, xZ, aB, x0 int32
	var ef, sd, x1, jU, jV, aC, x2, x3, x4, jW, x5, aD, x6, eg, se, x7 int32
	var jX, jY, aE, x8, x9, ya, jZ, yb, aF, yc, eh, sf, yd, j0, j1, aG int32
	var ye, yf, yg, j2, yh, sg, j3, yi, j4, yj, yk, j5, j6, aH, yl, ym int32
	var yn, j7, yo, aI, yp, ei, sh, yq, j8, j9, aJ, yr, ys, yt, ka, yu int32
	var si, kb, yv, kc, yw, yx, kd, ke, aK, yy, yz, yA, kf, yB, aL, yC int32
	var ej, sj, yD, kg, kh, aM, yE, yF, yG, ki, yH, aN, yI, ek, sk, yJ int32
	var kj, kk, aO, yK, yL, yM, kl, yN, aP, yO, el, sl, yP, km, kn, aQ int32
	var yQ, yR, yS, ko, yT, aR, yU, em, sm, yV, kp, kq, aS, yW, yX, yY int32
	var kr, yZ, aT, y0, en, sn, y1, ks, kt, aU, y2, y3, y4, ku, y5, aV int32
	var y6, eo, so, y7, kv, kw, aW, y8, y9, za, kx, zb, aX, zc, ep, sp int32
	var zd, ky, kz, aY, ze, zf, zg, kA, zh, aZ, zi, eq, sq, zj, kB, kC int32
	var a0, zk, zl, zm, kD, zn, sr, kE, zo, kF, zp, zq, kG, kH, a1, zr int32
	var zs, zt, kI, zu, a2, zv, er, ss, zw, kJ, kK, a3, zx, zy, zz, kL int32
	var zA, a4, zB, es, st, zC, kM, kN, a5, zD, zE, zF, kO, zG, a6, zH int32
	var et, su, zI, kP, kQ, a7, zJ, zK, zL, kR, zM, a8, zN, eu, sv, zO int32
	var kS, kT, a9, zP, zQ, zR, kU, zS, ba, zT, ev, sw, zU, kV, kW, bb int32
	var zV, zW, zX, kX, zY, bc, zZ, ew, sx, z0, kY, kZ, bd, z1, z2, z3 int32
	var k0, z4, be, z5, ex, sy, z6, k1, k2, bf, z7, z8, z9, k3, Aa, bg int32
	var Ab, ey, sz, Ac, k4, k5, bh, Ad, Ae, Af, k6, Ag, sA, k7, Ah, k8 int32
	var Ai, Aj, k9, la, bi, Ak, Al, Am, lb, An, bj, Ao, ez, sB, Ap, lc int32
	var ld, bk, Aq, Ar, As, le, At, bl, Au, eA, sC, Av, lf, lg, bm, Aw int32
	var Ax, Ay, lh, Az, bn, AA, eB, sD, AB, li, lj, bo, AC, AD, AE, lk int32
	var AF, bp, AG, eC, sE, AH, ll, lm, bq, AI, AJ, AK, ln, AL, br, AM int32
	var eD, sF, AN, lo, lp, bs, AO, AP, AQ, lq, AR, bt, AS, eE, sG, AT int32
	var lr, ls, bu, AU, AV, AW, lt, AX, bv, AY, eF, sH, AZ, lu, lv, bw int32
	var A0, A1, A2, lw, A3, bx, A4, eG, sI, A5, lx, ly, by, A6, A7, A8 int32
	var lz, A9, bz, Ba, eH, sJ, Bb, lA, lB, bA, Bc, Bd, Be, lC, Bf, bB int32
	var Bg, eI, sK, Bh, lD, lE, bC, Bi, Bj, Bk, lF, Bl, bD, Bm, eJ, sL int32
	var Bn, lG, lH, bE, Bo, Bp, Bq, lI, Br, bF, Bs, eK, sM, Bt, lJ, lK int32
	var bG, Bu, Bv, Bw, lL, Bx, bH, By, eL, sN, Bz, lM, lN, bI, BA, BB int32
	var BC, lO, BD, bJ, BE, eM, sO, BF, lP, lQ, bK, BG, BH, BI, lR, BJ int32
	var bL, BK, eN, sP, BL, lS, lT, bM, BM, BN, BO, lU, BP, bN, BQ, eO int32
	var sQ, BR, lV, lW, bO, BS, BT, BU, lX, BV, bP, BW, eP, sR, BX, lY int32
	var lZ, bQ, BY, BZ, B0, l0, B1, bR, B2, eQ, sS, B3, l1, l2, bS, B4 int32
	var B5, B6, l3, B7, bT, B8, eR, sT, B9, l4, l5, bU, Ca, Cb, Cc, l6 int32
	var Cd, bV, Ce, eS, sU, Cf, l7, l8, bW, Cg, Ch, Ci, l9, Cj, bX, Ck int32
	var eT, sV, Cl, ma, mb, bY, Cm, Cn, Co, mc, Cp, bZ, Cq, eU, sW, Cr int32
	var md, me, b0, Cs, Ct, Cu, mf, Cv, b1, Cw, eV, sX, Cx, mg, mh, b2 int32
	var Cy, Cz, CA, mi, CB, sY, mj, CC, mk, CD, CE, ml, mm, b3, CF, CG int32
	var CH, mn, CI, sZ, mo, CJ, mp, CK, CL, mq, mr, b4, CM, CN, CO, ms int32
	var CP, s0, mt, CQ, mu, CR, CS, mv, mw, b5, CT, CU, CV, mx, CW, b6 int32
	var CX, eW, s1, CY, my, mz, b7, CZ, C0, C1, mA, C2, b8, C3, eX, s2 int32
	var C4, mB, mC, b9, C5, C6, C7, mD, C8, ca, C9, eY, s3, Da, mE, mF int32
	var cb, Db, Dc, Dd, mG, De, cc, Df, eZ, s4, Dg, mH, mI, cd, Dh, Di int32
	var Dj, mJ, Dk, ce, Dl, e0, s5, Dm, mK, mL, cf, Dn, Do, Dp, mM, Dq int32
	var s6, mN, Dr, mO, Ds, Dt, mP, mQ, cg, Du, Dv, Dw, mR, Dx, ch, Dy int32
	var e1, s7, Dz, mS, mT, ci, DA, DB, DC, mU, DD, cj, DE, e2, s8, DF int32
	var mV, mW, ck, DG, DH, DI, mX, DJ, cl, DK, e3, s9, DL, mY, mZ, cm int32
	var DM, DN, DO, m0, DP, cn, DQ, e4, ta, DR, m1, m2, co, DS, DT, DU int32
	var m3, DV, cp, DW, e5, tb, DX, m4, m5, cq, DY, DZ, D0, m6, D1, cr int32
	var D2, e6, tc, D3, m7, m8, cs, D4, D5, D6, m9, D7, ct, D8, e7, td int32
	var D9, na, nb, cu, Ea, Eb, Ec, nc, Ed, cv, Ee, e8, te, Ef, nd, ne int32
	var cw, Eg, Eh, Ei, nf, Ej, tf, ng, Ek, nh, El, Em, ni, nj, cx, En int32
	var Eo, Ep, nk, Eq, tg, nl, Er, nm, Es, Et, nn, no, cy, Eu, Ev, Ew int32
	var np, Ex, th, nq, Ey, nr, Ez, EA, ns, nt, cz, EB, EC, ED, nu, EE int32
	var ti, nv, EF, nw, EG, EH, nx, ny, cA, EI, EJ, EK, nz, EL, tj, nA int32
	var EM, nB, EN, EO, nC, nD, cB, EP, EQ, ER, nE, ES, cC, ET, e9, tk int32
	var EU, nF, nG, cD, EV, EW, EX, nH, EY, tl, nI, EZ, nJ, E0, E1, nK int32
	var nL, cE, E2, E3, E4, nM, E5, tm, nN, E6, nO, E7, E8, nP, nQ, cF int32
	var E9, Fa, Fb, nR, Fc, tn, nS, Fd, nT, Fe, Ff, nU, nV, cG, Fg, Fh int32
	var Fi, nW, Fj, to, nX, Fk, nY, Fl, Fm, nZ, n0, cH, Fn, Fo, Fp, n1 int32
	var Fq, tp, n2, Fr, n3, Fs, Ft, n4, n5, cI, Fu, Fv, Fw, n6, Fx, tq int32
	var n7, Fy, n8, Fz, FA, n9, oa, cJ, FB, FC, FD, ob, FE, tr, oc, FF int32
	var od, FG, FH, oe, of, cK, FI, FJ, FK, og, FL, ts, oh, FM, oi, FN int32
	var FO, oj, ok, cL, FP, FQ, FR, ol, FS, tt, om, FT, on, FU, FV, oo int32
	var op, cM, FW, FX, FY, oq, FZ, tu, or, F0, os, F1, F2, ot, ou, cN int32
	var F3, F4, F5, ov, F6, tv, ow, F7, ox, F8, F9, oy, oz, cO, Ga, Gb int32
	var Gc, oA, Gd, tw, oB, Ge, oC, Gf, Gg, oD, oE, cP, Gh, Gi, Gj, oF int32
	var Gk, tx, oG, Gl, oH, Gm, Gn, oI, oJ, cQ, Go, Gp, Gq, oK, Gr, ty int32
	var oL, Gs, oM, Gt, Gu, oN, oO, cR, Gv, Gw, Gx, oP, Gy, tz, oQ, Gz int32
	var oR, GA, GB, oS, oT, cS, GC, GD, GE, oU, GF, tA, oV, GG, oW, GH int32
	var GI, oX, oY, cT, GJ, GK, GL, oZ, GM, tB, o0, GN, o1, GO, GP, o2 int32
	var o3, cU, GQ, GR, GS, o4, GT, tC, o5, GU, o6, GV, GW, o7, o8, cV int32
	var GX, GY, GZ, o9, G0, tD, pa, G1, pb, G2, G3, pc, pd, cW, G4, G5 int32
	var G6, pe, G7, tE, pf, G8, pg, G9, Ha, ph, pi, cX, Hb, Hc, Hd, pj int32
	var He, tF, pk, Hf, pl, Hg, Hh, pm, pn, cY, Hi, Hj, Hk, po, Hl, tG int32
	var pp, Hm, pq, Hn, Ho, pr, ps, cZ, Hp, Hq, Hr, pt, Hs, tH, pu, Ht int32
	var pv, Hu, Hv, pw, px, c0, Hw, Hx, Hy, py, Hz, tI, pz, HA, pA, HB int32
	var HC, pB, pC, c1, HD, HE, HF, pD, HG, tJ, pE, HH, pF, HI, HJ, pG int32
	var pH, c2, HK, HL, HM, pI, HN, tK, pJ, HO, pK, HP, HQ, pL, pM, c3 int32
	var HR, HS, HT, pN, HU, tL, pO, HV, pP, HW, HX, pQ, pR, c4, HY, HZ int32
	var H0, pS, H1, c5, H2, fa, tM, H3, pT, pU, c6, H4, H5, H6, pV, H7 int32
	var tN, pW, H8, pX, H9, Ia, pY, pZ, c7, Ib, Ic, Id, p0, Ie, tO, p1 int32
	var If, p2, Ig, Ih, p3, p4, c8, Ii, Ij, Ik, p5, Il, tP, p6, Im, p7 int32
	var In, Io, p8, p9, c9, Ip, Iq, Ir, qa, Is, tQ, qb, It, qc, Iu, Iv int32
	var qd, qe, da, Iw, Ix, Iy, qf, Iz, tR, qg, IA, qh, IB, IC, qi, qj int32
	var db, ID, IE, IF, qk, IG, tS, ql, IH, qm, II, IJ, qn, qo, dc, IK int32
	var IL, IM, qp, IN, tT, qq, IO, qr, IP, IQ, qs, qt, dd, IR, IS, IT int32
	var qu, IU, tU, qv, IV, qw, IW, IX, qx, qy, de, IY, IZ, I0, qz, I1 int32
	var tV, qA, I2, qB, I3, I4, qC, qD, df, I5, I6, I7, qE, I8, tW, qF int32
	var I9, qG, Ja, Jb, qH, qI, dg, Jc, Jd, Je, qJ, Jf, tX, qK, Jg, qL int32
	var Jh, Ji, qM, qN, dh, Jj, Jk, Jl, qO, Jm, tY, qP, Jn, qQ, Jo, Jp int32
	var qR, qS, di, Jq, Jr, Js, qT, Jt, tZ, qU, Ju, qV, Jv, Jw, qW, qX int32
	var dj, Jx, Jy, Jz, qY, JA, t0, qZ, JB, q0, JC, JD, q1, q2, dk, JE int32
	var JF, JG, q3, JH, t1, q4, JI, q5, JJ, JK, q6, q7, dl, JL, JM, JN int32
	var q8, JO, dm, JP, fb, t2, JQ, q9, ra, dn, JR, JS, JT, rb, JU, do int32
	var JV, fc, t3, JW, rc, rd, dp, JX, JY, JZ, re, J0, dq, J1, fd, t4 int32
	var J2, rf, rg, dr, J3, J4, J5, rh, J6, ds, J7, fe, t5, J8, ri, rj int32
	var dt, J9, Ka, Kb, rk, Kc, du, Kd, ff, t6, Ke, rl, rm, dv, Kf, Kg int32
	var Kh, rn, Ki, dw, Kj, fg, t7, Kk, ro, rp, dx, Kl, Km, Kn, rq, Ko int32
	var dy, Kp, fh, t8, Kq, rr, rs, dz, Kr, Ks, Kt, rt, Ku, dA, Kv, fi int32
	var t9, Kw, ru, rv, dB, Kx, Ky, Kz, rw, KA, dC, KB, fj, ua, KC, rx int32
	var ry, dD, KD, KE, KF, rz int32
	var fk, KG, fl, KH, fm, KI, fn, KJ, fo, KK, fp, KL, fq, KM, fr, KN float64
	var fs, KO, ft, KP, fu, KQ, fv, KR, fw, KS, fx, KT, fy, KU, fz, KV float64
	var fA, KW, fB, KX, fC, KY, fD, KZ, fE, K0, fF, K1, fG, K2, fH, K3 float64
	var fI, K4, fJ, K5, fK, K6, fL, K7, fM, K8, fN, K9, fO, La, fP, Lb float64
	var fQ, Lc, fR, Ld, fS, Le, fT, Lf, fU, Lg, fV, Lh, fW, Li, fX, Lj float64
	var fY, Lk, fZ, Ll, f0, Lm, f1, Ln, f2, Lo, f3, Lp, f4, Lq, f5, Lr float64
	var f6, Ls, f7, Lt, f8, Lu, f9, Lv, ga, Lw, gb, Lx, gc, Ly, gd, Lz float64
	var ge, LA, gf, LB, gg, LC, gh, LD, gi, LE, gj, LF, gk, LG, gl, LH float64
	var gm, LI, gn, LJ, gp, LK, gq, LL, gr, LM, gs, LN, gt, LO, gu, LP float64
	var gv, LQ, gw, LR, gx, LS, gy, LT, gz, LU, gA, LV, gB, LW, gC, LX float64
	var gD, LY, gE, LZ, gF, L0, gG, L3, gH, L6, gI, L7, gJ, L9, gK, Ma float64
	var gL, Mb, gM, Mc, gN, Md, gO, Me, gP, Mf, gQ, Mg, gR, Mh, gS, Mi float64
	var gT, Mj, gU, Mk, gV, Ml, gW, Mm, gX, Mn, gY, Mo, gZ, Mp, g0, Mq float64
	var g1, Mr, g2, Ms, g3, Mt, g4, Mu, g5, Mv, g6, Mw, g7, Mx, g8, My float64
	var g9, Mz, ha, MA, hb, MB, hc, MC, hd, MD, he, ME, hf, MF, hg, MG float64
	var hh, MH, hi, MI, hj, MJ, hk, MK, hl, ML, hm, MM, hn, MN, ho, MO float64
	var hp, MP, hq, MQ, hr, MR, hs, MS, ht, MT, hu, MU, hv, MV, hw, MW float64
	var hx, MX, hy, MY, hz, MZ, hA, M0, hB, M1, hC, M2, hD, M3, hE, M4 float64
	var hF, M5, hG, M6, hH, M7, hI, M8, hJ, M9, hK, Na, hL, Nb, hM, Nc float64
	var hN, Nd, hO, Ne, hP, Nf, hQ, Ng, hR, Nh, hS, Ni, hT, Nj, hU, Nk float64
	var hV, Nl float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ub, ud, uk, uo, uq, uu, uw, uA, uC, uJ, uN, uP, uT, uV, uZ, u1
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = u5, u7, vb, vd, vh, vj, vn, vp, vt, vv, vz, vB, vF, vH, vL, vN
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = vR, vT, vX, vZ, v3, v5, v9, wb, wf, wh, wl, wn, wr, wt, wx, wz
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = wD, wF, wJ, wL, wP, wR, wV, wX, w1, w3, w7, w9, xd, xf, xj, xl
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = xp, xr, xv, xx, xB, xD, xH, xJ, xN, xP, xT, xV, xZ, x1, x5, x7
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = yb, yd, yk, yo, yq, yx, yB, yD, yH, yJ, yN, yP, yT, yV, yZ, y1
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = y5, y7, zb, zd, zh, zj, zq, zu, zw, zA, zC, zG, zI, zM, zO, zS
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = zU, zY, z0, z4, z6, Aa, Ac, Aj, An, Ap, At, Av, Az, AB, AF, AH
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = AL, AN, AR, AT, AX, AZ, A3, A5, A9, Bb, Bf, Bh, Bl, Bn, Br, Bt
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Bx, Bz, BD, BF, BJ, BL, BP, BR, BV, BX, B1, B3, B7, B9, Cd, Cf
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Cj, Cl, Cp, Cr, Cv, Cx, CE, CL, CS, CW, CY, C2, C4, C8, Da, De
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Dg, Dk, Dm, Dt, Dx, Dz, DD, DF, DJ, DL, DP, DR, DV, DX, D1, D3
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = D7, D9, Ed, Ef, Em, Et, EA, EH, EO, ES, EU, E1, E8, Ff, Fm, Ft
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = FA, FH, FO, FV, F2, F9, Gg, Gn, Gu, GB, GI, GP, GW, G3, Ha, Hh
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Ho, Hv, HC, HJ, HQ, HX, H1, H3, Ia, Ih, Io, Iv, IC, IJ, IQ, IX
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = I4, Jb, Ji, Jp, Jw, JD, JK, JO, JQ, JU, JW, J0, J2, J6, J8, Kc
	_, _, _, _, _, _, _, _, _ = Ke, Ki, Kk, Ko, Kq, Ku, Kw, KA, KC
	ub = 0
	fk = *(*float64)(unsafe.Add(a, _consts[28]))
	b = *(*int32)(unsafe.Add(a, _consts[29]))
	uc = *(*int32)(unsafe.Add(a, _consts[30]))
	if uc != 0 {
		goto dB
	}
	Fn2516(m, fk, b)
	a = m.M
bV:
	uh = 0
	rB = *(*int32)(unsafe.Add(a, _consts[36]))
	if rB == uh {
		goto a
	}
	fl = base.F64_convert_i32_u(rB)
	hZ = 7
	ui = *(*int32)(unsafe.Add(a, _consts[30]))
	if ui != 0 {
		goto dC
	}
	Fn2516(m, fl, hZ)
	a = m.M
a:
	uo = 0
	fm = *(*float64)(unsafe.Add(a, _consts[37]))
	e = *(*int32)(unsafe.Add(a, _consts[38]))
	up = *(*int32)(unsafe.Add(a, _consts[30]))
	if up != 0 {
		goto dD
	}
	Fn2516(m, fm, e)
	a = m.M
bW:
	uu = 0
	fn = *(*float64)(unsafe.Add(a, _consts[39]))
	g = *(*int32)(unsafe.Add(a, _consts[40]))
	uv = *(*int32)(unsafe.Add(a, _consts[30]))
	if uv != 0 {
		goto dE
	}
	Fn2516(m, fn, g)
	a = m.M
bX:
	uA = 0
	fo = *(*float64)(unsafe.Add(a, _consts[41]))
	i = *(*int32)(unsafe.Add(a, _consts[42]))
	uB = *(*int32)(unsafe.Add(a, _consts[30]))
	if uB != 0 {
		goto dF
	}
	Fn2516(m, fo, i)
	a = m.M
bY:
	uG = 0
	rF = *(*int32)(unsafe.Add(a, _consts[43]))
	if rF == uG {
		goto b
	}
	fp = base.F64_convert_i32_u(rF)
	id = 7
	uH = *(*int32)(unsafe.Add(a, _consts[30]))
	if uH != 0 {
		goto dG
	}
	Fn2516(m, fp, id)
	a = m.M
b:
	uN = 0
	fq = *(*float64)(unsafe.Add(a, _consts[44]))
	l = *(*int32)(unsafe.Add(a, _consts[45]))
	uO = *(*int32)(unsafe.Add(a, _consts[30]))
	if uO != 0 {
		goto dH
	}
	Fn2516(m, fq, l)
	a = m.M
bZ:
	uT = 0
	fr = *(*float64)(unsafe.Add(a, _consts[46]))
	o = *(*int32)(unsafe.Add(a, _consts[47]))
	uU = *(*int32)(unsafe.Add(a, _consts[30]))
	if uU != 0 {
		goto dI
	}
	Fn2516(m, fr, o)
	a = m.M
b0:
	uZ = 0
	fs = *(*float64)(unsafe.Add(a, _consts[48]))
	q = *(*int32)(unsafe.Add(a, _consts[49]))
	u0 = *(*int32)(unsafe.Add(a, _consts[30]))
	if u0 != 0 {
		goto dJ
	}
	Fn2516(m, fs, q)
	a = m.M
b1:
	u5 = 0
	ft = *(*float64)(unsafe.Add(a, _consts[50]))
	s = *(*int32)(unsafe.Add(a, _consts[51]))
	u6 = *(*int32)(unsafe.Add(a, _consts[30]))
	if u6 != 0 {
		goto dK
	}
	Fn2516(m, ft, s)
	a = m.M
b2:
	vb = 0
	fu = *(*float64)(unsafe.Add(a, _consts[52]))
	u = *(*int32)(unsafe.Add(a, _consts[53]))
	vc = *(*int32)(unsafe.Add(a, _consts[30]))
	if vc != 0 {
		goto dL
	}
	Fn2516(m, fu, u)
	a = m.M
b3:
	vh = 0
	fv = *(*float64)(unsafe.Add(a, _consts[54]))
	w = *(*int32)(unsafe.Add(a, _consts[55]))
	vi = *(*int32)(unsafe.Add(a, _consts[30]))
	if vi != 0 {
		goto dM
	}
	Fn2516(m, fv, w)
	a = m.M
b4:
	vn = 0
	fw = *(*float64)(unsafe.Add(a, _consts[56]))
	y = *(*int32)(unsafe.Add(a, _consts[57]))
	vo = *(*int32)(unsafe.Add(a, _consts[30]))
	if vo != 0 {
		goto dN
	}
	Fn2516(m, fw, y)
	a = m.M
b5:
	vt = 0
	fx = *(*float64)(unsafe.Add(a, _consts[58]))
	A = *(*int32)(unsafe.Add(a, _consts[59]))
	vu = *(*int32)(unsafe.Add(a, _consts[30]))
	if vu != 0 {
		goto dO
	}
	Fn2516(m, fx, A)
	a = m.M
b6:
	vz = 0
	fy = *(*float64)(unsafe.Add(a, _consts[60]))
	C = *(*int32)(unsafe.Add(a, _consts[61]))
	vA = *(*int32)(unsafe.Add(a, _consts[30]))
	if vA != 0 {
		goto dP
	}
	Fn2516(m, fy, C)
	a = m.M
b7:
	vF = 0
	fz = *(*float64)(unsafe.Add(a, _consts[62]))
	E = *(*int32)(unsafe.Add(a, _consts[63]))
	vG = *(*int32)(unsafe.Add(a, _consts[30]))
	if vG != 0 {
		goto dQ
	}
	Fn2516(m, fz, E)
	a = m.M
b8:
	vL = 0
	fA = *(*float64)(unsafe.Add(a, _consts[64]))
	G = *(*int32)(unsafe.Add(a, _consts[65]))
	vM = *(*int32)(unsafe.Add(a, _consts[30]))
	if vM != 0 {
		goto dR
	}
	Fn2516(m, fA, G)
	a = m.M
b9:
	vR = 0
	fB = *(*float64)(unsafe.Add(a, _consts[66]))
	I = *(*int32)(unsafe.Add(a, _consts[67]))
	vS = *(*int32)(unsafe.Add(a, _consts[30]))
	if vS != 0 {
		goto dS
	}
	Fn2516(m, fB, I)
	a = m.M
ca:
	vX = 0
	fC = *(*float64)(unsafe.Add(a, _consts[68]))
	K = *(*int32)(unsafe.Add(a, _consts[69]))
	vY = *(*int32)(unsafe.Add(a, _consts[30]))
	if vY != 0 {
		goto dT
	}
	Fn2516(m, fC, K)
	a = m.M
cb:
	v3 = 0
	fD = *(*float64)(unsafe.Add(a, _consts[70]))
	N = *(*int32)(unsafe.Add(a, _consts[71]))
	v4 = *(*int32)(unsafe.Add(a, _consts[30]))
	if v4 != 0 {
		goto dU
	}
	Fn2516(m, fD, N)
	a = m.M
cc:
	v9 = 0
	fE = *(*float64)(unsafe.Add(a, _consts[72]))
	P = *(*int32)(unsafe.Add(a, _consts[73]))
	wa = *(*int32)(unsafe.Add(a, _consts[30]))
	if wa != 0 {
		goto dV
	}
	Fn2516(m, fE, P)
	a = m.M
cd:
	wf = 0
	fF = *(*float64)(unsafe.Add(a, _consts[74]))
	R = *(*int32)(unsafe.Add(a, _consts[75]))
	wg = *(*int32)(unsafe.Add(a, _consts[30]))
	if wg != 0 {
		goto dW
	}
	Fn2516(m, fF, R)
	a = m.M
ce:
	wl = 0
	fG = *(*float64)(unsafe.Add(a, _consts[76]))
	T = *(*int32)(unsafe.Add(a, _consts[77]))
	wm = *(*int32)(unsafe.Add(a, _consts[30]))
	if wm != 0 {
		goto dX
	}
	Fn2516(m, fG, T)
	a = m.M
cf:
	wr = 0
	fH = *(*float64)(unsafe.Add(a, _consts[78]))
	V = *(*int32)(unsafe.Add(a, _consts[79]))
	ws = *(*int32)(unsafe.Add(a, _consts[30]))
	if ws != 0 {
		goto dY
	}
	Fn2516(m, fH, V)
	a = m.M
cg:
	wx = 0
	fI = *(*float64)(unsafe.Add(a, _consts[80]))
	X = *(*int32)(unsafe.Add(a, _consts[81]))
	wy = *(*int32)(unsafe.Add(a, _consts[30]))
	if wy != 0 {
		goto dZ
	}
	Fn2516(m, fI, X)
	a = m.M
ch:
	wD = 0
	fJ = *(*float64)(unsafe.Add(a, _consts[82]))
	Z = *(*int32)(unsafe.Add(a, _consts[83]))
	wE = *(*int32)(unsafe.Add(a, _consts[30]))
	if wE != 0 {
		goto d0
	}
	Fn2516(m, fJ, Z)
	a = m.M
ci:
	wJ = 0
	fK = *(*float64)(unsafe.Add(a, _consts[84]))
	ab = *(*int32)(unsafe.Add(a, _consts[85]))
	wK = *(*int32)(unsafe.Add(a, _consts[30]))
	if wK != 0 {
		goto d1
	}
	Fn2516(m, fK, ab)
	a = m.M
cj:
	wP = 0
	fL = *(*float64)(unsafe.Add(a, _consts[86]))
	ad = *(*int32)(unsafe.Add(a, _consts[87]))
	wQ = *(*int32)(unsafe.Add(a, _consts[30]))
	if wQ != 0 {
		goto d2
	}
	Fn2516(m, fL, ad)
	a = m.M
ck:
	wV = 0
	fM = *(*float64)(unsafe.Add(a, _consts[88]))
	af = *(*int32)(unsafe.Add(a, _consts[89]))
	wW = *(*int32)(unsafe.Add(a, _consts[30]))
	if wW != 0 {
		goto d3
	}
	Fn2516(m, fM, af)
	a = m.M
cl:
	w1 = 0
	fN = *(*float64)(unsafe.Add(a, _consts[90]))
	ah = *(*int32)(unsafe.Add(a, _consts[91]))
	w2 = *(*int32)(unsafe.Add(a, _consts[30]))
	if w2 != 0 {
		goto d4
	}
	Fn2516(m, fN, ah)
	a = m.M
cm:
	w7 = 0
	fO = *(*float64)(unsafe.Add(a, _consts[92]))
	aj = *(*int32)(unsafe.Add(a, _consts[93]))
	w8 = *(*int32)(unsafe.Add(a, _consts[30]))
	if w8 != 0 {
		goto d5
	}
	Fn2516(m, fO, aj)
	a = m.M
cn:
	xd = 0
	fP = *(*float64)(unsafe.Add(a, _consts[94]))
	al = *(*int32)(unsafe.Add(a, _consts[95]))
	xe = *(*int32)(unsafe.Add(a, _consts[30]))
	if xe != 0 {
		goto d6
	}
	Fn2516(m, fP, al)
	a = m.M
co:
	xj = 0
	fQ = *(*float64)(unsafe.Add(a, _consts[96]))
	an = *(*int32)(unsafe.Add(a, _consts[97]))
	xk = *(*int32)(unsafe.Add(a, _consts[30]))
	if xk != 0 {
		goto d7
	}
	Fn2516(m, fQ, an)
	a = m.M
cp:
	xp = 0
	fR = *(*float64)(unsafe.Add(a, _consts[98]))
	ap = *(*int32)(unsafe.Add(a, _consts[99]))
	xq = *(*int32)(unsafe.Add(a, _consts[30]))
	if xq != 0 {
		goto d8
	}
	Fn2516(m, fR, ap)
	a = m.M
cq:
	xv = 0
	fS = *(*float64)(unsafe.Add(a, _consts[100]))
	ar = *(*int32)(unsafe.Add(a, _consts[101]))
	xw = *(*int32)(unsafe.Add(a, _consts[30]))
	if xw != 0 {
		goto d9
	}
	Fn2516(m, fS, ar)
	a = m.M
cr:
	xB = 0
	fT = *(*float64)(unsafe.Add(a, _consts[102]))
	at = *(*int32)(unsafe.Add(a, _consts[103]))
	xC = *(*int32)(unsafe.Add(a, _consts[30]))
	if xC != 0 {
		goto ea
	}
	Fn2516(m, fT, at)
	a = m.M
cs:
	xH = 0
	fU = *(*float64)(unsafe.Add(a, _consts[104]))
	av = *(*int32)(unsafe.Add(a, _consts[105]))
	xI = *(*int32)(unsafe.Add(a, _consts[30]))
	if xI != 0 {
		goto eb
	}
	Fn2516(m, fU, av)
	a = m.M
ct:
	xN = 0
	fV = *(*float64)(unsafe.Add(a, _consts[106]))
	ax = *(*int32)(unsafe.Add(a, _consts[107]))
	xO = *(*int32)(unsafe.Add(a, _consts[30]))
	if xO != 0 {
		goto ec
	}
	Fn2516(m, fV, ax)
	a = m.M
cu:
	xT = 0
	fW = *(*float64)(unsafe.Add(a, _consts[108]))
	az = *(*int32)(unsafe.Add(a, _consts[109]))
	xU = *(*int32)(unsafe.Add(a, _consts[30]))
	if xU != 0 {
		goto ed
	}
	Fn2516(m, fW, az)
	a = m.M
cv:
	xZ = 0
	fX = *(*float64)(unsafe.Add(a, _consts[110]))
	aB = *(*int32)(unsafe.Add(a, _consts[111]))
	x0 = *(*int32)(unsafe.Add(a, _consts[30]))
	if x0 != 0 {
		goto ee
	}
	Fn2516(m, fX, aB)
	a = m.M
cw:
	x5 = 0
	fY = *(*float64)(unsafe.Add(a, _consts[112]))
	aD = *(*int32)(unsafe.Add(a, _consts[113]))
	x6 = *(*int32)(unsafe.Add(a, _consts[30]))
	if x6 != 0 {
		goto ef
	}
	Fn2516(m, fY, aD)
	a = m.M
cx:
	yb = 0
	fZ = *(*float64)(unsafe.Add(a, _consts[114]))
	aF = *(*int32)(unsafe.Add(a, _consts[115]))
	yc = *(*int32)(unsafe.Add(a, _consts[30]))
	if yc != 0 {
		goto eg
	}
	Fn2516(m, fZ, aF)
	a = m.M
cy:
	yh = 0
	sg = *(*int32)(unsafe.Add(a, _consts[116]))
	if sg == yh {
		goto c
	}
	f0 = base.F64_convert_i32_u(sg)
	j3 = 7
	yi = *(*int32)(unsafe.Add(a, _consts[30]))
	if yi != 0 {
		goto eh
	}
	Fn2516(m, f0, j3)
	a = m.M
c:
	yo = 0
	f1 = *(*float64)(unsafe.Add(a, _consts[117]))
	aI = *(*int32)(unsafe.Add(a, _consts[118]))
	yp = *(*int32)(unsafe.Add(a, _consts[30]))
	if yp != 0 {
		goto ei
	}
	Fn2516(m, f1, aI)
	a = m.M
cz:
	yu = 0
	si = *(*int32)(unsafe.Add(a, _consts[119]))
	if si == yu {
		goto d
	}
	f2 = base.F64_convert_i32_u(si)
	kb = 6
	yv = *(*int32)(unsafe.Add(a, _consts[30]))
	if yv != 0 {
		goto ej
	}
	Fn2516(m, f2, kb)
	a = m.M
d:
	yB = 0
	f3 = *(*float64)(unsafe.Add(a, _consts[120]))
	aL = *(*int32)(unsafe.Add(a, _consts[121]))
	yC = *(*int32)(unsafe.Add(a, _consts[30]))
	if yC != 0 {
		goto ek
	}
	Fn2516(m, f3, aL)
	a = m.M
cA:
	yH = 0
	f4 = *(*float64)(unsafe.Add(a, _consts[122]))
	aN = *(*int32)(unsafe.Add(a, _consts[123]))
	yI = *(*int32)(unsafe.Add(a, _consts[30]))
	if yI != 0 {
		goto el
	}
	Fn2516(m, f4, aN)
	a = m.M
cB:
	yN = 0
	f5 = *(*float64)(unsafe.Add(a, _consts[124]))
	aP = *(*int32)(unsafe.Add(a, _consts[125]))
	yO = *(*int32)(unsafe.Add(a, _consts[30]))
	if yO != 0 {
		goto em
	}
	Fn2516(m, f5, aP)
	a = m.M
cC:
	yT = 0
	f6 = *(*float64)(unsafe.Add(a, _consts[126]))
	aR = *(*int32)(unsafe.Add(a, _consts[127]))
	yU = *(*int32)(unsafe.Add(a, _consts[30]))
	if yU != 0 {
		goto en
	}
	Fn2516(m, f6, aR)
	a = m.M
cD:
	yZ = 0
	f7 = *(*float64)(unsafe.Add(a, _consts[128]))
	aT = *(*int32)(unsafe.Add(a, _consts[129]))
	y0 = *(*int32)(unsafe.Add(a, _consts[30]))
	if y0 != 0 {
		goto eo
	}
	Fn2516(m, f7, aT)
	a = m.M
cE:
	y5 = 0
	f8 = *(*float64)(unsafe.Add(a, _consts[130]))
	aV = *(*int32)(unsafe.Add(a, _consts[131]))
	y6 = *(*int32)(unsafe.Add(a, _consts[30]))
	if y6 != 0 {
		goto ep
	}
	Fn2516(m, f8, aV)
	a = m.M
cF:
	zb = 0
	f9 = *(*float64)(unsafe.Add(a, _consts[132]))
	aX = *(*int32)(unsafe.Add(a, _consts[133]))
	zc = *(*int32)(unsafe.Add(a, _consts[30]))
	if zc != 0 {
		goto eq
	}
	Fn2516(m, f9, aX)
	a = m.M
cG:
	zh = 0
	ga = *(*float64)(unsafe.Add(a, _consts[134]))
	aZ = *(*int32)(unsafe.Add(a, _consts[135]))
	zi = *(*int32)(unsafe.Add(a, _consts[30]))
	if zi != 0 {
		goto er
	}
	Fn2516(m, ga, aZ)
	a = m.M
cH:
	zn = 0
	sr = *(*int32)(unsafe.Add(a, _consts[136]))
	if sr == zn {
		goto e
	}
	gb = base.F64_convert_i32_u(sr)
	kE = 7
	zo = *(*int32)(unsafe.Add(a, _consts[30]))
	if zo != 0 {
		goto es
	}
	Fn2516(m, gb, kE)
	a = m.M
e:
	zu = 0
	gc = *(*float64)(unsafe.Add(a, _consts[137]))
	a2 = *(*int32)(unsafe.Add(a, _consts[138]))
	zv = *(*int32)(unsafe.Add(a, _consts[30]))
	if zv != 0 {
		goto et
	}
	Fn2516(m, gc, a2)
	a = m.M
cI:
	zA = 0
	gd = *(*float64)(unsafe.Add(a, _consts[139]))
	a4 = *(*int32)(unsafe.Add(a, _consts[140]))
	zB = *(*int32)(unsafe.Add(a, _consts[30]))
	if zB != 0 {
		goto eu
	}
	Fn2516(m, gd, a4)
	a = m.M
cJ:
	zG = 0
	ge = *(*float64)(unsafe.Add(a, _consts[141]))
	a6 = *(*int32)(unsafe.Add(a, _consts[142]))
	zH = *(*int32)(unsafe.Add(a, _consts[30]))
	if zH != 0 {
		goto ev
	}
	Fn2516(m, ge, a6)
	a = m.M
cK:
	zM = 0
	gf = *(*float64)(unsafe.Add(a, _consts[143]))
	a8 = *(*int32)(unsafe.Add(a, _consts[144]))
	zN = *(*int32)(unsafe.Add(a, _consts[30]))
	if zN != 0 {
		goto ew
	}
	Fn2516(m, gf, a8)
	a = m.M
cL:
	zS = 0
	gg = *(*float64)(unsafe.Add(a, _consts[145]))
	ba = *(*int32)(unsafe.Add(a, _consts[146]))
	zT = *(*int32)(unsafe.Add(a, _consts[30]))
	if zT != 0 {
		goto ex
	}
	Fn2516(m, gg, ba)
	a = m.M
cM:
	zY = 0
	gh = *(*float64)(unsafe.Add(a, _consts[147]))
	bc = *(*int32)(unsafe.Add(a, _consts[148]))
	zZ = *(*int32)(unsafe.Add(a, _consts[30]))
	if zZ != 0 {
		goto ey
	}
	Fn2516(m, gh, bc)
	a = m.M
cN:
	z4 = 0
	gi = *(*float64)(unsafe.Add(a, _consts[149]))
	be = *(*int32)(unsafe.Add(a, _consts[150]))
	z5 = *(*int32)(unsafe.Add(a, _consts[30]))
	if z5 != 0 {
		goto ez
	}
	Fn2516(m, gi, be)
	a = m.M
cO:
	Aa = 0
	gj = *(*float64)(unsafe.Add(a, _consts[151]))
	bg = *(*int32)(unsafe.Add(a, _consts[152]))
	Ab = *(*int32)(unsafe.Add(a, _consts[30]))
	if Ab != 0 {
		goto eA
	}
	Fn2516(m, gj, bg)
	a = m.M
cP:
	Ag = 0
	sA = *(*int32)(unsafe.Add(a, _consts[153]))
	if sA == Ag {
		goto f
	}
	gk = base.F64_convert_i32_u(sA)
	k7 = 7
	Ah = *(*int32)(unsafe.Add(a, _consts[30]))
	if Ah != 0 {
		goto eB
	}
	Fn2516(m, gk, k7)
	a = m.M
f:
	An = 0
	gl = *(*float64)(unsafe.Add(a, _consts[154]))
	bj = *(*int32)(unsafe.Add(a, _consts[155]))
	Ao = *(*int32)(unsafe.Add(a, _consts[30]))
	if Ao != 0 {
		goto eC
	}
	Fn2516(m, gl, bj)
	a = m.M
cQ:
	At = 0
	gm = *(*float64)(unsafe.Add(a, _consts[156]))
	bl = *(*int32)(unsafe.Add(a, _consts[157]))
	Au = *(*int32)(unsafe.Add(a, _consts[30]))
	if Au != 0 {
		goto eD
	}
	Fn2516(m, gm, bl)
	a = m.M
cR:
	Az = 0
	gn = *(*float64)(unsafe.Add(a, _consts[158]))
	bn = *(*int32)(unsafe.Add(a, _consts[159]))
	AA = *(*int32)(unsafe.Add(a, _consts[30]))
	if AA != 0 {
		goto eE
	}
	Fn2516(m, gn, bn)
	a = m.M
cS:
	AF = 0
	gp = *(*float64)(unsafe.Add(a, _consts[160]))
	bp = *(*int32)(unsafe.Add(a, _consts[161]))
	AG = *(*int32)(unsafe.Add(a, _consts[30]))
	if AG != 0 {
		goto eF
	}
	Fn2516(m, gp, bp)
	a = m.M
cT:
	AL = 0
	gq = *(*float64)(unsafe.Add(a, _consts[162]))
	br = *(*int32)(unsafe.Add(a, _consts[163]))
	AM = *(*int32)(unsafe.Add(a, _consts[30]))
	if AM != 0 {
		goto eG
	}
	Fn2516(m, gq, br)
	a = m.M
cU:
	AR = 0
	gr = *(*float64)(unsafe.Add(a, _consts[164]))
	bt = *(*int32)(unsafe.Add(a, _consts[165]))
	AS = *(*int32)(unsafe.Add(a, _consts[30]))
	if AS != 0 {
		goto eH
	}
	Fn2516(m, gr, bt)
	a = m.M
cV:
	AX = 0
	gs = *(*float64)(unsafe.Add(a, _consts[166]))
	bv = *(*int32)(unsafe.Add(a, _consts[167]))
	AY = *(*int32)(unsafe.Add(a, _consts[30]))
	if AY != 0 {
		goto eI
	}
	Fn2516(m, gs, bv)
	a = m.M
cW:
	A3 = 0
	gt = *(*float64)(unsafe.Add(a, _consts[168]))
	bx = *(*int32)(unsafe.Add(a, _consts[169]))
	A4 = *(*int32)(unsafe.Add(a, _consts[30]))
	if A4 != 0 {
		goto eJ
	}
	Fn2516(m, gt, bx)
	a = m.M
cX:
	A9 = 0
	gu = *(*float64)(unsafe.Add(a, _consts[170]))
	bz = *(*int32)(unsafe.Add(a, _consts[171]))
	Ba = *(*int32)(unsafe.Add(a, _consts[30]))
	if Ba != 0 {
		goto eK
	}
	Fn2516(m, gu, bz)
	a = m.M
cY:
	Bf = 0
	gv = *(*float64)(unsafe.Add(a, _consts[172]))
	bB = *(*int32)(unsafe.Add(a, _consts[173]))
	Bg = *(*int32)(unsafe.Add(a, _consts[30]))
	if Bg != 0 {
		goto eL
	}
	Fn2516(m, gv, bB)
	a = m.M
cZ:
	Bl = 0
	gw = *(*float64)(unsafe.Add(a, _consts[174]))
	bD = *(*int32)(unsafe.Add(a, _consts[175]))
	Bm = *(*int32)(unsafe.Add(a, _consts[30]))
	if Bm != 0 {
		goto eM
	}
	Fn2516(m, gw, bD)
	a = m.M
c0:
	Br = 0
	gx = *(*float64)(unsafe.Add(a, _consts[176]))
	bF = *(*int32)(unsafe.Add(a, _consts[177]))
	Bs = *(*int32)(unsafe.Add(a, _consts[30]))
	if Bs != 0 {
		goto eN
	}
	Fn2516(m, gx, bF)
	a = m.M
c1:
	Bx = 0
	gy = *(*float64)(unsafe.Add(a, _consts[178]))
	bH = *(*int32)(unsafe.Add(a, _consts[179]))
	By = *(*int32)(unsafe.Add(a, _consts[30]))
	if By != 0 {
		goto eO
	}
	Fn2516(m, gy, bH)
	a = m.M
c2:
	BD = 0
	gz = *(*float64)(unsafe.Add(a, _consts[180]))
	bJ = *(*int32)(unsafe.Add(a, _consts[181]))
	BE = *(*int32)(unsafe.Add(a, _consts[30]))
	if BE != 0 {
		goto eP
	}
	Fn2516(m, gz, bJ)
	a = m.M
c3:
	BJ = 0
	gA = *(*float64)(unsafe.Add(a, _consts[182]))
	bL = *(*int32)(unsafe.Add(a, _consts[183]))
	BK = *(*int32)(unsafe.Add(a, _consts[30]))
	if BK != 0 {
		goto eQ
	}
	Fn2516(m, gA, bL)
	a = m.M
c4:
	BP = 0
	gB = *(*float64)(unsafe.Add(a, _consts[184]))
	bN = *(*int32)(unsafe.Add(a, _consts[185]))
	BQ = *(*int32)(unsafe.Add(a, _consts[30]))
	if BQ != 0 {
		goto eR
	}
	Fn2516(m, gB, bN)
	a = m.M
c5:
	BV = 0
	gC = *(*float64)(unsafe.Add(a, _consts[186]))
	bP = *(*int32)(unsafe.Add(a, _consts[187]))
	BW = *(*int32)(unsafe.Add(a, _consts[30]))
	if BW != 0 {
		goto eS
	}
	Fn2516(m, gC, bP)
	a = m.M
c6:
	B1 = 0
	gD = *(*float64)(unsafe.Add(a, _consts[188]))
	bR = *(*int32)(unsafe.Add(a, _consts[189]))
	B2 = *(*int32)(unsafe.Add(a, _consts[30]))
	if B2 != 0 {
		goto eT
	}
	Fn2516(m, gD, bR)
	a = m.M
c7:
	B7 = 0
	gE = *(*float64)(unsafe.Add(a, _consts[190]))
	bT = *(*int32)(unsafe.Add(a, _consts[191]))
	B8 = *(*int32)(unsafe.Add(a, _consts[30]))
	if B8 != 0 {
		goto eU
	}
	Fn2516(m, gE, bT)
	a = m.M
c8:
	Cd = 0
	gF = *(*float64)(unsafe.Add(a, _consts[192]))
	bV = *(*int32)(unsafe.Add(a, _consts[193]))
	Ce = *(*int32)(unsafe.Add(a, _consts[30]))
	if Ce != 0 {
		goto eV
	}
	Fn2516(m, gF, bV)
	a = m.M
c9:
	Cj = 0
	gG = *(*float64)(unsafe.Add(a, _consts[194]))
	bX = *(*int32)(unsafe.Add(a, _consts[195]))
	Ck = *(*int32)(unsafe.Add(a, _consts[30]))
	if Ck != 0 {
		goto eW
	}
	Fn2516(m, gG, bX)
	a = m.M
da:
	Cp = 0
	gH = *(*float64)(unsafe.Add(a, _consts[196]))
	bZ = *(*int32)(unsafe.Add(a, _consts[197]))
	Cq = *(*int32)(unsafe.Add(a, _consts[30]))
	if Cq != 0 {
		goto eX
	}
	Fn2516(m, gH, bZ)
	a = m.M
db:
	Cv = 0
	gI = *(*float64)(unsafe.Add(a, _consts[198]))
	b1 = *(*int32)(unsafe.Add(a, _consts[199]))
	Cw = *(*int32)(unsafe.Add(a, _consts[30]))
	if Cw != 0 {
		goto eY
	}
	Fn2516(m, gI, b1)
	a = m.M
dc:
	CB = 0
	sY = *(*int32)(unsafe.Add(a, _consts[200]))
	if sY == CB {
		goto g
	}
	gJ = base.F64_convert_i32_u(sY)
	mj = 7
	CC = *(*int32)(unsafe.Add(a, _consts[30]))
	if CC != 0 {
		goto eZ
	}
	Fn2516(m, gJ, mj)
	a = m.M
g:
	CI = 0
	sZ = *(*int32)(unsafe.Add(a, _consts[201]))
	if sZ == CI {
		goto h
	}
	gK = base.F64_convert_i32_u(sZ)
	mo = 6
	CJ = *(*int32)(unsafe.Add(a, _consts[30]))
	if CJ != 0 {
		goto e0
	}
	Fn2516(m, gK, mo)
	a = m.M
h:
	CP = 0
	s0 = *(*int32)(unsafe.Add(a, _consts[202]))
	if s0 == CP {
		goto i
	}
	gL = base.F64_convert_i32_u(s0)
	mt = 6
	CQ = *(*int32)(unsafe.Add(a, _consts[30]))
	if CQ != 0 {
		goto e1
	}
	Fn2516(m, gL, mt)
	a = m.M
i:
	CW = 0
	gM = *(*float64)(unsafe.Add(a, _consts[203]))
	b6 = *(*int32)(unsafe.Add(a, _consts[204]))
	CX = *(*int32)(unsafe.Add(a, _consts[30]))
	if CX != 0 {
		goto e2
	}
	Fn2516(m, gM, b6)
	a = m.M
dd:
	C2 = 0
	gN = *(*float64)(unsafe.Add(a, _consts[205]))
	b8 = *(*int32)(unsafe.Add(a, _consts[206]))
	C3 = *(*int32)(unsafe.Add(a, _consts[30]))
	if C3 != 0 {
		goto e3
	}
	Fn2516(m, gN, b8)
	a = m.M
de:
	C8 = 0
	gO = *(*float64)(unsafe.Add(a, _consts[207]))
	ca = *(*int32)(unsafe.Add(a, _consts[208]))
	C9 = *(*int32)(unsafe.Add(a, _consts[30]))
	if C9 != 0 {
		goto e4
	}
	Fn2516(m, gO, ca)
	a = m.M
df:
	De = 0
	gP = *(*float64)(unsafe.Add(a, _consts[209]))
	cc = *(*int32)(unsafe.Add(a, _consts[210]))
	Df = *(*int32)(unsafe.Add(a, _consts[30]))
	if Df != 0 {
		goto e5
	}
	Fn2516(m, gP, cc)
	a = m.M
dg:
	Dk = 0
	gQ = *(*float64)(unsafe.Add(a, _consts[211]))
	ce = *(*int32)(unsafe.Add(a, _consts[212]))
	Dl = *(*int32)(unsafe.Add(a, _consts[30]))
	if Dl != 0 {
		goto e6
	}
	Fn2516(m, gQ, ce)
	a = m.M
dh:
	Dq = 0
	s6 = *(*int32)(unsafe.Add(a, _consts[27]))
	if s6 == Dq {
		goto j
	}
	gR = base.F64_convert_i32_u(s6)
	mN = 6
	Dr = *(*int32)(unsafe.Add(a, _consts[30]))
	if Dr != 0 {
		goto e7
	}
	Fn2516(m, gR, mN)
	a = m.M
j:
	Dx = 0
	gS = *(*float64)(unsafe.Add(a, _consts[213]))
	ch = *(*int32)(unsafe.Add(a, _consts[214]))
	Dy = *(*int32)(unsafe.Add(a, _consts[30]))
	if Dy != 0 {
		goto e8
	}
	Fn2516(m, gS, ch)
	a = m.M
di:
	DD = 0
	gT = *(*float64)(unsafe.Add(a, _consts[215]))
	cj = *(*int32)(unsafe.Add(a, _consts[216]))
	DE = *(*int32)(unsafe.Add(a, _consts[30]))
	if DE != 0 {
		goto e9
	}
	Fn2516(m, gT, cj)
	a = m.M
dj:
	DJ = 0
	gU = *(*float64)(unsafe.Add(a, _consts[217]))
	cl = *(*int32)(unsafe.Add(a, _consts[218]))
	DK = *(*int32)(unsafe.Add(a, _consts[30]))
	if DK != 0 {
		goto fa
	}
	Fn2516(m, gU, cl)
	a = m.M
dk:
	DP = 0
	gV = *(*float64)(unsafe.Add(a, _consts[219]))
	cn = *(*int32)(unsafe.Add(a, _consts[220]))
	DQ = *(*int32)(unsafe.Add(a, _consts[30]))
	if DQ != 0 {
		goto fb
	}
	Fn2516(m, gV, cn)
	a = m.M
dl:
	DV = 0
	gW = *(*float64)(unsafe.Add(a, _consts[25]))
	cp = *(*int32)(unsafe.Add(a, _consts[26]))
	DW = *(*int32)(unsafe.Add(a, _consts[30]))
	if DW != 0 {
		goto fc
	}
	Fn2516(m, gW, cp)
	a = m.M
dm:
	D1 = 0
	gX = *(*float64)(unsafe.Add(a, _consts[221]))
	cr = *(*int32)(unsafe.Add(a, _consts[222]))
	D2 = *(*int32)(unsafe.Add(a, _consts[30]))
	if D2 != 0 {
		goto fd
	}
	Fn2516(m, gX, cr)
	a = m.M
dn:
	D7 = 0
	gY = *(*float64)(unsafe.Add(a, _consts[223]))
	ct = *(*int32)(unsafe.Add(a, _consts[224]))
	D8 = *(*int32)(unsafe.Add(a, _consts[30]))
	if D8 != 0 {
		goto fe
	}
	Fn2516(m, gY, ct)
	a = m.M
do:
	Ed = 0
	gZ = *(*float64)(unsafe.Add(a, _consts[225]))
	cv = *(*int32)(unsafe.Add(a, _consts[226]))
	Ee = *(*int32)(unsafe.Add(a, _consts[30]))
	if Ee != 0 {
		goto ff
	}
	Fn2516(m, gZ, cv)
	a = m.M
dp:
	Ej = 0
	tf = *(*int32)(unsafe.Add(a, _consts[227]))
	if tf == Ej {
		goto k
	}
	g0 = base.F64_convert_i32_u(tf)
	ng = 7
	Ek = *(*int32)(unsafe.Add(a, _consts[30]))
	if Ek != 0 {
		goto fg
	}
	Fn2516(m, g0, ng)
	a = m.M
k:
	Eq = 0
	tg = *(*int32)(unsafe.Add(a, _consts[228]))
	if tg == Eq {
		goto l
	}
	g1 = base.F64_convert_i32_u(tg)
	nl = 6
	Er = *(*int32)(unsafe.Add(a, _consts[30]))
	if Er != 0 {
		goto fh
	}
	Fn2516(m, g1, nl)
	a = m.M
l:
	Ex = 0
	th = *(*int32)(unsafe.Add(a, _consts[229]))
	if th == Ex {
		goto m
	}
	g2 = base.F64_convert_i32_u(th)
	nq = 6
	Ey = *(*int32)(unsafe.Add(a, _consts[30]))
	if Ey != 0 {
		goto fi
	}
	Fn2516(m, g2, nq)
	a = m.M
m:
	EE = 0
	ti = *(*int32)(unsafe.Add(a, _consts[230]))
	if ti == EE {
		goto n
	}
	g3 = base.F64_convert_i32_u(ti)
	nv = 6
	EF = *(*int32)(unsafe.Add(a, _consts[30]))
	if EF != 0 {
		goto fj
	}
	Fn2516(m, g3, nv)
	a = m.M
n:
	EL = 0
	tj = *(*int32)(unsafe.Add(a, _consts[231]))
	if tj == EL {
		goto o
	}
	g4 = base.F64_convert_i32_u(tj)
	nA = 6
	EM = *(*int32)(unsafe.Add(a, _consts[30]))
	if EM != 0 {
		goto fk
	}
	Fn2516(m, g4, nA)
	a = m.M
o:
	ES = 0
	g5 = *(*float64)(unsafe.Add(a, _consts[232]))
	cC = *(*int32)(unsafe.Add(a, _consts[233]))
	ET = *(*int32)(unsafe.Add(a, _consts[30]))
	if ET != 0 {
		goto fl
	}
	Fn2516(m, g5, cC)
	a = m.M
dq:
	EY = 0
	tl = *(*int32)(unsafe.Add(a, _consts[234]))
	if tl == EY {
		goto p
	}
	g6 = base.F64_convert_i32_u(tl)
	nI = 7
	EZ = *(*int32)(unsafe.Add(a, _consts[30]))
	if EZ != 0 {
		goto fm
	}
	Fn2516(m, g6, nI)
	a = m.M
p:
	E5 = 0
	tm = *(*int32)(unsafe.Add(a, _consts[235]))
	if tm == E5 {
		goto q
	}
	g7 = base.F64_convert_i32_u(tm)
	nN = 7
	E6 = *(*int32)(unsafe.Add(a, _consts[30]))
	if E6 != 0 {
		goto fn
	}
	Fn2516(m, g7, nN)
	a = m.M
q:
	Fc = 0
	tn = *(*int32)(unsafe.Add(a, _consts[236]))
	if tn == Fc {
		goto r
	}
	g8 = base.F64_convert_i32_u(tn)
	nS = 7
	Fd = *(*int32)(unsafe.Add(a, _consts[30]))
	if Fd != 0 {
		goto fo
	}
	Fn2516(m, g8, nS)
	a = m.M
r:
	Fj = 0
	to = *(*int32)(unsafe.Add(a, _consts[237]))
	if to == Fj {
		goto s
	}
	g9 = base.F64_convert_i32_u(to)
	nX = 7
	Fk = *(*int32)(unsafe.Add(a, _consts[30]))
	if Fk != 0 {
		goto fp
	}
	Fn2516(m, g9, nX)
	a = m.M
s:
	Fq = 0
	tp = *(*int32)(unsafe.Add(a, _consts[238]))
	if tp == Fq {
		goto t
	}
	ha = base.F64_convert_i32_u(tp)
	n2 = 7
	Fr = *(*int32)(unsafe.Add(a, _consts[30]))
	if Fr != 0 {
		goto fq
	}
	Fn2516(m, ha, n2)
	a = m.M
t:
	Fx = 0
	tq = *(*int32)(unsafe.Add(a, _consts[239]))
	if tq == Fx {
		goto u
	}
	hb = base.F64_convert_i32_u(tq)
	n7 = 7
	Fy = *(*int32)(unsafe.Add(a, _consts[30]))
	if Fy != 0 {
		goto fr
	}
	Fn2516(m, hb, n7)
	a = m.M
u:
	FE = 0
	tr = *(*int32)(unsafe.Add(a, _consts[240]))
	if tr == FE {
		goto v
	}
	hc = base.F64_convert_i32_u(tr)
	oc = 7
	FF = *(*int32)(unsafe.Add(a, _consts[30]))
	if FF != 0 {
		goto fs
	}
	Fn2516(m, hc, oc)
	a = m.M
v:
	FL = 0
	ts = *(*int32)(unsafe.Add(a, _consts[241]))
	if ts == FL {
		goto w
	}
	hd = base.F64_convert_i32_u(ts)
	oh = 7
	FM = *(*int32)(unsafe.Add(a, _consts[30]))
	if FM != 0 {
		goto ft
	}
	Fn2516(m, hd, oh)
	a = m.M
w:
	FS = 0
	tt = *(*int32)(unsafe.Add(a, _consts[242]))
	if tt == FS {
		goto x
	}
	he = base.F64_convert_i32_u(tt)
	om = 7
	FT = *(*int32)(unsafe.Add(a, _consts[30]))
	if FT != 0 {
		goto fu
	}
	Fn2516(m, he, om)
	a = m.M
x:
	FZ = 0
	tu = *(*int32)(unsafe.Add(a, _consts[243]))
	if tu == FZ {
		goto y
	}
	hf = base.F64_convert_i32_u(tu)
	or = 7
	F0 = *(*int32)(unsafe.Add(a, _consts[30]))
	if F0 != 0 {
		goto fv
	}
	Fn2516(m, hf, or)
	a = m.M
y:
	F6 = 0
	tv = *(*int32)(unsafe.Add(a, _consts[244]))
	if tv == F6 {
		goto z
	}
	hg = base.F64_convert_i32_u(tv)
	ow = 7
	F7 = *(*int32)(unsafe.Add(a, _consts[30]))
	if F7 != 0 {
		goto fw
	}
	Fn2516(m, hg, ow)
	a = m.M
z:
	Gd = 0
	tw = *(*int32)(unsafe.Add(a, _consts[245]))
	if tw == Gd {
		goto A
	}
	hh = base.F64_convert_i32_u(tw)
	oB = 7
	Ge = *(*int32)(unsafe.Add(a, _consts[30]))
	if Ge != 0 {
		goto fx
	}
	Fn2516(m, hh, oB)
	a = m.M
A:
	Gk = 0
	tx = *(*int32)(unsafe.Add(a, _consts[246]))
	if tx == Gk {
		goto B
	}
	hi = base.F64_convert_i32_u(tx)
	oG = 7
	Gl = *(*int32)(unsafe.Add(a, _consts[30]))
	if Gl != 0 {
		goto fy
	}
	Fn2516(m, hi, oG)
	a = m.M
B:
	Gr = 0
	ty = *(*int32)(unsafe.Add(a, _consts[247]))
	if ty == Gr {
		goto C
	}
	hj = base.F64_convert_i32_u(ty)
	oL = 7
	Gs = *(*int32)(unsafe.Add(a, _consts[30]))
	if Gs != 0 {
		goto fz
	}
	Fn2516(m, hj, oL)
	a = m.M
C:
	Gy = 0
	tz = *(*int32)(unsafe.Add(a, _consts[248]))
	if tz == Gy {
		goto D
	}
	hk = base.F64_convert_i32_u(tz)
	oQ = 7
	Gz = *(*int32)(unsafe.Add(a, _consts[30]))
	if Gz != 0 {
		goto fA
	}
	Fn2516(m, hk, oQ)
	a = m.M
D:
	GF = 0
	tA = *(*int32)(unsafe.Add(a, _consts[249]))
	if tA == GF {
		goto E
	}
	hl = base.F64_convert_i32_u(tA)
	oV = 7
	GG = *(*int32)(unsafe.Add(a, _consts[30]))
	if GG != 0 {
		goto fB
	}
	Fn2516(m, hl, oV)
	a = m.M
E:
	GM = 0
	tB = *(*int32)(unsafe.Add(a, _consts[250]))
	if tB == GM {
		goto F
	}
	hm = base.F64_convert_i32_u(tB)
	o0 = 7
	GN = *(*int32)(unsafe.Add(a, _consts[30]))
	if GN != 0 {
		goto fC
	}
	Fn2516(m, hm, o0)
	a = m.M
F:
	GT = 0
	tC = *(*int32)(unsafe.Add(a, _consts[251]))
	if tC == GT {
		goto G
	}
	hn = base.F64_convert_i32_u(tC)
	o5 = 7
	GU = *(*int32)(unsafe.Add(a, _consts[30]))
	if GU != 0 {
		goto fD
	}
	Fn2516(m, hn, o5)
	a = m.M
G:
	G0 = 0
	tD = *(*int32)(unsafe.Add(a, _consts[252]))
	if tD == G0 {
		goto H
	}
	ho = base.F64_convert_i32_u(tD)
	pa = 7
	G1 = *(*int32)(unsafe.Add(a, _consts[30]))
	if G1 != 0 {
		goto fE
	}
	Fn2516(m, ho, pa)
	a = m.M
H:
	G7 = 0
	tE = *(*int32)(unsafe.Add(a, _consts[253]))
	if tE == G7 {
		goto I
	}
	hp = base.F64_convert_i32_u(tE)
	pf = 7
	G8 = *(*int32)(unsafe.Add(a, _consts[30]))
	if G8 != 0 {
		goto fF
	}
	Fn2516(m, hp, pf)
	a = m.M
I:
	He = 0
	tF = *(*int32)(unsafe.Add(a, _consts[254]))
	if tF == He {
		goto J
	}
	hq = base.F64_convert_i32_u(tF)
	pk = 7
	Hf = *(*int32)(unsafe.Add(a, _consts[30]))
	if Hf != 0 {
		goto fG
	}
	Fn2516(m, hq, pk)
	a = m.M
J:
	Hl = 0
	tG = *(*int32)(unsafe.Add(a, _consts[255]))
	if tG == Hl {
		goto K
	}
	hr = base.F64_convert_i32_u(tG)
	pp = 7
	Hm = *(*int32)(unsafe.Add(a, _consts[30]))
	if Hm != 0 {
		goto fH
	}
	Fn2516(m, hr, pp)
	a = m.M
K:
	Hs = 0
	tH = *(*int32)(unsafe.Add(a, _consts[256]))
	if tH == Hs {
		goto L
	}
	hs = base.F64_convert_i32_u(tH)
	pu = 7
	Ht = *(*int32)(unsafe.Add(a, _consts[30]))
	if Ht != 0 {
		goto fI
	}
	Fn2516(m, hs, pu)
	a = m.M
L:
	Hz = 0
	tI = *(*int32)(unsafe.Add(a, _consts[257]))
	if tI == Hz {
		goto M
	}
	ht = base.F64_convert_i32_u(tI)
	pz = 7
	HA = *(*int32)(unsafe.Add(a, _consts[30]))
	if HA != 0 {
		goto fJ
	}
	Fn2516(m, ht, pz)
	a = m.M
M:
	HG = 0
	tJ = *(*int32)(unsafe.Add(a, _consts[258]))
	if tJ == HG {
		goto N
	}
	hu = base.F64_convert_i32_u(tJ)
	pE = 7
	HH = *(*int32)(unsafe.Add(a, _consts[30]))
	if HH != 0 {
		goto fK
	}
	Fn2516(m, hu, pE)
	a = m.M
N:
	HN = 0
	tK = *(*int32)(unsafe.Add(a, _consts[259]))
	if tK == HN {
		goto O
	}
	hv = base.F64_convert_i32_u(tK)
	pJ = 7
	HO = *(*int32)(unsafe.Add(a, _consts[30]))
	if HO != 0 {
		goto fL
	}
	Fn2516(m, hv, pJ)
	a = m.M
O:
	HU = 0
	tL = *(*int32)(unsafe.Add(a, _consts[260]))
	if tL == HU {
		goto P
	}
	hw = base.F64_convert_i32_u(tL)
	pO = 6
	HV = *(*int32)(unsafe.Add(a, _consts[30]))
	if HV != 0 {
		goto fM
	}
	Fn2516(m, hw, pO)
	a = m.M
P:
	H1 = 0
	hx = *(*float64)(unsafe.Add(a, _consts[261]))
	c5 = *(*int32)(unsafe.Add(a, _consts[262]))
	H2 = *(*int32)(unsafe.Add(a, _consts[30]))
	if H2 != 0 {
		goto fN
	}
	Fn2516(m, hx, c5)
	a = m.M
dr:
	H7 = 0
	tN = *(*int32)(unsafe.Add(a, _consts[263]))
	if tN == H7 {
		goto Q
	}
	hy = base.F64_convert_i32_u(tN)
	pW = 6
	H8 = *(*int32)(unsafe.Add(a, _consts[30]))
	if H8 != 0 {
		goto fO
	}
	Fn2516(m, hy, pW)
	a = m.M
Q:
	Ie = 0
	tO = *(*int32)(unsafe.Add(a, _consts[264]))
	if tO == Ie {
		goto R
	}
	hz = base.F64_convert_i32_u(tO)
	p1 = 6
	If = *(*int32)(unsafe.Add(a, _consts[30]))
	if If != 0 {
		goto fP
	}
	Fn2516(m, hz, p1)
	a = m.M
R:
	Il = 0
	tP = *(*int32)(unsafe.Add(a, _consts[265]))
	if tP == Il {
		goto S
	}
	hA = base.F64_convert_i32_u(tP)
	p6 = 6
	Im = *(*int32)(unsafe.Add(a, _consts[30]))
	if Im != 0 {
		goto fQ
	}
	Fn2516(m, hA, p6)
	a = m.M
S:
	Is = 0
	tQ = *(*int32)(unsafe.Add(a, _consts[266]))
	if tQ == Is {
		goto T
	}
	hB = base.F64_convert_i32_u(tQ)
	qb = 6
	It = *(*int32)(unsafe.Add(a, _consts[30]))
	if It != 0 {
		goto fR
	}
	Fn2516(m, hB, qb)
	a = m.M
T:
	Iz = 0
	tR = *(*int32)(unsafe.Add(a, _consts[267]))
	if tR == Iz {
		goto U
	}
	hC = base.F64_convert_i32_u(tR)
	qg = 6
	IA = *(*int32)(unsafe.Add(a, _consts[30]))
	if IA != 0 {
		goto fS
	}
	Fn2516(m, hC, qg)
	a = m.M
U:
	IG = 0
	tS = *(*int32)(unsafe.Add(a, _consts[268]))
	if tS == IG {
		goto V
	}
	hD = base.F64_convert_i32_u(tS)
	ql = 6
	IH = *(*int32)(unsafe.Add(a, _consts[30]))
	if IH != 0 {
		goto fT
	}
	Fn2516(m, hD, ql)
	a = m.M
V:
	IN = 0
	tT = *(*int32)(unsafe.Add(a, _consts[269]))
	if tT == IN {
		goto W
	}
	hE = base.F64_convert_i32_u(tT)
	qq = 6
	IO = *(*int32)(unsafe.Add(a, _consts[30]))
	if IO != 0 {
		goto fU
	}
	Fn2516(m, hE, qq)
	a = m.M
W:
	IU = 0
	tU = *(*int32)(unsafe.Add(a, _consts[270]))
	if tU == IU {
		goto X
	}
	hF = base.F64_convert_i32_u(tU)
	qv = 6
	IV = *(*int32)(unsafe.Add(a, _consts[30]))
	if IV != 0 {
		goto fV
	}
	Fn2516(m, hF, qv)
	a = m.M
X:
	I1 = 0
	tV = *(*int32)(unsafe.Add(a, _consts[271]))
	if tV == I1 {
		goto Y
	}
	hG = base.F64_convert_i32_u(tV)
	qA = 6
	I2 = *(*int32)(unsafe.Add(a, _consts[30]))
	if I2 != 0 {
		goto fW
	}
	Fn2516(m, hG, qA)
	a = m.M
Y:
	I8 = 0
	tW = *(*int32)(unsafe.Add(a, _consts[272]))
	if tW == I8 {
		goto Z
	}
	hH = base.F64_convert_i32_u(tW)
	qF = 6
	I9 = *(*int32)(unsafe.Add(a, _consts[30]))
	if I9 != 0 {
		goto fX
	}
	Fn2516(m, hH, qF)
	a = m.M
Z:
	Jf = 0
	tX = *(*int32)(unsafe.Add(a, _consts[273]))
	if tX == Jf {
		goto aa
	}
	hI = base.F64_convert_i32_u(tX)
	qK = 6
	Jg = *(*int32)(unsafe.Add(a, _consts[30]))
	if Jg != 0 {
		goto fY
	}
	Fn2516(m, hI, qK)
	a = m.M
aa:
	Jm = 0
	tY = *(*int32)(unsafe.Add(a, _consts[274]))
	if tY == Jm {
		goto ab
	}
	hJ = base.F64_convert_i32_u(tY)
	qP = 6
	Jn = *(*int32)(unsafe.Add(a, _consts[30]))
	if Jn != 0 {
		goto fZ
	}
	Fn2516(m, hJ, qP)
	a = m.M
ab:
	Jt = 0
	tZ = *(*int32)(unsafe.Add(a, _consts[275]))
	if tZ == Jt {
		goto ac
	}
	hK = base.F64_convert_i32_u(tZ)
	qU = 6
	Ju = *(*int32)(unsafe.Add(a, _consts[30]))
	if Ju != 0 {
		goto f0
	}
	Fn2516(m, hK, qU)
	a = m.M
ac:
	JA = 0
	t0 = *(*int32)(unsafe.Add(a, _consts[276]))
	if t0 == JA {
		goto ad
	}
	hL = base.F64_convert_i32_u(t0)
	qZ = 6
	JB = *(*int32)(unsafe.Add(a, _consts[30]))
	if JB != 0 {
		goto f1
	}
	Fn2516(m, hL, qZ)
	a = m.M
ad:
	JH = 0
	t1 = *(*int32)(unsafe.Add(a, _consts[277]))
	if t1 == JH {
		goto ae
	}
	hM = base.F64_convert_i32_u(t1)
	q4 = 6
	JI = *(*int32)(unsafe.Add(a, _consts[30]))
	if JI != 0 {
		goto f2
	}
	Fn2516(m, hM, q4)
	a = m.M
ae:
	JO = 0
	hN = *(*float64)(unsafe.Add(a, _consts[278]))
	dm = *(*int32)(unsafe.Add(a, _consts[279]))
	JP = *(*int32)(unsafe.Add(a, _consts[30]))
	if JP != 0 {
		goto f3
	}
	Fn2516(m, hN, dm)
	a = m.M
ds:
	JU = 0
	hO = *(*float64)(unsafe.Add(a, _consts[280]))
	do = *(*int32)(unsafe.Add(a, _consts[281]))
	JV = *(*int32)(unsafe.Add(a, _consts[30]))
	if JV != 0 {
		goto f4
	}
	Fn2516(m, hO, do)
	a = m.M
dt:
	J0 = 0
	hP = *(*float64)(unsafe.Add(a, _consts[282]))
	dq = *(*int32)(unsafe.Add(a, _consts[283]))
	J1 = *(*int32)(unsafe.Add(a, _consts[30]))
	if J1 != 0 {
		goto f5
	}
	Fn2516(m, hP, dq)
	a = m.M
du:
	J6 = 0
	hQ = *(*float64)(unsafe.Add(a, _consts[284]))
	ds = *(*int32)(unsafe.Add(a, _consts[285]))
	J7 = *(*int32)(unsafe.Add(a, _consts[30]))
	if J7 != 0 {
		goto f6
	}
	Fn2516(m, hQ, ds)
	a = m.M
dv:
	Kc = 0
	hR = *(*float64)(unsafe.Add(a, _consts[286]))
	du = *(*int32)(unsafe.Add(a, _consts[287]))
	Kd = *(*int32)(unsafe.Add(a, _consts[30]))
	if Kd != 0 {
		goto f7
	}
	Fn2516(m, hR, du)
	a = m.M
dw:
	Ki = 0
	hS = *(*float64)(unsafe.Add(a, _consts[288]))
	dw = *(*int32)(unsafe.Add(a, _consts[289]))
	Kj = *(*int32)(unsafe.Add(a, _consts[30]))
	if Kj != 0 {
		goto f8
	}
	Fn2516(m, hS, dw)
	a = m.M
dx:
	Ko = 0
	hT = *(*float64)(unsafe.Add(a, _consts[290]))
	dy = *(*int32)(unsafe.Add(a, _consts[291]))
	Kp = *(*int32)(unsafe.Add(a, _consts[30]))
	if Kp != 0 {
		goto f9
	}
	Fn2516(m, hT, dy)
	a = m.M
dy:
	Ku = 0
	hU = *(*float64)(unsafe.Add(a, _consts[292]))
	dA = *(*int32)(unsafe.Add(a, _consts[293]))
	Kv = *(*int32)(unsafe.Add(a, _consts[30]))
	if Kv != 0 {
		goto ga
	}
	Fn2516(m, hU, dA)
	a = m.M
dz:
	KA = 0
	hV = *(*float64)(unsafe.Add(a, _consts[294]))
	dC = *(*int32)(unsafe.Add(a, _consts[295]))
	KB = *(*int32)(unsafe.Add(a, _consts[30]))
	if KB != 0 {
		goto gb
	}
	Fn2516(m, hV, dC)
	a = m.M
dA:
	return
dB:
	dE = base.I32_trunc_sat_f64_s(fk)
	if dE != 0 {
		goto gc
	}
	if b != 4 {
		goto af
	}
gc:
	rA = *(*int32)(unsafe.Add(a, _consts[6]))
	if b&-129 != 67 {
		goto gd
	}
	if uint32(dE) < uint32(rA) {
		goto af
	}
gd:
	if dE < 1 {
		goto ge
	}
	if !(uint32(dE) < uint32(rA)) {
	}
ge:
	ud = 0
	hW = *(*int32)(unsafe.Add(a, _consts[31]))
	hX = *(*int32)(unsafe.Add(a, _consts[32]))
	if hX != 16 {
		goto gf
	}
	c = hW << 4
	ue = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))) = ue
	uf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = b
	KG = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = fk
	*(*int32)(unsafe.Add(a, _consts[31])) = (hW + 1) & 15
	Fn2516(m, KG, uf)
	a = m.M
	goto bV
af:
	goto bV
gf:
	ug = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = hX + 1
	hY = (hW + hX) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[33]))) = ug
	*(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[34]))) = b
	*(*float64)(unsafe.Add(a, uint32(hY)+uint32(_consts[35]))) = fk
	goto af
dC:
	h0 = base.I32_trunc_sat_f64_s(fl)
	if h0 != 0 {
		goto gg
	}
gh:
	goto a
gg:
	uj = *(*int32)(unsafe.Add(a, _consts[6]))
	if h0 < 1 {
		goto gi
	}
	if !(uint32(h0) < uint32(uj)) {
	}
gi:
	uk = 0
	h1 = *(*int32)(unsafe.Add(a, _consts[31]))
	h2 = *(*int32)(unsafe.Add(a, _consts[32]))
	if h2 == 16 {
		d = h1 << 4
		ul = 0
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33]))) = ul
		um = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[34])))
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[34]))) = hZ
		KH = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[35])))
		*(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[35]))) = fl
		*(*int32)(unsafe.Add(a, _consts[31])) = (h1 + 1) & 15
		Fn2516(m, KH, um)
		a = m.M
		goto a
	}
	un = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = h2 + 1
	h3 = (h1 + h2) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[33]))) = un
	*(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[34]))) = hZ
	*(*float64)(unsafe.Add(a, uint32(h3)+uint32(_consts[35]))) = fl
	goto gh
dD:
	dF = base.I32_trunc_sat_f64_s(fm)
	if dF != 0 {
		goto gj
	}
	if e != 4 {
		goto ag
	}
gj:
	rC = *(*int32)(unsafe.Add(a, _consts[6]))
	if e&-129 != 67 {
		goto gk
	}
	if uint32(dF) < uint32(rC) {
		goto ag
	}
gk:
	if dF < 1 {
		goto gl
	}
	if !(uint32(dF) < uint32(rC)) {
	}
gl:
	uq = 0
	h4 = *(*int32)(unsafe.Add(a, _consts[31]))
	h5 = *(*int32)(unsafe.Add(a, _consts[32]))
	if h5 != 16 {
		goto gm
	}
	f = h4 << 4
	ur = 0
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[33]))) = ur
	us = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[34]))) = e
	KI = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[35]))) = fm
	*(*int32)(unsafe.Add(a, _consts[31])) = (h4 + 1) & 15
	Fn2516(m, KI, us)
	a = m.M
	goto bW
ag:
	goto bW
gm:
	ut = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = h5 + 1
	h6 = (h4 + h5) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[33]))) = ut
	*(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[34]))) = e
	*(*float64)(unsafe.Add(a, uint32(h6)+uint32(_consts[35]))) = fm
	goto ag
dE:
	dG = base.I32_trunc_sat_f64_s(fn)
	if dG != 0 {
		goto gn
	}
	if g != 4 {
		goto ah
	}
gn:
	rD = *(*int32)(unsafe.Add(a, _consts[6]))
	if g&-129 != 67 {
		goto gp
	}
	if uint32(dG) < uint32(rD) {
		goto ah
	}
gp:
	if dG < 1 {
		goto gq
	}
	if !(uint32(dG) < uint32(rD)) {
	}
gq:
	uw = 0
	h7 = *(*int32)(unsafe.Add(a, _consts[31]))
	h8 = *(*int32)(unsafe.Add(a, _consts[32]))
	if h8 != 16 {
		goto gr
	}
	h = h7 << 4
	ux = 0
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[33]))) = ux
	uy = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[34]))) = g
	KJ = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[35]))) = fn
	*(*int32)(unsafe.Add(a, _consts[31])) = (h7 + 1) & 15
	Fn2516(m, KJ, uy)
	a = m.M
	goto bX
ah:
	goto bX
gr:
	uz = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = h8 + 1
	h9 = (h7 + h8) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[33]))) = uz
	*(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[34]))) = g
	*(*float64)(unsafe.Add(a, uint32(h9)+uint32(_consts[35]))) = fn
	goto ah
dF:
	dH = base.I32_trunc_sat_f64_s(fo)
	if dH != 0 {
		goto gs
	}
	if i != 4 {
		goto ai
	}
gs:
	rE = *(*int32)(unsafe.Add(a, _consts[6]))
	if i&-129 != 67 {
		goto gt
	}
	if uint32(dH) < uint32(rE) {
		goto ai
	}
gt:
	if dH < 1 {
		goto gu
	}
	if !(uint32(dH) < uint32(rE)) {
	}
gu:
	uC = 0
	ia = *(*int32)(unsafe.Add(a, _consts[31]))
	ib = *(*int32)(unsafe.Add(a, _consts[32]))
	if ib != 16 {
		goto gv
	}
	j = ia << 4
	uD = 0
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[33]))) = uD
	uE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[34]))) = i
	KK = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[35]))) = fo
	*(*int32)(unsafe.Add(a, _consts[31])) = (ia + 1) & 15
	Fn2516(m, KK, uE)
	a = m.M
	goto bY
ai:
	goto bY
gv:
	uF = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = ib + 1
	ic = (ia + ib) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[33]))) = uF
	*(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[34]))) = i
	*(*float64)(unsafe.Add(a, uint32(ic)+uint32(_consts[35]))) = fo
	goto ai
dG:
	ie = base.I32_trunc_sat_f64_s(fp)
	if ie != 0 {
		goto gw
	}
gx:
	goto b
gw:
	uI = *(*int32)(unsafe.Add(a, _consts[6]))
	if ie < 1 {
		goto gy
	}
	if !(uint32(ie) < uint32(uI)) {
	}
gy:
	uJ = 0
	ig = *(*int32)(unsafe.Add(a, _consts[31]))
	ih = *(*int32)(unsafe.Add(a, _consts[32]))
	if ih == 16 {
		k = ig << 4
		uK = 0
		*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[33]))) = uK
		uL = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[34])))
		*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[34]))) = id
		KL = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[35])))
		*(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[35]))) = fp
		*(*int32)(unsafe.Add(a, _consts[31])) = (ig + 1) & 15
		Fn2516(m, KL, uL)
		a = m.M
		goto b
	}
	uM = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = ih + 1
	ii = (ig + ih) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[33]))) = uM
	*(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[34]))) = id
	*(*float64)(unsafe.Add(a, uint32(ii)+uint32(_consts[35]))) = fp
	goto gx
dH:
	dI = base.I32_trunc_sat_f64_s(fq)
	if dI != 0 {
		goto gz
	}
	if l != 4 {
		goto aj
	}
gz:
	rG = *(*int32)(unsafe.Add(a, _consts[6]))
	if l&-129 != 67 {
		goto gA
	}
	if uint32(dI) < uint32(rG) {
		goto aj
	}
gA:
	if dI < 1 {
		goto gB
	}
	if !(uint32(dI) < uint32(rG)) {
	}
gB:
	uP = 0
	ij = *(*int32)(unsafe.Add(a, _consts[31]))
	ik = *(*int32)(unsafe.Add(a, _consts[32]))
	if ik != 16 {
		goto gC
	}
	n = ij << 4
	uQ = 0
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[33]))) = uQ
	uR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[34]))) = l
	KM = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[35]))) = fq
	*(*int32)(unsafe.Add(a, _consts[31])) = (ij + 1) & 15
	Fn2516(m, KM, uR)
	a = m.M
	goto bZ
aj:
	goto bZ
gC:
	uS = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = ik + 1
	il = (ij + ik) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[33]))) = uS
	*(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[34]))) = l
	*(*float64)(unsafe.Add(a, uint32(il)+uint32(_consts[35]))) = fq
	goto aj
dI:
	dJ = base.I32_trunc_sat_f64_s(fr)
	if dJ != 0 {
		goto gD
	}
	if o != 4 {
		goto ak
	}
gD:
	rH = *(*int32)(unsafe.Add(a, _consts[6]))
	if o&-129 != 67 {
		goto gE
	}
	if uint32(dJ) < uint32(rH) {
		goto ak
	}
gE:
	if dJ < 1 {
		goto gF
	}
	if !(uint32(dJ) < uint32(rH)) {
	}
gF:
	uV = 0
	im = *(*int32)(unsafe.Add(a, _consts[31]))
	in = *(*int32)(unsafe.Add(a, _consts[32]))
	if in != 16 {
		goto gG
	}
	p = im << 4
	uW = 0
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[33]))) = uW
	uX = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[34]))) = o
	KN = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[35]))) = fr
	*(*int32)(unsafe.Add(a, _consts[31])) = (im + 1) & 15
	Fn2516(m, KN, uX)
	a = m.M
	goto b0
ak:
	goto b0
gG:
	uY = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = in + 1
	io = (im + in) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[33]))) = uY
	*(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[34]))) = o
	*(*float64)(unsafe.Add(a, uint32(io)+uint32(_consts[35]))) = fr
	goto ak
dJ:
	dK = base.I32_trunc_sat_f64_s(fs)
	if dK != 0 {
		goto gH
	}
	if q != 4 {
		goto al
	}
gH:
	rI = *(*int32)(unsafe.Add(a, _consts[6]))
	if q&-129 != 67 {
		goto gI
	}
	if uint32(dK) < uint32(rI) {
		goto al
	}
gI:
	if dK < 1 {
		goto gJ
	}
	if !(uint32(dK) < uint32(rI)) {
	}
gJ:
	u1 = 0
	ip = *(*int32)(unsafe.Add(a, _consts[31]))
	iq = *(*int32)(unsafe.Add(a, _consts[32]))
	if iq != 16 {
		goto gK
	}
	r = ip << 4
	u2 = 0
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[33]))) = u2
	u3 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[34]))) = q
	KO = *(*float64)(unsafe.Add(a, uint32(r)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(r)+uint32(_consts[35]))) = fs
	*(*int32)(unsafe.Add(a, _consts[31])) = (ip + 1) & 15
	Fn2516(m, KO, u3)
	a = m.M
	goto b1
al:
	goto b1
gK:
	u4 = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = iq + 1
	ir = (ip + iq) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[33]))) = u4
	*(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[34]))) = q
	*(*float64)(unsafe.Add(a, uint32(ir)+uint32(_consts[35]))) = fs
	goto al
dK:
	dL = base.I32_trunc_sat_f64_s(ft)
	if dL != 0 {
		goto gL
	}
	if s != 4 {
		goto am
	}
gL:
	rJ = *(*int32)(unsafe.Add(a, _consts[6]))
	if s&-129 != 67 {
		goto gM
	}
	if uint32(dL) < uint32(rJ) {
		goto am
	}
gM:
	if dL < 1 {
		goto gN
	}
	if !(uint32(dL) < uint32(rJ)) {
	}
gN:
	u7 = 0
	is = *(*int32)(unsafe.Add(a, _consts[31]))
	it = *(*int32)(unsafe.Add(a, _consts[32]))
	if it != 16 {
		goto gO
	}
	t = is << 4
	u8 = 0
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[33]))) = u8
	u9 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[34]))) = s
	KP = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[35]))) = ft
	*(*int32)(unsafe.Add(a, _consts[31])) = (is + 1) & 15
	Fn2516(m, KP, u9)
	a = m.M
	goto b2
am:
	goto b2
gO:
	va = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = it + 1
	iu = (is + it) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[33]))) = va
	*(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[34]))) = s
	*(*float64)(unsafe.Add(a, uint32(iu)+uint32(_consts[35]))) = ft
	goto am
dL:
	dM = base.I32_trunc_sat_f64_s(fu)
	if dM != 0 {
		goto gP
	}
	if u != 4 {
		goto an
	}
gP:
	rK = *(*int32)(unsafe.Add(a, _consts[6]))
	if u&-129 != 67 {
		goto gQ
	}
	if uint32(dM) < uint32(rK) {
		goto an
	}
gQ:
	if dM < 1 {
		goto gR
	}
	if !(uint32(dM) < uint32(rK)) {
	}
gR:
	vd = 0
	iv = *(*int32)(unsafe.Add(a, _consts[31]))
	iw = *(*int32)(unsafe.Add(a, _consts[32]))
	if iw != 16 {
		goto gS
	}
	v = iv << 4
	ve = 0
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[33]))) = ve
	vf = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[34]))) = u
	KQ = *(*float64)(unsafe.Add(a, uint32(v)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(v)+uint32(_consts[35]))) = fu
	*(*int32)(unsafe.Add(a, _consts[31])) = (iv + 1) & 15
	Fn2516(m, KQ, vf)
	a = m.M
	goto b3
an:
	goto b3
gS:
	vg = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = iw + 1
	ix = (iv + iw) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[33]))) = vg
	*(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[34]))) = u
	*(*float64)(unsafe.Add(a, uint32(ix)+uint32(_consts[35]))) = fu
	goto an
dM:
	dN = base.I32_trunc_sat_f64_s(fv)
	if dN != 0 {
		goto gT
	}
	if w != 4 {
		goto ao
	}
gT:
	rL = *(*int32)(unsafe.Add(a, _consts[6]))
	if w&-129 != 67 {
		goto gU
	}
	if uint32(dN) < uint32(rL) {
		goto ao
	}
gU:
	if dN < 1 {
		goto gV
	}
	if !(uint32(dN) < uint32(rL)) {
	}
gV:
	vj = 0
	iy = *(*int32)(unsafe.Add(a, _consts[31]))
	iz = *(*int32)(unsafe.Add(a, _consts[32]))
	if iz != 16 {
		goto gW
	}
	x = iy << 4
	vk = 0
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[33]))) = vk
	vl = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[34]))) = w
	KR = *(*float64)(unsafe.Add(a, uint32(x)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(x)+uint32(_consts[35]))) = fv
	*(*int32)(unsafe.Add(a, _consts[31])) = (iy + 1) & 15
	Fn2516(m, KR, vl)
	a = m.M
	goto b4
ao:
	goto b4
gW:
	vm = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = iz + 1
	iA = (iy + iz) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[33]))) = vm
	*(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[34]))) = w
	*(*float64)(unsafe.Add(a, uint32(iA)+uint32(_consts[35]))) = fv
	goto ao
dN:
	dO = base.I32_trunc_sat_f64_s(fw)
	if dO != 0 {
		goto gX
	}
	if y != 4 {
		goto ap
	}
gX:
	rM = *(*int32)(unsafe.Add(a, _consts[6]))
	if y&-129 != 67 {
		goto gY
	}
	if uint32(dO) < uint32(rM) {
		goto ap
	}
gY:
	if dO < 1 {
		goto gZ
	}
	if !(uint32(dO) < uint32(rM)) {
	}
gZ:
	vp = 0
	iB = *(*int32)(unsafe.Add(a, _consts[31]))
	iC = *(*int32)(unsafe.Add(a, _consts[32]))
	if iC != 16 {
		goto g0
	}
	z = iB << 4
	vq = 0
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[33]))) = vq
	vr = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[34]))) = y
	KS = *(*float64)(unsafe.Add(a, uint32(z)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(z)+uint32(_consts[35]))) = fw
	*(*int32)(unsafe.Add(a, _consts[31])) = (iB + 1) & 15
	Fn2516(m, KS, vr)
	a = m.M
	goto b5
ap:
	goto b5
g0:
	vs = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = iC + 1
	iD = (iB + iC) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[33]))) = vs
	*(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[34]))) = y
	*(*float64)(unsafe.Add(a, uint32(iD)+uint32(_consts[35]))) = fw
	goto ap
dO:
	dP = base.I32_trunc_sat_f64_s(fx)
	if dP != 0 {
		goto g1
	}
	if A != 4 {
		goto aq
	}
g1:
	rN = *(*int32)(unsafe.Add(a, _consts[6]))
	if A&-129 != 67 {
		goto g2
	}
	if uint32(dP) < uint32(rN) {
		goto aq
	}
g2:
	if dP < 1 {
		goto g3
	}
	if !(uint32(dP) < uint32(rN)) {
	}
g3:
	vv = 0
	iE = *(*int32)(unsafe.Add(a, _consts[31]))
	iF = *(*int32)(unsafe.Add(a, _consts[32]))
	if iF != 16 {
		goto g4
	}
	B = iE << 4
	vw = 0
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[33]))) = vw
	vx = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[34]))) = A
	KT = *(*float64)(unsafe.Add(a, uint32(B)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(B)+uint32(_consts[35]))) = fx
	*(*int32)(unsafe.Add(a, _consts[31])) = (iE + 1) & 15
	Fn2516(m, KT, vx)
	a = m.M
	goto b6
aq:
	goto b6
g4:
	vy = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = iF + 1
	iG = (iE + iF) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[33]))) = vy
	*(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[34]))) = A
	*(*float64)(unsafe.Add(a, uint32(iG)+uint32(_consts[35]))) = fx
	goto aq
dP:
	dQ = base.I32_trunc_sat_f64_s(fy)
	if dQ != 0 {
		goto g5
	}
	if C != 4 {
		goto ar
	}
g5:
	rO = *(*int32)(unsafe.Add(a, _consts[6]))
	if C&-129 != 67 {
		goto g6
	}
	if uint32(dQ) < uint32(rO) {
		goto ar
	}
g6:
	if dQ < 1 {
		goto g7
	}
	if !(uint32(dQ) < uint32(rO)) {
	}
g7:
	vB = 0
	iH = *(*int32)(unsafe.Add(a, _consts[31]))
	iI = *(*int32)(unsafe.Add(a, _consts[32]))
	if iI != 16 {
		goto g8
	}
	D = iH << 4
	vC = 0
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[33]))) = vC
	vD = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[34]))) = C
	KU = *(*float64)(unsafe.Add(a, uint32(D)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(D)+uint32(_consts[35]))) = fy
	*(*int32)(unsafe.Add(a, _consts[31])) = (iH + 1) & 15
	Fn2516(m, KU, vD)
	a = m.M
	goto b7
ar:
	goto b7
g8:
	vE = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = iI + 1
	iJ = (iH + iI) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[33]))) = vE
	*(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[34]))) = C
	*(*float64)(unsafe.Add(a, uint32(iJ)+uint32(_consts[35]))) = fy
	goto ar
dQ:
	dR = base.I32_trunc_sat_f64_s(fz)
	if dR != 0 {
		goto g9
	}
	if E != 4 {
		goto as
	}
g9:
	rP = *(*int32)(unsafe.Add(a, _consts[6]))
	if E&-129 != 67 {
		goto ha
	}
	if uint32(dR) < uint32(rP) {
		goto as
	}
ha:
	if dR < 1 {
		goto hb
	}
	if !(uint32(dR) < uint32(rP)) {
	}
hb:
	vH = 0
	iK = *(*int32)(unsafe.Add(a, _consts[31]))
	iL = *(*int32)(unsafe.Add(a, _consts[32]))
	if iL != 16 {
		goto hc
	}
	F = iK << 4
	vI = 0
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[33]))) = vI
	vJ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[34]))) = E
	KV = *(*float64)(unsafe.Add(a, uint32(F)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(F)+uint32(_consts[35]))) = fz
	*(*int32)(unsafe.Add(a, _consts[31])) = (iK + 1) & 15
	Fn2516(m, KV, vJ)
	a = m.M
	goto b8
as:
	goto b8
hc:
	vK = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = iL + 1
	iM = (iK + iL) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[33]))) = vK
	*(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[34]))) = E
	*(*float64)(unsafe.Add(a, uint32(iM)+uint32(_consts[35]))) = fz
	goto as
dR:
	dS = base.I32_trunc_sat_f64_s(fA)
	if dS != 0 {
		goto hd
	}
	if G != 4 {
		goto at
	}
hd:
	rQ = *(*int32)(unsafe.Add(a, _consts[6]))
	if G&-129 != 67 {
		goto he
	}
	if uint32(dS) < uint32(rQ) {
		goto at
	}
he:
	if dS < 1 {
		goto hf
	}
	if !(uint32(dS) < uint32(rQ)) {
	}
hf:
	vN = 0
	iN = *(*int32)(unsafe.Add(a, _consts[31]))
	iO = *(*int32)(unsafe.Add(a, _consts[32]))
	if iO != 16 {
		goto hg
	}
	H = iN << 4
	vO = 0
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[33]))) = vO
	vP = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[34]))) = G
	KW = *(*float64)(unsafe.Add(a, uint32(H)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(H)+uint32(_consts[35]))) = fA
	*(*int32)(unsafe.Add(a, _consts[31])) = (iN + 1) & 15
	Fn2516(m, KW, vP)
	a = m.M
	goto b9
at:
	goto b9
hg:
	vQ = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = iO + 1
	iP = (iN + iO) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[33]))) = vQ
	*(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[34]))) = G
	*(*float64)(unsafe.Add(a, uint32(iP)+uint32(_consts[35]))) = fA
	goto at
dS:
	dT = base.I32_trunc_sat_f64_s(fB)
	if dT != 0 {
		goto hh
	}
	if I != 4 {
		goto au
	}
hh:
	rR = *(*int32)(unsafe.Add(a, _consts[6]))
	if I&-129 != 67 {
		goto hi
	}
	if uint32(dT) < uint32(rR) {
		goto au
	}
hi:
	if dT < 1 {
		goto hj
	}
	if !(uint32(dT) < uint32(rR)) {
	}
hj:
	vT = 0
	iQ = *(*int32)(unsafe.Add(a, _consts[31]))
	iR = *(*int32)(unsafe.Add(a, _consts[32]))
	if iR != 16 {
		goto hk
	}
	J = iQ << 4
	vU = 0
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[33]))) = vU
	vV = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[34]))) = I
	KX = *(*float64)(unsafe.Add(a, uint32(J)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(J)+uint32(_consts[35]))) = fB
	*(*int32)(unsafe.Add(a, _consts[31])) = (iQ + 1) & 15
	Fn2516(m, KX, vV)
	a = m.M
	goto ca
au:
	goto ca
hk:
	vW = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = iR + 1
	iS = (iQ + iR) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[33]))) = vW
	*(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[34]))) = I
	*(*float64)(unsafe.Add(a, uint32(iS)+uint32(_consts[35]))) = fB
	goto au
dT:
	dU = base.I32_trunc_sat_f64_s(fC)
	if dU != 0 {
		goto hl
	}
	if K != 4 {
		goto av
	}
hl:
	rS = *(*int32)(unsafe.Add(a, _consts[6]))
	if K&-129 != 67 {
		goto hm
	}
	if uint32(dU) < uint32(rS) {
		goto av
	}
hm:
	if dU < 1 {
		goto hn
	}
	if !(uint32(dU) < uint32(rS)) {
	}
hn:
	vZ = 0
	iT = *(*int32)(unsafe.Add(a, _consts[31]))
	iU = *(*int32)(unsafe.Add(a, _consts[32]))
	if iU != 16 {
		goto ho
	}
	L = iT << 4
	v0 = 0
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[33]))) = v0
	v1 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[34]))) = K
	KY = *(*float64)(unsafe.Add(a, uint32(L)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(L)+uint32(_consts[35]))) = fC
	*(*int32)(unsafe.Add(a, _consts[31])) = (iT + 1) & 15
	Fn2516(m, KY, v1)
	a = m.M
	goto cb
av:
	goto cb
ho:
	v2 = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = iU + 1
	iV = (iT + iU) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[33]))) = v2
	*(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[34]))) = K
	*(*float64)(unsafe.Add(a, uint32(iV)+uint32(_consts[35]))) = fC
	goto av
dU:
	dV = base.I32_trunc_sat_f64_s(fD)
	if dV != 0 {
		goto hp
	}
	if N != 4 {
		goto aw
	}
hp:
	rT = *(*int32)(unsafe.Add(a, _consts[6]))
	if N&-129 != 67 {
		goto hq
	}
	if uint32(dV) < uint32(rT) {
		goto aw
	}
hq:
	if dV < 1 {
		goto hr
	}
	if !(uint32(dV) < uint32(rT)) {
	}
hr:
	v5 = 0
	iW = *(*int32)(unsafe.Add(a, _consts[31]))
	iX = *(*int32)(unsafe.Add(a, _consts[32]))
	if iX != 16 {
		goto hs
	}
	O = iW << 4
	v6 = 0
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[33]))) = v6
	v7 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[34]))) = N
	KZ = *(*float64)(unsafe.Add(a, uint32(O)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(O)+uint32(_consts[35]))) = fD
	*(*int32)(unsafe.Add(a, _consts[31])) = (iW + 1) & 15
	Fn2516(m, KZ, v7)
	a = m.M
	goto cc
aw:
	goto cc
hs:
	v8 = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = iX + 1
	iY = (iW + iX) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[33]))) = v8
	*(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[34]))) = N
	*(*float64)(unsafe.Add(a, uint32(iY)+uint32(_consts[35]))) = fD
	goto aw
dV:
	dW = base.I32_trunc_sat_f64_s(fE)
	if dW != 0 {
		goto ht
	}
	if P != 4 {
		goto ax
	}
ht:
	rU = *(*int32)(unsafe.Add(a, _consts[6]))
	if P&-129 != 67 {
		goto hu
	}
	if uint32(dW) < uint32(rU) {
		goto ax
	}
hu:
	if dW < 1 {
		goto hv
	}
	if !(uint32(dW) < uint32(rU)) {
	}
hv:
	wb = 0
	iZ = *(*int32)(unsafe.Add(a, _consts[31]))
	i0 = *(*int32)(unsafe.Add(a, _consts[32]))
	if i0 != 16 {
		goto hw
	}
	Q = iZ << 4
	wc = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[33]))) = wc
	wd = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[34]))) = P
	K0 = *(*float64)(unsafe.Add(a, uint32(Q)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(Q)+uint32(_consts[35]))) = fE
	*(*int32)(unsafe.Add(a, _consts[31])) = (iZ + 1) & 15
	Fn2516(m, K0, wd)
	a = m.M
	goto cd
ax:
	goto cd
hw:
	we = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = i0 + 1
	i1 = (iZ + i0) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[33]))) = we
	*(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[34]))) = P
	*(*float64)(unsafe.Add(a, uint32(i1)+uint32(_consts[35]))) = fE
	goto ax
dW:
	dX = base.I32_trunc_sat_f64_s(fF)
	if dX != 0 {
		goto hx
	}
	if R != 4 {
		goto ay
	}
hx:
	rV = *(*int32)(unsafe.Add(a, _consts[6]))
	if R&-129 != 67 {
		goto hy
	}
	if uint32(dX) < uint32(rV) {
		goto ay
	}
hy:
	if dX < 1 {
		goto hz
	}
	if !(uint32(dX) < uint32(rV)) {
	}
hz:
	wh = 0
	i2 = *(*int32)(unsafe.Add(a, _consts[31]))
	i3 = *(*int32)(unsafe.Add(a, _consts[32]))
	if i3 != 16 {
		goto hA
	}
	S = i2 << 4
	wi = 0
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[33]))) = wi
	wj = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[34]))) = R
	K1 = *(*float64)(unsafe.Add(a, uint32(S)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(S)+uint32(_consts[35]))) = fF
	*(*int32)(unsafe.Add(a, _consts[31])) = (i2 + 1) & 15
	Fn2516(m, K1, wj)
	a = m.M
	goto ce
ay:
	goto ce
hA:
	wk = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = i3 + 1
	i4 = (i2 + i3) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[33]))) = wk
	*(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[34]))) = R
	*(*float64)(unsafe.Add(a, uint32(i4)+uint32(_consts[35]))) = fF
	goto ay
dX:
	dY = base.I32_trunc_sat_f64_s(fG)
	if dY != 0 {
		goto hB
	}
	if T != 4 {
		goto az
	}
hB:
	rW = *(*int32)(unsafe.Add(a, _consts[6]))
	if T&-129 != 67 {
		goto hC
	}
	if uint32(dY) < uint32(rW) {
		goto az
	}
hC:
	if dY < 1 {
		goto hD
	}
	if !(uint32(dY) < uint32(rW)) {
	}
hD:
	wn = 0
	i5 = *(*int32)(unsafe.Add(a, _consts[31]))
	i6 = *(*int32)(unsafe.Add(a, _consts[32]))
	if i6 != 16 {
		goto hE
	}
	U = i5 << 4
	wo = 0
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[33]))) = wo
	wp = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[34]))) = T
	K2 = *(*float64)(unsafe.Add(a, uint32(U)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(U)+uint32(_consts[35]))) = fG
	*(*int32)(unsafe.Add(a, _consts[31])) = (i5 + 1) & 15
	Fn2516(m, K2, wp)
	a = m.M
	goto cf
az:
	goto cf
hE:
	wq = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = i6 + 1
	i7 = (i5 + i6) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[33]))) = wq
	*(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[34]))) = T
	*(*float64)(unsafe.Add(a, uint32(i7)+uint32(_consts[35]))) = fG
	goto az
dY:
	dZ = base.I32_trunc_sat_f64_s(fH)
	if dZ != 0 {
		goto hF
	}
	if V != 4 {
		goto aA
	}
hF:
	rX = *(*int32)(unsafe.Add(a, _consts[6]))
	if V&-129 != 67 {
		goto hG
	}
	if uint32(dZ) < uint32(rX) {
		goto aA
	}
hG:
	if dZ < 1 {
		goto hH
	}
	if !(uint32(dZ) < uint32(rX)) {
	}
hH:
	wt = 0
	i8 = *(*int32)(unsafe.Add(a, _consts[31]))
	i9 = *(*int32)(unsafe.Add(a, _consts[32]))
	if i9 != 16 {
		goto hI
	}
	W = i8 << 4
	wu = 0
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[33]))) = wu
	wv = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[34]))) = V
	K3 = *(*float64)(unsafe.Add(a, uint32(W)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(W)+uint32(_consts[35]))) = fH
	*(*int32)(unsafe.Add(a, _consts[31])) = (i8 + 1) & 15
	Fn2516(m, K3, wv)
	a = m.M
	goto cg
aA:
	goto cg
hI:
	ww = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = i9 + 1
	ja = (i8 + i9) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[33]))) = ww
	*(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[34]))) = V
	*(*float64)(unsafe.Add(a, uint32(ja)+uint32(_consts[35]))) = fH
	goto aA
dZ:
	d0 = base.I32_trunc_sat_f64_s(fI)
	if d0 != 0 {
		goto hJ
	}
	if X != 4 {
		goto aB
	}
hJ:
	rY = *(*int32)(unsafe.Add(a, _consts[6]))
	if X&-129 != 67 {
		goto hK
	}
	if uint32(d0) < uint32(rY) {
		goto aB
	}
hK:
	if d0 < 1 {
		goto hL
	}
	if !(uint32(d0) < uint32(rY)) {
	}
hL:
	wz = 0
	jb = *(*int32)(unsafe.Add(a, _consts[31]))
	jc = *(*int32)(unsafe.Add(a, _consts[32]))
	if jc != 16 {
		goto hM
	}
	Y = jb << 4
	wA = 0
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[33]))) = wA
	wB = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[34]))) = X
	K4 = *(*float64)(unsafe.Add(a, uint32(Y)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(Y)+uint32(_consts[35]))) = fI
	*(*int32)(unsafe.Add(a, _consts[31])) = (jb + 1) & 15
	Fn2516(m, K4, wB)
	a = m.M
	goto ch
aB:
	goto ch
hM:
	wC = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = jc + 1
	jd = (jb + jc) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[33]))) = wC
	*(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[34]))) = X
	*(*float64)(unsafe.Add(a, uint32(jd)+uint32(_consts[35]))) = fI
	goto aB
d0:
	d1 = base.I32_trunc_sat_f64_s(fJ)
	if d1 != 0 {
		goto hN
	}
	if Z != 4 {
		goto aC
	}
hN:
	rZ = *(*int32)(unsafe.Add(a, _consts[6]))
	if Z&-129 != 67 {
		goto hO
	}
	if uint32(d1) < uint32(rZ) {
		goto aC
	}
hO:
	if d1 < 1 {
		goto hP
	}
	if !(uint32(d1) < uint32(rZ)) {
	}
hP:
	wF = 0
	je = *(*int32)(unsafe.Add(a, _consts[31]))
	jf = *(*int32)(unsafe.Add(a, _consts[32]))
	if jf != 16 {
		goto hQ
	}
	aa = je << 4
	wG = 0
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[33]))) = wG
	wH = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[34]))) = Z
	K5 = *(*float64)(unsafe.Add(a, uint32(aa)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(aa)+uint32(_consts[35]))) = fJ
	*(*int32)(unsafe.Add(a, _consts[31])) = (je + 1) & 15
	Fn2516(m, K5, wH)
	a = m.M
	goto ci
aC:
	goto ci
hQ:
	wI = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = jf + 1
	jg = (je + jf) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[33]))) = wI
	*(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[34]))) = Z
	*(*float64)(unsafe.Add(a, uint32(jg)+uint32(_consts[35]))) = fJ
	goto aC
d1:
	d2 = base.I32_trunc_sat_f64_s(fK)
	if d2 != 0 {
		goto hR
	}
	if ab != 4 {
		goto aD
	}
hR:
	r0 = *(*int32)(unsafe.Add(a, _consts[6]))
	if ab&-129 != 67 {
		goto hS
	}
	if uint32(d2) < uint32(r0) {
		goto aD
	}
hS:
	if d2 < 1 {
		goto hT
	}
	if !(uint32(d2) < uint32(r0)) {
	}
hT:
	wL = 0
	jh = *(*int32)(unsafe.Add(a, _consts[31]))
	ji = *(*int32)(unsafe.Add(a, _consts[32]))
	if ji != 16 {
		goto hU
	}
	ac = jh << 4
	wM = 0
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[33]))) = wM
	wN = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[34]))) = ab
	K6 = *(*float64)(unsafe.Add(a, uint32(ac)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(ac)+uint32(_consts[35]))) = fK
	*(*int32)(unsafe.Add(a, _consts[31])) = (jh + 1) & 15
	Fn2516(m, K6, wN)
	a = m.M
	goto cj
aD:
	goto cj
hU:
	wO = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = ji + 1
	jj = (jh + ji) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[33]))) = wO
	*(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[34]))) = ab
	*(*float64)(unsafe.Add(a, uint32(jj)+uint32(_consts[35]))) = fK
	goto aD
d2:
	d3 = base.I32_trunc_sat_f64_s(fL)
	if d3 != 0 {
		goto hV
	}
	if ad != 4 {
		goto aE
	}
hV:
	r1 = *(*int32)(unsafe.Add(a, _consts[6]))
	if ad&-129 != 67 {
		goto hW
	}
	if uint32(d3) < uint32(r1) {
		goto aE
	}
hW:
	if d3 < 1 {
		goto hX
	}
	if !(uint32(d3) < uint32(r1)) {
	}
hX:
	wR = 0
	jk = *(*int32)(unsafe.Add(a, _consts[31]))
	jl = *(*int32)(unsafe.Add(a, _consts[32]))
	if jl != 16 {
		goto hY
	}
	ae = jk << 4
	wS = 0
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[33]))) = wS
	wT = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[34]))) = ad
	K7 = *(*float64)(unsafe.Add(a, uint32(ae)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(ae)+uint32(_consts[35]))) = fL
	*(*int32)(unsafe.Add(a, _consts[31])) = (jk + 1) & 15
	Fn2516(m, K7, wT)
	a = m.M
	goto ck
aE:
	goto ck
hY:
	wU = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = jl + 1
	jm = (jk + jl) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[33]))) = wU
	*(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[34]))) = ad
	*(*float64)(unsafe.Add(a, uint32(jm)+uint32(_consts[35]))) = fL
	goto aE
d3:
	d4 = base.I32_trunc_sat_f64_s(fM)
	if d4 != 0 {
		goto hZ
	}
	if af != 4 {
		goto aF
	}
hZ:
	r2 = *(*int32)(unsafe.Add(a, _consts[6]))
	if af&-129 != 67 {
		goto h0
	}
	if uint32(d4) < uint32(r2) {
		goto aF
	}
h0:
	if d4 < 1 {
		goto h1
	}
	if !(uint32(d4) < uint32(r2)) {
	}
h1:
	wX = 0
	jn = *(*int32)(unsafe.Add(a, _consts[31]))
	jo = *(*int32)(unsafe.Add(a, _consts[32]))
	if jo != 16 {
		goto h2
	}
	ag = jn << 4
	wY = 0
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[33]))) = wY
	wZ = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[34]))) = af
	K8 = *(*float64)(unsafe.Add(a, uint32(ag)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(ag)+uint32(_consts[35]))) = fM
	*(*int32)(unsafe.Add(a, _consts[31])) = (jn + 1) & 15
	Fn2516(m, K8, wZ)
	a = m.M
	goto cl
aF:
	goto cl
h2:
	w0 = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = jo + 1
	jp = (jn + jo) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[33]))) = w0
	*(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[34]))) = af
	*(*float64)(unsafe.Add(a, uint32(jp)+uint32(_consts[35]))) = fM
	goto aF
d4:
	d5 = base.I32_trunc_sat_f64_s(fN)
	if d5 != 0 {
		goto h3
	}
	if ah != 4 {
		goto aG
	}
h3:
	r3 = *(*int32)(unsafe.Add(a, _consts[6]))
	if ah&-129 != 67 {
		goto h4
	}
	if uint32(d5) < uint32(r3) {
		goto aG
	}
h4:
	if d5 < 1 {
		goto h5
	}
	if !(uint32(d5) < uint32(r3)) {
	}
h5:
	w3 = 0
	jq = *(*int32)(unsafe.Add(a, _consts[31]))
	jr = *(*int32)(unsafe.Add(a, _consts[32]))
	if jr != 16 {
		goto h6
	}
	ai = jq << 4
	w4 = 0
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[33]))) = w4
	w5 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[34]))) = ah
	K9 = *(*float64)(unsafe.Add(a, uint32(ai)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(ai)+uint32(_consts[35]))) = fN
	*(*int32)(unsafe.Add(a, _consts[31])) = (jq + 1) & 15
	Fn2516(m, K9, w5)
	a = m.M
	goto cm
aG:
	goto cm
h6:
	w6 = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = jr + 1
	js = (jq + jr) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[33]))) = w6
	*(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[34]))) = ah
	*(*float64)(unsafe.Add(a, uint32(js)+uint32(_consts[35]))) = fN
	goto aG
d5:
	d6 = base.I32_trunc_sat_f64_s(fO)
	if d6 != 0 {
		goto h7
	}
	if aj != 4 {
		goto aH
	}
h7:
	r4 = *(*int32)(unsafe.Add(a, _consts[6]))
	if aj&-129 != 67 {
		goto h8
	}
	if uint32(d6) < uint32(r4) {
		goto aH
	}
h8:
	if d6 < 1 {
		goto h9
	}
	if !(uint32(d6) < uint32(r4)) {
	}
h9:
	w9 = 0
	jt = *(*int32)(unsafe.Add(a, _consts[31]))
	ju = *(*int32)(unsafe.Add(a, _consts[32]))
	if ju != 16 {
		goto ia
	}
	ak = jt << 4
	xa = 0
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[33]))) = xa
	xb = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[34]))) = aj
	La = *(*float64)(unsafe.Add(a, uint32(ak)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(ak)+uint32(_consts[35]))) = fO
	*(*int32)(unsafe.Add(a, _consts[31])) = (jt + 1) & 15
	Fn2516(m, La, xb)
	a = m.M
	goto cn
aH:
	goto cn
ia:
	xc = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = ju + 1
	jv = (jt + ju) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[33]))) = xc
	*(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[34]))) = aj
	*(*float64)(unsafe.Add(a, uint32(jv)+uint32(_consts[35]))) = fO
	goto aH
d6:
	d7 = base.I32_trunc_sat_f64_s(fP)
	if d7 != 0 {
		goto ib
	}
	if al != 4 {
		goto aI
	}
ib:
	r5 = *(*int32)(unsafe.Add(a, _consts[6]))
	if al&-129 != 67 {
		goto ic
	}
	if uint32(d7) < uint32(r5) {
		goto aI
	}
ic:
	if d7 < 1 {
		goto id
	}
	if !(uint32(d7) < uint32(r5)) {
	}
id:
	xf = 0
	jw = *(*int32)(unsafe.Add(a, _consts[31]))
	jx = *(*int32)(unsafe.Add(a, _consts[32]))
	if jx != 16 {
		goto ie
	}
	am = jw << 4
	xg = 0
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[33]))) = xg
	xh = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[34]))) = al
	Lb = *(*float64)(unsafe.Add(a, uint32(am)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(am)+uint32(_consts[35]))) = fP
	*(*int32)(unsafe.Add(a, _consts[31])) = (jw + 1) & 15
	Fn2516(m, Lb, xh)
	a = m.M
	goto co
aI:
	goto co
ie:
	xi = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = jx + 1
	jy = (jw + jx) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[33]))) = xi
	*(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[34]))) = al
	*(*float64)(unsafe.Add(a, uint32(jy)+uint32(_consts[35]))) = fP
	goto aI
d7:
	d8 = base.I32_trunc_sat_f64_s(fQ)
	if d8 != 0 {
		goto ig
	}
	if an != 4 {
		goto aJ
	}
ig:
	r6 = *(*int32)(unsafe.Add(a, _consts[6]))
	if an&-129 != 67 {
		goto ih
	}
	if uint32(d8) < uint32(r6) {
		goto aJ
	}
ih:
	if d8 < 1 {
		goto ii
	}
	if !(uint32(d8) < uint32(r6)) {
	}
ii:
	xl = 0
	jz = *(*int32)(unsafe.Add(a, _consts[31]))
	jA = *(*int32)(unsafe.Add(a, _consts[32]))
	if jA != 16 {
		goto ij
	}
	ao = jz << 4
	xm = 0
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[33]))) = xm
	xn = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[34]))) = an
	Lc = *(*float64)(unsafe.Add(a, uint32(ao)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(ao)+uint32(_consts[35]))) = fQ
	*(*int32)(unsafe.Add(a, _consts[31])) = (jz + 1) & 15
	Fn2516(m, Lc, xn)
	a = m.M
	goto cp
aJ:
	goto cp
ij:
	xo = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = jA + 1
	jB = (jz + jA) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[33]))) = xo
	*(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[34]))) = an
	*(*float64)(unsafe.Add(a, uint32(jB)+uint32(_consts[35]))) = fQ
	goto aJ
d8:
	d9 = base.I32_trunc_sat_f64_s(fR)
	if d9 != 0 {
		goto ik
	}
	if ap != 4 {
		goto aK
	}
ik:
	r7 = *(*int32)(unsafe.Add(a, _consts[6]))
	if ap&-129 != 67 {
		goto il
	}
	if uint32(d9) < uint32(r7) {
		goto aK
	}
il:
	if d9 < 1 {
		goto im
	}
	if !(uint32(d9) < uint32(r7)) {
	}
im:
	xr = 0
	jC = *(*int32)(unsafe.Add(a, _consts[31]))
	jD = *(*int32)(unsafe.Add(a, _consts[32]))
	if jD != 16 {
		goto in
	}
	aq = jC << 4
	xs = 0
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[33]))) = xs
	xt = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[34]))) = ap
	Ld = *(*float64)(unsafe.Add(a, uint32(aq)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(aq)+uint32(_consts[35]))) = fR
	*(*int32)(unsafe.Add(a, _consts[31])) = (jC + 1) & 15
	Fn2516(m, Ld, xt)
	a = m.M
	goto cq
aK:
	goto cq
in:
	xu = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = jD + 1
	jE = (jC + jD) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[33]))) = xu
	*(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[34]))) = ap
	*(*float64)(unsafe.Add(a, uint32(jE)+uint32(_consts[35]))) = fR
	goto aK
d9:
	ea = base.I32_trunc_sat_f64_s(fS)
	if ea != 0 {
		goto io
	}
	if ar != 4 {
		goto aL
	}
io:
	r8 = *(*int32)(unsafe.Add(a, _consts[6]))
	if ar&-129 != 67 {
		goto ip
	}
	if uint32(ea) < uint32(r8) {
		goto aL
	}
ip:
	if ea < 1 {
		goto iq
	}
	if !(uint32(ea) < uint32(r8)) {
	}
iq:
	xx = 0
	jF = *(*int32)(unsafe.Add(a, _consts[31]))
	jG = *(*int32)(unsafe.Add(a, _consts[32]))
	if jG != 16 {
		goto ir
	}
	as = jF << 4
	xy = 0
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[33]))) = xy
	xz = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[34]))) = ar
	Le = *(*float64)(unsafe.Add(a, uint32(as)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(as)+uint32(_consts[35]))) = fS
	*(*int32)(unsafe.Add(a, _consts[31])) = (jF + 1) & 15
	Fn2516(m, Le, xz)
	a = m.M
	goto cr
aL:
	goto cr
ir:
	xA = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = jG + 1
	jH = (jF + jG) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[33]))) = xA
	*(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[34]))) = ar
	*(*float64)(unsafe.Add(a, uint32(jH)+uint32(_consts[35]))) = fS
	goto aL
ea:
	eb = base.I32_trunc_sat_f64_s(fT)
	if eb != 0 {
		goto is
	}
	if at != 4 {
		goto aM
	}
is:
	r9 = *(*int32)(unsafe.Add(a, _consts[6]))
	if at&-129 != 67 {
		goto it
	}
	if uint32(eb) < uint32(r9) {
		goto aM
	}
it:
	if eb < 1 {
		goto iu
	}
	if !(uint32(eb) < uint32(r9)) {
	}
iu:
	xD = 0
	jI = *(*int32)(unsafe.Add(a, _consts[31]))
	jJ = *(*int32)(unsafe.Add(a, _consts[32]))
	if jJ != 16 {
		goto iv
	}
	au = jI << 4
	xE = 0
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[33]))) = xE
	xF = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[34]))) = at
	Lf = *(*float64)(unsafe.Add(a, uint32(au)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(au)+uint32(_consts[35]))) = fT
	*(*int32)(unsafe.Add(a, _consts[31])) = (jI + 1) & 15
	Fn2516(m, Lf, xF)
	a = m.M
	goto cs
aM:
	goto cs
iv:
	xG = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = jJ + 1
	jK = (jI + jJ) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[33]))) = xG
	*(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[34]))) = at
	*(*float64)(unsafe.Add(a, uint32(jK)+uint32(_consts[35]))) = fT
	goto aM
eb:
	ec = base.I32_trunc_sat_f64_s(fU)
	if ec != 0 {
		goto iw
	}
	if av != 4 {
		goto aN
	}
iw:
	sa = *(*int32)(unsafe.Add(a, _consts[6]))
	if av&-129 != 67 {
		goto ix
	}
	if uint32(ec) < uint32(sa) {
		goto aN
	}
ix:
	if ec < 1 {
		goto iy
	}
	if !(uint32(ec) < uint32(sa)) {
	}
iy:
	xJ = 0
	jL = *(*int32)(unsafe.Add(a, _consts[31]))
	jM = *(*int32)(unsafe.Add(a, _consts[32]))
	if jM != 16 {
		goto iz
	}
	aw = jL << 4
	xK = 0
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[33]))) = xK
	xL = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[34]))) = av
	Lg = *(*float64)(unsafe.Add(a, uint32(aw)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(aw)+uint32(_consts[35]))) = fU
	*(*int32)(unsafe.Add(a, _consts[31])) = (jL + 1) & 15
	Fn2516(m, Lg, xL)
	a = m.M
	goto ct
aN:
	goto ct
iz:
	xM = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = jM + 1
	jN = (jL + jM) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[33]))) = xM
	*(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[34]))) = av
	*(*float64)(unsafe.Add(a, uint32(jN)+uint32(_consts[35]))) = fU
	goto aN
ec:
	ed = base.I32_trunc_sat_f64_s(fV)
	if ed != 0 {
		goto iA
	}
	if ax != 4 {
		goto aO
	}
iA:
	sb = *(*int32)(unsafe.Add(a, _consts[6]))
	if ax&-129 != 67 {
		goto iB
	}
	if uint32(ed) < uint32(sb) {
		goto aO
	}
iB:
	if ed < 1 {
		goto iC
	}
	if !(uint32(ed) < uint32(sb)) {
	}
iC:
	xP = 0
	jO = *(*int32)(unsafe.Add(a, _consts[31]))
	jP = *(*int32)(unsafe.Add(a, _consts[32]))
	if jP != 16 {
		goto iD
	}
	ay = jO << 4
	xQ = 0
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[33]))) = xQ
	xR = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[34]))) = ax
	Lh = *(*float64)(unsafe.Add(a, uint32(ay)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(ay)+uint32(_consts[35]))) = fV
	*(*int32)(unsafe.Add(a, _consts[31])) = (jO + 1) & 15
	Fn2516(m, Lh, xR)
	a = m.M
	goto cu
aO:
	goto cu
iD:
	xS = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = jP + 1
	jQ = (jO + jP) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[33]))) = xS
	*(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[34]))) = ax
	*(*float64)(unsafe.Add(a, uint32(jQ)+uint32(_consts[35]))) = fV
	goto aO
ed:
	ee = base.I32_trunc_sat_f64_s(fW)
	if ee != 0 {
		goto iE
	}
	if az != 4 {
		goto aP
	}
iE:
	sc = *(*int32)(unsafe.Add(a, _consts[6]))
	if az&-129 != 67 {
		goto iF
	}
	if uint32(ee) < uint32(sc) {
		goto aP
	}
iF:
	if ee < 1 {
		goto iG
	}
	if !(uint32(ee) < uint32(sc)) {
	}
iG:
	xV = 0
	jR = *(*int32)(unsafe.Add(a, _consts[31]))
	jS = *(*int32)(unsafe.Add(a, _consts[32]))
	if jS != 16 {
		goto iH
	}
	aA = jR << 4
	xW = 0
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[33]))) = xW
	xX = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[34]))) = az
	Li = *(*float64)(unsafe.Add(a, uint32(aA)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(aA)+uint32(_consts[35]))) = fW
	*(*int32)(unsafe.Add(a, _consts[31])) = (jR + 1) & 15
	Fn2516(m, Li, xX)
	a = m.M
	goto cv
aP:
	goto cv
iH:
	xY = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = jS + 1
	jT = (jR + jS) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[33]))) = xY
	*(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[34]))) = az
	*(*float64)(unsafe.Add(a, uint32(jT)+uint32(_consts[35]))) = fW
	goto aP
ee:
	ef = base.I32_trunc_sat_f64_s(fX)
	if ef != 0 {
		goto iI
	}
	if aB != 4 {
		goto aQ
	}
iI:
	sd = *(*int32)(unsafe.Add(a, _consts[6]))
	if aB&-129 != 67 {
		goto iJ
	}
	if uint32(ef) < uint32(sd) {
		goto aQ
	}
iJ:
	if ef < 1 {
		goto iK
	}
	if !(uint32(ef) < uint32(sd)) {
	}
iK:
	x1 = 0
	jU = *(*int32)(unsafe.Add(a, _consts[31]))
	jV = *(*int32)(unsafe.Add(a, _consts[32]))
	if jV != 16 {
		goto iL
	}
	aC = jU << 4
	x2 = 0
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[33]))) = x2
	x3 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[34]))) = aB
	Lj = *(*float64)(unsafe.Add(a, uint32(aC)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(aC)+uint32(_consts[35]))) = fX
	*(*int32)(unsafe.Add(a, _consts[31])) = (jU + 1) & 15
	Fn2516(m, Lj, x3)
	a = m.M
	goto cw
aQ:
	goto cw
iL:
	x4 = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = jV + 1
	jW = (jU + jV) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[33]))) = x4
	*(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[34]))) = aB
	*(*float64)(unsafe.Add(a, uint32(jW)+uint32(_consts[35]))) = fX
	goto aQ
ef:
	eg = base.I32_trunc_sat_f64_s(fY)
	if eg != 0 {
		goto iM
	}
	if aD != 4 {
		goto aR
	}
iM:
	se = *(*int32)(unsafe.Add(a, _consts[6]))
	if aD&-129 != 67 {
		goto iN
	}
	if uint32(eg) < uint32(se) {
		goto aR
	}
iN:
	if eg < 1 {
		goto iO
	}
	if !(uint32(eg) < uint32(se)) {
	}
iO:
	x7 = 0
	jX = *(*int32)(unsafe.Add(a, _consts[31]))
	jY = *(*int32)(unsafe.Add(a, _consts[32]))
	if jY != 16 {
		goto iP
	}
	aE = jX << 4
	x8 = 0
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[33]))) = x8
	x9 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[34]))) = aD
	Lk = *(*float64)(unsafe.Add(a, uint32(aE)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(aE)+uint32(_consts[35]))) = fY
	*(*int32)(unsafe.Add(a, _consts[31])) = (jX + 1) & 15
	Fn2516(m, Lk, x9)
	a = m.M
	goto cx
aR:
	goto cx
iP:
	ya = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = jY + 1
	jZ = (jX + jY) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[33]))) = ya
	*(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[34]))) = aD
	*(*float64)(unsafe.Add(a, uint32(jZ)+uint32(_consts[35]))) = fY
	goto aR
eg:
	eh = base.I32_trunc_sat_f64_s(fZ)
	if eh != 0 {
		goto iQ
	}
	if aF != 4 {
		goto aS
	}
iQ:
	sf = *(*int32)(unsafe.Add(a, _consts[6]))
	if aF&-129 != 67 {
		goto iR
	}
	if uint32(eh) < uint32(sf) {
		goto aS
	}
iR:
	if eh < 1 {
		goto iS
	}
	if !(uint32(eh) < uint32(sf)) {
	}
iS:
	yd = 0
	j0 = *(*int32)(unsafe.Add(a, _consts[31]))
	j1 = *(*int32)(unsafe.Add(a, _consts[32]))
	if j1 != 16 {
		goto iT
	}
	aG = j0 << 4
	ye = 0
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[33]))) = ye
	yf = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[34]))) = aF
	Ll = *(*float64)(unsafe.Add(a, uint32(aG)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(aG)+uint32(_consts[35]))) = fZ
	*(*int32)(unsafe.Add(a, _consts[31])) = (j0 + 1) & 15
	Fn2516(m, Ll, yf)
	a = m.M
	goto cy
aS:
	goto cy
iT:
	yg = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = j1 + 1
	j2 = (j0 + j1) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[33]))) = yg
	*(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[34]))) = aF
	*(*float64)(unsafe.Add(a, uint32(j2)+uint32(_consts[35]))) = fZ
	goto aS
eh:
	j4 = base.I32_trunc_sat_f64_s(f0)
	if j4 != 0 {
		goto iU
	}
iV:
	goto c
iU:
	yj = *(*int32)(unsafe.Add(a, _consts[6]))
	if j4 < 1 {
		goto iW
	}
	if !(uint32(j4) < uint32(yj)) {
	}
iW:
	yk = 0
	j5 = *(*int32)(unsafe.Add(a, _consts[31]))
	j6 = *(*int32)(unsafe.Add(a, _consts[32]))
	if j6 == 16 {
		aH = j5 << 4
		yl = 0
		*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[33]))) = yl
		ym = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[34])))
		*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[34]))) = j3
		Lm = *(*float64)(unsafe.Add(a, uint32(aH)+uint32(_consts[35])))
		*(*float64)(unsafe.Add(a, uint32(aH)+uint32(_consts[35]))) = f0
		*(*int32)(unsafe.Add(a, _consts[31])) = (j5 + 1) & 15
		Fn2516(m, Lm, ym)
		a = m.M
		goto c
	}
	yn = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = j6 + 1
	j7 = (j5 + j6) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[33]))) = yn
	*(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[34]))) = j3
	*(*float64)(unsafe.Add(a, uint32(j7)+uint32(_consts[35]))) = f0
	goto iV
ei:
	ei = base.I32_trunc_sat_f64_s(f1)
	if ei != 0 {
		goto iX
	}
	if aI != 4 {
		goto aT
	}
iX:
	sh = *(*int32)(unsafe.Add(a, _consts[6]))
	if aI&-129 != 67 {
		goto iY
	}
	if uint32(ei) < uint32(sh) {
		goto aT
	}
iY:
	if ei < 1 {
		goto iZ
	}
	if !(uint32(ei) < uint32(sh)) {
	}
iZ:
	yq = 0
	j8 = *(*int32)(unsafe.Add(a, _consts[31]))
	j9 = *(*int32)(unsafe.Add(a, _consts[32]))
	if j9 != 16 {
		goto i0
	}
	aJ = j8 << 4
	yr = 0
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[33]))) = yr
	ys = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[34]))) = aI
	Ln = *(*float64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[35]))) = f1
	*(*int32)(unsafe.Add(a, _consts[31])) = (j8 + 1) & 15
	Fn2516(m, Ln, ys)
	a = m.M
	goto cz
aT:
	goto cz
i0:
	yt = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = j9 + 1
	ka = (j8 + j9) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[33]))) = yt
	*(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[34]))) = aI
	*(*float64)(unsafe.Add(a, uint32(ka)+uint32(_consts[35]))) = f1
	goto aT
ej:
	kc = base.I32_trunc_sat_f64_s(f2)
	if kc != 0 {
		goto i1
	}
i2:
	goto d
i1:
	yw = *(*int32)(unsafe.Add(a, _consts[6]))
	if kc < 1 {
		goto i3
	}
	if !(uint32(kc) < uint32(yw)) {
	}
i3:
	yx = 0
	kd = *(*int32)(unsafe.Add(a, _consts[31]))
	ke = *(*int32)(unsafe.Add(a, _consts[32]))
	if ke == 16 {
		aK = kd << 4
		yy = 0
		*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[33]))) = yy
		yz = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[34])))
		*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[34]))) = kb
		Lo = *(*float64)(unsafe.Add(a, uint32(aK)+uint32(_consts[35])))
		*(*float64)(unsafe.Add(a, uint32(aK)+uint32(_consts[35]))) = f2
		*(*int32)(unsafe.Add(a, _consts[31])) = (kd + 1) & 15
		Fn2516(m, Lo, yz)
		a = m.M
		goto d
	}
	yA = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = ke + 1
	kf = (kd + ke) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[33]))) = yA
	*(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[34]))) = kb
	*(*float64)(unsafe.Add(a, uint32(kf)+uint32(_consts[35]))) = f2
	goto i2
ek:
	ej = base.I32_trunc_sat_f64_s(f3)
	if ej != 0 {
		goto i4
	}
	if aL != 4 {
		goto aU
	}
i4:
	sj = *(*int32)(unsafe.Add(a, _consts[6]))
	if aL&-129 != 67 {
		goto i5
	}
	if uint32(ej) < uint32(sj) {
		goto aU
	}
i5:
	if ej < 1 {
		goto i6
	}
	if !(uint32(ej) < uint32(sj)) {
	}
i6:
	yD = 0
	kg = *(*int32)(unsafe.Add(a, _consts[31]))
	kh = *(*int32)(unsafe.Add(a, _consts[32]))
	if kh != 16 {
		goto i7
	}
	aM = kg << 4
	yE = 0
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[33]))) = yE
	yF = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[34]))) = aL
	Lp = *(*float64)(unsafe.Add(a, uint32(aM)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(aM)+uint32(_consts[35]))) = f3
	*(*int32)(unsafe.Add(a, _consts[31])) = (kg + 1) & 15
	Fn2516(m, Lp, yF)
	a = m.M
	goto cA
aU:
	goto cA
i7:
	yG = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = kh + 1
	ki = (kg + kh) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[33]))) = yG
	*(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[34]))) = aL
	*(*float64)(unsafe.Add(a, uint32(ki)+uint32(_consts[35]))) = f3
	goto aU
el:
	ek = base.I32_trunc_sat_f64_s(f4)
	if ek != 0 {
		goto i8
	}
	if aN != 4 {
		goto aV
	}
i8:
	sk = *(*int32)(unsafe.Add(a, _consts[6]))
	if aN&-129 != 67 {
		goto i9
	}
	if uint32(ek) < uint32(sk) {
		goto aV
	}
i9:
	if ek < 1 {
		goto ja
	}
	if !(uint32(ek) < uint32(sk)) {
	}
ja:
	yJ = 0
	kj = *(*int32)(unsafe.Add(a, _consts[31]))
	kk = *(*int32)(unsafe.Add(a, _consts[32]))
	if kk != 16 {
		goto jb
	}
	aO = kj << 4
	yK = 0
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[33]))) = yK
	yL = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[34]))) = aN
	Lq = *(*float64)(unsafe.Add(a, uint32(aO)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(aO)+uint32(_consts[35]))) = f4
	*(*int32)(unsafe.Add(a, _consts[31])) = (kj + 1) & 15
	Fn2516(m, Lq, yL)
	a = m.M
	goto cB
aV:
	goto cB
jb:
	yM = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = kk + 1
	kl = (kj + kk) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[33]))) = yM
	*(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[34]))) = aN
	*(*float64)(unsafe.Add(a, uint32(kl)+uint32(_consts[35]))) = f4
	goto aV
em:
	el = base.I32_trunc_sat_f64_s(f5)
	if el != 0 {
		goto jc
	}
	if aP != 4 {
		goto aW
	}
jc:
	sl = *(*int32)(unsafe.Add(a, _consts[6]))
	if aP&-129 != 67 {
		goto jd
	}
	if uint32(el) < uint32(sl) {
		goto aW
	}
jd:
	if el < 1 {
		goto je
	}
	if !(uint32(el) < uint32(sl)) {
	}
je:
	yP = 0
	km = *(*int32)(unsafe.Add(a, _consts[31]))
	kn = *(*int32)(unsafe.Add(a, _consts[32]))
	if kn != 16 {
		goto jf
	}
	aQ = km << 4
	yQ = 0
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[33]))) = yQ
	yR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[34]))) = aP
	Lr = *(*float64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[35]))) = f5
	*(*int32)(unsafe.Add(a, _consts[31])) = (km + 1) & 15
	Fn2516(m, Lr, yR)
	a = m.M
	goto cC
aW:
	goto cC
jf:
	yS = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = kn + 1
	ko = (km + kn) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[33]))) = yS
	*(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[34]))) = aP
	*(*float64)(unsafe.Add(a, uint32(ko)+uint32(_consts[35]))) = f5
	goto aW
en:
	em = base.I32_trunc_sat_f64_s(f6)
	if em != 0 {
		goto jg
	}
	if aR != 4 {
		goto aX
	}
jg:
	sm = *(*int32)(unsafe.Add(a, _consts[6]))
	if aR&-129 != 67 {
		goto jh
	}
	if uint32(em) < uint32(sm) {
		goto aX
	}
jh:
	if em < 1 {
		goto ji
	}
	if !(uint32(em) < uint32(sm)) {
	}
ji:
	yV = 0
	kp = *(*int32)(unsafe.Add(a, _consts[31]))
	kq = *(*int32)(unsafe.Add(a, _consts[32]))
	if kq != 16 {
		goto jj
	}
	aS = kp << 4
	yW = 0
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[33]))) = yW
	yX = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[34]))) = aR
	Ls = *(*float64)(unsafe.Add(a, uint32(aS)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(aS)+uint32(_consts[35]))) = f6
	*(*int32)(unsafe.Add(a, _consts[31])) = (kp + 1) & 15
	Fn2516(m, Ls, yX)
	a = m.M
	goto cD
aX:
	goto cD
jj:
	yY = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = kq + 1
	kr = (kp + kq) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[33]))) = yY
	*(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[34]))) = aR
	*(*float64)(unsafe.Add(a, uint32(kr)+uint32(_consts[35]))) = f6
	goto aX
eo:
	en = base.I32_trunc_sat_f64_s(f7)
	if en != 0 {
		goto jk
	}
	if aT != 4 {
		goto aY
	}
jk:
	sn = *(*int32)(unsafe.Add(a, _consts[6]))
	if aT&-129 != 67 {
		goto jl
	}
	if uint32(en) < uint32(sn) {
		goto aY
	}
jl:
	if en < 1 {
		goto jm
	}
	if !(uint32(en) < uint32(sn)) {
	}
jm:
	y1 = 0
	ks = *(*int32)(unsafe.Add(a, _consts[31]))
	kt = *(*int32)(unsafe.Add(a, _consts[32]))
	if kt != 16 {
		goto jn
	}
	aU = ks << 4
	y2 = 0
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[33]))) = y2
	y3 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[34]))) = aT
	Lt = *(*float64)(unsafe.Add(a, uint32(aU)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(aU)+uint32(_consts[35]))) = f7
	*(*int32)(unsafe.Add(a, _consts[31])) = (ks + 1) & 15
	Fn2516(m, Lt, y3)
	a = m.M
	goto cE
aY:
	goto cE
jn:
	y4 = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = kt + 1
	ku = (ks + kt) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[33]))) = y4
	*(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[34]))) = aT
	*(*float64)(unsafe.Add(a, uint32(ku)+uint32(_consts[35]))) = f7
	goto aY
ep:
	eo = base.I32_trunc_sat_f64_s(f8)
	if eo != 0 {
		goto jo
	}
	if aV != 4 {
		goto aZ
	}
jo:
	so = *(*int32)(unsafe.Add(a, _consts[6]))
	if aV&-129 != 67 {
		goto jp
	}
	if uint32(eo) < uint32(so) {
		goto aZ
	}
jp:
	if eo < 1 {
		goto jq
	}
	if !(uint32(eo) < uint32(so)) {
	}
jq:
	y7 = 0
	kv = *(*int32)(unsafe.Add(a, _consts[31]))
	kw = *(*int32)(unsafe.Add(a, _consts[32]))
	if kw != 16 {
		goto jr
	}
	aW = kv << 4
	y8 = 0
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[33]))) = y8
	y9 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[34]))) = aV
	Lu = *(*float64)(unsafe.Add(a, uint32(aW)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(aW)+uint32(_consts[35]))) = f8
	*(*int32)(unsafe.Add(a, _consts[31])) = (kv + 1) & 15
	Fn2516(m, Lu, y9)
	a = m.M
	goto cF
aZ:
	goto cF
jr:
	za = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = kw + 1
	kx = (kv + kw) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[33]))) = za
	*(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[34]))) = aV
	*(*float64)(unsafe.Add(a, uint32(kx)+uint32(_consts[35]))) = f8
	goto aZ
eq:
	ep = base.I32_trunc_sat_f64_s(f9)
	if ep != 0 {
		goto js
	}
	if aX != 4 {
		goto a0
	}
js:
	sp = *(*int32)(unsafe.Add(a, _consts[6]))
	if aX&-129 != 67 {
		goto jt
	}
	if uint32(ep) < uint32(sp) {
		goto a0
	}
jt:
	if ep < 1 {
		goto ju
	}
	if !(uint32(ep) < uint32(sp)) {
	}
ju:
	zd = 0
	ky = *(*int32)(unsafe.Add(a, _consts[31]))
	kz = *(*int32)(unsafe.Add(a, _consts[32]))
	if kz != 16 {
		goto jv
	}
	aY = ky << 4
	ze = 0
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[33]))) = ze
	zf = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[34]))) = aX
	Lv = *(*float64)(unsafe.Add(a, uint32(aY)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(aY)+uint32(_consts[35]))) = f9
	*(*int32)(unsafe.Add(a, _consts[31])) = (ky + 1) & 15
	Fn2516(m, Lv, zf)
	a = m.M
	goto cG
a0:
	goto cG
jv:
	zg = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = kz + 1
	kA = (ky + kz) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[33]))) = zg
	*(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[34]))) = aX
	*(*float64)(unsafe.Add(a, uint32(kA)+uint32(_consts[35]))) = f9
	goto a0
er:
	eq = base.I32_trunc_sat_f64_s(ga)
	if eq != 0 {
		goto jw
	}
	if aZ != 4 {
		goto a1
	}
jw:
	sq = *(*int32)(unsafe.Add(a, _consts[6]))
	if aZ&-129 != 67 {
		goto jx
	}
	if uint32(eq) < uint32(sq) {
		goto a1
	}
jx:
	if eq < 1 {
		goto jy
	}
	if !(uint32(eq) < uint32(sq)) {
	}
jy:
	zj = 0
	kB = *(*int32)(unsafe.Add(a, _consts[31]))
	kC = *(*int32)(unsafe.Add(a, _consts[32]))
	if kC != 16 {
		goto jz
	}
	a0 = kB << 4
	zk = 0
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[33]))) = zk
	zl = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[34]))) = aZ
	Lw = *(*float64)(unsafe.Add(a, uint32(a0)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(a0)+uint32(_consts[35]))) = ga
	*(*int32)(unsafe.Add(a, _consts[31])) = (kB + 1) & 15
	Fn2516(m, Lw, zl)
	a = m.M
	goto cH
a1:
	goto cH
jz:
	zm = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = kC + 1
	kD = (kB + kC) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[33]))) = zm
	*(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[34]))) = aZ
	*(*float64)(unsafe.Add(a, uint32(kD)+uint32(_consts[35]))) = ga
	goto a1
es:
	kF = base.I32_trunc_sat_f64_s(gb)
	if kF != 0 {
		goto jA
	}
jB:
	goto e
jA:
	zp = *(*int32)(unsafe.Add(a, _consts[6]))
	if kF < 1 {
		goto jC
	}
	if !(uint32(kF) < uint32(zp)) {
	}
jC:
	zq = 0
	kG = *(*int32)(unsafe.Add(a, _consts[31]))
	kH = *(*int32)(unsafe.Add(a, _consts[32]))
	if kH == 16 {
		a1 = kG << 4
		zr = 0
		*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[33]))) = zr
		zs = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[34])))
		*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[34]))) = kE
		Lx = *(*float64)(unsafe.Add(a, uint32(a1)+uint32(_consts[35])))
		*(*float64)(unsafe.Add(a, uint32(a1)+uint32(_consts[35]))) = gb
		*(*int32)(unsafe.Add(a, _consts[31])) = (kG + 1) & 15
		Fn2516(m, Lx, zs)
		a = m.M
		goto e
	}
	zt = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = kH + 1
	kI = (kG + kH) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[33]))) = zt
	*(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[34]))) = kE
	*(*float64)(unsafe.Add(a, uint32(kI)+uint32(_consts[35]))) = gb
	goto jB
et:
	er = base.I32_trunc_sat_f64_s(gc)
	if er != 0 {
		goto jD
	}
	if a2 != 4 {
		goto a2
	}
jD:
	ss = *(*int32)(unsafe.Add(a, _consts[6]))
	if a2&-129 != 67 {
		goto jE
	}
	if uint32(er) < uint32(ss) {
		goto a2
	}
jE:
	if er < 1 {
		goto jF
	}
	if !(uint32(er) < uint32(ss)) {
	}
jF:
	zw = 0
	kJ = *(*int32)(unsafe.Add(a, _consts[31]))
	kK = *(*int32)(unsafe.Add(a, _consts[32]))
	if kK != 16 {
		goto jG
	}
	a3 = kJ << 4
	zx = 0
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[33]))) = zx
	zy = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[34]))) = a2
	Ly = *(*float64)(unsafe.Add(a, uint32(a3)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(a3)+uint32(_consts[35]))) = gc
	*(*int32)(unsafe.Add(a, _consts[31])) = (kJ + 1) & 15
	Fn2516(m, Ly, zy)
	a = m.M
	goto cI
a2:
	goto cI
jG:
	zz = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = kK + 1
	kL = (kJ + kK) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[33]))) = zz
	*(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[34]))) = a2
	*(*float64)(unsafe.Add(a, uint32(kL)+uint32(_consts[35]))) = gc
	goto a2
eu:
	es = base.I32_trunc_sat_f64_s(gd)
	if es != 0 {
		goto jH
	}
	if a4 != 4 {
		goto a3
	}
jH:
	st = *(*int32)(unsafe.Add(a, _consts[6]))
	if a4&-129 != 67 {
		goto jI
	}
	if uint32(es) < uint32(st) {
		goto a3
	}
jI:
	if es < 1 {
		goto jJ
	}
	if !(uint32(es) < uint32(st)) {
	}
jJ:
	zC = 0
	kM = *(*int32)(unsafe.Add(a, _consts[31]))
	kN = *(*int32)(unsafe.Add(a, _consts[32]))
	if kN != 16 {
		goto jK
	}
	a5 = kM << 4
	zD = 0
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[33]))) = zD
	zE = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[34]))) = a4
	Lz = *(*float64)(unsafe.Add(a, uint32(a5)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(a5)+uint32(_consts[35]))) = gd
	*(*int32)(unsafe.Add(a, _consts[31])) = (kM + 1) & 15
	Fn2516(m, Lz, zE)
	a = m.M
	goto cJ
a3:
	goto cJ
jK:
	zF = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = kN + 1
	kO = (kM + kN) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[33]))) = zF
	*(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[34]))) = a4
	*(*float64)(unsafe.Add(a, uint32(kO)+uint32(_consts[35]))) = gd
	goto a3
ev:
	et = base.I32_trunc_sat_f64_s(ge)
	if et != 0 {
		goto jL
	}
	if a6 != 4 {
		goto a4
	}
jL:
	su = *(*int32)(unsafe.Add(a, _consts[6]))
	if a6&-129 != 67 {
		goto jM
	}
	if uint32(et) < uint32(su) {
		goto a4
	}
jM:
	if et < 1 {
		goto jN
	}
	if !(uint32(et) < uint32(su)) {
	}
jN:
	zI = 0
	kP = *(*int32)(unsafe.Add(a, _consts[31]))
	kQ = *(*int32)(unsafe.Add(a, _consts[32]))
	if kQ != 16 {
		goto jO
	}
	a7 = kP << 4
	zJ = 0
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[33]))) = zJ
	zK = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[34]))) = a6
	LA = *(*float64)(unsafe.Add(a, uint32(a7)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(a7)+uint32(_consts[35]))) = ge
	*(*int32)(unsafe.Add(a, _consts[31])) = (kP + 1) & 15
	Fn2516(m, LA, zK)
	a = m.M
	goto cK
a4:
	goto cK
jO:
	zL = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = kQ + 1
	kR = (kP + kQ) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[33]))) = zL
	*(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[34]))) = a6
	*(*float64)(unsafe.Add(a, uint32(kR)+uint32(_consts[35]))) = ge
	goto a4
ew:
	eu = base.I32_trunc_sat_f64_s(gf)
	if eu != 0 {
		goto jP
	}
	if a8 != 4 {
		goto a5
	}
jP:
	sv = *(*int32)(unsafe.Add(a, _consts[6]))
	if a8&-129 != 67 {
		goto jQ
	}
	if uint32(eu) < uint32(sv) {
		goto a5
	}
jQ:
	if eu < 1 {
		goto jR
	}
	if !(uint32(eu) < uint32(sv)) {
	}
jR:
	zO = 0
	kS = *(*int32)(unsafe.Add(a, _consts[31]))
	kT = *(*int32)(unsafe.Add(a, _consts[32]))
	if kT != 16 {
		goto jS
	}
	a9 = kS << 4
	zP = 0
	*(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[33]))) = zP
	zQ = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[34]))) = a8
	LB = *(*float64)(unsafe.Add(a, uint32(a9)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(a9)+uint32(_consts[35]))) = gf
	*(*int32)(unsafe.Add(a, _consts[31])) = (kS + 1) & 15
	Fn2516(m, LB, zQ)
	a = m.M
	goto cL
a5:
	goto cL
jS:
	zR = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = kT + 1
	kU = (kS + kT) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[33]))) = zR
	*(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[34]))) = a8
	*(*float64)(unsafe.Add(a, uint32(kU)+uint32(_consts[35]))) = gf
	goto a5
ex:
	ev = base.I32_trunc_sat_f64_s(gg)
	if ev != 0 {
		goto jT
	}
	if ba != 4 {
		goto a6
	}
jT:
	sw = *(*int32)(unsafe.Add(a, _consts[6]))
	if ba&-129 != 67 {
		goto jU
	}
	if uint32(ev) < uint32(sw) {
		goto a6
	}
jU:
	if ev < 1 {
		goto jV
	}
	if !(uint32(ev) < uint32(sw)) {
	}
jV:
	zU = 0
	kV = *(*int32)(unsafe.Add(a, _consts[31]))
	kW = *(*int32)(unsafe.Add(a, _consts[32]))
	if kW != 16 {
		goto jW
	}
	bb = kV << 4
	zV = 0
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[33]))) = zV
	zW = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[34]))) = ba
	LC = *(*float64)(unsafe.Add(a, uint32(bb)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(bb)+uint32(_consts[35]))) = gg
	*(*int32)(unsafe.Add(a, _consts[31])) = (kV + 1) & 15
	Fn2516(m, LC, zW)
	a = m.M
	goto cM
a6:
	goto cM
jW:
	zX = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = kW + 1
	kX = (kV + kW) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[33]))) = zX
	*(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[34]))) = ba
	*(*float64)(unsafe.Add(a, uint32(kX)+uint32(_consts[35]))) = gg
	goto a6
ey:
	ew = base.I32_trunc_sat_f64_s(gh)
	if ew != 0 {
		goto jX
	}
	if bc != 4 {
		goto a7
	}
jX:
	sx = *(*int32)(unsafe.Add(a, _consts[6]))
	if bc&-129 != 67 {
		goto jY
	}
	if uint32(ew) < uint32(sx) {
		goto a7
	}
jY:
	if ew < 1 {
		goto jZ
	}
	if !(uint32(ew) < uint32(sx)) {
	}
jZ:
	z0 = 0
	kY = *(*int32)(unsafe.Add(a, _consts[31]))
	kZ = *(*int32)(unsafe.Add(a, _consts[32]))
	if kZ != 16 {
		goto j0
	}
	bd = kY << 4
	z1 = 0
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[33]))) = z1
	z2 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[34]))) = bc
	LD = *(*float64)(unsafe.Add(a, uint32(bd)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(bd)+uint32(_consts[35]))) = gh
	*(*int32)(unsafe.Add(a, _consts[31])) = (kY + 1) & 15
	Fn2516(m, LD, z2)
	a = m.M
	goto cN
a7:
	goto cN
j0:
	z3 = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = kZ + 1
	k0 = (kY + kZ) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[33]))) = z3
	*(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[34]))) = bc
	*(*float64)(unsafe.Add(a, uint32(k0)+uint32(_consts[35]))) = gh
	goto a7
ez:
	ex = base.I32_trunc_sat_f64_s(gi)
	if ex != 0 {
		goto j1
	}
	if be != 4 {
		goto a8
	}
j1:
	sy = *(*int32)(unsafe.Add(a, _consts[6]))
	if be&-129 != 67 {
		goto j2
	}
	if uint32(ex) < uint32(sy) {
		goto a8
	}
j2:
	if ex < 1 {
		goto j3
	}
	if !(uint32(ex) < uint32(sy)) {
	}
j3:
	z6 = 0
	k1 = *(*int32)(unsafe.Add(a, _consts[31]))
	k2 = *(*int32)(unsafe.Add(a, _consts[32]))
	if k2 != 16 {
		goto j4
	}
	bf = k1 << 4
	z7 = 0
	*(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[33]))) = z7
	z8 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[34]))) = be
	LE = *(*float64)(unsafe.Add(a, uint32(bf)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(bf)+uint32(_consts[35]))) = gi
	*(*int32)(unsafe.Add(a, _consts[31])) = (k1 + 1) & 15
	Fn2516(m, LE, z8)
	a = m.M
	goto cO
a8:
	goto cO
j4:
	z9 = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = k2 + 1
	k3 = (k1 + k2) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[33]))) = z9
	*(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[34]))) = be
	*(*float64)(unsafe.Add(a, uint32(k3)+uint32(_consts[35]))) = gi
	goto a8
eA:
	ey = base.I32_trunc_sat_f64_s(gj)
	if ey != 0 {
		goto j5
	}
	if bg != 4 {
		goto a9
	}
j5:
	sz = *(*int32)(unsafe.Add(a, _consts[6]))
	if bg&-129 != 67 {
		goto j6
	}
	if uint32(ey) < uint32(sz) {
		goto a9
	}
j6:
	if ey < 1 {
		goto j7
	}
	if !(uint32(ey) < uint32(sz)) {
	}
j7:
	Ac = 0
	k4 = *(*int32)(unsafe.Add(a, _consts[31]))
	k5 = *(*int32)(unsafe.Add(a, _consts[32]))
	if k5 != 16 {
		goto j8
	}
	bh = k4 << 4
	Ad = 0
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[33]))) = Ad
	Ae = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[34]))) = bg
	LF = *(*float64)(unsafe.Add(a, uint32(bh)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(bh)+uint32(_consts[35]))) = gj
	*(*int32)(unsafe.Add(a, _consts[31])) = (k4 + 1) & 15
	Fn2516(m, LF, Ae)
	a = m.M
	goto cP
a9:
	goto cP
j8:
	Af = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = k5 + 1
	k6 = (k4 + k5) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[33]))) = Af
	*(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[34]))) = bg
	*(*float64)(unsafe.Add(a, uint32(k6)+uint32(_consts[35]))) = gj
	goto a9
eB:
	k8 = base.I32_trunc_sat_f64_s(gk)
	if k8 != 0 {
		goto j9
	}
ka:
	goto f
j9:
	Ai = *(*int32)(unsafe.Add(a, _consts[6]))
	if k8 < 1 {
		goto kb
	}
	if !(uint32(k8) < uint32(Ai)) {
	}
kb:
	Aj = 0
	k9 = *(*int32)(unsafe.Add(a, _consts[31]))
	la = *(*int32)(unsafe.Add(a, _consts[32]))
	if la == 16 {
		bi = k9 << 4
		Ak = 0
		*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[33]))) = Ak
		Al = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[34])))
		*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[34]))) = k7
		LG = *(*float64)(unsafe.Add(a, uint32(bi)+uint32(_consts[35])))
		*(*float64)(unsafe.Add(a, uint32(bi)+uint32(_consts[35]))) = gk
		*(*int32)(unsafe.Add(a, _consts[31])) = (k9 + 1) & 15
		Fn2516(m, LG, Al)
		a = m.M
		goto f
	}
	Am = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = la + 1
	lb = (k9 + la) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[33]))) = Am
	*(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[34]))) = k7
	*(*float64)(unsafe.Add(a, uint32(lb)+uint32(_consts[35]))) = gk
	goto ka
eC:
	ez = base.I32_trunc_sat_f64_s(gl)
	if ez != 0 {
		goto kc
	}
	if bj != 4 {
		goto ba
	}
kc:
	sB = *(*int32)(unsafe.Add(a, _consts[6]))
	if bj&-129 != 67 {
		goto kd
	}
	if uint32(ez) < uint32(sB) {
		goto ba
	}
kd:
	if ez < 1 {
		goto ke
	}
	if !(uint32(ez) < uint32(sB)) {
	}
ke:
	Ap = 0
	lc = *(*int32)(unsafe.Add(a, _consts[31]))
	ld = *(*int32)(unsafe.Add(a, _consts[32]))
	if ld != 16 {
		goto kf
	}
	bk = lc << 4
	Aq = 0
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[33]))) = Aq
	Ar = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[34]))) = bj
	LH = *(*float64)(unsafe.Add(a, uint32(bk)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(bk)+uint32(_consts[35]))) = gl
	*(*int32)(unsafe.Add(a, _consts[31])) = (lc + 1) & 15
	Fn2516(m, LH, Ar)
	a = m.M
	goto cQ
ba:
	goto cQ
kf:
	As = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = ld + 1
	le = (lc + ld) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[33]))) = As
	*(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[34]))) = bj
	*(*float64)(unsafe.Add(a, uint32(le)+uint32(_consts[35]))) = gl
	goto ba
eD:
	eA = base.I32_trunc_sat_f64_s(gm)
	if eA != 0 {
		goto kg
	}
	if bl != 4 {
		goto bb
	}
kg:
	sC = *(*int32)(unsafe.Add(a, _consts[6]))
	if bl&-129 != 67 {
		goto kh
	}
	if uint32(eA) < uint32(sC) {
		goto bb
	}
kh:
	if eA < 1 {
		goto ki
	}
	if !(uint32(eA) < uint32(sC)) {
	}
ki:
	Av = 0
	lf = *(*int32)(unsafe.Add(a, _consts[31]))
	lg = *(*int32)(unsafe.Add(a, _consts[32]))
	if lg != 16 {
		goto kj
	}
	bm = lf << 4
	Aw = 0
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[33]))) = Aw
	Ax = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[34]))) = bl
	LI = *(*float64)(unsafe.Add(a, uint32(bm)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(bm)+uint32(_consts[35]))) = gm
	*(*int32)(unsafe.Add(a, _consts[31])) = (lf + 1) & 15
	Fn2516(m, LI, Ax)
	a = m.M
	goto cR
bb:
	goto cR
kj:
	Ay = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = lg + 1
	lh = (lf + lg) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[33]))) = Ay
	*(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[34]))) = bl
	*(*float64)(unsafe.Add(a, uint32(lh)+uint32(_consts[35]))) = gm
	goto bb
eE:
	eB = base.I32_trunc_sat_f64_s(gn)
	if eB != 0 {
		goto kk
	}
	if bn != 4 {
		goto bc
	}
kk:
	sD = *(*int32)(unsafe.Add(a, _consts[6]))
	if bn&-129 != 67 {
		goto kl
	}
	if uint32(eB) < uint32(sD) {
		goto bc
	}
kl:
	if eB < 1 {
		goto km
	}
	if !(uint32(eB) < uint32(sD)) {
	}
km:
	AB = 0
	li = *(*int32)(unsafe.Add(a, _consts[31]))
	lj = *(*int32)(unsafe.Add(a, _consts[32]))
	if lj != 16 {
		goto kn
	}
	bo = li << 4
	AC = 0
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[33]))) = AC
	AD = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[34]))) = bn
	LJ = *(*float64)(unsafe.Add(a, uint32(bo)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(bo)+uint32(_consts[35]))) = gn
	*(*int32)(unsafe.Add(a, _consts[31])) = (li + 1) & 15
	Fn2516(m, LJ, AD)
	a = m.M
	goto cS
bc:
	goto cS
kn:
	AE = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = lj + 1
	lk = (li + lj) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[33]))) = AE
	*(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[34]))) = bn
	*(*float64)(unsafe.Add(a, uint32(lk)+uint32(_consts[35]))) = gn
	goto bc
eF:
	eC = base.I32_trunc_sat_f64_s(gp)
	if eC != 0 {
		goto ko
	}
	if bp != 4 {
		goto bd
	}
ko:
	sE = *(*int32)(unsafe.Add(a, _consts[6]))
	if bp&-129 != 67 {
		goto kp
	}
	if uint32(eC) < uint32(sE) {
		goto bd
	}
kp:
	if eC < 1 {
		goto kq
	}
	if !(uint32(eC) < uint32(sE)) {
	}
kq:
	AH = 0
	ll = *(*int32)(unsafe.Add(a, _consts[31]))
	lm = *(*int32)(unsafe.Add(a, _consts[32]))
	if lm != 16 {
		goto kr
	}
	bq = ll << 4
	AI = 0
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[33]))) = AI
	AJ = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[34]))) = bp
	LK = *(*float64)(unsafe.Add(a, uint32(bq)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(bq)+uint32(_consts[35]))) = gp
	*(*int32)(unsafe.Add(a, _consts[31])) = (ll + 1) & 15
	Fn2516(m, LK, AJ)
	a = m.M
	goto cT
bd:
	goto cT
kr:
	AK = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = lm + 1
	ln = (ll + lm) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[33]))) = AK
	*(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[34]))) = bp
	*(*float64)(unsafe.Add(a, uint32(ln)+uint32(_consts[35]))) = gp
	goto bd
eG:
	eD = base.I32_trunc_sat_f64_s(gq)
	if eD != 0 {
		goto ks
	}
	if br != 4 {
		goto be
	}
ks:
	sF = *(*int32)(unsafe.Add(a, _consts[6]))
	if br&-129 != 67 {
		goto kt
	}
	if uint32(eD) < uint32(sF) {
		goto be
	}
kt:
	if eD < 1 {
		goto ku
	}
	if !(uint32(eD) < uint32(sF)) {
	}
ku:
	AN = 0
	lo = *(*int32)(unsafe.Add(a, _consts[31]))
	lp = *(*int32)(unsafe.Add(a, _consts[32]))
	if lp != 16 {
		goto kv
	}
	bs = lo << 4
	AO = 0
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[33]))) = AO
	AP = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[34]))) = br
	LL = *(*float64)(unsafe.Add(a, uint32(bs)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(bs)+uint32(_consts[35]))) = gq
	*(*int32)(unsafe.Add(a, _consts[31])) = (lo + 1) & 15
	Fn2516(m, LL, AP)
	a = m.M
	goto cU
be:
	goto cU
kv:
	AQ = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = lp + 1
	lq = (lo + lp) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[33]))) = AQ
	*(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[34]))) = br
	*(*float64)(unsafe.Add(a, uint32(lq)+uint32(_consts[35]))) = gq
	goto be
eH:
	eE = base.I32_trunc_sat_f64_s(gr)
	if eE != 0 {
		goto kw
	}
	if bt != 4 {
		goto bf
	}
kw:
	sG = *(*int32)(unsafe.Add(a, _consts[6]))
	if bt&-129 != 67 {
		goto kx
	}
	if uint32(eE) < uint32(sG) {
		goto bf
	}
kx:
	if eE < 1 {
		goto ky
	}
	if !(uint32(eE) < uint32(sG)) {
	}
ky:
	AT = 0
	lr = *(*int32)(unsafe.Add(a, _consts[31]))
	ls = *(*int32)(unsafe.Add(a, _consts[32]))
	if ls != 16 {
		goto kz
	}
	bu = lr << 4
	AU = 0
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[33]))) = AU
	AV = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[34]))) = bt
	LM = *(*float64)(unsafe.Add(a, uint32(bu)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(bu)+uint32(_consts[35]))) = gr
	*(*int32)(unsafe.Add(a, _consts[31])) = (lr + 1) & 15
	Fn2516(m, LM, AV)
	a = m.M
	goto cV
bf:
	goto cV
kz:
	AW = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = ls + 1
	lt = (lr + ls) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[33]))) = AW
	*(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[34]))) = bt
	*(*float64)(unsafe.Add(a, uint32(lt)+uint32(_consts[35]))) = gr
	goto bf
eI:
	eF = base.I32_trunc_sat_f64_s(gs)
	if eF != 0 {
		goto kA
	}
	if bv != 4 {
		goto bg
	}
kA:
	sH = *(*int32)(unsafe.Add(a, _consts[6]))
	if bv&-129 != 67 {
		goto kB
	}
	if uint32(eF) < uint32(sH) {
		goto bg
	}
kB:
	if eF < 1 {
		goto kC
	}
	if !(uint32(eF) < uint32(sH)) {
	}
kC:
	AZ = 0
	lu = *(*int32)(unsafe.Add(a, _consts[31]))
	lv = *(*int32)(unsafe.Add(a, _consts[32]))
	if lv != 16 {
		goto kD
	}
	bw = lu << 4
	A0 = 0
	*(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[33]))) = A0
	A1 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[34]))) = bv
	LN = *(*float64)(unsafe.Add(a, uint32(bw)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(bw)+uint32(_consts[35]))) = gs
	*(*int32)(unsafe.Add(a, _consts[31])) = (lu + 1) & 15
	Fn2516(m, LN, A1)
	a = m.M
	goto cW
bg:
	goto cW
kD:
	A2 = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = lv + 1
	lw = (lu + lv) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[33]))) = A2
	*(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[34]))) = bv
	*(*float64)(unsafe.Add(a, uint32(lw)+uint32(_consts[35]))) = gs
	goto bg
eJ:
	eG = base.I32_trunc_sat_f64_s(gt)
	if eG != 0 {
		goto kE
	}
	if bx != 4 {
		goto bh
	}
kE:
	sI = *(*int32)(unsafe.Add(a, _consts[6]))
	if bx&-129 != 67 {
		goto kF
	}
	if uint32(eG) < uint32(sI) {
		goto bh
	}
kF:
	if eG < 1 {
		goto kG
	}
	if !(uint32(eG) < uint32(sI)) {
	}
kG:
	A5 = 0
	lx = *(*int32)(unsafe.Add(a, _consts[31]))
	ly = *(*int32)(unsafe.Add(a, _consts[32]))
	if ly != 16 {
		goto kH
	}
	by = lx << 4
	A6 = 0
	*(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[33]))) = A6
	A7 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[34]))) = bx
	LO = *(*float64)(unsafe.Add(a, uint32(by)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(by)+uint32(_consts[35]))) = gt
	*(*int32)(unsafe.Add(a, _consts[31])) = (lx + 1) & 15
	Fn2516(m, LO, A7)
	a = m.M
	goto cX
bh:
	goto cX
kH:
	A8 = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = ly + 1
	lz = (lx + ly) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[33]))) = A8
	*(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[34]))) = bx
	*(*float64)(unsafe.Add(a, uint32(lz)+uint32(_consts[35]))) = gt
	goto bh
eK:
	eH = base.I32_trunc_sat_f64_s(gu)
	if eH != 0 {
		goto kI
	}
	if bz != 4 {
		goto bi
	}
kI:
	sJ = *(*int32)(unsafe.Add(a, _consts[6]))
	if bz&-129 != 67 {
		goto kJ
	}
	if uint32(eH) < uint32(sJ) {
		goto bi
	}
kJ:
	if eH < 1 {
		goto kK
	}
	if !(uint32(eH) < uint32(sJ)) {
	}
kK:
	Bb = 0
	lA = *(*int32)(unsafe.Add(a, _consts[31]))
	lB = *(*int32)(unsafe.Add(a, _consts[32]))
	if lB != 16 {
		goto kL
	}
	bA = lA << 4
	Bc = 0
	*(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[33]))) = Bc
	Bd = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[34]))) = bz
	LP = *(*float64)(unsafe.Add(a, uint32(bA)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(bA)+uint32(_consts[35]))) = gu
	*(*int32)(unsafe.Add(a, _consts[31])) = (lA + 1) & 15
	Fn2516(m, LP, Bd)
	a = m.M
	goto cY
bi:
	goto cY
kL:
	Be = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = lB + 1
	lC = (lA + lB) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[33]))) = Be
	*(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[34]))) = bz
	*(*float64)(unsafe.Add(a, uint32(lC)+uint32(_consts[35]))) = gu
	goto bi
eL:
	eI = base.I32_trunc_sat_f64_s(gv)
	if eI != 0 {
		goto kM
	}
	if bB != 4 {
		goto bj
	}
kM:
	sK = *(*int32)(unsafe.Add(a, _consts[6]))
	if bB&-129 != 67 {
		goto kN
	}
	if uint32(eI) < uint32(sK) {
		goto bj
	}
kN:
	if eI < 1 {
		goto kO
	}
	if !(uint32(eI) < uint32(sK)) {
	}
kO:
	Bh = 0
	lD = *(*int32)(unsafe.Add(a, _consts[31]))
	lE = *(*int32)(unsafe.Add(a, _consts[32]))
	if lE != 16 {
		goto kP
	}
	bC = lD << 4
	Bi = 0
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[33]))) = Bi
	Bj = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[34]))) = bB
	LQ = *(*float64)(unsafe.Add(a, uint32(bC)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(bC)+uint32(_consts[35]))) = gv
	*(*int32)(unsafe.Add(a, _consts[31])) = (lD + 1) & 15
	Fn2516(m, LQ, Bj)
	a = m.M
	goto cZ
bj:
	goto cZ
kP:
	Bk = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = lE + 1
	lF = (lD + lE) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[33]))) = Bk
	*(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[34]))) = bB
	*(*float64)(unsafe.Add(a, uint32(lF)+uint32(_consts[35]))) = gv
	goto bj
eM:
	eJ = base.I32_trunc_sat_f64_s(gw)
	if eJ != 0 {
		goto kQ
	}
	if bD != 4 {
		goto bk
	}
kQ:
	sL = *(*int32)(unsafe.Add(a, _consts[6]))
	if bD&-129 != 67 {
		goto kR
	}
	if uint32(eJ) < uint32(sL) {
		goto bk
	}
kR:
	if eJ < 1 {
		goto kS
	}
	if !(uint32(eJ) < uint32(sL)) {
	}
kS:
	Bn = 0
	lG = *(*int32)(unsafe.Add(a, _consts[31]))
	lH = *(*int32)(unsafe.Add(a, _consts[32]))
	if lH != 16 {
		goto kT
	}
	bE = lG << 4
	Bo = 0
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[33]))) = Bo
	Bp = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[34]))) = bD
	LR = *(*float64)(unsafe.Add(a, uint32(bE)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(bE)+uint32(_consts[35]))) = gw
	*(*int32)(unsafe.Add(a, _consts[31])) = (lG + 1) & 15
	Fn2516(m, LR, Bp)
	a = m.M
	goto c0
bk:
	goto c0
kT:
	Bq = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = lH + 1
	lI = (lG + lH) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[33]))) = Bq
	*(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[34]))) = bD
	*(*float64)(unsafe.Add(a, uint32(lI)+uint32(_consts[35]))) = gw
	goto bk
eN:
	eK = base.I32_trunc_sat_f64_s(gx)
	if eK != 0 {
		goto kU
	}
	if bF != 4 {
		goto bl
	}
kU:
	sM = *(*int32)(unsafe.Add(a, _consts[6]))
	if bF&-129 != 67 {
		goto kV
	}
	if uint32(eK) < uint32(sM) {
		goto bl
	}
kV:
	if eK < 1 {
		goto kW
	}
	if !(uint32(eK) < uint32(sM)) {
	}
kW:
	Bt = 0
	lJ = *(*int32)(unsafe.Add(a, _consts[31]))
	lK = *(*int32)(unsafe.Add(a, _consts[32]))
	if lK != 16 {
		goto kX
	}
	bG = lJ << 4
	Bu = 0
	*(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[33]))) = Bu
	Bv = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[34]))) = bF
	LS = *(*float64)(unsafe.Add(a, uint32(bG)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(bG)+uint32(_consts[35]))) = gx
	*(*int32)(unsafe.Add(a, _consts[31])) = (lJ + 1) & 15
	Fn2516(m, LS, Bv)
	a = m.M
	goto c1
bl:
	goto c1
kX:
	Bw = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = lK + 1
	lL = (lJ + lK) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[33]))) = Bw
	*(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[34]))) = bF
	*(*float64)(unsafe.Add(a, uint32(lL)+uint32(_consts[35]))) = gx
	goto bl
eO:
	eL = base.I32_trunc_sat_f64_s(gy)
	if eL != 0 {
		goto kY
	}
	if bH != 4 {
		goto bm
	}
kY:
	sN = *(*int32)(unsafe.Add(a, _consts[6]))
	if bH&-129 != 67 {
		goto kZ
	}
	if uint32(eL) < uint32(sN) {
		goto bm
	}
kZ:
	if eL < 1 {
		goto k0
	}
	if !(uint32(eL) < uint32(sN)) {
	}
k0:
	Bz = 0
	lM = *(*int32)(unsafe.Add(a, _consts[31]))
	lN = *(*int32)(unsafe.Add(a, _consts[32]))
	if lN != 16 {
		goto k1
	}
	bI = lM << 4
	BA = 0
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[33]))) = BA
	BB = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[34]))) = bH
	LT = *(*float64)(unsafe.Add(a, uint32(bI)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(bI)+uint32(_consts[35]))) = gy
	*(*int32)(unsafe.Add(a, _consts[31])) = (lM + 1) & 15
	Fn2516(m, LT, BB)
	a = m.M
	goto c2
bm:
	goto c2
k1:
	BC = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = lN + 1
	lO = (lM + lN) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[33]))) = BC
	*(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[34]))) = bH
	*(*float64)(unsafe.Add(a, uint32(lO)+uint32(_consts[35]))) = gy
	goto bm
eP:
	eM = base.I32_trunc_sat_f64_s(gz)
	if eM != 0 {
		goto k2
	}
	if bJ != 4 {
		goto bn
	}
k2:
	sO = *(*int32)(unsafe.Add(a, _consts[6]))
	if bJ&-129 != 67 {
		goto k3
	}
	if uint32(eM) < uint32(sO) {
		goto bn
	}
k3:
	if eM < 1 {
		goto k4
	}
	if !(uint32(eM) < uint32(sO)) {
	}
k4:
	BF = 0
	lP = *(*int32)(unsafe.Add(a, _consts[31]))
	lQ = *(*int32)(unsafe.Add(a, _consts[32]))
	if lQ != 16 {
		goto k5
	}
	bK = lP << 4
	BG = 0
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[33]))) = BG
	BH = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[34]))) = bJ
	LU = *(*float64)(unsafe.Add(a, uint32(bK)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(bK)+uint32(_consts[35]))) = gz
	*(*int32)(unsafe.Add(a, _consts[31])) = (lP + 1) & 15
	Fn2516(m, LU, BH)
	a = m.M
	goto c3
bn:
	goto c3
k5:
	BI = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = lQ + 1
	lR = (lP + lQ) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[33]))) = BI
	*(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[34]))) = bJ
	*(*float64)(unsafe.Add(a, uint32(lR)+uint32(_consts[35]))) = gz
	goto bn
eQ:
	eN = base.I32_trunc_sat_f64_s(gA)
	if eN != 0 {
		goto k6
	}
	if bL != 4 {
		goto bo
	}
k6:
	sP = *(*int32)(unsafe.Add(a, _consts[6]))
	if bL&-129 != 67 {
		goto k7
	}
	if uint32(eN) < uint32(sP) {
		goto bo
	}
k7:
	if eN < 1 {
		goto k8
	}
	if !(uint32(eN) < uint32(sP)) {
	}
k8:
	BL = 0
	lS = *(*int32)(unsafe.Add(a, _consts[31]))
	lT = *(*int32)(unsafe.Add(a, _consts[32]))
	if lT != 16 {
		goto k9
	}
	bM = lS << 4
	BM = 0
	*(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[33]))) = BM
	BN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[34]))) = bL
	LV = *(*float64)(unsafe.Add(a, uint32(bM)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(bM)+uint32(_consts[35]))) = gA
	*(*int32)(unsafe.Add(a, _consts[31])) = (lS + 1) & 15
	Fn2516(m, LV, BN)
	a = m.M
	goto c4
bo:
	goto c4
k9:
	BO = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = lT + 1
	lU = (lS + lT) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[33]))) = BO
	*(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[34]))) = bL
	*(*float64)(unsafe.Add(a, uint32(lU)+uint32(_consts[35]))) = gA
	goto bo
eR:
	eO = base.I32_trunc_sat_f64_s(gB)
	if eO != 0 {
		goto la
	}
	if bN != 4 {
		goto bp
	}
la:
	sQ = *(*int32)(unsafe.Add(a, _consts[6]))
	if bN&-129 != 67 {
		goto lb
	}
	if uint32(eO) < uint32(sQ) {
		goto bp
	}
lb:
	if eO < 1 {
		goto lc
	}
	if !(uint32(eO) < uint32(sQ)) {
	}
lc:
	BR = 0
	lV = *(*int32)(unsafe.Add(a, _consts[31]))
	lW = *(*int32)(unsafe.Add(a, _consts[32]))
	if lW != 16 {
		goto ld
	}
	bO = lV << 4
	BS = 0
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[33]))) = BS
	BT = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[34]))) = bN
	LW = *(*float64)(unsafe.Add(a, uint32(bO)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(bO)+uint32(_consts[35]))) = gB
	*(*int32)(unsafe.Add(a, _consts[31])) = (lV + 1) & 15
	Fn2516(m, LW, BT)
	a = m.M
	goto c5
bp:
	goto c5
ld:
	BU = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = lW + 1
	lX = (lV + lW) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[33]))) = BU
	*(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[34]))) = bN
	*(*float64)(unsafe.Add(a, uint32(lX)+uint32(_consts[35]))) = gB
	goto bp
eS:
	eP = base.I32_trunc_sat_f64_s(gC)
	if eP != 0 {
		goto le
	}
	if bP != 4 {
		goto bq
	}
le:
	sR = *(*int32)(unsafe.Add(a, _consts[6]))
	if bP&-129 != 67 {
		goto lf
	}
	if uint32(eP) < uint32(sR) {
		goto bq
	}
lf:
	if eP < 1 {
		goto lg
	}
	if !(uint32(eP) < uint32(sR)) {
	}
lg:
	BX = 0
	lY = *(*int32)(unsafe.Add(a, _consts[31]))
	lZ = *(*int32)(unsafe.Add(a, _consts[32]))
	if lZ != 16 {
		goto lh
	}
	bQ = lY << 4
	BY = 0
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[33]))) = BY
	BZ = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[34]))) = bP
	LX = *(*float64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[35]))) = gC
	*(*int32)(unsafe.Add(a, _consts[31])) = (lY + 1) & 15
	Fn2516(m, LX, BZ)
	a = m.M
	goto c6
bq:
	goto c6
lh:
	B0 = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = lZ + 1
	l0 = (lY + lZ) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[33]))) = B0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34]))) = bP
	*(*float64)(unsafe.Add(a, uint32(l0)+uint32(_consts[35]))) = gC
	goto bq
eT:
	eQ = base.I32_trunc_sat_f64_s(gD)
	if eQ != 0 {
		goto li
	}
	if bR != 4 {
		goto br
	}
li:
	sS = *(*int32)(unsafe.Add(a, _consts[6]))
	if bR&-129 != 67 {
		goto lj
	}
	if uint32(eQ) < uint32(sS) {
		goto br
	}
lj:
	if eQ < 1 {
		goto lk
	}
	if !(uint32(eQ) < uint32(sS)) {
	}
lk:
	B3 = 0
	l1 = *(*int32)(unsafe.Add(a, _consts[31]))
	l2 = *(*int32)(unsafe.Add(a, _consts[32]))
	if l2 != 16 {
		goto ll
	}
	bS = l1 << 4
	B4 = 0
	*(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[33]))) = B4
	B5 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[34]))) = bR
	LY = *(*float64)(unsafe.Add(a, uint32(bS)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(bS)+uint32(_consts[35]))) = gD
	*(*int32)(unsafe.Add(a, _consts[31])) = (l1 + 1) & 15
	Fn2516(m, LY, B5)
	a = m.M
	goto c7
br:
	goto c7
ll:
	B6 = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = l2 + 1
	l3 = (l1 + l2) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[33]))) = B6
	*(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[34]))) = bR
	*(*float64)(unsafe.Add(a, uint32(l3)+uint32(_consts[35]))) = gD
	goto br
eU:
	eR = base.I32_trunc_sat_f64_s(gE)
	if eR != 0 {
		goto lm
	}
	if bT != 4 {
		goto bs
	}
lm:
	sT = *(*int32)(unsafe.Add(a, _consts[6]))
	if bT&-129 != 67 {
		goto ln
	}
	if uint32(eR) < uint32(sT) {
		goto bs
	}
ln:
	if eR < 1 {
		goto lo
	}
	if !(uint32(eR) < uint32(sT)) {
	}
lo:
	B9 = 0
	l4 = *(*int32)(unsafe.Add(a, _consts[31]))
	l5 = *(*int32)(unsafe.Add(a, _consts[32]))
	if l5 != 16 {
		goto lp
	}
	bU = l4 << 4
	Ca = 0
	*(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[33]))) = Ca
	Cb = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[34]))) = bT
	LZ = *(*float64)(unsafe.Add(a, uint32(bU)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(bU)+uint32(_consts[35]))) = gE
	*(*int32)(unsafe.Add(a, _consts[31])) = (l4 + 1) & 15
	Fn2516(m, LZ, Cb)
	a = m.M
	goto c8
bs:
	goto c8
lp:
	Cc = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = l5 + 1
	l6 = (l4 + l5) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[33]))) = Cc
	*(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[34]))) = bT
	*(*float64)(unsafe.Add(a, uint32(l6)+uint32(_consts[35]))) = gE
	goto bs
eV:
	eS = base.I32_trunc_sat_f64_s(gF)
	if eS != 0 {
		goto lq
	}
	if bV != 4 {
		goto bt
	}
lq:
	sU = *(*int32)(unsafe.Add(a, _consts[6]))
	if bV&-129 != 67 {
		goto lr
	}
	if uint32(eS) < uint32(sU) {
		goto bt
	}
lr:
	if eS < 1 {
		goto ls
	}
	if !(uint32(eS) < uint32(sU)) {
	}
ls:
	Cf = 0
	l7 = *(*int32)(unsafe.Add(a, _consts[31]))
	l8 = *(*int32)(unsafe.Add(a, _consts[32]))
	if l8 != 16 {
		goto lt
	}
	bW = l7 << 4
	Cg = 0
	*(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[33]))) = Cg
	Ch = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[34]))) = bV
	L0 = *(*float64)(unsafe.Add(a, uint32(bW)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(bW)+uint32(_consts[35]))) = gF
	*(*int32)(unsafe.Add(a, _consts[31])) = (l7 + 1) & 15
	Fn2516(m, L0, Ch)
	a = m.M
	goto c9
bt:
	goto c9
lt:
	Ci = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = l8 + 1
	l9 = (l7 + l8) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[33]))) = Ci
	*(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[34]))) = bV
	*(*float64)(unsafe.Add(a, uint32(l9)+uint32(_consts[35]))) = gF
	goto bt
eW:
	eT = base.I32_trunc_sat_f64_s(gG)
	if eT != 0 {
		goto lu
	}
	if bX != 4 {
		goto bu
	}
lu:
	sV = *(*int32)(unsafe.Add(a, _consts[6]))
	if bX&-129 != 67 {
		goto lv
	}
	if uint32(eT) < uint32(sV) {
		goto bu
	}
lv:
	if eT < 1 {
		goto lw
	}
	if !(uint32(eT) < uint32(sV)) {
	}
lw:
	Cl = 0
	ma = *(*int32)(unsafe.Add(a, _consts[31]))
	mb = *(*int32)(unsafe.Add(a, _consts[32]))
	if mb != 16 {
		goto lx
	}
	bY = ma << 4
	Cm = 0
	*(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[33]))) = Cm
	Cn = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[34]))) = bX
	L3 = *(*float64)(unsafe.Add(a, uint32(bY)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(bY)+uint32(_consts[35]))) = gG
	*(*int32)(unsafe.Add(a, _consts[31])) = (ma + 1) & 15
	Fn2516(m, L3, Cn)
	a = m.M
	goto da
bu:
	goto da
lx:
	Co = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = mb + 1
	mc = (ma + mb) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[33]))) = Co
	*(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[34]))) = bX
	*(*float64)(unsafe.Add(a, uint32(mc)+uint32(_consts[35]))) = gG
	goto bu
eX:
	eU = base.I32_trunc_sat_f64_s(gH)
	if eU != 0 {
		goto ly
	}
	if bZ != 4 {
		goto bv
	}
ly:
	sW = *(*int32)(unsafe.Add(a, _consts[6]))
	if bZ&-129 != 67 {
		goto lz
	}
	if uint32(eU) < uint32(sW) {
		goto bv
	}
lz:
	if eU < 1 {
		goto lA
	}
	if !(uint32(eU) < uint32(sW)) {
	}
lA:
	Cr = 0
	md = *(*int32)(unsafe.Add(a, _consts[31]))
	me = *(*int32)(unsafe.Add(a, _consts[32]))
	if me != 16 {
		goto lB
	}
	b0 = md << 4
	Cs = 0
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[33]))) = Cs
	Ct = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[34]))) = bZ
	L6 = *(*float64)(unsafe.Add(a, uint32(b0)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(b0)+uint32(_consts[35]))) = gH
	*(*int32)(unsafe.Add(a, _consts[31])) = (md + 1) & 15
	Fn2516(m, L6, Ct)
	a = m.M
	goto db
bv:
	goto db
lB:
	Cu = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = me + 1
	mf = (md + me) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[33]))) = Cu
	*(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[34]))) = bZ
	*(*float64)(unsafe.Add(a, uint32(mf)+uint32(_consts[35]))) = gH
	goto bv
eY:
	eV = base.I32_trunc_sat_f64_s(gI)
	if eV != 0 {
		goto lC
	}
	if b1 != 4 {
		goto bw
	}
lC:
	sX = *(*int32)(unsafe.Add(a, _consts[6]))
	if b1&-129 != 67 {
		goto lD
	}
	if uint32(eV) < uint32(sX) {
		goto bw
	}
lD:
	if eV < 1 {
		goto lE
	}
	if !(uint32(eV) < uint32(sX)) {
	}
lE:
	Cx = 0
	mg = *(*int32)(unsafe.Add(a, _consts[31]))
	mh = *(*int32)(unsafe.Add(a, _consts[32]))
	if mh != 16 {
		goto lF
	}
	b2 = mg << 4
	Cy = 0
	*(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[33]))) = Cy
	Cz = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[34]))) = b1
	L7 = *(*float64)(unsafe.Add(a, uint32(b2)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(b2)+uint32(_consts[35]))) = gI
	*(*int32)(unsafe.Add(a, _consts[31])) = (mg + 1) & 15
	Fn2516(m, L7, Cz)
	a = m.M
	goto dc
bw:
	goto dc
lF:
	CA = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = mh + 1
	mi = (mg + mh) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[33]))) = CA
	*(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[34]))) = b1
	*(*float64)(unsafe.Add(a, uint32(mi)+uint32(_consts[35]))) = gI
	goto bw
eZ:
	mk = base.I32_trunc_sat_f64_s(gJ)
	if mk != 0 {
		goto lG
	}
lH:
	goto g
lG:
	CD = *(*int32)(unsafe.Add(a, _consts[6]))
	if mk < 1 {
		goto lI
	}
	if !(uint32(mk) < uint32(CD)) {
	}
lI:
	CE = 0
	ml = *(*int32)(unsafe.Add(a, _consts[31]))
	mm = *(*int32)(unsafe.Add(a, _consts[32]))
	if mm == 16 {
		b3 = ml << 4
		CF = 0
		*(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[33]))) = CF
		CG = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[34])))
		*(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[34]))) = mj
		L9 = *(*float64)(unsafe.Add(a, uint32(b3)+uint32(_consts[35])))
		*(*float64)(unsafe.Add(a, uint32(b3)+uint32(_consts[35]))) = gJ
		*(*int32)(unsafe.Add(a, _consts[31])) = (ml + 1) & 15
		Fn2516(m, L9, CG)
		a = m.M
		goto g
	}
	CH = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = mm + 1
	mn = (ml + mm) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[33]))) = CH
	*(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[34]))) = mj
	*(*float64)(unsafe.Add(a, uint32(mn)+uint32(_consts[35]))) = gJ
	goto lH
e0:
	mp = base.I32_trunc_sat_f64_s(gK)
	if mp != 0 {
		goto lJ
	}
lK:
	goto h
lJ:
	CK = *(*int32)(unsafe.Add(a, _consts[6]))
	if mp < 1 {
		goto lL
	}
	if !(uint32(mp) < uint32(CK)) {
	}
lL:
	CL = 0
	mq = *(*int32)(unsafe.Add(a, _consts[31]))
	mr = *(*int32)(unsafe.Add(a, _consts[32]))
	if mr == 16 {
		b4 = mq << 4
		CM = 0
		*(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[33]))) = CM
		CN = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[34])))
		*(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[34]))) = mo
		Ma = *(*float64)(unsafe.Add(a, uint32(b4)+uint32(_consts[35])))
		*(*float64)(unsafe.Add(a, uint32(b4)+uint32(_consts[35]))) = gK
		*(*int32)(unsafe.Add(a, _consts[31])) = (mq + 1) & 15
		Fn2516(m, Ma, CN)
		a = m.M
		goto h
	}
	CO = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = mr + 1
	ms = (mq + mr) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[33]))) = CO
	*(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[34]))) = mo
	*(*float64)(unsafe.Add(a, uint32(ms)+uint32(_consts[35]))) = gK
	goto lK
e1:
	mu = base.I32_trunc_sat_f64_s(gL)
	if mu != 0 {
		goto lM
	}
lN:
	goto i
lM:
	CR = *(*int32)(unsafe.Add(a, _consts[6]))
	if mu < 1 {
		goto lO
	}
	if !(uint32(mu) < uint32(CR)) {
	}
lO:
	CS = 0
	mv = *(*int32)(unsafe.Add(a, _consts[31]))
	mw = *(*int32)(unsafe.Add(a, _consts[32]))
	if mw == 16 {
		b5 = mv << 4
		CT = 0
		*(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[33]))) = CT
		CU = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[34])))
		*(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[34]))) = mt
		Mb = *(*float64)(unsafe.Add(a, uint32(b5)+uint32(_consts[35])))
		*(*float64)(unsafe.Add(a, uint32(b5)+uint32(_consts[35]))) = gL
		*(*int32)(unsafe.Add(a, _consts[31])) = (mv + 1) & 15
		Fn2516(m, Mb, CU)
		a = m.M
		goto i
	}
	CV = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = mw + 1
	mx = (mv + mw) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[33]))) = CV
	*(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[34]))) = mt
	*(*float64)(unsafe.Add(a, uint32(mx)+uint32(_consts[35]))) = gL
	goto lN
e2:
	eW = base.I32_trunc_sat_f64_s(gM)
	if eW != 0 {
		goto lP
	}
	if b6 != 4 {
		goto bx
	}
lP:
	s1 = *(*int32)(unsafe.Add(a, _consts[6]))
	if b6&-129 != 67 {
		goto lQ
	}
	if uint32(eW) < uint32(s1) {
		goto bx
	}
lQ:
	if eW < 1 {
		goto lR
	}
	if !(uint32(eW) < uint32(s1)) {
	}
lR:
	CY = 0
	my = *(*int32)(unsafe.Add(a, _consts[31]))
	mz = *(*int32)(unsafe.Add(a, _consts[32]))
	if mz != 16 {
		goto lS
	}
	b7 = my << 4
	CZ = 0
	*(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[33]))) = CZ
	C0 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[34]))) = b6
	Mc = *(*float64)(unsafe.Add(a, uint32(b7)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(b7)+uint32(_consts[35]))) = gM
	*(*int32)(unsafe.Add(a, _consts[31])) = (my + 1) & 15
	Fn2516(m, Mc, C0)
	a = m.M
	goto dd
bx:
	goto dd
lS:
	C1 = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = mz + 1
	mA = (my + mz) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[33]))) = C1
	*(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[34]))) = b6
	*(*float64)(unsafe.Add(a, uint32(mA)+uint32(_consts[35]))) = gM
	goto bx
e3:
	eX = base.I32_trunc_sat_f64_s(gN)
	if eX != 0 {
		goto lT
	}
	if b8 != 4 {
		goto by
	}
lT:
	s2 = *(*int32)(unsafe.Add(a, _consts[6]))
	if b8&-129 != 67 {
		goto lU
	}
	if uint32(eX) < uint32(s2) {
		goto by
	}
lU:
	if eX < 1 {
		goto lV
	}
	if !(uint32(eX) < uint32(s2)) {
	}
lV:
	C4 = 0
	mB = *(*int32)(unsafe.Add(a, _consts[31]))
	mC = *(*int32)(unsafe.Add(a, _consts[32]))
	if mC != 16 {
		goto lW
	}
	b9 = mB << 4
	C5 = 0
	*(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[33]))) = C5
	C6 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[34]))) = b8
	Md = *(*float64)(unsafe.Add(a, uint32(b9)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(b9)+uint32(_consts[35]))) = gN
	*(*int32)(unsafe.Add(a, _consts[31])) = (mB + 1) & 15
	Fn2516(m, Md, C6)
	a = m.M
	goto de
by:
	goto de
lW:
	C7 = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = mC + 1
	mD = (mB + mC) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[33]))) = C7
	*(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[34]))) = b8
	*(*float64)(unsafe.Add(a, uint32(mD)+uint32(_consts[35]))) = gN
	goto by
e4:
	eY = base.I32_trunc_sat_f64_s(gO)
	if eY != 0 {
		goto lX
	}
	if ca != 4 {
		goto bz
	}
lX:
	s3 = *(*int32)(unsafe.Add(a, _consts[6]))
	if ca&-129 != 67 {
		goto lY
	}
	if uint32(eY) < uint32(s3) {
		goto bz
	}
lY:
	if eY < 1 {
		goto lZ
	}
	if !(uint32(eY) < uint32(s3)) {
	}
lZ:
	Da = 0
	mE = *(*int32)(unsafe.Add(a, _consts[31]))
	mF = *(*int32)(unsafe.Add(a, _consts[32]))
	if mF != 16 {
		goto l0
	}
	cb = mE << 4
	Db = 0
	*(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[33]))) = Db
	Dc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[34]))) = ca
	Me = *(*float64)(unsafe.Add(a, uint32(cb)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(cb)+uint32(_consts[35]))) = gO
	*(*int32)(unsafe.Add(a, _consts[31])) = (mE + 1) & 15
	Fn2516(m, Me, Dc)
	a = m.M
	goto df
bz:
	goto df
l0:
	Dd = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = mF + 1
	mG = (mE + mF) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[33]))) = Dd
	*(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[34]))) = ca
	*(*float64)(unsafe.Add(a, uint32(mG)+uint32(_consts[35]))) = gO
	goto bz
e5:
	eZ = base.I32_trunc_sat_f64_s(gP)
	if eZ != 0 {
		goto l1
	}
	if cc != 4 {
		goto bA
	}
l1:
	s4 = *(*int32)(unsafe.Add(a, _consts[6]))
	if cc&-129 != 67 {
		goto l2
	}
	if uint32(eZ) < uint32(s4) {
		goto bA
	}
l2:
	if eZ < 1 {
		goto l3
	}
	if !(uint32(eZ) < uint32(s4)) {
	}
l3:
	Dg = 0
	mH = *(*int32)(unsafe.Add(a, _consts[31]))
	mI = *(*int32)(unsafe.Add(a, _consts[32]))
	if mI != 16 {
		goto l4
	}
	cd = mH << 4
	Dh = 0
	*(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[33]))) = Dh
	Di = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[34]))) = cc
	Mf = *(*float64)(unsafe.Add(a, uint32(cd)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(cd)+uint32(_consts[35]))) = gP
	*(*int32)(unsafe.Add(a, _consts[31])) = (mH + 1) & 15
	Fn2516(m, Mf, Di)
	a = m.M
	goto dg
bA:
	goto dg
l4:
	Dj = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = mI + 1
	mJ = (mH + mI) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[33]))) = Dj
	*(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[34]))) = cc
	*(*float64)(unsafe.Add(a, uint32(mJ)+uint32(_consts[35]))) = gP
	goto bA
e6:
	e0 = base.I32_trunc_sat_f64_s(gQ)
	if e0 != 0 {
		goto l5
	}
	if ce != 4 {
		goto bB
	}
l5:
	s5 = *(*int32)(unsafe.Add(a, _consts[6]))
	if ce&-129 != 67 {
		goto l6
	}
	if uint32(e0) < uint32(s5) {
		goto bB
	}
l6:
	if e0 < 1 {
		goto l7
	}
	if !(uint32(e0) < uint32(s5)) {
	}
l7:
	Dm = 0
	mK = *(*int32)(unsafe.Add(a, _consts[31]))
	mL = *(*int32)(unsafe.Add(a, _consts[32]))
	if mL != 16 {
		goto l8
	}
	cf = mK << 4
	Dn = 0
	*(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[33]))) = Dn
	Do = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[34]))) = ce
	Mg = *(*float64)(unsafe.Add(a, uint32(cf)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(cf)+uint32(_consts[35]))) = gQ
	*(*int32)(unsafe.Add(a, _consts[31])) = (mK + 1) & 15
	Fn2516(m, Mg, Do)
	a = m.M
	goto dh
bB:
	goto dh
l8:
	Dp = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = mL + 1
	mM = (mK + mL) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[33]))) = Dp
	*(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[34]))) = ce
	*(*float64)(unsafe.Add(a, uint32(mM)+uint32(_consts[35]))) = gQ
	goto bB
e7:
	mO = base.I32_trunc_sat_f64_s(gR)
	if mO != 0 {
		goto l9
	}
ma:
	goto j
l9:
	Ds = *(*int32)(unsafe.Add(a, _consts[6]))
	if mO < 1 {
		goto mb
	}
	if !(uint32(mO) < uint32(Ds)) {
	}
mb:
	Dt = 0
	mP = *(*int32)(unsafe.Add(a, _consts[31]))
	mQ = *(*int32)(unsafe.Add(a, _consts[32]))
	if mQ == 16 {
		cg = mP << 4
		Du = 0
		*(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[33]))) = Du
		Dv = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[34])))
		*(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[34]))) = mN
		Mh = *(*float64)(unsafe.Add(a, uint32(cg)+uint32(_consts[35])))
		*(*float64)(unsafe.Add(a, uint32(cg)+uint32(_consts[35]))) = gR
		*(*int32)(unsafe.Add(a, _consts[31])) = (mP + 1) & 15
		Fn2516(m, Mh, Dv)
		a = m.M
		goto j
	}
	Dw = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = mQ + 1
	mR = (mP + mQ) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[33]))) = Dw
	*(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[34]))) = mN
	*(*float64)(unsafe.Add(a, uint32(mR)+uint32(_consts[35]))) = gR
	goto ma
e8:
	e1 = base.I32_trunc_sat_f64_s(gS)
	if e1 != 0 {
		goto mc
	}
	if ch != 4 {
		goto bC
	}
mc:
	s7 = *(*int32)(unsafe.Add(a, _consts[6]))
	if ch&-129 != 67 {
		goto md
	}
	if uint32(e1) < uint32(s7) {
		goto bC
	}
md:
	if e1 < 1 {
		goto me
	}
	if !(uint32(e1) < uint32(s7)) {
	}
me:
	Dz = 0
	mS = *(*int32)(unsafe.Add(a, _consts[31]))
	mT = *(*int32)(unsafe.Add(a, _consts[32]))
	if mT != 16 {
		goto mf
	}
	ci = mS << 4
	DA = 0
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[33]))) = DA
	DB = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[34]))) = ch
	Mi = *(*float64)(unsafe.Add(a, uint32(ci)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(ci)+uint32(_consts[35]))) = gS
	*(*int32)(unsafe.Add(a, _consts[31])) = (mS + 1) & 15
	Fn2516(m, Mi, DB)
	a = m.M
	goto di
bC:
	goto di
mf:
	DC = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = mT + 1
	mU = (mS + mT) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[33]))) = DC
	*(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[34]))) = ch
	*(*float64)(unsafe.Add(a, uint32(mU)+uint32(_consts[35]))) = gS
	goto bC
e9:
	e2 = base.I32_trunc_sat_f64_s(gT)
	if e2 != 0 {
		goto mg
	}
	if cj != 4 {
		goto bD
	}
mg:
	s8 = *(*int32)(unsafe.Add(a, _consts[6]))
	if cj&-129 != 67 {
		goto mh
	}
	if uint32(e2) < uint32(s8) {
		goto bD
	}
mh:
	if e2 < 1 {
		goto mi
	}
	if !(uint32(e2) < uint32(s8)) {
	}
mi:
	DF = 0
	mV = *(*int32)(unsafe.Add(a, _consts[31]))
	mW = *(*int32)(unsafe.Add(a, _consts[32]))
	if mW != 16 {
		goto mj
	}
	ck = mV << 4
	DG = 0
	*(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[33]))) = DG
	DH = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[34]))) = cj
	Mj = *(*float64)(unsafe.Add(a, uint32(ck)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(ck)+uint32(_consts[35]))) = gT
	*(*int32)(unsafe.Add(a, _consts[31])) = (mV + 1) & 15
	Fn2516(m, Mj, DH)
	a = m.M
	goto dj
bD:
	goto dj
mj:
	DI = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = mW + 1
	mX = (mV + mW) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[33]))) = DI
	*(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[34]))) = cj
	*(*float64)(unsafe.Add(a, uint32(mX)+uint32(_consts[35]))) = gT
	goto bD
fa:
	e3 = base.I32_trunc_sat_f64_s(gU)
	if e3 != 0 {
		goto mk
	}
	if cl != 4 {
		goto bE
	}
mk:
	s9 = *(*int32)(unsafe.Add(a, _consts[6]))
	if cl&-129 != 67 {
		goto ml
	}
	if uint32(e3) < uint32(s9) {
		goto bE
	}
ml:
	if e3 < 1 {
		goto mm
	}
	if !(uint32(e3) < uint32(s9)) {
	}
mm:
	DL = 0
	mY = *(*int32)(unsafe.Add(a, _consts[31]))
	mZ = *(*int32)(unsafe.Add(a, _consts[32]))
	if mZ != 16 {
		goto mn
	}
	cm = mY << 4
	DM = 0
	*(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[33]))) = DM
	DN = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[34]))) = cl
	Mk = *(*float64)(unsafe.Add(a, uint32(cm)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(cm)+uint32(_consts[35]))) = gU
	*(*int32)(unsafe.Add(a, _consts[31])) = (mY + 1) & 15
	Fn2516(m, Mk, DN)
	a = m.M
	goto dk
bE:
	goto dk
mn:
	DO = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = mZ + 1
	m0 = (mY + mZ) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[33]))) = DO
	*(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[34]))) = cl
	*(*float64)(unsafe.Add(a, uint32(m0)+uint32(_consts[35]))) = gU
	goto bE
fb:
	e4 = base.I32_trunc_sat_f64_s(gV)
	if e4 != 0 {
		goto mo
	}
	if cn != 4 {
		goto bF
	}
mo:
	ta = *(*int32)(unsafe.Add(a, _consts[6]))
	if cn&-129 != 67 {
		goto mp
	}
	if uint32(e4) < uint32(ta) {
		goto bF
	}
mp:
	if e4 < 1 {
		goto mq
	}
	if !(uint32(e4) < uint32(ta)) {
	}
mq:
	DR = 0
	m1 = *(*int32)(unsafe.Add(a, _consts[31]))
	m2 = *(*int32)(unsafe.Add(a, _consts[32]))
	if m2 != 16 {
		goto mr
	}
	co = m1 << 4
	DS = 0
	*(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[33]))) = DS
	DT = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[34]))) = cn
	Ml = *(*float64)(unsafe.Add(a, uint32(co)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(co)+uint32(_consts[35]))) = gV
	*(*int32)(unsafe.Add(a, _consts[31])) = (m1 + 1) & 15
	Fn2516(m, Ml, DT)
	a = m.M
	goto dl
bF:
	goto dl
mr:
	DU = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = m2 + 1
	m3 = (m1 + m2) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[33]))) = DU
	*(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[34]))) = cn
	*(*float64)(unsafe.Add(a, uint32(m3)+uint32(_consts[35]))) = gV
	goto bF
fc:
	e5 = base.I32_trunc_sat_f64_s(gW)
	if e5 != 0 {
		goto ms
	}
	if cp != 4 {
		goto bG
	}
ms:
	tb = *(*int32)(unsafe.Add(a, _consts[6]))
	if cp&-129 != 67 {
		goto mt
	}
	if uint32(e5) < uint32(tb) {
		goto bG
	}
mt:
	if e5 < 1 {
		goto mu
	}
	if !(uint32(e5) < uint32(tb)) {
	}
mu:
	DX = 0
	m4 = *(*int32)(unsafe.Add(a, _consts[31]))
	m5 = *(*int32)(unsafe.Add(a, _consts[32]))
	if m5 != 16 {
		goto mv
	}
	cq = m4 << 4
	DY = 0
	*(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[33]))) = DY
	DZ = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[34]))) = cp
	Mm = *(*float64)(unsafe.Add(a, uint32(cq)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(cq)+uint32(_consts[35]))) = gW
	*(*int32)(unsafe.Add(a, _consts[31])) = (m4 + 1) & 15
	Fn2516(m, Mm, DZ)
	a = m.M
	goto dm
bG:
	goto dm
mv:
	D0 = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = m5 + 1
	m6 = (m4 + m5) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[33]))) = D0
	*(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[34]))) = cp
	*(*float64)(unsafe.Add(a, uint32(m6)+uint32(_consts[35]))) = gW
	goto bG
fd:
	e6 = base.I32_trunc_sat_f64_s(gX)
	if e6 != 0 {
		goto mw
	}
	if cr != 4 {
		goto bH
	}
mw:
	tc = *(*int32)(unsafe.Add(a, _consts[6]))
	if cr&-129 != 67 {
		goto mx
	}
	if uint32(e6) < uint32(tc) {
		goto bH
	}
mx:
	if e6 < 1 {
		goto my
	}
	if !(uint32(e6) < uint32(tc)) {
	}
my:
	D3 = 0
	m7 = *(*int32)(unsafe.Add(a, _consts[31]))
	m8 = *(*int32)(unsafe.Add(a, _consts[32]))
	if m8 != 16 {
		goto mz
	}
	cs = m7 << 4
	D4 = 0
	*(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[33]))) = D4
	D5 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[34]))) = cr
	Mn = *(*float64)(unsafe.Add(a, uint32(cs)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(cs)+uint32(_consts[35]))) = gX
	*(*int32)(unsafe.Add(a, _consts[31])) = (m7 + 1) & 15
	Fn2516(m, Mn, D5)
	a = m.M
	goto dn
bH:
	goto dn
mz:
	D6 = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = m8 + 1
	m9 = (m7 + m8) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[33]))) = D6
	*(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[34]))) = cr
	*(*float64)(unsafe.Add(a, uint32(m9)+uint32(_consts[35]))) = gX
	goto bH
fe:
	e7 = base.I32_trunc_sat_f64_s(gY)
	if e7 != 0 {
		goto mA
	}
	if ct != 4 {
		goto bI
	}
mA:
	td = *(*int32)(unsafe.Add(a, _consts[6]))
	if ct&-129 != 67 {
		goto mB
	}
	if uint32(e7) < uint32(td) {
		goto bI
	}
mB:
	if e7 < 1 {
		goto mC
	}
	if !(uint32(e7) < uint32(td)) {
	}
mC:
	D9 = 0
	na = *(*int32)(unsafe.Add(a, _consts[31]))
	nb = *(*int32)(unsafe.Add(a, _consts[32]))
	if nb != 16 {
		goto mD
	}
	cu = na << 4
	Ea = 0
	*(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[33]))) = Ea
	Eb = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[34]))) = ct
	Mo = *(*float64)(unsafe.Add(a, uint32(cu)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(cu)+uint32(_consts[35]))) = gY
	*(*int32)(unsafe.Add(a, _consts[31])) = (na + 1) & 15
	Fn2516(m, Mo, Eb)
	a = m.M
	goto do
bI:
	goto do
mD:
	Ec = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = nb + 1
	nc = (na + nb) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[33]))) = Ec
	*(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[34]))) = ct
	*(*float64)(unsafe.Add(a, uint32(nc)+uint32(_consts[35]))) = gY
	goto bI
ff:
	e8 = base.I32_trunc_sat_f64_s(gZ)
	if e8 != 0 {
		goto mE
	}
	if cv != 4 {
		goto bJ
	}
mE:
	te = *(*int32)(unsafe.Add(a, _consts[6]))
	if cv&-129 != 67 {
		goto mF
	}
	if uint32(e8) < uint32(te) {
		goto bJ
	}
mF:
	if e8 < 1 {
		goto mG
	}
	if !(uint32(e8) < uint32(te)) {
	}
mG:
	Ef = 0
	nd = *(*int32)(unsafe.Add(a, _consts[31]))
	ne = *(*int32)(unsafe.Add(a, _consts[32]))
	if ne != 16 {
		goto mH
	}
	cw = nd << 4
	Eg = 0
	*(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[33]))) = Eg
	Eh = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[34]))) = cv
	Mp = *(*float64)(unsafe.Add(a, uint32(cw)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(cw)+uint32(_consts[35]))) = gZ
	*(*int32)(unsafe.Add(a, _consts[31])) = (nd + 1) & 15
	Fn2516(m, Mp, Eh)
	a = m.M
	goto dp
bJ:
	goto dp
mH:
	Ei = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = ne + 1
	nf = (nd + ne) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[33]))) = Ei
	*(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[34]))) = cv
	*(*float64)(unsafe.Add(a, uint32(nf)+uint32(_consts[35]))) = gZ
	goto bJ
fg:
	nh = base.I32_trunc_sat_f64_s(g0)
	if nh != 0 {
		goto mI
	}
mJ:
	goto k
mI:
	El = *(*int32)(unsafe.Add(a, _consts[6]))
	if nh < 1 {
		goto mK
	}
	if !(uint32(nh) < uint32(El)) {
	}
mK:
	Em = 0
	ni = *(*int32)(unsafe.Add(a, _consts[31]))
	nj = *(*int32)(unsafe.Add(a, _consts[32]))
	if nj == 16 {
		cx = ni << 4
		En = 0
		*(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[33]))) = En
		Eo = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[34])))
		*(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[34]))) = ng
		Mq = *(*float64)(unsafe.Add(a, uint32(cx)+uint32(_consts[35])))
		*(*float64)(unsafe.Add(a, uint32(cx)+uint32(_consts[35]))) = g0
		*(*int32)(unsafe.Add(a, _consts[31])) = (ni + 1) & 15
		Fn2516(m, Mq, Eo)
		a = m.M
		goto k
	}
	Ep = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = nj + 1
	nk = (ni + nj) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[33]))) = Ep
	*(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[34]))) = ng
	*(*float64)(unsafe.Add(a, uint32(nk)+uint32(_consts[35]))) = g0
	goto mJ
fh:
	nm = base.I32_trunc_sat_f64_s(g1)
	if nm != 0 {
		goto mL
	}
mM:
	goto l
mL:
	Es = *(*int32)(unsafe.Add(a, _consts[6]))
	if nm < 1 {
		goto mN
	}
	if !(uint32(nm) < uint32(Es)) {
	}
mN:
	Et = 0
	nn = *(*int32)(unsafe.Add(a, _consts[31]))
	no = *(*int32)(unsafe.Add(a, _consts[32]))
	if no == 16 {
		cy = nn << 4
		Eu = 0
		*(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[33]))) = Eu
		Ev = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[34])))
		*(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[34]))) = nl
		Mr = *(*float64)(unsafe.Add(a, uint32(cy)+uint32(_consts[35])))
		*(*float64)(unsafe.Add(a, uint32(cy)+uint32(_consts[35]))) = g1
		*(*int32)(unsafe.Add(a, _consts[31])) = (nn + 1) & 15
		Fn2516(m, Mr, Ev)
		a = m.M
		goto l
	}
	Ew = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = no + 1
	np = (nn + no) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[33]))) = Ew
	*(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[34]))) = nl
	*(*float64)(unsafe.Add(a, uint32(np)+uint32(_consts[35]))) = g1
	goto mM
fi:
	nr = base.I32_trunc_sat_f64_s(g2)
	if nr != 0 {
		goto mO
	}
mP:
	goto m
mO:
	Ez = *(*int32)(unsafe.Add(a, _consts[6]))
	if nr < 1 {
		goto mQ
	}
	if !(uint32(nr) < uint32(Ez)) {
	}
mQ:
	EA = 0
	ns = *(*int32)(unsafe.Add(a, _consts[31]))
	nt = *(*int32)(unsafe.Add(a, _consts[32]))
	if nt == 16 {
		cz = ns << 4
		EB = 0
		*(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[33]))) = EB
		EC = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[34])))
		*(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[34]))) = nq
		Ms = *(*float64)(unsafe.Add(a, uint32(cz)+uint32(_consts[35])))
		*(*float64)(unsafe.Add(a, uint32(cz)+uint32(_consts[35]))) = g2
		*(*int32)(unsafe.Add(a, _consts[31])) = (ns + 1) & 15
		Fn2516(m, Ms, EC)
		a = m.M
		goto m
	}
	ED = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = nt + 1
	nu = (ns + nt) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[33]))) = ED
	*(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[34]))) = nq
	*(*float64)(unsafe.Add(a, uint32(nu)+uint32(_consts[35]))) = g2
	goto mP
fj:
	nw = base.I32_trunc_sat_f64_s(g3)
	if nw != 0 {
		goto mR
	}
mS:
	goto n
mR:
	EG = *(*int32)(unsafe.Add(a, _consts[6]))
	if nw < 1 {
		goto mT
	}
	if !(uint32(nw) < uint32(EG)) {
	}
mT:
	EH = 0
	nx = *(*int32)(unsafe.Add(a, _consts[31]))
	ny = *(*int32)(unsafe.Add(a, _consts[32]))
	if ny == 16 {
		cA = nx << 4
		EI = 0
		*(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[33]))) = EI
		EJ = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[34])))
		*(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[34]))) = nv
		Mt = *(*float64)(unsafe.Add(a, uint32(cA)+uint32(_consts[35])))
		*(*float64)(unsafe.Add(a, uint32(cA)+uint32(_consts[35]))) = g3
		*(*int32)(unsafe.Add(a, _consts[31])) = (nx + 1) & 15
		Fn2516(m, Mt, EJ)
		a = m.M
		goto n
	}
	EK = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = ny + 1
	nz = (nx + ny) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[33]))) = EK
	*(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[34]))) = nv
	*(*float64)(unsafe.Add(a, uint32(nz)+uint32(_consts[35]))) = g3
	goto mS
fk:
	nB = base.I32_trunc_sat_f64_s(g4)
	if nB != 0 {
		goto mU
	}
mV:
	goto o
mU:
	EN = *(*int32)(unsafe.Add(a, _consts[6]))
	if nB < 1 {
		goto mW
	}
	if !(uint32(nB) < uint32(EN)) {
	}
mW:
	EO = 0
	nC = *(*int32)(unsafe.Add(a, _consts[31]))
	nD = *(*int32)(unsafe.Add(a, _consts[32]))
	if nD == 16 {
		cB = nC << 4
		EP = 0
		*(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[33]))) = EP
		EQ = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[34])))
		*(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[34]))) = nA
		Mu = *(*float64)(unsafe.Add(a, uint32(cB)+uint32(_consts[35])))
		*(*float64)(unsafe.Add(a, uint32(cB)+uint32(_consts[35]))) = g4
		*(*int32)(unsafe.Add(a, _consts[31])) = (nC + 1) & 15
		Fn2516(m, Mu, EQ)
		a = m.M
		goto o
	}
	ER = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = nD + 1
	nE = (nC + nD) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[33]))) = ER
	*(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[34]))) = nA
	*(*float64)(unsafe.Add(a, uint32(nE)+uint32(_consts[35]))) = g4
	goto mV
fl:
	e9 = base.I32_trunc_sat_f64_s(g5)
	if e9 != 0 {
		goto mX
	}
	if cC != 4 {
		goto bK
	}
mX:
	tk = *(*int32)(unsafe.Add(a, _consts[6]))
	if cC&-129 != 67 {
		goto mY
	}
	if uint32(e9) < uint32(tk) {
		goto bK
	}
mY:
	if e9 < 1 {
		goto mZ
	}
	if !(uint32(e9) < uint32(tk)) {
	}
mZ:
	EU = 0
	nF = *(*int32)(unsafe.Add(a, _consts[31]))
	nG = *(*int32)(unsafe.Add(a, _consts[32]))
	if nG != 16 {
		goto m0
	}
	cD = nF << 4
	EV = 0
	*(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[33]))) = EV
	EW = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[34]))) = cC
	Mv = *(*float64)(unsafe.Add(a, uint32(cD)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(cD)+uint32(_consts[35]))) = g5
	*(*int32)(unsafe.Add(a, _consts[31])) = (nF + 1) & 15
	Fn2516(m, Mv, EW)
	a = m.M
	goto dq
bK:
	goto dq
m0:
	EX = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = nG + 1
	nH = (nF + nG) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[33]))) = EX
	*(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[34]))) = cC
	*(*float64)(unsafe.Add(a, uint32(nH)+uint32(_consts[35]))) = g5
	goto bK
fm:
	nJ = base.I32_trunc_sat_f64_s(g6)
	if nJ != 0 {
		goto m1
	}
m2:
	goto p
m1:
	E0 = *(*int32)(unsafe.Add(a, _consts[6]))
	if nJ < 1 {
		goto m3
	}
	if !(uint32(nJ) < uint32(E0)) {
	}
m3:
	E1 = 0
	nK = *(*int32)(unsafe.Add(a, _consts[31]))
	nL = *(*int32)(unsafe.Add(a, _consts[32]))
	if nL == 16 {
		cE = nK << 4
		E2 = 0
		*(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[33]))) = E2
		E3 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[34])))
		*(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[34]))) = nI
		Mw = *(*float64)(unsafe.Add(a, uint32(cE)+uint32(_consts[35])))
		*(*float64)(unsafe.Add(a, uint32(cE)+uint32(_consts[35]))) = g6
		*(*int32)(unsafe.Add(a, _consts[31])) = (nK + 1) & 15
		Fn2516(m, Mw, E3)
		a = m.M
		goto p
	}
	E4 = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = nL + 1
	nM = (nK + nL) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[33]))) = E4
	*(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[34]))) = nI
	*(*float64)(unsafe.Add(a, uint32(nM)+uint32(_consts[35]))) = g6
	goto m2
fn:
	nO = base.I32_trunc_sat_f64_s(g7)
	if nO != 0 {
		goto m4
	}
m5:
	goto q
m4:
	E7 = *(*int32)(unsafe.Add(a, _consts[6]))
	if nO < 1 {
		goto m6
	}
	if !(uint32(nO) < uint32(E7)) {
	}
m6:
	E8 = 0
	nP = *(*int32)(unsafe.Add(a, _consts[31]))
	nQ = *(*int32)(unsafe.Add(a, _consts[32]))
	if nQ == 16 {
		cF = nP << 4
		E9 = 0
		*(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[33]))) = E9
		Fa = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[34])))
		*(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[34]))) = nN
		Mx = *(*float64)(unsafe.Add(a, uint32(cF)+uint32(_consts[35])))
		*(*float64)(unsafe.Add(a, uint32(cF)+uint32(_consts[35]))) = g7
		*(*int32)(unsafe.Add(a, _consts[31])) = (nP + 1) & 15
		Fn2516(m, Mx, Fa)
		a = m.M
		goto q
	}
	Fb = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = nQ + 1
	nR = (nP + nQ) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[33]))) = Fb
	*(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[34]))) = nN
	*(*float64)(unsafe.Add(a, uint32(nR)+uint32(_consts[35]))) = g7
	goto m5
fo:
	nT = base.I32_trunc_sat_f64_s(g8)
	if nT != 0 {
		goto m7
	}
m8:
	goto r
m7:
	Fe = *(*int32)(unsafe.Add(a, _consts[6]))
	if nT < 1 {
		goto m9
	}
	if !(uint32(nT) < uint32(Fe)) {
	}
m9:
	Ff = 0
	nU = *(*int32)(unsafe.Add(a, _consts[31]))
	nV = *(*int32)(unsafe.Add(a, _consts[32]))
	if nV == 16 {
		cG = nU << 4
		Fg = 0
		*(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[33]))) = Fg
		Fh = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[34])))
		*(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[34]))) = nS
		My = *(*float64)(unsafe.Add(a, uint32(cG)+uint32(_consts[35])))
		*(*float64)(unsafe.Add(a, uint32(cG)+uint32(_consts[35]))) = g8
		*(*int32)(unsafe.Add(a, _consts[31])) = (nU + 1) & 15
		Fn2516(m, My, Fh)
		a = m.M
		goto r
	}
	Fi = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = nV + 1
	nW = (nU + nV) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[33]))) = Fi
	*(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[34]))) = nS
	*(*float64)(unsafe.Add(a, uint32(nW)+uint32(_consts[35]))) = g8
	goto m8
fp:
	nY = base.I32_trunc_sat_f64_s(g9)
	if nY != 0 {
		goto na
	}
nb:
	goto s
na:
	Fl = *(*int32)(unsafe.Add(a, _consts[6]))
	if nY < 1 {
		goto nc
	}
	if !(uint32(nY) < uint32(Fl)) {
	}
nc:
	Fm = 0
	nZ = *(*int32)(unsafe.Add(a, _consts[31]))
	n0 = *(*int32)(unsafe.Add(a, _consts[32]))
	if n0 == 16 {
		cH = nZ << 4
		Fn = 0
		*(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[33]))) = Fn
		Fo = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[34])))
		*(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[34]))) = nX
		Mz = *(*float64)(unsafe.Add(a, uint32(cH)+uint32(_consts[35])))
		*(*float64)(unsafe.Add(a, uint32(cH)+uint32(_consts[35]))) = g9
		*(*int32)(unsafe.Add(a, _consts[31])) = (nZ + 1) & 15
		Fn2516(m, Mz, Fo)
		a = m.M
		goto s
	}
	Fp = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = n0 + 1
	n1 = (nZ + n0) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[33]))) = Fp
	*(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[34]))) = nX
	*(*float64)(unsafe.Add(a, uint32(n1)+uint32(_consts[35]))) = g9
	goto nb
fq:
	n3 = base.I32_trunc_sat_f64_s(ha)
	if n3 != 0 {
		goto nd
	}
ne:
	goto t
nd:
	Fs = *(*int32)(unsafe.Add(a, _consts[6]))
	if n3 < 1 {
		goto nf
	}
	if !(uint32(n3) < uint32(Fs)) {
	}
nf:
	Ft = 0
	n4 = *(*int32)(unsafe.Add(a, _consts[31]))
	n5 = *(*int32)(unsafe.Add(a, _consts[32]))
	if n5 == 16 {
		cI = n4 << 4
		Fu = 0
		*(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[33]))) = Fu
		Fv = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[34])))
		*(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[34]))) = n2
		MA = *(*float64)(unsafe.Add(a, uint32(cI)+uint32(_consts[35])))
		*(*float64)(unsafe.Add(a, uint32(cI)+uint32(_consts[35]))) = ha
		*(*int32)(unsafe.Add(a, _consts[31])) = (n4 + 1) & 15
		Fn2516(m, MA, Fv)
		a = m.M
		goto t
	}
	Fw = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = n5 + 1
	n6 = (n4 + n5) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[33]))) = Fw
	*(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[34]))) = n2
	*(*float64)(unsafe.Add(a, uint32(n6)+uint32(_consts[35]))) = ha
	goto ne
fr:
	n8 = base.I32_trunc_sat_f64_s(hb)
	if n8 != 0 {
		goto ng
	}
nh:
	goto u
ng:
	Fz = *(*int32)(unsafe.Add(a, _consts[6]))
	if n8 < 1 {
		goto ni
	}
	if !(uint32(n8) < uint32(Fz)) {
	}
ni:
	FA = 0
	n9 = *(*int32)(unsafe.Add(a, _consts[31]))
	oa = *(*int32)(unsafe.Add(a, _consts[32]))
	if oa == 16 {
		cJ = n9 << 4
		FB = 0
		*(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[33]))) = FB
		FC = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[34])))
		*(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[34]))) = n7
		MB = *(*float64)(unsafe.Add(a, uint32(cJ)+uint32(_consts[35])))
		*(*float64)(unsafe.Add(a, uint32(cJ)+uint32(_consts[35]))) = hb
		*(*int32)(unsafe.Add(a, _consts[31])) = (n9 + 1) & 15
		Fn2516(m, MB, FC)
		a = m.M
		goto u
	}
	FD = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = oa + 1
	ob = (n9 + oa) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[33]))) = FD
	*(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[34]))) = n7
	*(*float64)(unsafe.Add(a, uint32(ob)+uint32(_consts[35]))) = hb
	goto nh
fs:
	od = base.I32_trunc_sat_f64_s(hc)
	if od != 0 {
		goto nj
	}
nk:
	goto v
nj:
	FG = *(*int32)(unsafe.Add(a, _consts[6]))
	if od < 1 {
		goto nl
	}
	if !(uint32(od) < uint32(FG)) {
	}
nl:
	FH = 0
	oe = *(*int32)(unsafe.Add(a, _consts[31]))
	of = *(*int32)(unsafe.Add(a, _consts[32]))
	if of == 16 {
		cK = oe << 4
		FI = 0
		*(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[33]))) = FI
		FJ = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[34])))
		*(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[34]))) = oc
		MC = *(*float64)(unsafe.Add(a, uint32(cK)+uint32(_consts[35])))
		*(*float64)(unsafe.Add(a, uint32(cK)+uint32(_consts[35]))) = hc
		*(*int32)(unsafe.Add(a, _consts[31])) = (oe + 1) & 15
		Fn2516(m, MC, FJ)
		a = m.M
		goto v
	}
	FK = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = of + 1
	og = (oe + of) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[33]))) = FK
	*(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[34]))) = oc
	*(*float64)(unsafe.Add(a, uint32(og)+uint32(_consts[35]))) = hc
	goto nk
ft:
	oi = base.I32_trunc_sat_f64_s(hd)
	if oi != 0 {
		goto nm
	}
nn:
	goto w
nm:
	FN = *(*int32)(unsafe.Add(a, _consts[6]))
	if oi < 1 {
		goto no
	}
	if !(uint32(oi) < uint32(FN)) {
	}
no:
	FO = 0
	oj = *(*int32)(unsafe.Add(a, _consts[31]))
	ok = *(*int32)(unsafe.Add(a, _consts[32]))
	if ok == 16 {
		cL = oj << 4
		FP = 0
		*(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[33]))) = FP
		FQ = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[34])))
		*(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[34]))) = oh
		MD = *(*float64)(unsafe.Add(a, uint32(cL)+uint32(_consts[35])))
		*(*float64)(unsafe.Add(a, uint32(cL)+uint32(_consts[35]))) = hd
		*(*int32)(unsafe.Add(a, _consts[31])) = (oj + 1) & 15
		Fn2516(m, MD, FQ)
		a = m.M
		goto w
	}
	FR = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = ok + 1
	ol = (oj + ok) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[33]))) = FR
	*(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[34]))) = oh
	*(*float64)(unsafe.Add(a, uint32(ol)+uint32(_consts[35]))) = hd
	goto nn
fu:
	on = base.I32_trunc_sat_f64_s(he)
	if on != 0 {
		goto np
	}
nq:
	goto x
np:
	FU = *(*int32)(unsafe.Add(a, _consts[6]))
	if on < 1 {
		goto nr
	}
	if !(uint32(on) < uint32(FU)) {
	}
nr:
	FV = 0
	oo = *(*int32)(unsafe.Add(a, _consts[31]))
	op = *(*int32)(unsafe.Add(a, _consts[32]))
	if op == 16 {
		cM = oo << 4
		FW = 0
		*(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[33]))) = FW
		FX = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[34])))
		*(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[34]))) = om
		ME = *(*float64)(unsafe.Add(a, uint32(cM)+uint32(_consts[35])))
		*(*float64)(unsafe.Add(a, uint32(cM)+uint32(_consts[35]))) = he
		*(*int32)(unsafe.Add(a, _consts[31])) = (oo + 1) & 15
		Fn2516(m, ME, FX)
		a = m.M
		goto x
	}
	FY = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = op + 1
	oq = (oo + op) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[33]))) = FY
	*(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[34]))) = om
	*(*float64)(unsafe.Add(a, uint32(oq)+uint32(_consts[35]))) = he
	goto nq
fv:
	os = base.I32_trunc_sat_f64_s(hf)
	if os != 0 {
		goto ns
	}
nt:
	goto y
ns:
	F1 = *(*int32)(unsafe.Add(a, _consts[6]))
	if os < 1 {
		goto nu
	}
	if !(uint32(os) < uint32(F1)) {
	}
nu:
	F2 = 0
	ot = *(*int32)(unsafe.Add(a, _consts[31]))
	ou = *(*int32)(unsafe.Add(a, _consts[32]))
	if ou == 16 {
		cN = ot << 4
		F3 = 0
		*(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[33]))) = F3
		F4 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[34])))
		*(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[34]))) = or
		MF = *(*float64)(unsafe.Add(a, uint32(cN)+uint32(_consts[35])))
		*(*float64)(unsafe.Add(a, uint32(cN)+uint32(_consts[35]))) = hf
		*(*int32)(unsafe.Add(a, _consts[31])) = (ot + 1) & 15
		Fn2516(m, MF, F4)
		a = m.M
		goto y
	}
	F5 = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = ou + 1
	ov = (ot + ou) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[33]))) = F5
	*(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[34]))) = or
	*(*float64)(unsafe.Add(a, uint32(ov)+uint32(_consts[35]))) = hf
	goto nt
fw:
	ox = base.I32_trunc_sat_f64_s(hg)
	if ox != 0 {
		goto nv
	}
nw:
	goto z
nv:
	F8 = *(*int32)(unsafe.Add(a, _consts[6]))
	if ox < 1 {
		goto nx
	}
	if !(uint32(ox) < uint32(F8)) {
	}
nx:
	F9 = 0
	oy = *(*int32)(unsafe.Add(a, _consts[31]))
	oz = *(*int32)(unsafe.Add(a, _consts[32]))
	if oz == 16 {
		cO = oy << 4
		Ga = 0
		*(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[33]))) = Ga
		Gb = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[34])))
		*(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[34]))) = ow
		MG = *(*float64)(unsafe.Add(a, uint32(cO)+uint32(_consts[35])))
		*(*float64)(unsafe.Add(a, uint32(cO)+uint32(_consts[35]))) = hg
		*(*int32)(unsafe.Add(a, _consts[31])) = (oy + 1) & 15
		Fn2516(m, MG, Gb)
		a = m.M
		goto z
	}
	Gc = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = oz + 1
	oA = (oy + oz) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[33]))) = Gc
	*(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[34]))) = ow
	*(*float64)(unsafe.Add(a, uint32(oA)+uint32(_consts[35]))) = hg
	goto nw
fx:
	oC = base.I32_trunc_sat_f64_s(hh)
	if oC != 0 {
		goto ny
	}
nz:
	goto A
ny:
	Gf = *(*int32)(unsafe.Add(a, _consts[6]))
	if oC < 1 {
		goto nA
	}
	if !(uint32(oC) < uint32(Gf)) {
	}
nA:
	Gg = 0
	oD = *(*int32)(unsafe.Add(a, _consts[31]))
	oE = *(*int32)(unsafe.Add(a, _consts[32]))
	if oE == 16 {
		cP = oD << 4
		Gh = 0
		*(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[33]))) = Gh
		Gi = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[34])))
		*(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[34]))) = oB
		MH = *(*float64)(unsafe.Add(a, uint32(cP)+uint32(_consts[35])))
		*(*float64)(unsafe.Add(a, uint32(cP)+uint32(_consts[35]))) = hh
		*(*int32)(unsafe.Add(a, _consts[31])) = (oD + 1) & 15
		Fn2516(m, MH, Gi)
		a = m.M
		goto A
	}
	Gj = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = oE + 1
	oF = (oD + oE) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[33]))) = Gj
	*(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[34]))) = oB
	*(*float64)(unsafe.Add(a, uint32(oF)+uint32(_consts[35]))) = hh
	goto nz
fy:
	oH = base.I32_trunc_sat_f64_s(hi)
	if oH != 0 {
		goto nB
	}
nC:
	goto B
nB:
	Gm = *(*int32)(unsafe.Add(a, _consts[6]))
	if oH < 1 {
		goto nD
	}
	if !(uint32(oH) < uint32(Gm)) {
	}
nD:
	Gn = 0
	oI = *(*int32)(unsafe.Add(a, _consts[31]))
	oJ = *(*int32)(unsafe.Add(a, _consts[32]))
	if oJ == 16 {
		cQ = oI << 4
		Go = 0
		*(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[33]))) = Go
		Gp = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[34])))
		*(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[34]))) = oG
		MI = *(*float64)(unsafe.Add(a, uint32(cQ)+uint32(_consts[35])))
		*(*float64)(unsafe.Add(a, uint32(cQ)+uint32(_consts[35]))) = hi
		*(*int32)(unsafe.Add(a, _consts[31])) = (oI + 1) & 15
		Fn2516(m, MI, Gp)
		a = m.M
		goto B
	}
	Gq = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = oJ + 1
	oK = (oI + oJ) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[33]))) = Gq
	*(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[34]))) = oG
	*(*float64)(unsafe.Add(a, uint32(oK)+uint32(_consts[35]))) = hi
	goto nC
fz:
	oM = base.I32_trunc_sat_f64_s(hj)
	if oM != 0 {
		goto nE
	}
nF:
	goto C
nE:
	Gt = *(*int32)(unsafe.Add(a, _consts[6]))
	if oM < 1 {
		goto nG
	}
	if !(uint32(oM) < uint32(Gt)) {
	}
nG:
	Gu = 0
	oN = *(*int32)(unsafe.Add(a, _consts[31]))
	oO = *(*int32)(unsafe.Add(a, _consts[32]))
	if oO == 16 {
		cR = oN << 4
		Gv = 0
		*(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[33]))) = Gv
		Gw = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[34])))
		*(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[34]))) = oL
		MJ = *(*float64)(unsafe.Add(a, uint32(cR)+uint32(_consts[35])))
		*(*float64)(unsafe.Add(a, uint32(cR)+uint32(_consts[35]))) = hj
		*(*int32)(unsafe.Add(a, _consts[31])) = (oN + 1) & 15
		Fn2516(m, MJ, Gw)
		a = m.M
		goto C
	}
	Gx = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = oO + 1
	oP = (oN + oO) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[33]))) = Gx
	*(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[34]))) = oL
	*(*float64)(unsafe.Add(a, uint32(oP)+uint32(_consts[35]))) = hj
	goto nF
fA:
	oR = base.I32_trunc_sat_f64_s(hk)
	if oR != 0 {
		goto nH
	}
nI:
	goto D
nH:
	GA = *(*int32)(unsafe.Add(a, _consts[6]))
	if oR < 1 {
		goto nJ
	}
	if !(uint32(oR) < uint32(GA)) {
	}
nJ:
	GB = 0
	oS = *(*int32)(unsafe.Add(a, _consts[31]))
	oT = *(*int32)(unsafe.Add(a, _consts[32]))
	if oT == 16 {
		cS = oS << 4
		GC = 0
		*(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[33]))) = GC
		GD = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[34])))
		*(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[34]))) = oQ
		MK = *(*float64)(unsafe.Add(a, uint32(cS)+uint32(_consts[35])))
		*(*float64)(unsafe.Add(a, uint32(cS)+uint32(_consts[35]))) = hk
		*(*int32)(unsafe.Add(a, _consts[31])) = (oS + 1) & 15
		Fn2516(m, MK, GD)
		a = m.M
		goto D
	}
	GE = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = oT + 1
	oU = (oS + oT) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[33]))) = GE
	*(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[34]))) = oQ
	*(*float64)(unsafe.Add(a, uint32(oU)+uint32(_consts[35]))) = hk
	goto nI
fB:
	oW = base.I32_trunc_sat_f64_s(hl)
	if oW != 0 {
		goto nK
	}
nL:
	goto E
nK:
	GH = *(*int32)(unsafe.Add(a, _consts[6]))
	if oW < 1 {
		goto nM
	}
	if !(uint32(oW) < uint32(GH)) {
	}
nM:
	GI = 0
	oX = *(*int32)(unsafe.Add(a, _consts[31]))
	oY = *(*int32)(unsafe.Add(a, _consts[32]))
	if oY == 16 {
		cT = oX << 4
		GJ = 0
		*(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[33]))) = GJ
		GK = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[34])))
		*(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[34]))) = oV
		ML = *(*float64)(unsafe.Add(a, uint32(cT)+uint32(_consts[35])))
		*(*float64)(unsafe.Add(a, uint32(cT)+uint32(_consts[35]))) = hl
		*(*int32)(unsafe.Add(a, _consts[31])) = (oX + 1) & 15
		Fn2516(m, ML, GK)
		a = m.M
		goto E
	}
	GL = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = oY + 1
	oZ = (oX + oY) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[33]))) = GL
	*(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[34]))) = oV
	*(*float64)(unsafe.Add(a, uint32(oZ)+uint32(_consts[35]))) = hl
	goto nL
fC:
	o1 = base.I32_trunc_sat_f64_s(hm)
	if o1 != 0 {
		goto nN
	}
nO:
	goto F
nN:
	GO = *(*int32)(unsafe.Add(a, _consts[6]))
	if o1 < 1 {
		goto nP
	}
	if !(uint32(o1) < uint32(GO)) {
	}
nP:
	GP = 0
	o2 = *(*int32)(unsafe.Add(a, _consts[31]))
	o3 = *(*int32)(unsafe.Add(a, _consts[32]))
	if o3 == 16 {
		cU = o2 << 4
		GQ = 0
		*(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[33]))) = GQ
		GR = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[34])))
		*(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[34]))) = o0
		MM = *(*float64)(unsafe.Add(a, uint32(cU)+uint32(_consts[35])))
		*(*float64)(unsafe.Add(a, uint32(cU)+uint32(_consts[35]))) = hm
		*(*int32)(unsafe.Add(a, _consts[31])) = (o2 + 1) & 15
		Fn2516(m, MM, GR)
		a = m.M
		goto F
	}
	GS = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = o3 + 1
	o4 = (o2 + o3) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[33]))) = GS
	*(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[34]))) = o0
	*(*float64)(unsafe.Add(a, uint32(o4)+uint32(_consts[35]))) = hm
	goto nO
fD:
	o6 = base.I32_trunc_sat_f64_s(hn)
	if o6 != 0 {
		goto nQ
	}
nR:
	goto G
nQ:
	GV = *(*int32)(unsafe.Add(a, _consts[6]))
	if o6 < 1 {
		goto nS
	}
	if !(uint32(o6) < uint32(GV)) {
	}
nS:
	GW = 0
	o7 = *(*int32)(unsafe.Add(a, _consts[31]))
	o8 = *(*int32)(unsafe.Add(a, _consts[32]))
	if o8 == 16 {
		cV = o7 << 4
		GX = 0
		*(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[33]))) = GX
		GY = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[34])))
		*(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[34]))) = o5
		MN = *(*float64)(unsafe.Add(a, uint32(cV)+uint32(_consts[35])))
		*(*float64)(unsafe.Add(a, uint32(cV)+uint32(_consts[35]))) = hn
		*(*int32)(unsafe.Add(a, _consts[31])) = (o7 + 1) & 15
		Fn2516(m, MN, GY)
		a = m.M
		goto G
	}
	GZ = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = o8 + 1
	o9 = (o7 + o8) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[33]))) = GZ
	*(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[34]))) = o5
	*(*float64)(unsafe.Add(a, uint32(o9)+uint32(_consts[35]))) = hn
	goto nR
fE:
	pb = base.I32_trunc_sat_f64_s(ho)
	if pb != 0 {
		goto nT
	}
nU:
	goto H
nT:
	G2 = *(*int32)(unsafe.Add(a, _consts[6]))
	if pb < 1 {
		goto nV
	}
	if !(uint32(pb) < uint32(G2)) {
	}
nV:
	G3 = 0
	pc = *(*int32)(unsafe.Add(a, _consts[31]))
	pd = *(*int32)(unsafe.Add(a, _consts[32]))
	if pd == 16 {
		cW = pc << 4
		G4 = 0
		*(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[33]))) = G4
		G5 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[34])))
		*(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[34]))) = pa
		MO = *(*float64)(unsafe.Add(a, uint32(cW)+uint32(_consts[35])))
		*(*float64)(unsafe.Add(a, uint32(cW)+uint32(_consts[35]))) = ho
		*(*int32)(unsafe.Add(a, _consts[31])) = (pc + 1) & 15
		Fn2516(m, MO, G5)
		a = m.M
		goto H
	}
	G6 = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = pd + 1
	pe = (pc + pd) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[33]))) = G6
	*(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[34]))) = pa
	*(*float64)(unsafe.Add(a, uint32(pe)+uint32(_consts[35]))) = ho
	goto nU
fF:
	pg = base.I32_trunc_sat_f64_s(hp)
	if pg != 0 {
		goto nW
	}
nX:
	goto I
nW:
	G9 = *(*int32)(unsafe.Add(a, _consts[6]))
	if pg < 1 {
		goto nY
	}
	if !(uint32(pg) < uint32(G9)) {
	}
nY:
	Ha = 0
	ph = *(*int32)(unsafe.Add(a, _consts[31]))
	pi = *(*int32)(unsafe.Add(a, _consts[32]))
	if pi == 16 {
		cX = ph << 4
		Hb = 0
		*(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[33]))) = Hb
		Hc = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[34])))
		*(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[34]))) = pf
		MP = *(*float64)(unsafe.Add(a, uint32(cX)+uint32(_consts[35])))
		*(*float64)(unsafe.Add(a, uint32(cX)+uint32(_consts[35]))) = hp
		*(*int32)(unsafe.Add(a, _consts[31])) = (ph + 1) & 15
		Fn2516(m, MP, Hc)
		a = m.M
		goto I
	}
	Hd = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = pi + 1
	pj = (ph + pi) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[33]))) = Hd
	*(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[34]))) = pf
	*(*float64)(unsafe.Add(a, uint32(pj)+uint32(_consts[35]))) = hp
	goto nX
fG:
	pl = base.I32_trunc_sat_f64_s(hq)
	if pl != 0 {
		goto nZ
	}
n0:
	goto J
nZ:
	Hg = *(*int32)(unsafe.Add(a, _consts[6]))
	if pl < 1 {
		goto n1
	}
	if !(uint32(pl) < uint32(Hg)) {
	}
n1:
	Hh = 0
	pm = *(*int32)(unsafe.Add(a, _consts[31]))
	pn = *(*int32)(unsafe.Add(a, _consts[32]))
	if pn == 16 {
		cY = pm << 4
		Hi = 0
		*(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[33]))) = Hi
		Hj = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[34])))
		*(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[34]))) = pk
		MQ = *(*float64)(unsafe.Add(a, uint32(cY)+uint32(_consts[35])))
		*(*float64)(unsafe.Add(a, uint32(cY)+uint32(_consts[35]))) = hq
		*(*int32)(unsafe.Add(a, _consts[31])) = (pm + 1) & 15
		Fn2516(m, MQ, Hj)
		a = m.M
		goto J
	}
	Hk = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = pn + 1
	po = (pm + pn) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[33]))) = Hk
	*(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[34]))) = pk
	*(*float64)(unsafe.Add(a, uint32(po)+uint32(_consts[35]))) = hq
	goto n0
fH:
	pq = base.I32_trunc_sat_f64_s(hr)
	if pq != 0 {
		goto n2
	}
n3:
	goto K
n2:
	Hn = *(*int32)(unsafe.Add(a, _consts[6]))
	if pq < 1 {
		goto n4
	}
	if !(uint32(pq) < uint32(Hn)) {
	}
n4:
	Ho = 0
	pr = *(*int32)(unsafe.Add(a, _consts[31]))
	ps = *(*int32)(unsafe.Add(a, _consts[32]))
	if ps == 16 {
		cZ = pr << 4
		Hp = 0
		*(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[33]))) = Hp
		Hq = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[34])))
		*(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[34]))) = pp
		MR = *(*float64)(unsafe.Add(a, uint32(cZ)+uint32(_consts[35])))
		*(*float64)(unsafe.Add(a, uint32(cZ)+uint32(_consts[35]))) = hr
		*(*int32)(unsafe.Add(a, _consts[31])) = (pr + 1) & 15
		Fn2516(m, MR, Hq)
		a = m.M
		goto K
	}
	Hr = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = ps + 1
	pt = (pr + ps) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[33]))) = Hr
	*(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[34]))) = pp
	*(*float64)(unsafe.Add(a, uint32(pt)+uint32(_consts[35]))) = hr
	goto n3
fI:
	pv = base.I32_trunc_sat_f64_s(hs)
	if pv != 0 {
		goto n5
	}
n6:
	goto L
n5:
	Hu = *(*int32)(unsafe.Add(a, _consts[6]))
	if pv < 1 {
		goto n7
	}
	if !(uint32(pv) < uint32(Hu)) {
	}
n7:
	Hv = 0
	pw = *(*int32)(unsafe.Add(a, _consts[31]))
	px = *(*int32)(unsafe.Add(a, _consts[32]))
	if px == 16 {
		c0 = pw << 4
		Hw = 0
		*(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[33]))) = Hw
		Hx = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[34])))
		*(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[34]))) = pu
		MS = *(*float64)(unsafe.Add(a, uint32(c0)+uint32(_consts[35])))
		*(*float64)(unsafe.Add(a, uint32(c0)+uint32(_consts[35]))) = hs
		*(*int32)(unsafe.Add(a, _consts[31])) = (pw + 1) & 15
		Fn2516(m, MS, Hx)
		a = m.M
		goto L
	}
	Hy = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = px + 1
	py = (pw + px) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[33]))) = Hy
	*(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[34]))) = pu
	*(*float64)(unsafe.Add(a, uint32(py)+uint32(_consts[35]))) = hs
	goto n6
fJ:
	pA = base.I32_trunc_sat_f64_s(ht)
	if pA != 0 {
		goto n8
	}
n9:
	goto M
n8:
	HB = *(*int32)(unsafe.Add(a, _consts[6]))
	if pA < 1 {
		goto oa
	}
	if !(uint32(pA) < uint32(HB)) {
	}
oa:
	HC = 0
	pB = *(*int32)(unsafe.Add(a, _consts[31]))
	pC = *(*int32)(unsafe.Add(a, _consts[32]))
	if pC == 16 {
		c1 = pB << 4
		HD = 0
		*(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[33]))) = HD
		HE = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[34])))
		*(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[34]))) = pz
		MT = *(*float64)(unsafe.Add(a, uint32(c1)+uint32(_consts[35])))
		*(*float64)(unsafe.Add(a, uint32(c1)+uint32(_consts[35]))) = ht
		*(*int32)(unsafe.Add(a, _consts[31])) = (pB + 1) & 15
		Fn2516(m, MT, HE)
		a = m.M
		goto M
	}
	HF = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = pC + 1
	pD = (pB + pC) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[33]))) = HF
	*(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[34]))) = pz
	*(*float64)(unsafe.Add(a, uint32(pD)+uint32(_consts[35]))) = ht
	goto n9
fK:
	pF = base.I32_trunc_sat_f64_s(hu)
	if pF != 0 {
		goto ob
	}
oc:
	goto N
ob:
	HI = *(*int32)(unsafe.Add(a, _consts[6]))
	if pF < 1 {
		goto od
	}
	if !(uint32(pF) < uint32(HI)) {
	}
od:
	HJ = 0
	pG = *(*int32)(unsafe.Add(a, _consts[31]))
	pH = *(*int32)(unsafe.Add(a, _consts[32]))
	if pH == 16 {
		c2 = pG << 4
		HK = 0
		*(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[33]))) = HK
		HL = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[34])))
		*(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[34]))) = pE
		MU = *(*float64)(unsafe.Add(a, uint32(c2)+uint32(_consts[35])))
		*(*float64)(unsafe.Add(a, uint32(c2)+uint32(_consts[35]))) = hu
		*(*int32)(unsafe.Add(a, _consts[31])) = (pG + 1) & 15
		Fn2516(m, MU, HL)
		a = m.M
		goto N
	}
	HM = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = pH + 1
	pI = (pG + pH) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[33]))) = HM
	*(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[34]))) = pE
	*(*float64)(unsafe.Add(a, uint32(pI)+uint32(_consts[35]))) = hu
	goto oc
fL:
	pK = base.I32_trunc_sat_f64_s(hv)
	if pK != 0 {
		goto oe
	}
of:
	goto O
oe:
	HP = *(*int32)(unsafe.Add(a, _consts[6]))
	if pK < 1 {
		goto og
	}
	if !(uint32(pK) < uint32(HP)) {
	}
og:
	HQ = 0
	pL = *(*int32)(unsafe.Add(a, _consts[31]))
	pM = *(*int32)(unsafe.Add(a, _consts[32]))
	if pM == 16 {
		c3 = pL << 4
		HR = 0
		*(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[33]))) = HR
		HS = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[34])))
		*(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[34]))) = pJ
		MV = *(*float64)(unsafe.Add(a, uint32(c3)+uint32(_consts[35])))
		*(*float64)(unsafe.Add(a, uint32(c3)+uint32(_consts[35]))) = hv
		*(*int32)(unsafe.Add(a, _consts[31])) = (pL + 1) & 15
		Fn2516(m, MV, HS)
		a = m.M
		goto O
	}
	HT = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = pM + 1
	pN = (pL + pM) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[33]))) = HT
	*(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[34]))) = pJ
	*(*float64)(unsafe.Add(a, uint32(pN)+uint32(_consts[35]))) = hv
	goto of
fM:
	pP = base.I32_trunc_sat_f64_s(hw)
	if pP != 0 {
		goto oh
	}
oi:
	goto P
oh:
	HW = *(*int32)(unsafe.Add(a, _consts[6]))
	if pP < 1 {
		goto oj
	}
	if !(uint32(pP) < uint32(HW)) {
	}
oj:
	HX = 0
	pQ = *(*int32)(unsafe.Add(a, _consts[31]))
	pR = *(*int32)(unsafe.Add(a, _consts[32]))
	if pR == 16 {
		c4 = pQ << 4
		HY = 0
		*(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[33]))) = HY
		HZ = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[34])))
		*(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[34]))) = pO
		MW = *(*float64)(unsafe.Add(a, uint32(c4)+uint32(_consts[35])))
		*(*float64)(unsafe.Add(a, uint32(c4)+uint32(_consts[35]))) = hw
		*(*int32)(unsafe.Add(a, _consts[31])) = (pQ + 1) & 15
		Fn2516(m, MW, HZ)
		a = m.M
		goto P
	}
	H0 = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = pR + 1
	pS = (pQ + pR) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[33]))) = H0
	*(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[34]))) = pO
	*(*float64)(unsafe.Add(a, uint32(pS)+uint32(_consts[35]))) = hw
	goto oi
fN:
	fa = base.I32_trunc_sat_f64_s(hx)
	if fa != 0 {
		goto ok
	}
	if c5 != 4 {
		goto bL
	}
ok:
	tM = *(*int32)(unsafe.Add(a, _consts[6]))
	if c5&-129 != 67 {
		goto ol
	}
	if uint32(fa) < uint32(tM) {
		goto bL
	}
ol:
	if fa < 1 {
		goto om
	}
	if !(uint32(fa) < uint32(tM)) {
	}
om:
	H3 = 0
	pT = *(*int32)(unsafe.Add(a, _consts[31]))
	pU = *(*int32)(unsafe.Add(a, _consts[32]))
	if pU != 16 {
		goto on
	}
	c6 = pT << 4
	H4 = 0
	*(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[33]))) = H4
	H5 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[34]))) = c5
	MX = *(*float64)(unsafe.Add(a, uint32(c6)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(c6)+uint32(_consts[35]))) = hx
	*(*int32)(unsafe.Add(a, _consts[31])) = (pT + 1) & 15
	Fn2516(m, MX, H5)
	a = m.M
	goto dr
bL:
	goto dr
on:
	H6 = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = pU + 1
	pV = (pT + pU) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[33]))) = H6
	*(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[34]))) = c5
	*(*float64)(unsafe.Add(a, uint32(pV)+uint32(_consts[35]))) = hx
	goto bL
fO:
	pX = base.I32_trunc_sat_f64_s(hy)
	if pX != 0 {
		goto oo
	}
op:
	goto Q
oo:
	H9 = *(*int32)(unsafe.Add(a, _consts[6]))
	if pX < 1 {
		goto oq
	}
	if !(uint32(pX) < uint32(H9)) {
	}
oq:
	Ia = 0
	pY = *(*int32)(unsafe.Add(a, _consts[31]))
	pZ = *(*int32)(unsafe.Add(a, _consts[32]))
	if pZ == 16 {
		c7 = pY << 4
		Ib = 0
		*(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[33]))) = Ib
		Ic = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[34])))
		*(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[34]))) = pW
		MY = *(*float64)(unsafe.Add(a, uint32(c7)+uint32(_consts[35])))
		*(*float64)(unsafe.Add(a, uint32(c7)+uint32(_consts[35]))) = hy
		*(*int32)(unsafe.Add(a, _consts[31])) = (pY + 1) & 15
		Fn2516(m, MY, Ic)
		a = m.M
		goto Q
	}
	Id = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = pZ + 1
	p0 = (pY + pZ) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[33]))) = Id
	*(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[34]))) = pW
	*(*float64)(unsafe.Add(a, uint32(p0)+uint32(_consts[35]))) = hy
	goto op
fP:
	p2 = base.I32_trunc_sat_f64_s(hz)
	if p2 != 0 {
		goto or
	}
os:
	goto R
or:
	Ig = *(*int32)(unsafe.Add(a, _consts[6]))
	if p2 < 1 {
		goto ot
	}
	if !(uint32(p2) < uint32(Ig)) {
	}
ot:
	Ih = 0
	p3 = *(*int32)(unsafe.Add(a, _consts[31]))
	p4 = *(*int32)(unsafe.Add(a, _consts[32]))
	if p4 == 16 {
		c8 = p3 << 4
		Ii = 0
		*(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[33]))) = Ii
		Ij = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[34])))
		*(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[34]))) = p1
		MZ = *(*float64)(unsafe.Add(a, uint32(c8)+uint32(_consts[35])))
		*(*float64)(unsafe.Add(a, uint32(c8)+uint32(_consts[35]))) = hz
		*(*int32)(unsafe.Add(a, _consts[31])) = (p3 + 1) & 15
		Fn2516(m, MZ, Ij)
		a = m.M
		goto R
	}
	Ik = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = p4 + 1
	p5 = (p3 + p4) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[33]))) = Ik
	*(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[34]))) = p1
	*(*float64)(unsafe.Add(a, uint32(p5)+uint32(_consts[35]))) = hz
	goto os
fQ:
	p7 = base.I32_trunc_sat_f64_s(hA)
	if p7 != 0 {
		goto ou
	}
ov:
	goto S
ou:
	In = *(*int32)(unsafe.Add(a, _consts[6]))
	if p7 < 1 {
		goto ow
	}
	if !(uint32(p7) < uint32(In)) {
	}
ow:
	Io = 0
	p8 = *(*int32)(unsafe.Add(a, _consts[31]))
	p9 = *(*int32)(unsafe.Add(a, _consts[32]))
	if p9 == 16 {
		c9 = p8 << 4
		Ip = 0
		*(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[33]))) = Ip
		Iq = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[34])))
		*(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[34]))) = p6
		M0 = *(*float64)(unsafe.Add(a, uint32(c9)+uint32(_consts[35])))
		*(*float64)(unsafe.Add(a, uint32(c9)+uint32(_consts[35]))) = hA
		*(*int32)(unsafe.Add(a, _consts[31])) = (p8 + 1) & 15
		Fn2516(m, M0, Iq)
		a = m.M
		goto S
	}
	Ir = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = p9 + 1
	qa = (p8 + p9) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[33]))) = Ir
	*(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[34]))) = p6
	*(*float64)(unsafe.Add(a, uint32(qa)+uint32(_consts[35]))) = hA
	goto ov
fR:
	qc = base.I32_trunc_sat_f64_s(hB)
	if qc != 0 {
		goto ox
	}
oy:
	goto T
ox:
	Iu = *(*int32)(unsafe.Add(a, _consts[6]))
	if qc < 1 {
		goto oz
	}
	if !(uint32(qc) < uint32(Iu)) {
	}
oz:
	Iv = 0
	qd = *(*int32)(unsafe.Add(a, _consts[31]))
	qe = *(*int32)(unsafe.Add(a, _consts[32]))
	if qe == 16 {
		da = qd << 4
		Iw = 0
		*(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[33]))) = Iw
		Ix = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[34])))
		*(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[34]))) = qb
		M1 = *(*float64)(unsafe.Add(a, uint32(da)+uint32(_consts[35])))
		*(*float64)(unsafe.Add(a, uint32(da)+uint32(_consts[35]))) = hB
		*(*int32)(unsafe.Add(a, _consts[31])) = (qd + 1) & 15
		Fn2516(m, M1, Ix)
		a = m.M
		goto T
	}
	Iy = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = qe + 1
	qf = (qd + qe) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[33]))) = Iy
	*(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[34]))) = qb
	*(*float64)(unsafe.Add(a, uint32(qf)+uint32(_consts[35]))) = hB
	goto oy
fS:
	qh = base.I32_trunc_sat_f64_s(hC)
	if qh != 0 {
		goto oA
	}
oB:
	goto U
oA:
	IB = *(*int32)(unsafe.Add(a, _consts[6]))
	if qh < 1 {
		goto oC
	}
	if !(uint32(qh) < uint32(IB)) {
	}
oC:
	IC = 0
	qi = *(*int32)(unsafe.Add(a, _consts[31]))
	qj = *(*int32)(unsafe.Add(a, _consts[32]))
	if qj == 16 {
		db = qi << 4
		ID = 0
		*(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[33]))) = ID
		IE = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[34])))
		*(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[34]))) = qg
		M2 = *(*float64)(unsafe.Add(a, uint32(db)+uint32(_consts[35])))
		*(*float64)(unsafe.Add(a, uint32(db)+uint32(_consts[35]))) = hC
		*(*int32)(unsafe.Add(a, _consts[31])) = (qi + 1) & 15
		Fn2516(m, M2, IE)
		a = m.M
		goto U
	}
	IF = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = qj + 1
	qk = (qi + qj) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[33]))) = IF
	*(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[34]))) = qg
	*(*float64)(unsafe.Add(a, uint32(qk)+uint32(_consts[35]))) = hC
	goto oB
fT:
	qm = base.I32_trunc_sat_f64_s(hD)
	if qm != 0 {
		goto oD
	}
oE:
	goto V
oD:
	II = *(*int32)(unsafe.Add(a, _consts[6]))
	if qm < 1 {
		goto oF
	}
	if !(uint32(qm) < uint32(II)) {
	}
oF:
	IJ = 0
	qn = *(*int32)(unsafe.Add(a, _consts[31]))
	qo = *(*int32)(unsafe.Add(a, _consts[32]))
	if qo == 16 {
		dc = qn << 4
		IK = 0
		*(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[33]))) = IK
		IL = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[34])))
		*(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[34]))) = ql
		M3 = *(*float64)(unsafe.Add(a, uint32(dc)+uint32(_consts[35])))
		*(*float64)(unsafe.Add(a, uint32(dc)+uint32(_consts[35]))) = hD
		*(*int32)(unsafe.Add(a, _consts[31])) = (qn + 1) & 15
		Fn2516(m, M3, IL)
		a = m.M
		goto V
	}
	IM = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = qo + 1
	qp = (qn + qo) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[33]))) = IM
	*(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[34]))) = ql
	*(*float64)(unsafe.Add(a, uint32(qp)+uint32(_consts[35]))) = hD
	goto oE
fU:
	qr = base.I32_trunc_sat_f64_s(hE)
	if qr != 0 {
		goto oG
	}
oH:
	goto W
oG:
	IP = *(*int32)(unsafe.Add(a, _consts[6]))
	if qr < 1 {
		goto oI
	}
	if !(uint32(qr) < uint32(IP)) {
	}
oI:
	IQ = 0
	qs = *(*int32)(unsafe.Add(a, _consts[31]))
	qt = *(*int32)(unsafe.Add(a, _consts[32]))
	if qt == 16 {
		dd = qs << 4
		IR = 0
		*(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[33]))) = IR
		IS = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[34])))
		*(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[34]))) = qq
		M4 = *(*float64)(unsafe.Add(a, uint32(dd)+uint32(_consts[35])))
		*(*float64)(unsafe.Add(a, uint32(dd)+uint32(_consts[35]))) = hE
		*(*int32)(unsafe.Add(a, _consts[31])) = (qs + 1) & 15
		Fn2516(m, M4, IS)
		a = m.M
		goto W
	}
	IT = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = qt + 1
	qu = (qs + qt) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[33]))) = IT
	*(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[34]))) = qq
	*(*float64)(unsafe.Add(a, uint32(qu)+uint32(_consts[35]))) = hE
	goto oH
fV:
	qw = base.I32_trunc_sat_f64_s(hF)
	if qw != 0 {
		goto oJ
	}
oK:
	goto X
oJ:
	IW = *(*int32)(unsafe.Add(a, _consts[6]))
	if qw < 1 {
		goto oL
	}
	if !(uint32(qw) < uint32(IW)) {
	}
oL:
	IX = 0
	qx = *(*int32)(unsafe.Add(a, _consts[31]))
	qy = *(*int32)(unsafe.Add(a, _consts[32]))
	if qy == 16 {
		de = qx << 4
		IY = 0
		*(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[33]))) = IY
		IZ = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[34])))
		*(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[34]))) = qv
		M5 = *(*float64)(unsafe.Add(a, uint32(de)+uint32(_consts[35])))
		*(*float64)(unsafe.Add(a, uint32(de)+uint32(_consts[35]))) = hF
		*(*int32)(unsafe.Add(a, _consts[31])) = (qx + 1) & 15
		Fn2516(m, M5, IZ)
		a = m.M
		goto X
	}
	I0 = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = qy + 1
	qz = (qx + qy) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[33]))) = I0
	*(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[34]))) = qv
	*(*float64)(unsafe.Add(a, uint32(qz)+uint32(_consts[35]))) = hF
	goto oK
fW:
	qB = base.I32_trunc_sat_f64_s(hG)
	if qB != 0 {
		goto oM
	}
oN:
	goto Y
oM:
	I3 = *(*int32)(unsafe.Add(a, _consts[6]))
	if qB < 1 {
		goto oO
	}
	if !(uint32(qB) < uint32(I3)) {
	}
oO:
	I4 = 0
	qC = *(*int32)(unsafe.Add(a, _consts[31]))
	qD = *(*int32)(unsafe.Add(a, _consts[32]))
	if qD == 16 {
		df = qC << 4
		I5 = 0
		*(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[33]))) = I5
		I6 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[34])))
		*(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[34]))) = qA
		M6 = *(*float64)(unsafe.Add(a, uint32(df)+uint32(_consts[35])))
		*(*float64)(unsafe.Add(a, uint32(df)+uint32(_consts[35]))) = hG
		*(*int32)(unsafe.Add(a, _consts[31])) = (qC + 1) & 15
		Fn2516(m, M6, I6)
		a = m.M
		goto Y
	}
	I7 = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = qD + 1
	qE = (qC + qD) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(qE)+uint32(_consts[33]))) = I7
	*(*int32)(unsafe.Add(a, uint32(qE)+uint32(_consts[34]))) = qA
	*(*float64)(unsafe.Add(a, uint32(qE)+uint32(_consts[35]))) = hG
	goto oN
fX:
	qG = base.I32_trunc_sat_f64_s(hH)
	if qG != 0 {
		goto oP
	}
oQ:
	goto Z
oP:
	Ja = *(*int32)(unsafe.Add(a, _consts[6]))
	if qG < 1 {
		goto oR
	}
	if !(uint32(qG) < uint32(Ja)) {
	}
oR:
	Jb = 0
	qH = *(*int32)(unsafe.Add(a, _consts[31]))
	qI = *(*int32)(unsafe.Add(a, _consts[32]))
	if qI == 16 {
		dg = qH << 4
		Jc = 0
		*(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[33]))) = Jc
		Jd = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[34])))
		*(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[34]))) = qF
		M7 = *(*float64)(unsafe.Add(a, uint32(dg)+uint32(_consts[35])))
		*(*float64)(unsafe.Add(a, uint32(dg)+uint32(_consts[35]))) = hH
		*(*int32)(unsafe.Add(a, _consts[31])) = (qH + 1) & 15
		Fn2516(m, M7, Jd)
		a = m.M
		goto Z
	}
	Je = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = qI + 1
	qJ = (qH + qI) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[33]))) = Je
	*(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[34]))) = qF
	*(*float64)(unsafe.Add(a, uint32(qJ)+uint32(_consts[35]))) = hH
	goto oQ
fY:
	qL = base.I32_trunc_sat_f64_s(hI)
	if qL != 0 {
		goto oS
	}
oT:
	goto aa
oS:
	Jh = *(*int32)(unsafe.Add(a, _consts[6]))
	if qL < 1 {
		goto oU
	}
	if !(uint32(qL) < uint32(Jh)) {
	}
oU:
	Ji = 0
	qM = *(*int32)(unsafe.Add(a, _consts[31]))
	qN = *(*int32)(unsafe.Add(a, _consts[32]))
	if qN == 16 {
		dh = qM << 4
		Jj = 0
		*(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[33]))) = Jj
		Jk = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[34])))
		*(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[34]))) = qK
		M8 = *(*float64)(unsafe.Add(a, uint32(dh)+uint32(_consts[35])))
		*(*float64)(unsafe.Add(a, uint32(dh)+uint32(_consts[35]))) = hI
		*(*int32)(unsafe.Add(a, _consts[31])) = (qM + 1) & 15
		Fn2516(m, M8, Jk)
		a = m.M
		goto aa
	}
	Jl = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = qN + 1
	qO = (qM + qN) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[33]))) = Jl
	*(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[34]))) = qK
	*(*float64)(unsafe.Add(a, uint32(qO)+uint32(_consts[35]))) = hI
	goto oT
fZ:
	qQ = base.I32_trunc_sat_f64_s(hJ)
	if qQ != 0 {
		goto oV
	}
oW:
	goto ab
oV:
	Jo = *(*int32)(unsafe.Add(a, _consts[6]))
	if qQ < 1 {
		goto oX
	}
	if !(uint32(qQ) < uint32(Jo)) {
	}
oX:
	Jp = 0
	qR = *(*int32)(unsafe.Add(a, _consts[31]))
	qS = *(*int32)(unsafe.Add(a, _consts[32]))
	if qS == 16 {
		di = qR << 4
		Jq = 0
		*(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[33]))) = Jq
		Jr = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[34])))
		*(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[34]))) = qP
		M9 = *(*float64)(unsafe.Add(a, uint32(di)+uint32(_consts[35])))
		*(*float64)(unsafe.Add(a, uint32(di)+uint32(_consts[35]))) = hJ
		*(*int32)(unsafe.Add(a, _consts[31])) = (qR + 1) & 15
		Fn2516(m, M9, Jr)
		a = m.M
		goto ab
	}
	Js = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = qS + 1
	qT = (qR + qS) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[33]))) = Js
	*(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[34]))) = qP
	*(*float64)(unsafe.Add(a, uint32(qT)+uint32(_consts[35]))) = hJ
	goto oW
f0:
	qV = base.I32_trunc_sat_f64_s(hK)
	if qV != 0 {
		goto oY
	}
oZ:
	goto ac
oY:
	Jv = *(*int32)(unsafe.Add(a, _consts[6]))
	if qV < 1 {
		goto o0
	}
	if !(uint32(qV) < uint32(Jv)) {
	}
o0:
	Jw = 0
	qW = *(*int32)(unsafe.Add(a, _consts[31]))
	qX = *(*int32)(unsafe.Add(a, _consts[32]))
	if qX == 16 {
		dj = qW << 4
		Jx = 0
		*(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[33]))) = Jx
		Jy = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[34])))
		*(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[34]))) = qU
		Na = *(*float64)(unsafe.Add(a, uint32(dj)+uint32(_consts[35])))
		*(*float64)(unsafe.Add(a, uint32(dj)+uint32(_consts[35]))) = hK
		*(*int32)(unsafe.Add(a, _consts[31])) = (qW + 1) & 15
		Fn2516(m, Na, Jy)
		a = m.M
		goto ac
	}
	Jz = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = qX + 1
	qY = (qW + qX) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[33]))) = Jz
	*(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[34]))) = qU
	*(*float64)(unsafe.Add(a, uint32(qY)+uint32(_consts[35]))) = hK
	goto oZ
f1:
	q0 = base.I32_trunc_sat_f64_s(hL)
	if q0 != 0 {
		goto o1
	}
o2:
	goto ad
o1:
	JC = *(*int32)(unsafe.Add(a, _consts[6]))
	if q0 < 1 {
		goto o3
	}
	if !(uint32(q0) < uint32(JC)) {
	}
o3:
	JD = 0
	q1 = *(*int32)(unsafe.Add(a, _consts[31]))
	q2 = *(*int32)(unsafe.Add(a, _consts[32]))
	if q2 == 16 {
		dk = q1 << 4
		JE = 0
		*(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[33]))) = JE
		JF = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[34])))
		*(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[34]))) = qZ
		Nb = *(*float64)(unsafe.Add(a, uint32(dk)+uint32(_consts[35])))
		*(*float64)(unsafe.Add(a, uint32(dk)+uint32(_consts[35]))) = hL
		*(*int32)(unsafe.Add(a, _consts[31])) = (q1 + 1) & 15
		Fn2516(m, Nb, JF)
		a = m.M
		goto ad
	}
	JG = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = q2 + 1
	q3 = (q1 + q2) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[33]))) = JG
	*(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[34]))) = qZ
	*(*float64)(unsafe.Add(a, uint32(q3)+uint32(_consts[35]))) = hL
	goto o2
f2:
	q5 = base.I32_trunc_sat_f64_s(hM)
	if q5 != 0 {
		goto o4
	}
o5:
	goto ae
o4:
	JJ = *(*int32)(unsafe.Add(a, _consts[6]))
	if q5 < 1 {
		goto o6
	}
	if !(uint32(q5) < uint32(JJ)) {
	}
o6:
	JK = 0
	q6 = *(*int32)(unsafe.Add(a, _consts[31]))
	q7 = *(*int32)(unsafe.Add(a, _consts[32]))
	if q7 == 16 {
		dl = q6 << 4
		JL = 0
		*(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[33]))) = JL
		JM = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[34])))
		*(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[34]))) = q4
		Nc = *(*float64)(unsafe.Add(a, uint32(dl)+uint32(_consts[35])))
		*(*float64)(unsafe.Add(a, uint32(dl)+uint32(_consts[35]))) = hM
		*(*int32)(unsafe.Add(a, _consts[31])) = (q6 + 1) & 15
		Fn2516(m, Nc, JM)
		a = m.M
		goto ae
	}
	JN = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = q7 + 1
	q8 = (q6 + q7) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(q8)+uint32(_consts[33]))) = JN
	*(*int32)(unsafe.Add(a, uint32(q8)+uint32(_consts[34]))) = q4
	*(*float64)(unsafe.Add(a, uint32(q8)+uint32(_consts[35]))) = hM
	goto o5
f3:
	fb = base.I32_trunc_sat_f64_s(hN)
	if fb != 0 {
		goto o7
	}
	if dm != 4 {
		goto bM
	}
o7:
	t2 = *(*int32)(unsafe.Add(a, _consts[6]))
	if dm&-129 != 67 {
		goto o8
	}
	if uint32(fb) < uint32(t2) {
		goto bM
	}
o8:
	if fb < 1 {
		goto o9
	}
	if !(uint32(fb) < uint32(t2)) {
	}
o9:
	JQ = 0
	q9 = *(*int32)(unsafe.Add(a, _consts[31]))
	ra = *(*int32)(unsafe.Add(a, _consts[32]))
	if ra != 16 {
		goto pa
	}
	dn = q9 << 4
	JR = 0
	*(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[33]))) = JR
	JS = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[34]))) = dm
	Nd = *(*float64)(unsafe.Add(a, uint32(dn)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(dn)+uint32(_consts[35]))) = hN
	*(*int32)(unsafe.Add(a, _consts[31])) = (q9 + 1) & 15
	Fn2516(m, Nd, JS)
	a = m.M
	goto ds
bM:
	goto ds
pa:
	JT = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = ra + 1
	rb = (q9 + ra) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[33]))) = JT
	*(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[34]))) = dm
	*(*float64)(unsafe.Add(a, uint32(rb)+uint32(_consts[35]))) = hN
	goto bM
f4:
	fc = base.I32_trunc_sat_f64_s(hO)
	if fc != 0 {
		goto pb
	}
	if do != 4 {
		goto bN
	}
pb:
	t3 = *(*int32)(unsafe.Add(a, _consts[6]))
	if do&-129 != 67 {
		goto pc
	}
	if uint32(fc) < uint32(t3) {
		goto bN
	}
pc:
	if fc < 1 {
		goto pd
	}
	if !(uint32(fc) < uint32(t3)) {
	}
pd:
	JW = 0
	rc = *(*int32)(unsafe.Add(a, _consts[31]))
	rd = *(*int32)(unsafe.Add(a, _consts[32]))
	if rd != 16 {
		goto pe
	}
	dp = rc << 4
	JX = 0
	*(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[33]))) = JX
	JY = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[34]))) = do
	Ne = *(*float64)(unsafe.Add(a, uint32(dp)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(dp)+uint32(_consts[35]))) = hO
	*(*int32)(unsafe.Add(a, _consts[31])) = (rc + 1) & 15
	Fn2516(m, Ne, JY)
	a = m.M
	goto dt
bN:
	goto dt
pe:
	JZ = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = rd + 1
	re = (rc + rd) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[33]))) = JZ
	*(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[34]))) = do
	*(*float64)(unsafe.Add(a, uint32(re)+uint32(_consts[35]))) = hO
	goto bN
f5:
	fd = base.I32_trunc_sat_f64_s(hP)
	if fd != 0 {
		goto pf
	}
	if dq != 4 {
		goto bO
	}
pf:
	t4 = *(*int32)(unsafe.Add(a, _consts[6]))
	if dq&-129 != 67 {
		goto pg
	}
	if uint32(fd) < uint32(t4) {
		goto bO
	}
pg:
	if fd < 1 {
		goto ph
	}
	if !(uint32(fd) < uint32(t4)) {
	}
ph:
	J2 = 0
	rf = *(*int32)(unsafe.Add(a, _consts[31]))
	rg = *(*int32)(unsafe.Add(a, _consts[32]))
	if rg != 16 {
		goto pi
	}
	dr = rf << 4
	J3 = 0
	*(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[33]))) = J3
	J4 = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[34]))) = dq
	Nf = *(*float64)(unsafe.Add(a, uint32(dr)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(dr)+uint32(_consts[35]))) = hP
	*(*int32)(unsafe.Add(a, _consts[31])) = (rf + 1) & 15
	Fn2516(m, Nf, J4)
	a = m.M
	goto du
bO:
	goto du
pi:
	J5 = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = rg + 1
	rh = (rf + rg) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[33]))) = J5
	*(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[34]))) = dq
	*(*float64)(unsafe.Add(a, uint32(rh)+uint32(_consts[35]))) = hP
	goto bO
f6:
	fe = base.I32_trunc_sat_f64_s(hQ)
	if fe != 0 {
		goto pj
	}
	if ds != 4 {
		goto bP
	}
pj:
	t5 = *(*int32)(unsafe.Add(a, _consts[6]))
	if ds&-129 != 67 {
		goto pk
	}
	if uint32(fe) < uint32(t5) {
		goto bP
	}
pk:
	if fe < 1 {
		goto pl
	}
	if !(uint32(fe) < uint32(t5)) {
	}
pl:
	J8 = 0
	ri = *(*int32)(unsafe.Add(a, _consts[31]))
	rj = *(*int32)(unsafe.Add(a, _consts[32]))
	if rj != 16 {
		goto pm
	}
	dt = ri << 4
	J9 = 0
	*(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[33]))) = J9
	Ka = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[34]))) = ds
	Ng = *(*float64)(unsafe.Add(a, uint32(dt)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(dt)+uint32(_consts[35]))) = hQ
	*(*int32)(unsafe.Add(a, _consts[31])) = (ri + 1) & 15
	Fn2516(m, Ng, Ka)
	a = m.M
	goto dv
bP:
	goto dv
pm:
	Kb = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = rj + 1
	rk = (ri + rj) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[33]))) = Kb
	*(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[34]))) = ds
	*(*float64)(unsafe.Add(a, uint32(rk)+uint32(_consts[35]))) = hQ
	goto bP
f7:
	ff = base.I32_trunc_sat_f64_s(hR)
	if ff != 0 {
		goto pn
	}
	if du != 4 {
		goto bQ
	}
pn:
	t6 = *(*int32)(unsafe.Add(a, _consts[6]))
	if du&-129 != 67 {
		goto po
	}
	if uint32(ff) < uint32(t6) {
		goto bQ
	}
po:
	if ff < 1 {
		goto pp
	}
	if !(uint32(ff) < uint32(t6)) {
	}
pp:
	Ke = 0
	rl = *(*int32)(unsafe.Add(a, _consts[31]))
	rm = *(*int32)(unsafe.Add(a, _consts[32]))
	if rm != 16 {
		goto pq
	}
	dv = rl << 4
	Kf = 0
	*(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[33]))) = Kf
	Kg = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[34]))) = du
	Nh = *(*float64)(unsafe.Add(a, uint32(dv)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(dv)+uint32(_consts[35]))) = hR
	*(*int32)(unsafe.Add(a, _consts[31])) = (rl + 1) & 15
	Fn2516(m, Nh, Kg)
	a = m.M
	goto dw
bQ:
	goto dw
pq:
	Kh = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = rm + 1
	rn = (rl + rm) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[33]))) = Kh
	*(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[34]))) = du
	*(*float64)(unsafe.Add(a, uint32(rn)+uint32(_consts[35]))) = hR
	goto bQ
f8:
	fg = base.I32_trunc_sat_f64_s(hS)
	if fg != 0 {
		goto pr
	}
	if dw != 4 {
		goto bR
	}
pr:
	t7 = *(*int32)(unsafe.Add(a, _consts[6]))
	if dw&-129 != 67 {
		goto ps
	}
	if uint32(fg) < uint32(t7) {
		goto bR
	}
ps:
	if fg < 1 {
		goto pt
	}
	if !(uint32(fg) < uint32(t7)) {
	}
pt:
	Kk = 0
	ro = *(*int32)(unsafe.Add(a, _consts[31]))
	rp = *(*int32)(unsafe.Add(a, _consts[32]))
	if rp != 16 {
		goto pu
	}
	dx = ro << 4
	Kl = 0
	*(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[33]))) = Kl
	Km = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[34]))) = dw
	Ni = *(*float64)(unsafe.Add(a, uint32(dx)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(dx)+uint32(_consts[35]))) = hS
	*(*int32)(unsafe.Add(a, _consts[31])) = (ro + 1) & 15
	Fn2516(m, Ni, Km)
	a = m.M
	goto dx
bR:
	goto dx
pu:
	Kn = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = rp + 1
	rq = (ro + rp) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[33]))) = Kn
	*(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[34]))) = dw
	*(*float64)(unsafe.Add(a, uint32(rq)+uint32(_consts[35]))) = hS
	goto bR
f9:
	fh = base.I32_trunc_sat_f64_s(hT)
	if fh != 0 {
		goto pv
	}
	if dy != 4 {
		goto bS
	}
pv:
	t8 = *(*int32)(unsafe.Add(a, _consts[6]))
	if dy&-129 != 67 {
		goto pw
	}
	if uint32(fh) < uint32(t8) {
		goto bS
	}
pw:
	if fh < 1 {
		goto px
	}
	if !(uint32(fh) < uint32(t8)) {
	}
px:
	Kq = 0
	rr = *(*int32)(unsafe.Add(a, _consts[31]))
	rs = *(*int32)(unsafe.Add(a, _consts[32]))
	if rs != 16 {
		goto py
	}
	dz = rr << 4
	Kr = 0
	*(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[33]))) = Kr
	Ks = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[34]))) = dy
	Nj = *(*float64)(unsafe.Add(a, uint32(dz)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(dz)+uint32(_consts[35]))) = hT
	*(*int32)(unsafe.Add(a, _consts[31])) = (rr + 1) & 15
	Fn2516(m, Nj, Ks)
	a = m.M
	goto dy
bS:
	goto dy
py:
	Kt = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = rs + 1
	rt = (rr + rs) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[33]))) = Kt
	*(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[34]))) = dy
	*(*float64)(unsafe.Add(a, uint32(rt)+uint32(_consts[35]))) = hT
	goto bS
ga:
	fi = base.I32_trunc_sat_f64_s(hU)
	if fi != 0 {
		goto pz
	}
	if dA != 4 {
		goto bT
	}
pz:
	t9 = *(*int32)(unsafe.Add(a, _consts[6]))
	if dA&-129 != 67 {
		goto pA
	}
	if uint32(fi) < uint32(t9) {
		goto bT
	}
pA:
	if fi < 1 {
		goto pB
	}
	if !(uint32(fi) < uint32(t9)) {
	}
pB:
	Kw = 0
	ru = *(*int32)(unsafe.Add(a, _consts[31]))
	rv = *(*int32)(unsafe.Add(a, _consts[32]))
	if rv != 16 {
		goto pC
	}
	dB = ru << 4
	Kx = 0
	*(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[33]))) = Kx
	Ky = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[34]))) = dA
	Nk = *(*float64)(unsafe.Add(a, uint32(dB)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(dB)+uint32(_consts[35]))) = hU
	*(*int32)(unsafe.Add(a, _consts[31])) = (ru + 1) & 15
	Fn2516(m, Nk, Ky)
	a = m.M
	goto dz
bT:
	goto dz
pC:
	Kz = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = rv + 1
	rw = (ru + rv) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[33]))) = Kz
	*(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[34]))) = dA
	*(*float64)(unsafe.Add(a, uint32(rw)+uint32(_consts[35]))) = hU
	goto bT
gb:
	fj = base.I32_trunc_sat_f64_s(hV)
	if fj != 0 {
		goto pD
	}
	if dC != 4 {
		goto bU
	}
pD:
	ua = *(*int32)(unsafe.Add(a, _consts[6]))
	if dC&-129 != 67 {
		goto pE
	}
	if uint32(fj) < uint32(ua) {
		goto bU
	}
pE:
	if fj < 1 {
		goto pF
	}
	if !(uint32(fj) < uint32(ua)) {
	}
pF:
	KC = 0
	rx = *(*int32)(unsafe.Add(a, _consts[31]))
	ry = *(*int32)(unsafe.Add(a, _consts[32]))
	if ry != 16 {
		goto pG
	}
	dD = rx << 4
	KD = 0
	*(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[33]))) = KD
	KE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[34]))) = dC
	Nl = *(*float64)(unsafe.Add(a, uint32(dD)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(dD)+uint32(_consts[35]))) = hV
	*(*int32)(unsafe.Add(a, _consts[31])) = (rx + 1) & 15
	Fn2516(m, Nl, KE)
	a = m.M
	goto dA
bU:
	goto dA
pG:
	KF = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = ry + 1
	rz = (rx + ry) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[33]))) = KF
	*(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[34]))) = dC
	*(*float64)(unsafe.Add(a, uint32(rz)+uint32(_consts[35]))) = hV
	goto bU
}
func Fn2511(m *base.Module, l0 int32) {
	a := m.M
	var gF, b, gG, gH, gI, gJ, y, R, aq, ar, gK, gL, as, at, cg, S int32
	var z, gM, gN, ch, ci, gO, gP, cj, ck, cl, bd, gQ, gR, T, cm, au int32
	var cn, co, cp, U, A, gS, cq, gT, av, aw, gU, cr, cs, B, ax, gV int32
	var V, be, ct, ay, cu, cv, cw, bf, q, cx, az, n, aA, W, cy, cz int32
	var cA, cB, C, aB, gW, X, bg, cC, aC, cD, cE, cF, bh, r, cG, aD int32
	var o, aE, Y, cH, cI, cJ, cK, D, aF, gX, Z, bi, cL, aG, cM, cN int32
	var cO, bj, s, cP, aH, p, aI, aa, cQ, cR, cS, cT, cU, cV, gY, gZ int32
	var cW, aJ, g0, cX, bk, cY, g1, g2, g3, g4, cZ, ab, g5, aK, c0, g6 int32
	var bl, bm, ac, g7, g8, g9, bn, c1, ha, c2, c3, hb, bo, aL, c4, bp int32
	var c5, E, hc, aM, c6, hd, bq, br, ad, he, hf, hg, bs, hh, hi, hj int32
	var bt, aN, c7, hk, c8, bu, c9, hl, hm, hn, bv, ho, bw, hp, hq, bx int32
	var by, ae, hr, hs, ht, bz, da, hu, hv, af, hw, db, dc, dd, hx, de int32
	var hy, df, hz, hA, hB, dg, hC, dh, di, hD, hE, ag, hF, aO, dj, hG int32
	var bA, bB, ah, hH, hI, hJ, bC, hK, ai, hL, aP, dk, hM, bD, bE, aj int32
	var hN, hO, hP, bF, dl, hQ, dm, hR, dn, hS, hT, hU, do, hV, dp, dq int32
	var hW, hX, hY, dr, ds, dt, hZ, bG, aQ, h0, bH, ak, h1, h2, h3, h4 int32
	var du, h5, dv, h6, dw, h7, h8, h9, dx, ia, dy, dz, ib, ic, id, ie int32
	var dA, dB, ig, ih, ii, ij, ik, il, im, in, e, io, ip, dC, iq, dD int32
	var ir, dE, is, it, dF, iu, iv, iw, dG, dH, ix, dI, iy, iz, iA, bI int32
	var dJ, iB, dK, iC, dL, dM, iD, dN, iE, dO, iF, iG, iH, dP, iI, dQ int32
	var dR, iJ, iK, dS, bJ, dT, iL, iM, iN, d, iO, dU, dV, iP, dW, g int32
	var aR, k, dX, dY, iQ, dZ, F, d0, d1, d2, aS, d3, iR, d4, d5, d6 int32
	var d7, d8, d9, ea, eb, iS, bK, ec, ed, G, aT, iT, iU, iV, iW, bL int32
	var ee, ef, bM, iX, iY, eg, bN, iZ, t, eh, i0, i1, ei, i2, i3, ej int32
	var i4, i5, ek, el, i6, i7, em, en, i8, i9, H, ja, eo, h, bO, ep int32
	var I, aU, jb, jc, jd, je, bP, eq, bQ, er, jf, jg, es, bR, jh, u int32
	var et, ji, jj, eu, jk, jl, ev, jm, jn, ew, jo, jp, ex, jq, jr, js int32
	var jt, ju, jv, jw, jx, jy, f, jz, jA, ey, jB, ez, jC, eA, jD, jE int32
	var eB, jF, jG, jH, eC, eD, jI, eE, jJ, jK, jL, bS, eF, jM, eG, jN int32
	var eH, eI, jO, eJ, jP, eK, jQ, jR, jS, eL, jT, eM, eN, jU, aV, eO int32
	var jV, eP, al, J, eQ, jW, am, eR, jX, aW, jY, eS, jZ, eT, j0, j1 int32
	var j2, eU, j3, j4, j5, eV, j6, j7, bT, eW, bU, eX, j8, eY, j9, ka int32
	var eZ, e0, kb, bV, e1, e2, e3, e4, e5, kc, kd, e6, e7, ke, kf, e8 int32
	var bW, kg, e9, c, bX, kh, ki, kj, kk, kl, fa, fb, i, aX, l, fc int32
	var fd, fe, km, ff, K, fg, fh, fi, aY, fj, kn, fk, fl, fm, fn, fo int32
	var fp, fq, fr, ko, bY, fs, ft, L, aZ, kp, kq, kr, ks, bZ, fu, fv int32
	var b0, kt, ku, fw, b1, kv, v, fx, kw, kx, fy, ky, kz, fz, kA, kB int32
	var fA, fB, kC, kD, kE, fC, fD, kF, N, kG, fE, j, b2, fF, O, a0 int32
	var kH, kI, kJ, kK, b3, fG, b4, fH, kL, kM, fI, b5, kN, w, fJ, kO int32
	var kP, fK, kQ, kR, fL, fM, kS, fN, b6, kT, a1, kU, fO, kV, kW, a2 int32
	var kX, kY, fP, fQ, kZ, k0, x, fR, fS, fT, k1, b7, an, k2, k3, fU int32
	var k4, k5, fV, fW, fX, k6, fY, fZ, k7, b8, b9, f0, f1, f2, f3, ca int32
	var k8, f4, f5, k9, cb, cc, f6, f7, f8, f9, cd, ga int32
	var a3, la, gb, lb, lc, ce, gc, ld, gd, le, lf, ge, a4, a5, a6, ao int64
	var lg, gf, lh, P, li, lj, cf, gg, lk, gh, gi, ll, gj, lm, ln, gk int64
	var gl, lo, gm, lp, lq, lr, gn, ls, Q, lt, lu, gp, gq, lv, lw, gr int64
	var lx, gs, gt, ly, lz, gu, gv, lA, lB, lC, gw, lD, lE, ap, gx, gy int64
	var gz, lF, lG, a7, lH, lI, lJ, gA, gB, lK, gC, lL, gD, gE, lM int64
	var a8, lN, a9, lO, ba, lP, lQ, bb, lR, bc, lS, lT, lU, lV, lW, lX float64
	var lY float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gS, gT, gU, g1, g6, hd, hh, hl, hq, hx, hC, hE, hG, hK, hM, hQ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hV, hX, h5, ia, ic, ig, iq, iw, iy, iD, iI, iL, i8, jm, jr, jB
	_, _, _, _, _, _, _ = jH, jJ, jO, jT, ke, kE, k6
	gF = m.G0
	b = gF - 32
	m.G0 = b
	gG = *(*int32)(unsafe.Add(a, _consts[296]))
	if gG != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, _consts[297])) = 1
t:
	m.G0 = b + 32
	return
U:
	gH = 0
	gI = *(*int32)(unsafe.Add(a, _consts[6]))
	if gI == gH {
		goto t
	}
	gJ = 0
	a3 = 0
	*(*int64)(unsafe.Add(a, _consts[298])) = a3
	*(*int64)(unsafe.Add(a, _consts[299])) = a3
	*(*int64)(unsafe.Add(a, _consts[300])) = a3
	*(*int64)(unsafe.Add(a, _consts[301])) = a3
	y = gJ
V:
	R = y * 12
	if 23 < uint32(y+-32) {
		goto W
	}
	aq = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[302])))
	ar = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[11])))
	if uint32(ar) <= uint32(aq) {
		U = aq
		A = ar
		goto c
	}
	gK = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[10]))))
	gL = *(*int32)(unsafe.Add(a, _consts[7]))
	as = aq
X:
	at = gL + int32(uint32(as)>>5)&134217696
	la = *(*int64)(unsafe.Add(a, uint32(at)))
	gb = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(as)>>4))) % 64)
	*(*int64)(unsafe.Add(a, uint32(at))) = la | gb
	lb = *(*int64)(unsafe.Add(a, uint32(at)+16))
	*(*int64)(unsafe.Add(a, uint32(at)+16)) = lb | gb
	cg = as + gK
	if uint32(cg) < uint32(ar) {
		as = cg
		goto X
	}
	U = aq
	A = ar
c:
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[302]))) = A
	gS = 0
	lf = *(*int64)(unsafe.Add(a, _consts[303]))
	*(*int64)(unsafe.Add(a, _consts[303])) = lf + base.I64_extend_i32_u(A-U)
	cq = y + 1
	if cq != 56 {
		y = cq
		goto V
	}
	gT = 0
	*(*int32)(unsafe.Add(a, _consts[304])) = l0
	av = *(*int32)(unsafe.Add(a, _consts[305]))
	aw = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[30])) = base.B2i32(33554432 < uint32(av-aw))
	if l0 != 0 {
		goto a
	}
	gU = 0
	ge = 0
	*(*int64)(unsafe.Add(a, _consts[306])) = ge
	*(*int64)(unsafe.Add(a, _consts[307])) = ge
	cr = *(*int32)(unsafe.Add(a, _consts[308]))
	if uint32(av) <= uint32(cr) {
		goto u
	}
	cs = *(*int32)(unsafe.Add(a, _consts[309]))
	if uint32(cs) <= uint32(aw) {
		goto u
	}
	B = int32(uint32(aw) >> 10)
	ax = int32(uint32(int32(uint32(cr)>>4)+63) >> 6)
	if uint32(ax) <= uint32(B) {
		goto v
	}
	gV = 0
	V = *(*int32)(unsafe.Add(a, _consts[7]))
	be = (ax - B) & 3
	if be == gV {
		bf = B
		goto Y
	}
	ct = 2
	ay = B << (uint(ct) % 32)
	cu = be << (uint(ct) % 32)
Z:
	cv = 3
	*(*int64)(unsafe.Add(a, uint32(V+ay&536870880<<(uint(cv)%32)+ay&28<<(uint(cv)%32)+8))) = 0
	cw = cu + -4
	if cw != 0 {
		ay = ay + 4
		cu = cw
		goto Z
	}
	bf = B + be
Y:
	if 4294967292 < uint32(B-ax) {
		goto v
	}
	q = bf << 2
	cx = ax - bf
aa:
	az = 536870880
	n = 3
	aA = 28
	W = 8
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(V+q&az<<(uint(n)%32)+q&aA<<(uint(n)%32)+W))) = a4
	cy = q + 4
	*(*int64)(unsafe.Add(a, uint32(V+cy&az<<(uint(n)%32)+cy&aA<<(uint(n)%32)+W))) = a4
	cz = q + W
	*(*int64)(unsafe.Add(a, uint32(V+cz&az<<(uint(n)%32)+cz&aA<<(uint(n)%32)+W))) = a4
	cA = q + 12
	*(*int64)(unsafe.Add(a, uint32(V+cA&az<<(uint(n)%32)+cA&aA<<(uint(n)%32)+W))) = a4
	cB = cx + -4
	if cB != 0 {
		q = q + 16
		cx = cB
		goto aa
	}
v:
	C = int32(uint32(cs) >> 10)
	aB = int32(uint32(int32(uint32(av)>>4)+63) >> 6)
	if uint32(aB) <= uint32(C) {
		goto a
	}
	gW = 0
	X = *(*int32)(unsafe.Add(a, _consts[7]))
	bg = (aB - C) & 3
	if bg == gW {
		bh = C
		goto ab
	}
	cC = 2
	aC = C << (uint(cC) % 32)
	cD = bg << (uint(cC) % 32)
ac:
	cE = 3
	*(*int64)(unsafe.Add(a, uint32(X+aC&536870880<<(uint(cE)%32)+aC&28<<(uint(cE)%32)+8))) = 0
	cF = cD + -4
	if cF != 0 {
		aC = aC + 4
		cD = cF
		goto ac
	}
	bh = C + bg
ab:
	if 4294967292 < uint32(C-aB) {
		goto a
	}
	r = bh << 2
	cG = aB - bh
ad:
	aD = 536870880
	o = 3
	aE = 28
	Y = 8
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(X+r&aD<<(uint(o)%32)+r&aE<<(uint(o)%32)+Y))) = a5
	cH = r + 4
	*(*int64)(unsafe.Add(a, uint32(X+cH&aD<<(uint(o)%32)+cH&aE<<(uint(o)%32)+Y))) = a5
	cI = r + Y
	*(*int64)(unsafe.Add(a, uint32(X+cI&aD<<(uint(o)%32)+cI&aE<<(uint(o)%32)+Y))) = a5
	cJ = r + 12
	*(*int64)(unsafe.Add(a, uint32(X+cJ&aD<<(uint(o)%32)+cJ&aE<<(uint(o)%32)+Y))) = a5
	cK = cG + -4
	if cK != 0 {
		r = r + 16
		cG = cK
		goto ad
	}
a:
	cU = 0
	*(*int32)(unsafe.Add(a, _consts[310])) = cU
	cV = *(*int32)(unsafe.Add(a, _consts[311]))
	if cV == cU {
		goto w
	}
	gY = 0
	gZ = *(*int32)(unsafe.Add(a, _consts[312]))
	cW = gZ << 3
	if cW == gY {
		goto w
	}
	base.MemoryFill(m, cV, int32(0), cW)
w:
	aJ = 0
	*(*int32)(unsafe.Add(a, _consts[313])) = aJ
	*(*int32)(unsafe.Add(a, _consts[314])) = aJ
	*(*int32)(unsafe.Add(a, _consts[315])) = aJ
	*(*int32)(unsafe.Add(a, _consts[316])) = aJ
	g0 = *(*int32)(unsafe.Add(a, _consts[317]))
	if g0 < 1 {
		goto ae
	}
	cX = 0
	bk = cX
	cY = cX
af:
	g1 = 0
	g2 = *(*int32)(unsafe.Add(a, _consts[318]))
	g3 = *(*int32)(unsafe.Add(a, _consts[319]))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3+bk)))
	cZ = g2 + g4<<4
	a8 = *(*float64)(unsafe.Add(a, uint32(cZ)))
	ab = *(*int32)(unsafe.Add(a, uint32(cZ)+8))
	g5 = *(*int32)(unsafe.Add(a, _consts[30]))
	if g5 != 0 {
		goto ag
	}
	Fn2516(m, a8, ab)
	a = m.M
x:
	c1 = cY + 1
	ha = *(*int32)(unsafe.Add(a, _consts[317]))
	if c1 < ha {
		bk = bk + 4
		cY = c1
		goto af
	}
ae:
	c2 = *(*int32)(unsafe.Add(a, _consts[320]))
	if c2 < 1 {
		goto ah
	}
	c3 = 0
	hb = *(*int32)(unsafe.Add(a, _consts[321]))
	bo = c3
	aL = hb
	c4 = c3
	bp = c2
ai:
	ao = *(*int64)(unsafe.Add(a, uint32(aL+bo)))
	if uint64(ao) < 18444492273895866368 {
		bt = aL
		aN = bp
		goto y
	}
	if ao&4398046511104 == 0 {
		goto aj
	}
	c5 = b + 16
	*(*int64)(unsafe.Add(a, uint32(c5)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(c5))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ao)), float64(2.251799813685248e+15))
	lg = *(*int64)(unsafe.Add(a, uint32(b)+24))
	gf = lg
ak:
	E = base.I32_wrap_i64(gf)
	if uint32(E) < 3 {
		bt = aL
		aN = bp
		goto y
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+16))
	hc = *(*int32)(unsafe.Add(a, _consts[30]))
	if hc != 0 {
		goto al
	}
	Fn2516(m, a9, E)
	a = m.M
z:
	hh = 0
	hi = *(*int32)(unsafe.Add(a, _consts[320]))
	hj = *(*int32)(unsafe.Add(a, _consts[321]))
	bt = hj
	aN = hi
y:
	c7 = c4 + 1
	if c7 < aN {
		bo = bo + 8
		aL = bt
		c4 = c7
		bp = aN
		goto ai
	}
ah:
	hk = *(*int32)(unsafe.Add(a, _consts[322]))
	if hk < 1 {
		goto am
	}
	c8 = 0
	bu = c8
	c9 = c8
an:
	hl = 0
	hm = *(*int32)(unsafe.Add(a, _consts[323]))
	hn = *(*int32)(unsafe.Add(a, uint32(hm+bu)))
	ba = base.F64_convert_i32_u(hn)
	bv = 29
	ho = *(*int32)(unsafe.Add(a, _consts[30]))
	if ho != 0 {
		goto ao
	}
	Fn2516(m, ba, bv)
	a = m.M
A:
	da = c9 + 1
	hu = *(*int32)(unsafe.Add(a, _consts[322]))
	if da < hu {
		bu = bu + 4
		c9 = da
		goto an
	}
am:
	hv = m.G0
	af = hv - 16
	m.G0 = af
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = 0
	hw = *(*int32)(unsafe.Add(a, _consts[324]))
	if uint32(hw) <= uint32(af+8) {
		goto ap
	}
	*(*int32)(unsafe.Add(a, _consts[324])) = af + 8
ap:
	db = *(*int32)(unsafe.Add(a, _consts[1]))
	if db < 1 {
		goto aq
	}
	dc = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn2568(m, dc, dc+db*164)
	a = m.M
aq:
	Fn2545(m)
	a = m.M
	Fn1677(m)
	a = m.M
B:
	dd = *(*int32)(unsafe.Add(a, _consts[314]))
	if dd < 1 {
		goto ar
	}
	hx = 0
	de = dd + -1
	*(*int32)(unsafe.Add(a, _consts[314])) = de
	hy = *(*int32)(unsafe.Add(a, _consts[325]))
	df = hy + de<<3
	hz = *(*int32)(unsafe.Add(a, uint32(df)))
	hA = *(*int32)(unsafe.Add(a, uint32(df)+4))
	Fn2515(m, hz, hA)
	a = m.M
	goto B
W:
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[11])))
	z = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[302])))
	if uint32(S) <= uint32(z) {
		U = z
		A = S
		goto c
	}
	gM = 0
	gN = *(*int32)(unsafe.Add(a, _consts[326]))
	ch = int32(uint32(z) >> 13)
	ci = gN + ch*12
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+2)))
	if gO&8 == gM {
		cj = ch
		goto as
	}
	gP = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	cj = gP
as:
	ck = 4
	cl = int32(uint32(z) >> (uint(ck) % 32))
	bd = int32(uint32(S) >> (uint(ck) % 32))
	if uint32(bd) <= uint32(cl) {
		U = z
		A = S
		goto c
	}
	gQ = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[327]))))
	gR = *(*int32)(unsafe.Add(a, _consts[7]))
	T = cl
at:
	cm = int32(uint32(T) >> 1)
	au = gR + cm&2147483392 + cm&224
	lc = *(*int64)(unsafe.Add(a, uint32(au)))
	ce = -1
	cn = T & -64
	co = bd - cn
	if uint32(co) < 64 {
		goto au
	}
	gc = ce
av:
	ld = *(*int64)(unsafe.Add(a, uint32(gQ<<3+16985264+int32(uint32(T-cj<<9&268434944)>>3)&536870904)))
	gd = gc & (int64(-1) << (uint(base.I64_extend_i32_u(T)) % 64)) & ld
	*(*int64)(unsafe.Add(a, uint32(au))) = lc | gd
	le = *(*int64)(unsafe.Add(a, uint32(au)+16))
	*(*int64)(unsafe.Add(a, uint32(au)+16)) = le | gd
	cp = cn + 64
	if uint32(cp) < uint32(bd) {
		T = cp
		goto at
	}
	U = z
	A = S
	goto c
au:
	gc = ce<<(uint(base.I64_extend_i32_u(co))%64) ^ ce
	goto av
u:
	D = int32(uint32(aw) >> 10)
	aF = int32(uint32(int32(uint32(av)>>4)+63) >> 6)
	if uint32(aF) <= uint32(D) {
		goto a
	}
	gX = 0
	Z = *(*int32)(unsafe.Add(a, _consts[7]))
	bi = (aF - D) & 3
	if bi == gX {
		bj = D
		goto aw
	}
	cL = 2
	aG = D << (uint(cL) % 32)
	cM = bi << (uint(cL) % 32)
ax:
	cN = 3
	*(*int64)(unsafe.Add(a, uint32(Z+aG&536870880<<(uint(cN)%32)+aG&28<<(uint(cN)%32)+8))) = 0
	cO = cM + -4
	if cO != 0 {
		aG = aG + 4
		cM = cO
		goto ax
	}
	bj = D + bi
aw:
	if 4294967292 < uint32(D-aF) {
		goto a
	}
	s = bj << 2
	cP = aF - bj
ay:
	aH = 536870880
	p = 3
	aI = 28
	aa = 8
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(Z+s&aH<<(uint(p)%32)+s&aI<<(uint(p)%32)+aa))) = a6
	cQ = s + 4
	*(*int64)(unsafe.Add(a, uint32(Z+cQ&aH<<(uint(p)%32)+cQ&aI<<(uint(p)%32)+aa))) = a6
	cR = s + aa
	*(*int64)(unsafe.Add(a, uint32(Z+cR&aH<<(uint(p)%32)+cR&aI<<(uint(p)%32)+aa))) = a6
	cS = s + 12
	*(*int64)(unsafe.Add(a, uint32(Z+cS&aH<<(uint(p)%32)+cS&aI<<(uint(p)%32)+aa))) = a6
	cT = cP + -4
	if cT != 0 {
		s = s + 16
		cP = cT
		goto ay
	}
	goto a
ag:
	aK = base.I32_trunc_sat_f64_s(a8)
	if aK != 0 {
		goto az
	}
	if ab != 4 {
		goto i
	}
az:
	c0 = *(*int32)(unsafe.Add(a, _consts[6]))
	if ab&-129 != 67 {
		goto aA
	}
	if uint32(aK) < uint32(c0) {
		goto i
	}
aA:
	if aK < 1 {
		goto aB
	}
	if !(uint32(aK) < uint32(c0)) {
	}
aB:
	g6 = 0
	bl = *(*int32)(unsafe.Add(a, _consts[31]))
	bm = *(*int32)(unsafe.Add(a, _consts[32]))
	if bm != 16 {
		goto aC
	}
	ac = bl << 4
	g7 = 0
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[33]))) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[34]))) = ab
	lN = *(*float64)(unsafe.Add(a, uint32(ac)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(ac)+uint32(_consts[35]))) = a8
	*(*int32)(unsafe.Add(a, _consts[31])) = (bl + 1) & 15
	Fn2516(m, lN, g8)
	a = m.M
	goto x
i:
	goto x
aC:
	g9 = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = bm + 1
	bn = (bl + bm) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[33]))) = g9
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[34]))) = ab
	*(*float64)(unsafe.Add(a, uint32(bn)+uint32(_consts[35]))) = a8
	goto i
aj:
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = base.F64_convert_i32_u(base.I32_wrap_i64(ao))
	gf = int64(uint64(ao)>>43) & 255
	goto ak
al:
	aM = base.I32_trunc_sat_f64_s(a9)
	if aM != 0 {
		goto aD
	}
	if E != 4 {
		goto j
	}
aD:
	c6 = *(*int32)(unsafe.Add(a, _consts[6]))
	if E&-129 != 67 {
		goto aE
	}
	if uint32(aM) < uint32(c6) {
		goto j
	}
aE:
	if aM < 1 {
		goto aF
	}
	if !(uint32(aM) < uint32(c6)) {
	}
aF:
	hd = 0
	bq = *(*int32)(unsafe.Add(a, _consts[31]))
	br = *(*int32)(unsafe.Add(a, _consts[32]))
	if br != 16 {
		goto aG
	}
	ad = bq << 4
	he = 0
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[33]))) = he
	hf = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[34]))) = E
	lO = *(*float64)(unsafe.Add(a, uint32(ad)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(ad)+uint32(_consts[35]))) = a9
	*(*int32)(unsafe.Add(a, _consts[31])) = (bq + 1) & 15
	Fn2516(m, lO, hf)
	a = m.M
	goto z
j:
	goto z
aG:
	hg = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = br + 1
	bs = (bq + br) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[33]))) = hg
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[34]))) = E
	*(*float64)(unsafe.Add(a, uint32(bs)+uint32(_consts[35]))) = a9
	goto j
ao:
	bw = base.I32_trunc_sat_f64_s(ba)
	if bw != 0 {
		goto aH
	}
aI:
	goto A
aH:
	hp = *(*int32)(unsafe.Add(a, _consts[6]))
	if bw < 1 {
		goto aJ
	}
	if !(uint32(bw) < uint32(hp)) {
	}
aJ:
	hq = 0
	bx = *(*int32)(unsafe.Add(a, _consts[31]))
	by = *(*int32)(unsafe.Add(a, _consts[32]))
	if by == 16 {
		ae = bx << 4
		hr = 0
		*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[33]))) = hr
		hs = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[34])))
		*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[34]))) = bv
		lP = *(*float64)(unsafe.Add(a, uint32(ae)+uint32(_consts[35])))
		*(*float64)(unsafe.Add(a, uint32(ae)+uint32(_consts[35]))) = ba
		*(*int32)(unsafe.Add(a, _consts[31])) = (bx + 1) & 15
		Fn2516(m, lP, hs)
		a = m.M
		goto A
	}
	ht = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = by + 1
	bz = (bx + by) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[33]))) = ht
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[34]))) = bv
	*(*float64)(unsafe.Add(a, uint32(bz)+uint32(_consts[35]))) = ba
	goto aI
aK:
	hE = 0
	bb = *(*float64)(unsafe.Add(a, _consts[4]))
	ag = *(*int32)(unsafe.Add(a, _consts[5]))
	hF = *(*int32)(unsafe.Add(a, _consts[30]))
	if hF != 0 {
		goto aL
	}
	Fn2516(m, bb, ag)
	a = m.M
C:
	hK = 0
	bc = *(*float64)(unsafe.Add(a, _consts[328]))
	ai = *(*int32)(unsafe.Add(a, _consts[329]))
	hL = *(*int32)(unsafe.Add(a, _consts[30]))
	if hL != 0 {
		goto aM
	}
	Fn2516(m, bc, ai)
	a = m.M
D:
	Fn1673(m)
	a = m.M
E:
	dl = *(*int32)(unsafe.Add(a, _consts[314]))
	if dl < 1 {
		goto aN
	}
	hQ = 0
	dm = dl + -1
	*(*int32)(unsafe.Add(a, _consts[314])) = dm
	hR = *(*int32)(unsafe.Add(a, _consts[325]))
	dn = hR + dm<<3
	hS = *(*int32)(unsafe.Add(a, uint32(dn)))
	hT = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	Fn2515(m, hS, hT)
	a = m.M
	goto E
aO:
	m.G0 = af + 16
	goto aK
ar:
	hB = 0
	dg = *(*int32)(unsafe.Add(a, _consts[32]))
	if dg == hB {
		goto aO
	}
	hC = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = dg + -1
	dh = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = (dh + 1) & 15
	di = dh << 4
	lQ = *(*float64)(unsafe.Add(a, uint32(di)+uint32(_consts[35])))
	hD = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[34])))
	Fn2516(m, lQ, hD)
	a = m.M
	goto B
aL:
	aO = base.I32_trunc_sat_f64_s(bb)
	if aO != 0 {
		goto aP
	}
	if ag != 4 {
		goto k
	}
aP:
	dj = *(*int32)(unsafe.Add(a, _consts[6]))
	if ag&-129 != 67 {
		goto aQ
	}
	if uint32(aO) < uint32(dj) {
		goto k
	}
aQ:
	if aO < 1 {
		goto aR
	}
	if !(uint32(aO) < uint32(dj)) {
	}
aR:
	hG = 0
	bA = *(*int32)(unsafe.Add(a, _consts[31]))
	bB = *(*int32)(unsafe.Add(a, _consts[32]))
	if bB != 16 {
		goto aS
	}
	ah = bA << 4
	hH = 0
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[33]))) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[34]))) = ag
	lR = *(*float64)(unsafe.Add(a, uint32(ah)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(ah)+uint32(_consts[35]))) = bb
	*(*int32)(unsafe.Add(a, _consts[31])) = (bA + 1) & 15
	Fn2516(m, lR, hI)
	a = m.M
	goto C
k:
	goto C
aS:
	hJ = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = bB + 1
	bC = (bA + bB) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[33]))) = hJ
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[34]))) = ag
	*(*float64)(unsafe.Add(a, uint32(bC)+uint32(_consts[35]))) = bb
	goto k
aM:
	aP = base.I32_trunc_sat_f64_s(bc)
	if aP != 0 {
		goto aT
	}
	if ai != 4 {
		goto l
	}
aT:
	dk = *(*int32)(unsafe.Add(a, _consts[6]))
	if ai&-129 != 67 {
		goto aU
	}
	if uint32(aP) < uint32(dk) {
		goto l
	}
aU:
	if aP < 1 {
		goto aV
	}
	if !(uint32(aP) < uint32(dk)) {
	}
aV:
	hM = 0
	bD = *(*int32)(unsafe.Add(a, _consts[31]))
	bE = *(*int32)(unsafe.Add(a, _consts[32]))
	if bE != 16 {
		goto aW
	}
	aj = bD << 4
	hN = 0
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[33]))) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[34]))) = ai
	lS = *(*float64)(unsafe.Add(a, uint32(aj)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(aj)+uint32(_consts[35]))) = bc
	*(*int32)(unsafe.Add(a, _consts[31])) = (bD + 1) & 15
	Fn2516(m, lS, hO)
	a = m.M
	goto D
l:
	goto D
aW:
	hP = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = bE + 1
	bF = (bD + bE) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[33]))) = hP
	*(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[34]))) = ai
	*(*float64)(unsafe.Add(a, uint32(bF)+uint32(_consts[35]))) = bc
	goto l
aX:
	if l0 == 0 {
		goto aY
	}
	hX = 0
	hY = *(*int32)(unsafe.Add(a, _consts[6]))
	dr = 9
	ds = int32(uint32(hY) >> (uint(dr) % 32))
	dt = ds & 8388600
	hZ = *(*int32)(unsafe.Add(a, _consts[305]))
	bG = int32(uint32(hZ) >> (uint(dr) % 32))
	if uint32(bG) <= uint32(dt) {
		goto F
	}
	aQ = dt
aZ:
	h0 = *(*int32)(unsafe.Add(a, _consts[8]))
	lh = *(*int64)(unsafe.Add(a, uint32(h0+aQ)))
	if lh == 0 {
		goto G
	}
	bH = 0
a0:
	ak = bH | aQ
	if uint32(ak) < uint32(ds) {
		goto d
	}
	if uint32(bG) <= uint32(ak) {
		goto d
	}
	h1 = 0
	h2 = *(*int32)(unsafe.Add(a, _consts[8]))
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(h2+ak))))
	if h3 == h1 {
		goto d
	}
	h4 = 0
	*(*int32)(unsafe.Add(a, _consts[330])) = h4
	Fn2570(m, ak)
	a = m.M
H:
	du = *(*int32)(unsafe.Add(a, _consts[314]))
	if du < 1 {
		goto a1
	}
	h5 = 0
	dv = du + -1
	*(*int32)(unsafe.Add(a, _consts[314])) = dv
	h6 = *(*int32)(unsafe.Add(a, _consts[325]))
	dw = h6 + dv<<3
	h7 = *(*int32)(unsafe.Add(a, uint32(dw)))
	h8 = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	Fn2515(m, h7, h8)
	a = m.M
	goto H
aN:
	hU = 0
	do = *(*int32)(unsafe.Add(a, _consts[32]))
	if do == hU {
		goto aX
	}
	hV = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = do + -1
	dp = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = (dp + 1) & 15
	dq = dp << 4
	lT = *(*float64)(unsafe.Add(a, uint32(dq)+uint32(_consts[35])))
	hW = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[34])))
	Fn2516(m, lT, hW)
	a = m.M
	goto E
b:
	ga = 0
	lM = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, _consts[331])) = lM
	base.MemoryFill(m, int32(17067536), ga, int32(672))
	*(*int64)(unsafe.Add(a, _consts[303])) = 0
	*(*int32)(unsafe.Add(a, _consts[304])) = ga
	goto t
I:
	k8 = 0
	lL = *(*int64)(unsafe.Add(a, _consts[306]))
	*(*int64)(unsafe.Add(a, _consts[306])) = lL + gC
	*(*int32)(unsafe.Add(a, _consts[332])) = k8
	f4 = *(*int32)(unsafe.Add(a, _consts[305]))
	f5 = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(f4) <= uint32(f5) {
		goto b
	}
	k9 = *(*int32)(unsafe.Add(a, _consts[333]))
	cb = f4
	cc = k9
a2:
	f6 = int32(uint32(cb)>>13) + -1
	gD = int64(1) << (uint(base.I64_extend_i32_u(f6)) % 64)
	f7 = int32(uint32(f6)>>3) & 536870904
	gE = *(*int64)(unsafe.Add(a, uint32(f7)+uint32(_consts[334])))
	if gD&gE == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(f7)+uint32(_consts[334]))) = gE & (gD ^ -1)
	if cc != 0 {
		goto a3
	}
	f9 = 0
a4:
	cd = cb + -8192
	*(*int32)(unsafe.Add(a, _consts[305])) = cd
	if uint32(f5) < uint32(cd) {
		cb = cd
		cc = f9
		goto a2
	}
	goto b
a5:
	lK = *(*int64)(unsafe.Add(a, uint32(b)+8))
	gC = lK
	goto I
aY:
	jr = 0
	js = *(*int32)(unsafe.Add(a, _consts[335]))
	jt = *(*int32)(unsafe.Add(a, _consts[336]))
	Fn2553(m, js, jt)
	a = m.M
	ju = *(*int32)(unsafe.Add(a, _consts[337]))
	Fn2537(m, ju)
	a = m.M
	jv = *(*int32)(unsafe.Add(a, _consts[338]))
	Fn2537(m, jv)
	a = m.M
	jw = *(*int32)(unsafe.Add(a, _consts[339]))
	Fn2537(m, jw)
	a = m.M
	jx = *(*int32)(unsafe.Add(a, _consts[340]))
	Fn2557(m, jx)
	a = m.M
	Fn967(m)
	a = m.M
	jy = m.G0
	f = jy - 32
	m.G0 = f
	jz = Fn2561(m)
	a = m.M
	jA = Fn1675(m)
	a = m.M
	if jz|jA == 0 {
		goto J
	}
m:
	ey = *(*int32)(unsafe.Add(a, _consts[314]))
	if ey < 1 {
		goto a6
	}
	jB = 0
	ez = ey + -1
	*(*int32)(unsafe.Add(a, _consts[314])) = ez
	jC = *(*int32)(unsafe.Add(a, _consts[325]))
	eA = jC + ez<<3
	jD = *(*int32)(unsafe.Add(a, uint32(eA)))
	jE = *(*int32)(unsafe.Add(a, uint32(eA)+4))
	Fn2515(m, jD, jE)
	a = m.M
	goto m
a7:
	ig = 0
	ih = *(*int32)(unsafe.Add(a, _consts[335]))
	ii = *(*int32)(unsafe.Add(a, _consts[336]))
	Fn2553(m, ih, ii)
	a = m.M
	ij = *(*int32)(unsafe.Add(a, _consts[337]))
	Fn2537(m, ij)
	a = m.M
	ik = *(*int32)(unsafe.Add(a, _consts[338]))
	Fn2537(m, ik)
	a = m.M
	il = *(*int32)(unsafe.Add(a, _consts[339]))
	Fn2537(m, il)
	a = m.M
	im = *(*int32)(unsafe.Add(a, _consts[340]))
	Fn2557(m, im)
	a = m.M
	Fn967(m)
	a = m.M
	in = m.G0
	e = in - 32
	m.G0 = e
	io = Fn2561(m)
	a = m.M
	ip = Fn1675(m)
	a = m.M
	if io|ip == 0 {
		goto K
	}
n:
	dC = *(*int32)(unsafe.Add(a, _consts[314]))
	if dC < 1 {
		goto a8
	}
	iq = 0
	dD = dC + -1
	*(*int32)(unsafe.Add(a, _consts[314])) = dD
	ir = *(*int32)(unsafe.Add(a, _consts[325]))
	dE = ir + dD<<3
	is = *(*int32)(unsafe.Add(a, uint32(dE)))
	it = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	Fn2515(m, is, it)
	a = m.M
	goto n
F:
	goto a7
G:
	dB = aQ + 8
	if uint32(dB) < uint32(bG) {
		aQ = dB
		goto aZ
	}
	goto F
d:
	dA = bH + 1
	if dA != 8 {
		bH = dA
		goto a0
	}
	goto G
a9:
	ic = 0
	id = *(*int32)(unsafe.Add(a, _consts[8]))
	ie = *(*int32)(unsafe.Add(a, _consts[330]))
	*(*uint8)(unsafe.Add(a, uint32(id+ak))) = uint8(ie)
	goto d
a1:
	h9 = 0
	dx = *(*int32)(unsafe.Add(a, _consts[32]))
	if dx == h9 {
		goto a9
	}
	ia = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = dx + -1
	dy = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = (dy + 1) & 15
	dz = dy << 4
	lU = *(*float64)(unsafe.Add(a, uint32(dz)+uint32(_consts[35])))
	ib = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[34])))
	Fn2516(m, lU, ib)
	a = m.M
	goto H
o:
	dM = *(*int32)(unsafe.Add(a, _consts[314]))
	if dM < 1 {
		goto ba
	}
	iD = 0
	dN = dM + -1
	*(*int32)(unsafe.Add(a, _consts[314])) = dN
	iE = *(*int32)(unsafe.Add(a, _consts[325]))
	dO = iE + dN<<3
	iF = *(*int32)(unsafe.Add(a, uint32(dO)))
	iG = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	Fn2515(m, iF, iG)
	a = m.M
	goto o
K:
	Fn2562(m)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, _consts[315]))
	if dI < 1 {
		goto bb
	}
	iy = 0
	iz = *(*int32)(unsafe.Add(a, _consts[341]))
	iA = *(*int32)(unsafe.Add(a, _consts[0]))
	bI = iz
	dJ = dI
bc:
	iB = *(*int32)(unsafe.Add(a, uint32(bI)))
	dK = iA + iB
	P = *(*int64)(unsafe.Add(a, uint32(dK)))
	if 18444492273895866367 < uint64(P) {
		goto bd
	}
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = P
L:
	li = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = lj
	iC = Fn2560(m, e)
	a = m.M
	if iC != 0 {
		goto be
	}
	*(*int64)(unsafe.Add(a, uint32(dK))) = -2251799813685248
be:
	dL = dJ + -1
	if dL != 0 {
		bI = bI + 4
		dJ = dL
		goto bc
	}
bb:
	Fn2565(m)
	a = m.M
	Fn1676(m)
	a = m.M
	m.G0 = e + 32
	goto o
a8:
	dF = *(*int32)(unsafe.Add(a, _consts[32]))
	if dF != 0 {
		goto bf
	}
	iu = Fn2561(m)
	a = m.M
	iv = Fn1675(m)
	a = m.M
	if iu|iv == 0 {
		goto K
	}
	goto n
bf:
	iw = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = dF + -1
	dG = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = (dG + 1) & 15
	dH = dG << 4
	lV = *(*float64)(unsafe.Add(a, uint32(dH)+uint32(_consts[35])))
	ix = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[34])))
	Fn2516(m, lV, ix)
	a = m.M
	goto n
bd:
	if P&4398046511104 != 0 {
		Fn2482(m, e+16, P)
		a = m.M
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = int64(uint64(P)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_convert_i32_u(base.I32_wrap_i64(P))
	goto L
bg:
	Fn970(m)
	a = m.M
	cf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cf
	*(*int64)(unsafe.Add(a, uint32(b))) = cf
	iK = *(*int32)(unsafe.Add(a, _consts[332]))
	if iK < 1 {
		gC = cf
		goto I
	}
	dS = 0
	bJ = dS
	dT = dS
bh:
	iL = 0
	iM = *(*int32)(unsafe.Add(a, _consts[342]))
	iN = *(*int32)(unsafe.Add(a, _consts[343]))
	d = *(*int32)(unsafe.Add(a, uint32(iN+bJ)))
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(iM+d))))
	switch iO + -1 {
	case 0:
		goto bi
	case 1:
		goto bj
	default:
	}
M:
	jm = 0
	jn = *(*int32)(unsafe.Add(a, _consts[326]))
	ew = jn + d*12
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(ew)+2)))
	jp = jo & 254
	*(*uint8)(unsafe.Add(a, uint32(ew)+2)) = uint8(jp)
	ex = dT + 1
	jq = *(*int32)(unsafe.Add(a, _consts[332]))
	if jq <= ex {
		goto a5
	}
	bJ = bJ + 4
	dT = ex
	goto bh
ba:
	iH = 0
	dP = *(*int32)(unsafe.Add(a, _consts[32]))
	if dP == iH {
		goto bg
	}
	iI = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = dP + -1
	dQ = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = (dQ + 1) & 15
	dR = dQ << 4
	lW = *(*float64)(unsafe.Add(a, uint32(dR)+uint32(_consts[35])))
	iJ = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[34])))
	Fn2516(m, lW, iJ)
	a = m.M
	goto o
bj:
	em = 8
	en = b + em
	i8 = 0
	i9 = *(*int32)(unsafe.Add(a, _consts[7]))
	H = i9 + d<<(uint(em)%32)&134217472
	gk = *(*int64)(unsafe.Add(a, uint32(H)+16))
	gl = gk & 1
	ja = *(*int32)(unsafe.Add(a, _consts[326]))
	eo = ja + d*12
	h = *(*int32)(unsafe.Add(a, uint32(eo)+8))
	if base.I32_wrap_i64(gl) != 0 {
		goto bk
	}
	lo = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = lo + base.I64_extend_i32_u(h)<<13
N:
	goto M
bi:
	dU = 1
	dV = b + 8
	iP = 0
	dW = *(*int32)(unsafe.Add(a, _consts[326]))
	g = dW + d*12
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[344]))))
	dX = k << 3
	if uint32(dU) < uint32(dX) {
		goto bl
	}
	dY = dU
bm:
	iQ = *(*int32)(unsafe.Add(a, _consts[7]))
	gg = int64(*(*uint16)(unsafe.Add(a, uint32(g))))
	dZ = iP
	F = iQ + d<<8
	d0 = dY
bn:
	lk = *(*int64)(unsafe.Add(a, uint32(F)))
	d1 = F + 16
	gh = *(*int64)(unsafe.Add(a, uint32(d1)))
	d2 = F + 8
	gi = *(*int64)(unsafe.Add(a, uint32(d2)))
	ll = *(*int64)(unsafe.Add(a, uint32(dV)))
	*(*int64)(unsafe.Add(a, uint32(dV))) = base.I64_popcnt(gh&gi)*gg + ll
	*(*int64)(unsafe.Add(a, uint32(d2))) = 0
	gj = lk & (gi | (gh ^ -1))
	*(*int64)(unsafe.Add(a, uint32(F))) = gj
	*(*int64)(unsafe.Add(a, uint32(d1))) = 0
	aS = dZ + base.I32_wrap_i64(base.I64_popcnt(gj))
	d3 = d0 + -1
	if d3 != 0 {
		dZ = aS
		F = F + 32
		d0 = d3
		goto bn
	}
	if aS != 0 {
		goto bo
	}
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if iR&4 == 0 {
		goto p
	}
	d4 = aR << 2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[345])))
	if d5 == 0 {
		goto p
	}
	d6 = d5 + -1
	if d6 != d {
		goto bp
	}
	eb = d4 + 17068208
bq:
	iS = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(eb))) = iS
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
p:
	bK = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(bK)
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(bK)
	ec = 3
	ed = k & ec
	if uint32((k+-1)&255) < uint32(ec) {
		ee = bK
		goto br
	}
	G = 0
bs:
	aT = 0
	iT = *(*int32)(unsafe.Add(a, _consts[342]))
	*(*uint8)(unsafe.Add(a, uint32(iT+d+G))) = uint8(aT)
	iU = *(*int32)(unsafe.Add(a, _consts[342]))
	*(*uint8)(unsafe.Add(a, uint32(iU+d+G+1))) = uint8(aT)
	iV = *(*int32)(unsafe.Add(a, _consts[342]))
	*(*uint8)(unsafe.Add(a, uint32(iV+d+G+2))) = uint8(aT)
	iW = *(*int32)(unsafe.Add(a, _consts[342]))
	*(*uint8)(unsafe.Add(a, uint32(iW+d+G+3))) = uint8(aT)
	bL = G + 4
	if k&252 != bL {
		G = bL
		goto bs
	}
	if ed == 0 {
		goto bt
	}
	ee = bL
br:
	ef = ed
	bM = ee + d
bu:
	iX = 0
	iY = *(*int32)(unsafe.Add(a, _consts[342]))
	*(*uint8)(unsafe.Add(a, uint32(iY+bM))) = uint8(iX)
	eg = ef + -1
	if eg != 0 {
		ef = eg
		bM = bM + 1
		goto bu
	}
bt:
	if 15 <= uint32((k+-2)&255) {
		goto O
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[346]))))
	if 7 < uint32(bN) {
		goto O
	}
	iZ = bN + 1
	*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[346]))) = uint8(iZ)
	*(*int32)(unsafe.Add(a, uint32(k<<5+bN<<2)+uint32(_consts[347]))) = d
bv:
	goto M
bl:
	dY = dX
	goto bm
e:
	goto bv
bo:
	i4 = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(i4)
	ln = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ln + base.I64_extend_i32_u(aS)*gg
	i5 = int32(*(*uint16)(unsafe.Add(a, uint32(aR<<1)+uint32(_consts[348]))))
	if uint32(i5) <= uint32(aS) {
		goto e
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if ek&4 != 0 {
		goto e
	}
	el = aR << 2
	i6 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = i6
	i7 = ek | 4
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(i7)
	*(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[345]))) = d + 1
	goto e
bp:
	d7 = d6
bw:
	d8 = dW + d7*12
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+8))
	if d9 == 0 {
		goto p
	}
	ea = d9 + -1
	if ea != d {
		d7 = ea
		goto bw
	}
	eb = d8 + 8
	goto bq
O:
	t = d
	eh = k
bx:
	i0 = 0
	i1 = *(*int32)(unsafe.Add(a, _consts[342]))
	*(*uint8)(unsafe.Add(a, uint32(i1+t))) = uint8(i0)
	ei = int32(uint32(t)>>3) & 536870904
	lm = *(*int64)(unsafe.Add(a, uint32(ei)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(a, uint32(ei)+uint32(_consts[334]))) = int64(1)<<(uint(base.I64_extend_i32_u(t))%64) | lm
	i2 = *(*int32)(unsafe.Add(a, _consts[333]))
	*(*int32)(unsafe.Add(a, _consts[333])) = i2 + 1
	i3 = *(*int32)(unsafe.Add(a, _consts[349]))
	if uint32(i3) <= uint32(t) {
		goto by
	}
	*(*int32)(unsafe.Add(a, _consts[349])) = t
by:
	ej = eh + -1
	if ej != 0 {
		t = t + 1
		eh = ej
		goto bx
	}
	goto e
bk:
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = gk & -2
	gm = *(*int64)(unsafe.Add(a, uint32(H)+8))
	if base.I32_wrap_i64(gm)&1 != 0 {
		goto bz
	}
	bO = 0
	*(*uint8)(unsafe.Add(a, uint32(eo)+2)) = uint8(bO)
	lp = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(H))) = lp & -2
	if h == bO {
		goto f
	}
	ep = h & 3
	if uint32(h) < 4 {
		eq = bO
		goto bA
	}
	I = 0
bB:
	aU = 0
	jb = *(*int32)(unsafe.Add(a, _consts[342]))
	*(*uint8)(unsafe.Add(a, uint32(jb+d+I))) = uint8(aU)
	jc = *(*int32)(unsafe.Add(a, _consts[342]))
	*(*uint8)(unsafe.Add(a, uint32(jc+d+I+1))) = uint8(aU)
	jd = *(*int32)(unsafe.Add(a, _consts[342]))
	*(*uint8)(unsafe.Add(a, uint32(jd+d+I+2))) = uint8(aU)
	je = *(*int32)(unsafe.Add(a, _consts[342]))
	*(*uint8)(unsafe.Add(a, uint32(je+d+I+3))) = uint8(aU)
	bP = I + 4
	if h&-4 != bP {
		I = bP
		goto bB
	}
	if ep == 0 {
		goto bC
	}
	eq = bP
bA:
	bQ = eq + d
	er = ep
bD:
	jf = 0
	jg = *(*int32)(unsafe.Add(a, _consts[342]))
	*(*uint8)(unsafe.Add(a, uint32(jg+bQ))) = uint8(jf)
	es = er + -1
	if es != 0 {
		bQ = bQ + 1
		er = es
		goto bD
	}
bC:
	if 15 <= uint32(h+-2) {
		goto P
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[346]))))
	if 7 < uint32(bR) {
		goto P
	}
	jh = bR + 1
	*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[346]))) = uint8(jh)
	*(*int32)(unsafe.Add(a, uint32(h<<5+bR<<2)+uint32(_consts[347]))) = d
	goto N
f:
	goto N
bz:
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = gm & -2
	lr = *(*int64)(unsafe.Add(a, uint32(b)))
	gn = base.I64_extend_i32_u(h) << 13
	*(*int64)(unsafe.Add(a, uint32(b))) = lr + gn
	if gl == 0 {
		goto f
	}
	ls = *(*int64)(unsafe.Add(a, uint32(en)))
	*(*int64)(unsafe.Add(a, uint32(en))) = ls + gn
	goto f
P:
	u = d
	et = h
bE:
	ji = 0
	jj = *(*int32)(unsafe.Add(a, _consts[342]))
	*(*uint8)(unsafe.Add(a, uint32(jj+u))) = uint8(ji)
	eu = int32(uint32(u)>>3) & 536870904
	lq = *(*int64)(unsafe.Add(a, uint32(eu)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(a, uint32(eu)+uint32(_consts[334]))) = int64(1)<<(uint(base.I64_extend_i32_u(u))%64) | lq
	jk = *(*int32)(unsafe.Add(a, _consts[333]))
	*(*int32)(unsafe.Add(a, _consts[333])) = jk + 1
	jl = *(*int32)(unsafe.Add(a, _consts[349]))
	if uint32(jl) <= uint32(u) {
		goto bF
	}
	*(*int32)(unsafe.Add(a, _consts[349])) = u
bF:
	ev = et + -1
	if ev != 0 {
		u = u + 1
		et = ev
		goto bE
	}
	goto f
q:
	eI = *(*int32)(unsafe.Add(a, _consts[314]))
	if eI < 1 {
		goto bG
	}
	jO = 0
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, _consts[314])) = eJ
	jP = *(*int32)(unsafe.Add(a, _consts[325]))
	eK = jP + eJ<<3
	jQ = *(*int32)(unsafe.Add(a, uint32(eK)))
	jR = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	Fn2515(m, jQ, jR)
	a = m.M
	goto q
J:
	Fn2562(m)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, _consts[315]))
	if eE < 1 {
		goto bH
	}
	jJ = 0
	jK = *(*int32)(unsafe.Add(a, _consts[341]))
	jL = *(*int32)(unsafe.Add(a, _consts[0]))
	bS = jK
	eF = eE
bI:
	jM = *(*int32)(unsafe.Add(a, uint32(bS)))
	eG = jL + jM
	Q = *(*int64)(unsafe.Add(a, uint32(eG)))
	if 18444492273895866367 < uint64(Q) {
		goto bJ
	}
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = Q
Q:
	lt = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = lu
	jN = Fn2560(m, f)
	a = m.M
	if jN != 0 {
		goto bK
	}
	*(*int64)(unsafe.Add(a, uint32(eG))) = -2251799813685248
bK:
	eH = eF + -1
	if eH != 0 {
		bS = bS + 4
		eF = eH
		goto bI
	}
bH:
	Fn2565(m)
	a = m.M
	Fn1676(m)
	a = m.M
	m.G0 = f + 32
	goto q
a6:
	eB = *(*int32)(unsafe.Add(a, _consts[32]))
	if eB != 0 {
		goto bL
	}
	jF = Fn2561(m)
	a = m.M
	jG = Fn1675(m)
	a = m.M
	if jF|jG == 0 {
		goto J
	}
	goto m
bL:
	jH = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = eB + -1
	eC = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = (eC + 1) & 15
	eD = eC << 4
	lX = *(*float64)(unsafe.Add(a, uint32(eD)+uint32(_consts[35])))
	jI = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[34])))
	Fn2516(m, lX, jI)
	a = m.M
	goto m
bJ:
	if Q&4398046511104 != 0 {
		Fn2482(m, f+16, Q)
		a = m.M
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = int64(uint64(Q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = base.F64_convert_i32_u(base.I32_wrap_i64(Q))
	goto Q
bM:
	Fn970(m)
	a = m.M
	gp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gp
	*(*int64)(unsafe.Add(a, uint32(b))) = gp
	aV = *(*int32)(unsafe.Add(a, _consts[332]))
	if aV < 1 {
		goto R
	}
	eO = aV & 3
	jV = 0
	eP = *(*int32)(unsafe.Add(a, _consts[343]))
	al = *(*int32)(unsafe.Add(a, _consts[326]))
	if uint32(aV) < 4 {
		eW = jV
		goto bN
	}
	J = eP
	eQ = 0
bO:
	jW = *(*int32)(unsafe.Add(a, uint32(J)))
	am = 12
	eR = al + jW*am
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(eR)+2)))
	aW = 254
	jY = jX & aW
	*(*uint8)(unsafe.Add(a, uint32(eR)+2)) = uint8(jY)
	eS = 4
	jZ = *(*int32)(unsafe.Add(a, uint32(J+eS)))
	eT = al + jZ*am
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(eT)+2)))
	j1 = j0 & aW
	*(*uint8)(unsafe.Add(a, uint32(eT)+2)) = uint8(j1)
	j2 = *(*int32)(unsafe.Add(a, uint32(J+8)))
	eU = al + j2*am
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(eU)+2)))
	j4 = j3 & aW
	*(*uint8)(unsafe.Add(a, uint32(eU)+2)) = uint8(j4)
	j5 = *(*int32)(unsafe.Add(a, uint32(J+am)))
	eV = al + j5*am
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(eV)+2)))
	j7 = j6 & aW
	*(*uint8)(unsafe.Add(a, uint32(eV)+2)) = uint8(j7)
	bT = eQ + eS
	if aV&2147483644 != bT {
		J = J + 16
		eQ = bT
		goto bO
	}
	if eO == 0 {
		goto R
	}
	eW = bT
bN:
	bU = eP + eW<<2
	eX = eO
bP:
	j8 = *(*int32)(unsafe.Add(a, uint32(bU)))
	eY = al + j8*12
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(eY)+2)))
	ka = j9 & 254
	*(*uint8)(unsafe.Add(a, uint32(eY)+2)) = uint8(ka)
	eZ = eX + -1
	if eZ != 0 {
		bU = bU + 4
		eX = eZ
		goto bP
	}
R:
	e0 = 0
	*(*int32)(unsafe.Add(a, _consts[332])) = e0
	kb = *(*int32)(unsafe.Add(a, _consts[326]))
	bV = e0
bQ:
	e1 = bV << 2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[345])))
	if e2 == 0 {
		goto bR
	}
	e3 = e2
bS:
	e4 = kb + e3*12
	e5 = e4 + -10
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(e5))))
	kd = kc & 251
	*(*uint8)(unsafe.Add(a, uint32(e5))) = uint8(kd)
	e6 = *(*int32)(unsafe.Add(a, uint32(e4+-4)))
	if e6 != 0 {
		e3 = e6
		goto bS
	}
bR:
	*(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[345]))) = 0
	e7 = bV + 1
	if e7 != 56 {
		bV = e7
		goto bQ
	}
	ke = 0
	kf = *(*int32)(unsafe.Add(a, _consts[6]))
	e8 = 13
	bW = int32(uint32(kf) >> (uint(e8) % 32))
	kg = *(*int32)(unsafe.Add(a, _consts[305]))
	e9 = int32(uint32(kg) >> (uint(e8) % 32))
	if uint32(e9) <= uint32(bW) {
		ap = 0
		goto bT
	}
	c = bW
	bX = bW*12 | 2
bU:
	kh = *(*int32)(unsafe.Add(a, _consts[342]))
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(kh+c))))
	switch ki + -1 {
	case 0:
		goto bV
	case 1:
		goto bW
	default:
	}
r:
	fM = c + 1
	if e9 != fM {
		c = fM
		bX = bX + 12
		goto bU
	}
	lE = *(*int64)(unsafe.Add(a, uint32(b)))
	ap = lE
bT:
	kS = 0
	*(*int64)(unsafe.Add(a, _consts[350])) = ap
	fN = 16
	b6 = b + fN
	kT = m.G0
	a1 = kT - fN
	m.G0 = a1
	kU = *(*int32)(unsafe.Add(a, _consts[351]))
	fO = Fn1044(m, kU, 1, a1+8)
	a = m.M
	if fO == kS {
		goto bX
	}
	*(*int32)(unsafe.Add(a, _consts[352])) = fO
bY:
	m.G0 = a1 + 16
	lG = *(*int64)(unsafe.Add(a, uint32(b)+16))
	kV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	kW = base.I32_div_s(kV, int32(1000000))
	a7 = base.I64_div_s(lG*1000+base.I64_extend_i32_s(kW), int64(125))
	a2 = base.I32_wrap_i64(a7) & 7 << 3
	lH = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[353])))
	if a7 != lH {
		goto bZ
	}
	lI = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[354])))
	if uint64(lI) <= uint64(ap) {
		goto b0
	}
bZ:
	*(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[354]))) = ap
b0:
	kX = 0
	*(*int64)(unsafe.Add(a, _consts[355])) = a7
	*(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[353]))) = a7
	*(*int64)(unsafe.Add(a, _consts[356])) = ap
	kY = *(*int32)(unsafe.Add(a, _consts[305]))
	fP = *(*int32)(unsafe.Add(a, _consts[6]))
	fQ = int32(uint32(kY-fP)>>9) + 1
	if fQ == kX {
		goto b1
	}
	kZ = 0
	k0 = *(*int32)(unsafe.Add(a, _consts[8]))
	base.MemoryFill(m, k0+int32(uint32(fP)>>9), kZ, fQ)
b1:
	x = 2
b2:
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[346]))))
	if fR == 0 {
		goto b3
	}
	fS = fR
b4:
	fT = fS + -1
	*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[346]))) = uint8(fT)
	k1 = *(*int32)(unsafe.Add(a, uint32(x<<5+17066992+fT&255<<2)))
	b7 = 0
b5:
	an = k1 + b7
	k2 = 0
	k3 = *(*int32)(unsafe.Add(a, _consts[342]))
	*(*uint8)(unsafe.Add(a, uint32(an+k3))) = uint8(k2)
	fU = int32(uint32(an)>>3) & 536870904
	lJ = *(*int64)(unsafe.Add(a, uint32(fU)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(a, uint32(fU)+uint32(_consts[334]))) = int64(1)<<(uint(base.I64_extend_i32_u(an))%64) | lJ
	k4 = *(*int32)(unsafe.Add(a, _consts[333]))
	*(*int32)(unsafe.Add(a, _consts[333])) = k4 + 1
	k5 = *(*int32)(unsafe.Add(a, _consts[349]))
	if uint32(k5) <= uint32(an) {
		goto b6
	}
	*(*int32)(unsafe.Add(a, _consts[349])) = an
b6:
	fV = b7 + 1
	if x != fV {
		b7 = fV
		goto b5
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[346]))))
	if fW != 0 {
		fS = fW
		goto b4
	}
b3:
	fX = x + 1
	if fX != 17 {
		x = fX
		goto b2
	}
	k6 = 0
	fY = *(*int32)(unsafe.Add(a, _consts[305]))
	fZ = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(fY) <= uint32(fZ) {
		goto b
	}
	k7 = *(*int32)(unsafe.Add(a, _consts[333]))
	b8 = fY
	b9 = k7
b7:
	f0 = int32(uint32(b8)>>13) + -1
	gA = int64(1) << (uint(base.I64_extend_i32_u(f0)) % 64)
	f1 = int32(uint32(f0)>>3) & 536870904
	gB = *(*int64)(unsafe.Add(a, uint32(f1)+uint32(_consts[334])))
	if gA&gB == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(f1)+uint32(_consts[334]))) = gB & (gA ^ -1)
	if b9 != 0 {
		goto b8
	}
	f3 = 0
b9:
	ca = b8 + -8192
	*(*int32)(unsafe.Add(a, _consts[305])) = ca
	if uint32(ca) <= uint32(fZ) {
		goto b
	}
	b8 = ca
	b9 = f3
	goto b7
bG:
	jS = 0
	eL = *(*int32)(unsafe.Add(a, _consts[32]))
	if eL == jS {
		goto bM
	}
	jT = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = eL + -1
	eM = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = (eM + 1) & 15
	eN = eM << 4
	lY = *(*float64)(unsafe.Add(a, uint32(eN)+uint32(_consts[35])))
	jU = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[34])))
	Fn2516(m, lY, jU)
	a = m.M
	goto q
bW:
	kE = 0
	fC = 8
	fD = b + fC
	kF = *(*int32)(unsafe.Add(a, _consts[7]))
	N = kF + c<<(uint(fC)%32)&134217472
	gu = *(*int64)(unsafe.Add(a, uint32(N)+16))
	kG = *(*int32)(unsafe.Add(a, _consts[326]))
	fE = kG + c*12
	j = *(*int32)(unsafe.Add(a, uint32(fE)+8))
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = gu & -2
	gv = *(*int64)(unsafe.Add(a, uint32(N)+8))
	if base.I32_wrap_i64(gv)&1 != 0 {
		goto ca
	}
	b2 = 0
	*(*uint8)(unsafe.Add(a, uint32(fE)+2)) = uint8(b2)
	lA = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(N))) = lA & -2
	if j == b2 {
		goto g
	}
	fF = j & 3
	if uint32(j) < 4 {
		fG = b2
		goto cb
	}
	O = 0
cc:
	a0 = 0
	kH = *(*int32)(unsafe.Add(a, _consts[342]))
	*(*uint8)(unsafe.Add(a, uint32(kH+c+O))) = uint8(a0)
	kI = *(*int32)(unsafe.Add(a, _consts[342]))
	*(*uint8)(unsafe.Add(a, uint32(kI+c+O+1))) = uint8(a0)
	kJ = *(*int32)(unsafe.Add(a, _consts[342]))
	*(*uint8)(unsafe.Add(a, uint32(kJ+c+O+2))) = uint8(a0)
	kK = *(*int32)(unsafe.Add(a, _consts[342]))
	*(*uint8)(unsafe.Add(a, uint32(kK+c+O+3))) = uint8(a0)
	b3 = O + 4
	if j&-4 != b3 {
		O = b3
		goto cc
	}
	if fF == 0 {
		goto cd
	}
	fG = b3
cb:
	b4 = fG + c
	fH = fF
ce:
	kL = 0
	kM = *(*int32)(unsafe.Add(a, _consts[342]))
	*(*uint8)(unsafe.Add(a, uint32(kM+b4))) = uint8(kL)
	fI = fH + -1
	if fI != 0 {
		b4 = b4 + 1
		fH = fI
		goto ce
	}
cd:
	if 15 <= uint32(j+-2) {
		goto S
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[346]))))
	if 7 < uint32(b5) {
		goto S
	}
	kN = b5 + 1
	*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[346]))) = uint8(kN)
	*(*int32)(unsafe.Add(a, uint32(j<<5+b5<<2)+uint32(_consts[347]))) = c
cf:
	goto r
bV:
	kj = *(*int32)(unsafe.Add(a, _consts[326]))
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(kj+bX))))
	if kk&8 != 0 {
		goto r
	}
	kl = 0
	fa = b + 8
	fb = *(*int32)(unsafe.Add(a, _consts[326]))
	i = fb + c*12
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+uint32(_consts[344]))))
	fc = l << 3
	fd = 1
	if uint32(fd) < uint32(fc) {
		goto cg
	}
	fe = fd
ch:
	km = *(*int32)(unsafe.Add(a, _consts[7]))
	gq = int64(*(*uint16)(unsafe.Add(a, uint32(i))))
	ff = kl
	K = km + c<<8
	fg = fe
ci:
	lv = *(*int64)(unsafe.Add(a, uint32(K)))
	fh = K + 16
	lw = *(*int64)(unsafe.Add(a, uint32(fh)))
	fi = K + 8
	gr = *(*int64)(unsafe.Add(a, uint32(fi)))
	lx = *(*int64)(unsafe.Add(a, uint32(fa)))
	*(*int64)(unsafe.Add(a, uint32(fa))) = base.I64_popcnt(lw&gr)*gq + lx
	gs = 0
	*(*int64)(unsafe.Add(a, uint32(fi))) = gs
	gt = lv & (gr | gs)
	*(*int64)(unsafe.Add(a, uint32(K))) = gt
	*(*int64)(unsafe.Add(a, uint32(fh))) = 0
	aY = ff + base.I32_wrap_i64(base.I64_popcnt(gt))
	fj = fg + -1
	if fj != 0 {
		ff = aY
		K = K + 32
		fg = fj
		goto ci
	}
	if aY != 0 {
		goto cj
	}
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if kn&4 == 0 {
		goto s
	}
	fk = aX << 2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[345])))
	if fl == 0 {
		goto s
	}
	fm = fl + -1
	if fm != c {
		goto ck
	}
	fr = fk + 17068208
cl:
	ko = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ko
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
s:
	bY = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(bY)
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(bY)
	fs = 3
	ft = l & fs
	if uint32((l+-1)&255) < uint32(fs) {
		fu = bY
		goto cm
	}
	L = 0
cn:
	aZ = 0
	kp = *(*int32)(unsafe.Add(a, _consts[342]))
	*(*uint8)(unsafe.Add(a, uint32(kp+c+L))) = uint8(aZ)
	kq = *(*int32)(unsafe.Add(a, _consts[342]))
	*(*uint8)(unsafe.Add(a, uint32(kq+c+L+1))) = uint8(aZ)
	kr = *(*int32)(unsafe.Add(a, _consts[342]))
	*(*uint8)(unsafe.Add(a, uint32(kr+c+L+2))) = uint8(aZ)
	ks = *(*int32)(unsafe.Add(a, _consts[342]))
	*(*uint8)(unsafe.Add(a, uint32(ks+c+L+3))) = uint8(aZ)
	bZ = L + 4
	if l&252 != bZ {
		L = bZ
		goto cn
	}
	if ft == 0 {
		goto co
	}
	fu = bZ
cm:
	fv = ft
	b0 = fu + c
cp:
	kt = 0
	ku = *(*int32)(unsafe.Add(a, _consts[342]))
	*(*uint8)(unsafe.Add(a, uint32(ku+b0))) = uint8(kt)
	fw = fv + -1
	if fw != 0 {
		fv = fw
		b0 = b0 + 1
		goto cp
	}
co:
	if 15 <= uint32((l+-2)&255) {
		goto T
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[346]))))
	if 7 < uint32(b1) {
		goto T
	}
	kv = b1 + 1
	*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[346]))) = uint8(kv)
	*(*int32)(unsafe.Add(a, uint32(l<<5+b1<<2)+uint32(_consts[347]))) = c
cq:
	goto r
cg:
	fe = fc
	goto ch
h:
	goto cq
cj:
	kA = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(kA)
	lz = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = lz + base.I64_extend_i32_u(aY)*gq
	kB = int32(*(*uint16)(unsafe.Add(a, uint32(aX<<1)+uint32(_consts[348]))))
	if uint32(kB) <= uint32(aY) {
		goto h
	}
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if fA&4 != 0 {
		goto h
	}
	fB = aX << 2
	kC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = kC
	kD = fA | 4
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(kD)
	*(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[345]))) = c + 1
	goto h
ck:
	fn = fm
cr:
	fo = fb + fn*12
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+8))
	if fp == 0 {
		goto s
	}
	fq = fp + -1
	if fq != c {
		fn = fq
		goto cr
	}
	fr = fo + 8
	goto cl
T:
	v = c
	fx = l
cs:
	kw = 0
	kx = *(*int32)(unsafe.Add(a, _consts[342]))
	*(*uint8)(unsafe.Add(a, uint32(kx+v))) = uint8(kw)
	fy = int32(uint32(v)>>3) & 536870904
	ly = *(*int64)(unsafe.Add(a, uint32(fy)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(a, uint32(fy)+uint32(_consts[334]))) = int64(1)<<(uint(base.I64_extend_i32_u(v))%64) | ly
	ky = *(*int32)(unsafe.Add(a, _consts[333]))
	*(*int32)(unsafe.Add(a, _consts[333])) = ky + 1
	kz = *(*int32)(unsafe.Add(a, _consts[349]))
	if uint32(kz) <= uint32(v) {
		goto ct
	}
	*(*int32)(unsafe.Add(a, _consts[349])) = v
ct:
	fz = fx + -1
	if fz != 0 {
		v = v + 1
		fx = fz
		goto cs
	}
	goto h
g:
	goto cf
ca:
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = gv & -2
	lC = *(*int64)(unsafe.Add(a, uint32(b)))
	gw = base.I64_extend_i32_u(j) << 13
	*(*int64)(unsafe.Add(a, uint32(b))) = lC + gw
	if gu&1 == 0 {
		goto g
	}
	lD = *(*int64)(unsafe.Add(a, uint32(fD)))
	*(*int64)(unsafe.Add(a, uint32(fD))) = lD + gw
	goto g
S:
	w = c
	fJ = j
cu:
	kO = 0
	kP = *(*int32)(unsafe.Add(a, _consts[342]))
	*(*uint8)(unsafe.Add(a, uint32(kP+w))) = uint8(kO)
	fK = int32(uint32(w)>>3) & 536870904
	lB = *(*int64)(unsafe.Add(a, uint32(fK)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(a, uint32(fK)+uint32(_consts[334]))) = int64(1)<<(uint(base.I64_extend_i32_u(w))%64) | lB
	kQ = *(*int32)(unsafe.Add(a, _consts[333]))
	*(*int32)(unsafe.Add(a, _consts[333])) = kQ + 1
	kR = *(*int32)(unsafe.Add(a, _consts[349]))
	if uint32(kR) <= uint32(w) {
		goto cv
	}
	*(*int32)(unsafe.Add(a, _consts[349])) = w
cv:
	fL = fJ + -1
	if fL != 0 {
		w = w + 1
		fJ = fL
		goto cu
	}
	goto g
bX:
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = 0
	gx = *(*int64)(unsafe.Add(a, uint32(a1)+8))
	gy = 1000000000
	gz = base.I64_div_u_s(gx, gy)
	*(*int64)(unsafe.Add(a, uint32(b6))) = gz
	lF = gx - gz*gy
	*(*uint32)(unsafe.Add(a, uint32(b6)+8)) = uint32(lF)
	goto bY
b8:
	f2 = b9 + -1
	*(*int32)(unsafe.Add(a, _consts[333])) = f2
	f3 = f2
	goto b9
a3:
	f8 = cc + -1
	*(*int32)(unsafe.Add(a, _consts[333])) = f8
	f9 = f8
	goto a4
}
