package p209

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p208"
	"unsafe"
)

func Fn286(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ay, b, az, aA, o, aB, i, aC, aD, aE, x, aF, aG, aH, aI, aJ int32
	var aK, aL, k, h, aM, e, y, aN, p, z, q, A, aO, aP, aQ, f int32
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int32
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB int32
	var l, B, C, bC, bD, D, E, bE, bF, F, G, bG, bH, H, I, bI int64
	var bJ, J, K, bK, bL, L, N, bM, bN, O, bO, bP, P, j, bQ, bR int64
	var bS, Q, R, bT, bU, S, bV, bW, T, U, bX, bY, bZ, b0, r, b1 int64
	var b2, b3, b4, V, b5, b6, s, b7, b8, b9, ca, cb, t, cc, u, W int64
	var X, Y, cd, ce, cf, cg, ch, Z, aa, ab, ci, cj, ck, cl, cm, ac int64
	var ad, ae, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA int64
	var cB, af, cC, cD, ag, v, g, ah, ai, aj, ak, al, cE, cF int64
	var d, am, an, n, ao, cG, ap, cH, w, aq, ar, as, at, au, av, cI float64
	var aw, cJ, ax, cK, cL, c float64
	_, _, _, _ = aN, a2, bc, bm
	ay = m.G0
	b = ay - 3216
	m.G0 = b
	if 33030144 <= uint32(b+1152) {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(az-(b+1152)) < 131073 {
		goto g
	}
	Fn8678(m, b+1152)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
g:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = l
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	o = base.I32_wrap_i64(B)
	switch o {
	case 0:
		goto o
	case 1:
		d = float64(216)
		goto e
	case 2:
		goto p
	case 3:
		goto h
	case 4:
		goto q
	case 5:
		goto r
	case 6:
		goto s
	default:
	}
	if o == 67 {
		goto t
	}
	if o != 195 {
		goto h
	}
t:
	d = float64(2856)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 195
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = d
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	i = aB + base.I32_trunc_sat_f64_u(d)
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	switch aC + -6 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	default:
	}
c:
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = v
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = 4694623073863729152
	Fn10143(m, b+3200, 3, b+816)
	a = m.M
	ah = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ai
	aj = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aj
	ak = 6
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = g
	al = 7
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	Fn9118(m, b+800, b+64, b+48, b+32, b+16)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b))) = cF
	Fn10015(m, b)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
p:
	d = float64(96584)
	goto e
h:
	d = float64(111656)
	goto e
q:
	d = float64(96632)
	goto e
r:
	d = float64(96616)
	goto e
s:
	d = float64(96600)
	goto e
o:
	d = float64(536)
	goto e
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 3216
	return
y:
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = af
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cD
	ag = 4681376913686528000
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = af
	bz = Fn10130(m, b+240, b+224)
	a = m.M
	if bz == 0 {
		goto c
	}
	c = float64(96632)
	goto b
d:
	a1 = *(*int32)(unsafe.Add(a, _consts[2]))
	if a1 != 0 {
		goto z
	}
	a2 = Fn9358(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
z:
	u = B & 4294967295
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = W
	X = 4681374714663272448
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = W
	a4 = Fn10129(m, b+496, 536, 9)
	a = m.M
	if a4 != 0 {
		goto i
	}
	if u != 33 {
		goto A
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[2]))
	if a5 != 0 {
		av = float64(87808)
		goto B
	}
	a6 = Fn9358(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	av = base.F64_convert_i32_u(a6)
B:
	Y = 6
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = av
	cd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Y
	Fn9164(m, b+3200, b+464, b+448)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
C:
	cI = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	if base.F64_eq(cI, float64(0)) != 0 {
		goto i
	}
	c = float64(97256)
	goto b
D:
	if x == 98 {
		goto y
	}
	goto c
E:
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = R
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bU
	S = 4682409355105009664
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = R
	aR = Fn10130(m, b+672, b+656)
	a = m.M
	if aR == 0 {
		goto c
	}
	bV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bW
	Fn8719(m, b+3200, b+640)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	cH = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	if base.F64_eq(cH, float64(0)) != 0 {
		goto F
	}
	c = float64(128576)
	goto b
G:
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = N
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bN
	O = 4641803840935428096
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = N
	aL = Fn10130(m, b+208, b+192)
	a = m.M
	if aL == 0 {
		goto c
	}
	bO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bP
	k = b + 3200
	h = b + 176
	aM = m.G0
	e = aM - 32
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	P = int64(*(*uint32)(unsafe.Add(a, uint32(h)+8)))
	if P == 1 {
		goto H
	}
	am = float64(0)
I:
	*(*float64)(unsafe.Add(a, uint32(k))) = am
	if P != 1 {
		goto J
	}
	an = *(*float64)(unsafe.Add(a, uint32(h)))
	j = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = j
	bQ = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(e))) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bS
	y = Fn10151(m, e+16, e)
	a = m.M
	if y != 2 {
		f = y
		goto f
	}
	aN = base.B2i32(base.I32_wrap_i64(j) == 2)
	if base.I32_wrap_i64(j) == 2 {
		goto K
	}
	n = an
L:
	if base.I32_wrap_i64(j) == 2 {
		goto M
	}
	Q = j
N:
	p = base.I32_wrap_i64(Q)
	z = p & -129
	if z != 67 {
		goto j
	}
	if p != 1 {
		goto j
	}
	if base.F64_eq(n, float64(0)) != 0 {
		goto k
	}
	f = 0
f:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	if f != 0 {
		goto O
	}
	ao = float64(1)
P:
	*(*float64)(unsafe.Add(a, uint32(k))) = ao
J:
	m.G0 = e + 32
	cG = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	if base.F64_ne(cG, float64(0)) != 0 {
		goto Q
	}
	ap = float64(216)
R:
	c = ap
	goto b
w:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aJ != 102 {
		goto c
	}
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = K
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bL
	L = 4681374714663272448
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = K
	aK = Fn10130(m, b+736, b+720)
	a = m.M
	if aK == 0 {
		goto c
	}
	c = float64(96600)
	goto b
v:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aH != 98 {
		goto c
	}
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = I
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bJ
	J = 4681373615151644672
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = I
	aI = Fn10130(m, b+704, b+688)
	a = m.M
	if aI == 0 {
		goto c
	}
	c = float64(96584)
	goto b
u:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	switch x + -110 {
	case 0:
		goto G
	case 1:
		goto E
	case 2, 3, 4:
		goto c
	case 5:
		goto S
	default:
		goto D
	}
x:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aD != 117 {
		goto c
	}
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = C
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bD
	D = 4647925921678884864
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	aE = Fn10130(m, b+96, b+80)
	a = m.M
	if aE == 0 {
		goto c
	}
	c = float64(536)
	goto b
S:
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = E
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bF
	F = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = E
	aF = Fn10130(m, b+160, b+144)
	a = m.M
	if aF != 0 {
		c = float64(2856)
		goto b
	}
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = G
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bH
	H = 4681375814174900224
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = G
	aG = Fn10130(m, b+128, b+112)
	a = m.M
	if aG == 0 {
		goto c
	}
	c = float64(96616)
	goto b
H:
	am = float64(1)
	goto I
K:
	n = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(an))
	goto L
k:
	A = base.I32_trunc_sat_f64_u(n)
	if A != 0 {
		goto T
	}
	f = 1
	goto f
j:
	q = 0
	if p != 1 {
		f = q
		goto f
	}
	if z != 67 {
		f = q
		goto f
	}
	if base.F64_ne(n, float64(0)) != 0 {
		f = q
		goto f
	}
	goto k
M:
	Q = 1
	goto N
T:
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[1]))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+A)))
	f = base.B2i32(aQ == aO)
	goto f
O:
	ao = float64(0)
	goto P
Q:
	ap = float64(725304)
	goto R
F:
	T = 7
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = T
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = U
	bX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = T
	aT = Fn10154(m, b+624, b+608)
	a = m.M
	if aT != 0 {
		c = float64(552)
		goto b
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b0
	Fn10157(m, b+3200, b+592, 54560, 5518032)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	r = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = w
	if 1 < uint64(r+-1) {
		goto U
	}
	aq = float64(0)
	if base.F64_gt(w, aq)|base.F64_lt(w, aq) != 1 {
		goto d
	}
V:
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b4
	Fn10157(m, b+1120, b+560, 54560, 5518104)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 2
	V = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1128)))
	if V == 6 {
		goto W
	}
	ar = float64(0)
X:
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = ar
	if V != 6 {
		goto d
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b6
	Fn10157(m, b+3200, b+544, 123640, 5518176)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = s
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = b7
	if 1 < uint64(s+-1) {
		goto Y
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	at = float64(0)
	if base.F64_gt(as, at)|base.F64_lt(as, at) != 1 {
		goto d
	}
Z:
	ca = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cb
	Fn10157(m, b+3200, b+512, 123640, 5518248)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = t
	cc = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 2
	a0 = base.B2i32(base.I32_wrap_i64(t) == 6)
	if base.I32_wrap_i64(t) == 6 {
		goto aa
	}
	au = float64(0)
ab:
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = au
	if a0 == 0 {
		goto d
	}
	c = float64(485920)
	goto b
U:
	if r == 0 {
		goto d
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b2
	aV = Fn10003(m, b+576)
	a = m.M
	if aV == 0 {
		goto d
	}
	goto V
W:
	ar = float64(1)
	goto X
Y:
	if s == 0 {
		goto d
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b9
	aY = Fn10003(m, b+528)
	a = m.M
	if aY == 0 {
		goto d
	}
	goto Z
aa:
	au = float64(1)
	goto ab
i:
	bb = *(*int32)(unsafe.Add(a, _consts[3]))
	if bb != 0 {
		goto ac
	}
	bc = Fn9374(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
ac:
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = Z
	aa = 4681374714663272448
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Z
	be = Fn10129(m, b+432, 536, 9)
	a = m.M
	if be != 0 {
		goto l
	}
	if u != 33 {
		goto ad
	}
	bf = *(*int32)(unsafe.Add(a, _consts[3]))
	if bf != 0 {
		aw = float64(87872)
		goto ae
	}
	bg = Fn9374(m)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	aw = base.F64_convert_i32_u(bg)
ae:
	ab = 6
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = aw
	ci = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ab
	Fn9164(m, b+3200, b+400, b+384)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
af:
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	if base.F64_eq(cJ, float64(0)) != 0 {
		goto l
	}
	c = float64(3128)
	goto b
A:
	cg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ch
	a9 = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn9034(m, b+3200, b+480, 12, a9)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto C
l:
	bl = *(*int32)(unsafe.Add(a, _consts[5]))
	if bl != 0 {
		goto ag
	}
	bm = Fn9352(m)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
ag:
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ac
	ad = 4681374714663272448
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ac
	bo = Fn10129(m, b+368, 536, 9)
	a = m.M
	if bo != 0 {
		goto m
	}
	if u != 33 {
		goto ah
	}
	bp = *(*int32)(unsafe.Add(a, _consts[5]))
	if bp != 0 {
		ax = float64(87776)
		goto ai
	}
	bq = Fn9352(m)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ax = base.F64_convert_i32_u(bq)
ai:
	ae = 6
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = ax
	cn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ae
	Fn9164(m, b+3200, b+336, b+320)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
aj:
	cK = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	if base.F64_eq(cK, float64(0)) != 0 {
		goto m
	}
	c = float64(722336)
	goto b
ad:
	cl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cm
	bj = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn9034(m, b+3200, b+416, 11, bj)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto af
m:
	cs = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cs
	ct = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ct
	Fn10157(m, b+3200, b+304, 102760, 5518320)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+3208))
	if bw == 0 {
		goto n
	}
	cu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cv
	cw = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cw
	cx = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cx
	Fn10157(m, b+1104, b+288, 102760, 5518392)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cB
	Fn9164(m, b+3200, b+272, b+256)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	cL = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	if base.F64_eq(cL, float64(0)) != 0 {
		goto n
	}
	c = float64(182856)
	goto b
ah:
	cq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cr
	bt = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn9034(m, b+3200, b+352, 10, bt)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto aj
n:
	c = float64(111656)
	goto b
}
func Fn421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var a7, b, a8, a9, ba, T, c, e, bb, n, E, bc, U, V, W, bd int32
	var be, X, f, bf, o, F, bg, Y, Z, aa, bh, bi, ab, g, bj, p int32
	var G, bk, ac, ad, ae, bl, bm, af, q, bn, r, H, bo, ag, ah, ai int32
	var bp, bq, aj, s, br, t, I, bs, ak, al, am, bt, bu, an, u, bv int32
	var v, J, bw, ao, ap, aq, bx, by, ar, h, bz, w, K, bA, as, at int32
	var au, bB, bC, av, x, bD, y, L, bE, aw, ax, ay, bF, bG, az, i int32
	var bH, aA, bI, bJ, aB, d, bK, z, N, bL, aC, aD, aE, aF, bM, aG int32
	var j, O, aH, bN, bO, bP, A, P, bQ, aI, aJ, aK, aL, bR, aM, k int32
	var bS, B, Q, bT, aN, aO, aP, aQ, bU, aR, l, bV, C, R, bW, aS int32
	var aT, aU, aV, bX, bY, bZ int32
	var aW, aX, b0, b1, D, aY, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb int64
	var cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr int64
	var cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, aZ, cG int64
	var cH, cI, a0, cJ, cK, cL, cM, cN, cO, a1, cP, cQ, cR, a2, cS, cT int64
	var cU, cV, cW, a3, cX, cY, cZ, c0, c1, a4, c2, c3, c4, c5, c6, c7 int64
	var a5, a6, c8, c9, da, db, dc, dd, de, df, S, dg, dh, di, dj, dk float64
	var dl, dm, dn float64
	a7 = m.G0
	b = a7 - 2592
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a8-(b+512)) < 131073 {
		goto c
	}
	Fn8678(m, b+512)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
c:
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(aX+-1) {
		goto u
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(l1)))
	a6 = float64(0)
	if base.F64_gt(a5, a6)|base.F64_lt(a5, a6) == 1 {
		goto d
	}
e:
	Fn10017(m, 42, 442216)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(D) == 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = 0
	aY = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = aY
	T = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	c8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b2 == aY {
		goto w
	}
	e = T
x:
	if e == 0 {
		n = T
		goto y
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	n = bb
y:
	if n == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[10])))
	if int32(uint32(E)>>16) != n {
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	U = c + bc
	V = E & 65535
	W = V << 3
	*(*int64)(unsafe.Add(a, uint32(U+W+E&65528)+8)) = 0
	bd = 7
	*(*uint8)(unsafe.Add(a, uint32(U+V+W&524224))) = uint8(bd)
	Fn10056(m, e)
	a = m.M
z:
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = 0
	X = 0
	c9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b7 == 7 {
		goto A
	}
	f = X
B:
	if f == 0 {
		o = X
		goto C
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	o = bf
C:
	if o == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[11])))
	if int32(uint32(F)>>16) != o {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	Y = c + bg
	Z = F & 65535
	aa = Z << 3
	*(*int64)(unsafe.Add(a, uint32(Y+aa+F&65528)+8)) = 0
	bh = 195
	*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))) = uint8(bh)
	Fn10056(m, f)
	a = m.M
D:
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = 0
	ab = 0
	da = *(*float64)(unsafe.Add(a, uint32(l2)))
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cc == 7 {
		goto E
	}
	g = ab
F:
	if g == 0 {
		p = ab
		goto G
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	p = bj
G:
	if p == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[12])))
	if int32(uint32(G)>>16) != p {
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	ac = c + bk
	ad = G & 65535
	ae = ad << 3
	*(*int64)(unsafe.Add(a, uint32(ac+ae+G&65528)+8)) = 0
	bl = 195
	*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))) = uint8(bl)
	Fn10056(m, g)
	a = m.M
H:
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = 0
	af = 0
	db = *(*float64)(unsafe.Add(a, uint32(l2)))
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ch == 7 {
		goto I
	}
	q = af
J:
	if q == 0 {
		r = af
		goto K
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = bn
K:
	if r == 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[13])))
	if int32(uint32(H)>>16) != r {
		goto i
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	ag = c + bo
	ah = H & 65535
	ai = ah << 3
	*(*int64)(unsafe.Add(a, uint32(ag+ai+H&65528)+8)) = 0
	bp = 1
	*(*uint8)(unsafe.Add(a, uint32(ag+ah+ai&524224))) = uint8(bp)
L:
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = 0
	aj = 0
	dc = *(*float64)(unsafe.Add(a, uint32(l2)))
	cm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cm == 7 {
		goto M
	}
	s = aj
N:
	if s == 0 {
		t = aj
		goto O
	}
	br = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = br
O:
	if t == 0 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[14])))
	if int32(uint32(I)>>16) != t {
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	ak = c + bs
	al = I & 65535
	am = al << 3
	*(*int64)(unsafe.Add(a, uint32(ak+am+I&65528)+8)) = 0
	bt = 1
	*(*uint8)(unsafe.Add(a, uint32(ak+al+am&524224))) = uint8(bt)
P:
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = 4607182418800017408
	an = 0
	dd = *(*float64)(unsafe.Add(a, uint32(l2)))
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cr == 7 {
		goto Q
	}
	u = an
R:
	if u == 0 {
		v = an
		goto S
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = bv
S:
	if v == 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[15])))
	if int32(uint32(J)>>16) != v {
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	ao = c + bw
	ap = J & 65535
	aq = ap << 3
	*(*int64)(unsafe.Add(a, uint32(ao+aq+J&65528)+8)) = 4607182418800017408
	bx = 2
	*(*uint8)(unsafe.Add(a, uint32(ao+ap+aq&524224))) = uint8(bx)
T:
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = 0
	ar = 0
	de = *(*float64)(unsafe.Add(a, uint32(l2)))
	cw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cw == 7 {
		goto U
	}
	h = ar
V:
	if h == 0 {
		w = ar
		goto W
	}
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	w = bz
W:
	if w == 0 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[16])))
	if int32(uint32(K)>>16) != w {
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	as = c + bA
	at = K & 65535
	au = at << 3
	*(*int64)(unsafe.Add(a, uint32(as+au+K&65528)+8)) = 0
	bB = 195
	*(*uint8)(unsafe.Add(a, uint32(as+at+au&524224))) = uint8(bB)
	Fn10056(m, h)
	a = m.M
X:
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = 0
	av = 0
	df = *(*float64)(unsafe.Add(a, uint32(l2)))
	cB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cB == 7 {
		goto Y
	}
	x = av
Z:
	if x == 0 {
		y = av
		goto aa
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = bD
aa:
	if y == 0 {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[17])))
	if int32(uint32(L)>>16) != y {
		goto m
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	aw = c + bE
	ax = L & 65535
	ay = ax << 3
	*(*int64)(unsafe.Add(a, uint32(aw+ay+L&65528)+8)) = 0
	bF = 1
	*(*uint8)(unsafe.Add(a, uint32(aw+ax+ay&524224))) = uint8(bF)
ab:
	S = *(*float64)(unsafe.Add(a, uint32(l2)))
	az = 2
	Fn9120(m, b+496, az)
	a = m.M
	dg = *(*float64)(unsafe.Add(a, uint32(b)+496))
	i = c + base.I32_trunc_sat_f64_u(dg)
	bH = 257
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(bH)
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(az)
	aA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[18])))
	if aA != 0 {
		goto ac
	}
	bI = Fn10115(m, 441592)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(bI)
	aZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aZ
	cG = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cI
	Fn9394(m, b+2576, b+176, 2260752, b+160)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = S
	aB = 0
	if D == 7 {
		goto ae
	}
	d = aB
af:
	if d == 0 {
		z = aB
		goto ag
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	z = bK
ag:
	if z == 0 {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[19])))
	if int32(uint32(N)>>16) != z {
		goto n
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	bL = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	aC = c + bL
	aD = N & 65535
	aE = 3
	aF = aD << (uint(aE) % 32)
	dh = *(*float64)(unsafe.Add(a, uint32(b)+496))
	*(*float64)(unsafe.Add(a, uint32(aC+aF+N&65528)+8)) = dh
	*(*uint8)(unsafe.Add(a, uint32(aC+aD+aF&524224))) = uint8(a0)
	if uint32(base.I32_wrap_i64(a0)) < uint32(aE) {
		goto o
	}
	Fn10056(m, d)
	a = m.M
o:
	aG = 5
	Fn9120(m, b+2576, aG)
	a = m.M
	cN = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cO
	di = *(*float64)(unsafe.Add(a, uint32(b)+496))
	j = c + base.I32_trunc_sat_f64_u(di)
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+20)) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = O
	base.MemoryFill(m, j+24, O, int32(40))
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aG)
	aH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20])))
	if aH != 0 {
		goto ah
	}
	bN = Fn10115(m, 441672)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(bN)
	a1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a1
	cP = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cR
	Fn9394(m, b+2576, b+112, 2260824, b+96)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
ai:
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = S
	if d != 0 {
		goto aj
	}
	A = 0
ak:
	if A == 0 {
		goto p
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[21])))
	if int32(uint32(P)>>16) != A {
		goto p
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	bQ = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	aI = c + bQ
	aJ = P & 65535
	aK = 3
	aL = aJ << (uint(aK) % 32)
	dj = *(*float64)(unsafe.Add(a, uint32(b)+496))
	*(*float64)(unsafe.Add(a, uint32(aI+aL+P&65528)+8)) = dj
	*(*uint8)(unsafe.Add(a, uint32(aI+aJ+aL&524224))) = uint8(a2)
	if uint32(base.I32_wrap_i64(a2)) < uint32(aK) {
		goto q
	}
	Fn10056(m, d)
	a = m.M
q:
	aM = 0
	dk = *(*float64)(unsafe.Add(a, uint32(l2)))
	cW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cW == 7 {
		goto al
	}
	k = aM
am:
	if k == 0 {
		B = aM
		goto an
	}
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	B = bS
an:
	if B == 0 {
		goto r
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[22])))
	if int32(uint32(Q)>>16) != B {
		goto r
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	aN = c + bT
	aO = Q & 65535
	aP = 3
	aQ = aO << (uint(aP) % 32)
	dl = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(aN+aQ+Q&65528)+8)) = dl
	*(*uint8)(unsafe.Add(a, uint32(aN+aO+aQ&524224))) = uint8(a3)
	if uint32(base.I32_wrap_i64(a3)) < uint32(aP) {
		goto s
	}
	Fn10056(m, k)
	a = m.M
s:
	aR = 0
	dm = *(*float64)(unsafe.Add(a, uint32(l2)))
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c1 == 7 {
		goto ao
	}
	l = aR
ap:
	if l == 0 {
		C = aR
		goto aq
	}
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	C = bV
aq:
	if C == 0 {
		goto t
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[23])))
	if int32(uint32(R)>>16) != C {
		goto t
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	aS = c + bW
	aT = R & 65535
	aU = 3
	aV = aT << (uint(aU) % 32)
	dn = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(aS+aV+R&65528)+8)) = dn
	*(*uint8)(unsafe.Add(a, uint32(aS+aT+aV&524224))) = uint8(a4)
	if uint32(base.I32_wrap_i64(a4)) < uint32(aU) {
		goto b
	}
	Fn10056(m, l)
	a = m.M
b:
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c7
	m.G0 = b + 2592
	return
u:
	if aX == 0 {
		goto e
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b1
	ba = Fn10003(m, b+448)
	a = m.M
	if ba == 0 {
		goto e
	}
	goto d
v:
	Fn10017(m, 42, 96824)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	e = base.I32_trunc_sat_f64_u(c8)
	goto x
f:
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b6
	Fn9166(m, b+2576, b+432, 440760, b+416, 3774912, 1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto z
A:
	f = base.I32_trunc_sat_f64_u(c9)
	goto B
g:
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cb
	Fn9166(m, b+2576, b+400, 441472, b+384, 3774984, 1)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto D
E:
	g = base.I32_trunc_sat_f64_u(da)
	goto F
h:
	cd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cg
	Fn9166(m, b+2576, b+368, 441480, b+352, 3775056, 1)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto H
I:
	q = base.I32_trunc_sat_f64_u(db)
	goto J
i:
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cl
	Fn9166(m, b+2576, b+336, 441488, b+320, 3775128, 1)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto L
M:
	s = base.I32_trunc_sat_f64_u(dc)
	goto N
j:
	cn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cq
	Fn9166(m, b+2576, b+304, 441504, b+288, 3775200, 1)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto P
Q:
	u = base.I32_trunc_sat_f64_u(dd)
	goto R
k:
	cs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cv
	Fn9166(m, b+2576, b+272, 441520, b+256, 3775272, 1)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto T
U:
	h = base.I32_trunc_sat_f64_u(de)
	goto V
l:
	cx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cA
	Fn9166(m, b+2576, b+240, 441544, b+224, 3775344, 1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto X
Y:
	x = base.I32_trunc_sat_f64_u(df)
	goto Z
m:
	cC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cF
	Fn9166(m, b+2576, b+208, 441560, b+192, 3775416, 1)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto ab
ac:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(aA)
	goto ad
ae:
	d = base.I32_trunc_sat_f64_u(S)
	goto af
n:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cM
	Fn9166(m, b+2576, b+144, 441576, b+128, 3775488, 1)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto o
ah:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(aH)
	goto ai
aj:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	A = bP
	goto ak
p:
	cS = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cV
	Fn9166(m, b+2576, b+80, 441624, b+64, 3775560, 1)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto q
al:
	k = base.I32_trunc_sat_f64_u(dk)
	goto am
r:
	cX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c0
	Fn9166(m, b+2576, b+48, 440760, b+32, 3775632, 1)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto s
ao:
	l = base.I32_trunc_sat_f64_u(dm)
	goto ap
t:
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c5
	Fn9166(m, b+2576, b+16, 441544, b, 3775704, 1)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn605(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var aN, b, aO, aP, N, x, d, aQ, O, aR, aS, e, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3 int32
	var h, P, Q, q, R, S, y, T, U, r, V, W, s, a4, a5, a6 int64
	var X, a7, a8, a9, ba, bb, Y, bc, z, bd, be, t, Z, aa, ab, ac int64
	var bf, A, f, ad, ae, af, bg, B, ag, ah, ai, bh, C, bi, bj, bk int64
	var bl, bm, bn, bo, bp, bq, u, aj, ak, al, am, br, D, an, ao, ap int64
	var bs, E, aq, ar, as, bt, F, bu, bv, bw, bx, by, bz, bA, bB, bC int64
	var bD, bE, at, v, au, av, aw, bF, G, ax, ay, az, bG, H, aA, aB int64
	var aC, bH, I, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, w, aD, aE, aF int64
	var aG, bR, J, aH, aI, aJ, bS, K, aK, aL, aM, bT, L, bU, bV, bW int64
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5 int64
	var b6, g, i, j, b7, b8, b9, ca, cb, k, c, cc, l, n, cd, o float64
	var ce, p float64
	aN = m.G0
	b = aN - 2784
	m.G0 = b
	if 33030144 <= uint32(b+736) {
		goto n
	}
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aO-(b+736)) < 131073 {
		goto n
	}
	Fn8678(m, b+736)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
n:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = h
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if base.I32_wrap_i64(P) != 0 {
		q = P
		goto A
	}
	Q = 7
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
	q = Q
A:
	R = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.I32_wrap_i64(R) != 0 {
		y = R
		goto B
	}
	S = 7
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	y = S
B:
	T = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if base.I32_wrap_i64(T) != 0 {
		r = T
		goto C
	}
	U = 7
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(l6))) = 0
	r = U
C:
	V = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if base.I32_wrap_i64(V) == 0 {
		goto D
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(l7)))
	s = V
	g = b6
E:
	a4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a5
	i = *(*float64)(unsafe.Add(a, uint32(l6)))
	j = *(*float64)(unsafe.Add(a, uint32(l4)))
	N = 5
	Fn9120(m, b+688, N)
	a = m.M
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+688))
	d = x + base.I32_trunc_sat_f64_u(b7)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(r)
	aQ = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aQ)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(q)
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(a6)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(s)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681600114546966528
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+704))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = b8
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = i
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = g
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(N)
	O = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[24])))
	if O != 0 {
		goto F
	}
	aR = Fn10115(m, 180808)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(aR)
	X = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = X
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a9
	Fn9394(m, b+640, b+336, 2166864, b+320)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
G:
	e = x + l1
	b9 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = b9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bb
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Y
	bc = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bc
	Fn10157(m, b+640, b+304, 99880, 2772816)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	ca = *(*float64)(unsafe.Add(a, uint32(b)+640))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = ca
	z = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = z
	bd = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bd
	cb = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = cb
	be = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = z
	Fn10157(m, b+640, b+288, 146776, 2772888)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = t
	k = *(*float64)(unsafe.Add(a, uint32(b)+640))
	Z = *(*int64)(unsafe.Add(a, uint32(b)+648))
	aa = Z + -1
	if 3 < uint64(aa) {
		goto b
	}
	switch base.I32_wrap_i64(aa) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto H
	}
	ab = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(ab) {
		goto I
	}
	ac = ab
J:
	A = ac
o:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = A
	c = *(*float64)(unsafe.Add(a, uint32(b)+720))
	f = *(*int64)(unsafe.Add(a, uint32(b)+728))
	ad = f + -1
	if 3 < uint64(ad) {
		goto c
	}
	switch base.I32_wrap_i64(ad) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto K
	}
	ae = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(ae) {
		goto L
	}
	af = ae
M:
	B = af
p:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = -536561674207912
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = B
	ag = q + -1
	if 3 < uint64(ag) {
		goto d
	}
	switch base.I32_wrap_i64(ag) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto N
	}
	ah = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(ah) {
		goto O
	}
	ai = ah
P:
	C = ai
q:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = C
	bi = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bn
	Fn9895(m, b+640, b+272, b+256, b+240, 5, b+568)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bo = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bo
	cc = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = cc
	bp = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bq
	Fn10157(m, b+640, b+224, 146936, 2772960)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = u
	l = *(*float64)(unsafe.Add(a, uint32(b)+640))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+648))
	ak = aj + -1
	if 3 < uint64(ak) {
		goto e
	}
	switch base.I32_wrap_i64(ak) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto Q
	}
	al = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(al) {
		goto R
	}
	am = al
S:
	D = am
r:
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = D
	an = f + -1
	if 3 < uint64(an) {
		goto f
	}
	switch base.I32_wrap_i64(an) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto T
	}
	ao = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(ao) {
		goto U
	}
	ap = ao
V:
	E = ap
s:
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = -536561674207752
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = E
	n = *(*float64)(unsafe.Add(a, uint32(l5)))
	aq = y + -1
	if 3 < uint64(aq) {
		goto g
	}
	switch base.I32_wrap_i64(aq) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto W
	}
	ar = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(ar) {
		goto X
	}
	as = ar
Y:
	F = as
t:
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = F
	bu = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bz
	Fn9895(m, b+640, b+208, b+192, b+176, 5, b+496)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	bA = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bA
	cd = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = cd
	if base.I32_wrap_i64(z) != 9 {
		goto Z
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bC
	Fn8799(m, b+640, b+144)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
aa:
	at = *(*int64)(unsafe.Add(a, uint32(b)+648))
	o = *(*float64)(unsafe.Add(a, uint32(b)+640))
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = v
	au = at + -1
	if 3 < uint64(au) {
		goto h
	}
	switch base.I32_wrap_i64(au) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto ab
	}
	av = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(av) {
		goto ac
	}
	aw = av
ad:
	G = aw
u:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = G
	ax = f + -1
	if 3 < uint64(ax) {
		goto i
	}
	switch base.I32_wrap_i64(ax) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto ae
	}
	ay = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(ay) {
		goto af
	}
	az = ay
ag:
	H = az
v:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = -536561674308400
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = H
	aA = r + -1
	if 3 < uint64(aA) {
		goto j
	}
	switch base.I32_wrap_i64(aA) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto ah
	}
	aB = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(aB) {
		goto ai
	}
	aC = aB
aj:
	I = aC
w:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = I
	bI = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bN
	Fn9895(m, b+640, b+128, b+112, b+96, 5, b+424)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	bO = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bO
	ce = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = ce
	bP = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bQ
	Fn10157(m, b+640, b+80, 146384, 2773104)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = w
	p = *(*float64)(unsafe.Add(a, uint32(b)+640))
	aD = *(*int64)(unsafe.Add(a, uint32(b)+648))
	aE = aD + -1
	if 3 < uint64(aE) {
		goto k
	}
	switch base.I32_wrap_i64(aE) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto ak
	}
	aF = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(aF) {
		goto al
	}
	aG = aF
am:
	J = aG
x:
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = J
	aH = f + -1
	if 3 < uint64(aH) {
		goto l
	}
	switch base.I32_wrap_i64(aH) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto an
	}
	aI = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(aI) {
		goto ao
	}
	aJ = aI
ap:
	K = aJ
y:
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = -536561674208304
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = K
	aK = s + -1
	if 3 < uint64(aK) {
		goto m
	}
	switch base.I32_wrap_i64(aK) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto aq
	}
	aL = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(aL) {
		goto ar
	}
	aM = aL
as:
	L = aM
z:
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = L
	bU = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bZ
	Fn9895(m, b+640, b+64, b+48, b+32, 5, b+352)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a3 == 0 {
		goto at
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b3
	Fn10004(m, l0, b+16, b)
	a = m.M
au:
	m.G0 = b + 2784
	return
a:
	return
D:
	W = 7
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l7))) = 0
	s = W
	g = float64(0)
	goto E
F:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(O)
	goto G
b:
	A = Z<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto o
H:
	if base.F64_ge(k, float64(0)) == 0 {
		goto av
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto b
	}
av:
	bf = Fn9997(m, k)
	a = m.M
	A = bf
	goto o
I:
	ac = 9221120237041090560
	goto J
c:
	B = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto p
K:
	if base.F64_ge(c, float64(0)) == 0 {
		goto aw
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
aw:
	bg = Fn9997(m, c)
	a = m.M
	B = bg
	goto p
L:
	af = 9221120237041090560
	goto M
d:
	C = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto q
N:
	if base.F64_ge(j, float64(0)) == 0 {
		goto ax
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto d
	}
ax:
	bh = Fn9997(m, j)
	a = m.M
	C = bh
	goto q
O:
	ai = 9221120237041090560
	goto P
e:
	D = aj<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto r
Q:
	if base.F64_ge(l, float64(0)) == 0 {
		goto ay
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto e
	}
ay:
	br = Fn9997(m, l)
	a = m.M
	D = br
	goto r
R:
	am = 9221120237041090560
	goto S
f:
	E = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto s
T:
	if base.F64_ge(c, float64(0)) == 0 {
		goto az
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
az:
	bs = Fn9997(m, c)
	a = m.M
	E = bs
	goto s
U:
	ap = 9221120237041090560
	goto V
g:
	F = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto t
W:
	if base.F64_ge(n, float64(0)) == 0 {
		goto aA
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto g
	}
aA:
	bt = Fn9997(m, n)
	a = m.M
	F = bt
	goto t
X:
	as = 9221120237041090560
	goto Y
Z:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bE
	Fn10157(m, b+640, b+160, 46288, 2773032)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto aa
h:
	G = at<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto u
ab:
	if base.F64_ge(o, float64(0)) == 0 {
		goto aB
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto h
	}
aB:
	bF = Fn9997(m, o)
	a = m.M
	G = bF
	goto u
ac:
	aw = 9221120237041090560
	goto ad
i:
	H = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto v
ae:
	if base.F64_ge(c, float64(0)) == 0 {
		goto aC
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto i
	}
aC:
	bG = Fn9997(m, c)
	a = m.M
	H = bG
	goto v
af:
	az = 9221120237041090560
	goto ag
j:
	I = r<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto w
ah:
	if base.F64_ge(i, float64(0)) == 0 {
		goto aD
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto j
	}
aD:
	bH = Fn9997(m, i)
	a = m.M
	I = bH
	goto w
ai:
	aC = 9221120237041090560
	goto aj
k:
	J = aD<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto x
ak:
	if base.F64_ge(p, float64(0)) == 0 {
		goto aE
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto k
	}
aE:
	bR = Fn9997(m, p)
	a = m.M
	J = bR
	goto x
al:
	aG = 9221120237041090560
	goto am
l:
	K = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto y
an:
	if base.F64_ge(c, float64(0)) == 0 {
		goto aF
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto l
	}
aF:
	bS = Fn9997(m, c)
	a = m.M
	K = bS
	goto y
ao:
	aJ = 9221120237041090560
	goto ap
m:
	L = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto z
aq:
	if base.F64_ge(g, float64(0)) == 0 {
		goto aG
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto m
	}
aG:
	bT = Fn9997(m, g)
	a = m.M
	L = bT
	goto z
ar:
	aM = 9221120237041090560
	goto as
at:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b5
	goto au
}
func Fn936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var aH, b, aI, aJ, H, I, u, d, aK, J, aL, aM, e, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY int32
	var f, K, L, o, N, O, P, Q, aZ, a0, a1, a2, a3, a4, R, a5 int64
	var a6, a7, a8, a9, S, ba, T, U, bb, v, bc, p, V, W, X, bd int64
	var w, g, Y, Z, aa, be, x, ab, ac, ad, bf, y, bg, bh, bi, bj int64
	var bk, bl, bm, bn, bo, z, bp, q, ae, af, ag, bq, A, ah, ai, aj int64
	var br, B, ak, al, am, an, bs, C, bt, bu, bv, bw, bx, by, bz, bA int64
	var bB, D, bC, r, ao, ap, aq, bD, E, ar, as, at, bE, F, au, av int64
	var aw, ax, bF, G, bG, bH, bI, bJ, bK, bL, bM, bN, bO, ay, az, s int64
	var aA, aB, bP, bQ, bR, bS, bT, bU, bV, bW, bX, aC, aD, t, aE, aF int64
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9 int64
	var ca, aG, cb, h, cc, cd, ce, cf, cg, i, c, ch, j, k, ci, l float64
	var n, cj, ck float64
	aH = m.G0
	b = aH - 2944
	m.G0 = b
	if 33030144 <= uint32(b+896) {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aI-(b+896)) < 131073 {
		goto k
	}
	Fn8678(m, b+896)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
k:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = f
	K = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if base.I32_wrap_i64(K) != 0 {
		o = K
		goto u
	}
	L = 7
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
	o = L
u:
	N = int64(*(*uint32)(unsafe.Add(a, uint32(l7)+8)))
	if N != 0 {
		P = N
		goto v
	}
	O = 2
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l7))) = 0
	P = O
v:
	Q = int64(*(*uint32)(unsafe.Add(a, uint32(l8)+8)))
	if Q == 0 {
		goto w
	}
	ca = *(*float64)(unsafe.Add(a, uint32(l8)))
	H = base.I32_wrap_i64(Q)
	aG = ca
x:
	aZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = a2
	cb = *(*float64)(unsafe.Add(a, uint32(l7)))
	h = *(*float64)(unsafe.Add(a, uint32(l4)))
	I = 6
	Fn9120(m, b+832, I)
	a = m.M
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	cc = *(*float64)(unsafe.Add(a, uint32(b)+832))
	d = u + base.I32_trunc_sat_f64_u(cc)
	cd = *(*float64)(unsafe.Add(a, uint32(b)+864))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = cd
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = h
	aK = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aK)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681508855081861120
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(o)
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(a3)
	ce = *(*float64)(unsafe.Add(a, uint32(b)+848))
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = ce
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(P)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(a4)
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(H)
	*(*float64)(unsafe.Add(a, uint32(d)+64)) = aG
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(I)
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = cb
	J = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[25])))
	if J != 0 {
		goto y
	}
	aL = Fn10115(m, 183248)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(aL)
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = R
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a7
	Fn9394(m, b+784, b+488, 2169600, b+472)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
z:
	e = u + l1
	cf = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = cf
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a9
	S = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = S
	ba = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ba
	Fn10157(m, b+848, b+456, 98552, 2783184)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = U
	bb = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bb
	cg = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = T
	Fn10157(m, b+784, b+440, 111736, 2783256)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = v
	bc = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bc
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = p
	i = *(*float64)(unsafe.Add(a, uint32(b)+848))
	V = v + -1
	if 3 < uint64(V) {
		goto b
	}
	switch base.I32_wrap_i64(V) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto A
	}
	W = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(W) {
		goto B
	}
	X = W
C:
	w = X
l:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = w
	c = *(*float64)(unsafe.Add(a, uint32(b)+880))
	g = *(*int64)(unsafe.Add(a, uint32(b)+888))
	Y = g + -1
	if 3 < uint64(Y) {
		goto c
	}
	switch base.I32_wrap_i64(Y) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto D
	}
	Z = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(Z) {
		goto E
	}
	aa = Z
F:
	x = aa
m:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = -536561674242952
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = x
	ab = o + -1
	if 3 < uint64(ab) {
		goto d
	}
	switch base.I32_wrap_i64(ab) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto G
	}
	ac = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(ac) {
		goto H
	}
	ad = ac
I:
	y = ad
n:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = y
	bg = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bl
	Fn9895(m, b+784, b+424, b+408, b+392, 5, b+712)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bm = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bm
	ch = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = ch
	bn = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bo
	Fn10157(m, b+784, b+376, 135176, 2783328)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = z
	bp = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bp
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = q
	j = *(*float64)(unsafe.Add(a, uint32(b)+848))
	ae = z + -1
	if 3 < uint64(ae) {
		goto e
	}
	switch base.I32_wrap_i64(ae) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto J
	}
	af = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(af) {
		goto K
	}
	ag = af
L:
	A = ag
o:
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = A
	ah = g + -1
	if 3 < uint64(ah) {
		goto f
	}
	switch base.I32_wrap_i64(ah) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto M
	}
	ai = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(ai) {
		goto N
	}
	aj = ai
O:
	B = aj
p:
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = -536561674219512
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = B
	k = *(*float64)(unsafe.Add(a, uint32(l5)))
	ak = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	al = ak + -1
	if 3 < uint64(al) {
		goto g
	}
	switch base.I32_wrap_i64(al) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto P
	}
	am = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(am) {
		goto Q
	}
	an = am
R:
	C = an
q:
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = C
	bt = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = by
	Fn9895(m, b+784, b+360, b+344, b+328, 5, b+640)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bz = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bz
	ci = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = ci
	bA = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bB
	Fn10157(m, b+784, b+312, 127048, 2783400)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = D
	bC = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bC
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = r
	l = *(*float64)(unsafe.Add(a, uint32(b)+848))
	ao = D + -1
	if 3 < uint64(ao) {
		goto h
	}
	switch base.I32_wrap_i64(ao) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto S
	}
	ap = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(ap) {
		goto T
	}
	aq = ap
U:
	E = aq
r:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = E
	ar = g + -1
	if 3 < uint64(ar) {
		goto i
	}
	switch base.I32_wrap_i64(ar) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto V
	}
	as = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(as) {
		goto W
	}
	at = as
X:
	F = at
s:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = -536561674227640
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = F
	n = *(*float64)(unsafe.Add(a, uint32(l6)))
	au = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	av = au + -1
	if 3 < uint64(av) {
		goto j
	}
	switch base.I32_wrap_i64(av) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto Y
	}
	aw = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(aw) {
		goto Z
	}
	ax = aw
aa:
	G = ax
t:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = G
	bG = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bL
	Fn9895(m, b+784, b+296, b+280, b+264, 5, b+568)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bM = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bM
	cj = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = cj
	bN = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bO
	Fn10157(m, b+784, b+248, 135192, 2783472)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = az
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = s
	aA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aA
	aB = 4683885174587392000
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = s
	bP = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ay
	bR = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aB
	bT = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bU
	Fn9924(m, b+784, b+232, b+216, b+200, b+184, b+168, b+152)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bV = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bV
	ck = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = ck
	bW = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bX
	Fn10157(m, b+784, b+136, 135208, 2783544)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aD
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = t
	aE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aE
	aF = 4683885724343205888
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = t
	bY = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aC
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
	b2 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b3
	Fn9924(m, b+784, b+120, b+104, b+88, b+72, b+56, b+40)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aY == 0 {
		goto ab
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b7
	Fn10004(m, l0, b+24, b+8)
	a = m.M
ac:
	m.G0 = b + 2944
	return
a:
	return
w:
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l8))) = 0
	H = 2
	aG = float64(0)
	goto x
y:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(J)
	goto z
b:
	w = v<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto l
A:
	if base.F64_ge(i, float64(0)) == 0 {
		goto ad
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto b
	}
ad:
	bd = Fn9997(m, i)
	a = m.M
	w = bd
	goto l
B:
	X = 9221120237041090560
	goto C
c:
	x = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
D:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ae
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
ae:
	be = Fn9997(m, c)
	a = m.M
	x = be
	goto m
E:
	aa = 9221120237041090560
	goto F
d:
	y = o<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto n
G:
	if base.F64_ge(h, float64(0)) == 0 {
		goto af
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto d
	}
af:
	bf = Fn9997(m, h)
	a = m.M
	y = bf
	goto n
H:
	ad = 9221120237041090560
	goto I
e:
	A = z<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto o
J:
	if base.F64_ge(j, float64(0)) == 0 {
		goto ag
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto e
	}
ag:
	bq = Fn9997(m, j)
	a = m.M
	A = bq
	goto o
K:
	ag = 9221120237041090560
	goto L
f:
	B = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto p
M:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ah
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
ah:
	br = Fn9997(m, c)
	a = m.M
	B = br
	goto p
N:
	aj = 9221120237041090560
	goto O
g:
	C = ak<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto q
P:
	if base.F64_ge(k, float64(0)) == 0 {
		goto ai
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto g
	}
ai:
	bs = Fn9997(m, k)
	a = m.M
	C = bs
	goto q
Q:
	an = 9221120237041090560
	goto R
h:
	E = D<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto r
S:
	if base.F64_ge(l, float64(0)) == 0 {
		goto aj
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto h
	}
aj:
	bD = Fn9997(m, l)
	a = m.M
	E = bD
	goto r
T:
	aq = 9221120237041090560
	goto U
i:
	F = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto s
V:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ak
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto i
	}
ak:
	bE = Fn9997(m, c)
	a = m.M
	F = bE
	goto s
W:
	at = 9221120237041090560
	goto X
j:
	G = au<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto t
Y:
	if base.F64_ge(n, float64(0)) == 0 {
		goto al
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto j
	}
al:
	bF = Fn9997(m, n)
	a = m.M
	G = bF
	goto t
Z:
	ax = 9221120237041090560
	goto aa
ab:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b9
	goto ac
}
func Fn959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var P, b, Q, R, S, f, d, T, h, e, g, U, V, W, X, Y int32
	var k, i, Z, l, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, n, o, aN, aO int32
	var c, p, aP, aQ, aR, q, r, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int64
	var a1, a2, s, a3, a4, a5, a6, a7, t, a8, a9, ba, u, bb, bc, bd int64
	var v, be, bf, bg, bh, bi, w, bj, bk, bl, bm, bn, x, bo, bp, bq int64
	var br, bs, y, bt, bu, bv, bw, bx, z, by, bz, bA, bB, bC, A, bD int64
	var bE, bF, bG, bH, B, bI, bJ, bK, bL, bM, C, bN, bO, bP, D, bQ int64
	var bR, bS, bT, bU, E, bV, bW, bX, bY, bZ, F, b0, b1, b2, b3, b4 int64
	var G, b5, b6, b7, b8, b9, H, ca, cb, cc, cd, ce, I, cf, cg, ch int64
	var ci, cj, J, ck, cl, cm, K, cn, co, cp, L, j, cq, N, O int64
	var cr, cs, ct, cu, cv, cw, cx, cy float64
	P = m.G0
	b = P - 3136
	m.G0 = b
	if 33030144 <= uint32(b+1088) {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Q-(b+1088)) < 131073 {
		goto b
	}
	Fn8678(m, b+1088)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	S = 0
	f = *(*int32)(unsafe.Add(a, _consts[26]))
	d = Fn10114(m, l1, 7)
	a = m.M
	T = Fn10113(m, f+4373, d)
	a = m.M
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	e = d + h
	g = 6
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = base.F64_convert_i32_u(T)
	Fn10056(m, d)
	a = m.M
	U = Fn10113(m, f+4375, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = base.F64_convert_i32_u(U)
	Fn10056(m, d)
	a = m.M
	V = Fn10113(m, f+4376, S)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(e)+64)) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = base.F64_convert_i32_u(V)
	Fn10056(m, d)
	a = m.M
	W = Fn10113(m, f+4386, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = base.F64_convert_i32_u(W)
	Fn10056(m, d)
	a = m.M
	X = Fn10113(m, f+4385, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(e)+96)) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(e)+88)) = base.F64_convert_i32_u(X)
	Fn10056(m, d)
	a = m.M
	Y = Fn10113(m, f+4387, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(e)+80)) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(e)+72)) = base.F64_convert_i32_u(Y)
	Fn10056(m, d)
	a = m.M
	k = 2
	Fn9120(m, b+1056, k)
	a = m.M
	cr = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	i = h + base.I32_trunc_sat_f64_u(cr)
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4607182418800017408
	Z = 1
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(Z)
	l = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27])))
	if l != 0 {
		goto c
	}
	aa = Fn10115(m, 507336)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(aa)
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = p
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aR
	Fn9394(m, b+1072, b+736, 2308848, b+720)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
d:
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = q
	r = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = r
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = q
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aV
	Fn9304(m, b+1072, b+704, b+688, b+672)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aW = int64(*(*uint8)(unsafe.Add(a, uint32(e)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aW
	cs = *(*float64)(unsafe.Add(a, uint32(e)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = cs
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad == 0 {
		goto e
	}
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a0
	Fn9166(m, b+768, b+656, 150128, b+640, 4389360, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = a2
	s = int64(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = s
	ct = *(*float64)(unsafe.Add(a, uint32(e)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = ct
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = s
	Fn9166(m, b+768, b+624, 507400, b+608, 4390152, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = a7
	ag = Fn10113(m, f+4404, d)
	a = m.M
	t = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(ag)
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = t
	Fn9166(m, b+1072, b+592, 507568, b+576, 4390512, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn10113(m, f+4395, d)
	a = m.M
	u = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(ai)
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = u
	Fn9166(m, b+768, b+560, 507768, b+544, 4390584, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	v = int64(*(*uint8)(unsafe.Add(a, uint32(e)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = v
	cu = *(*float64)(unsafe.Add(a, uint32(e)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = cu
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = v
	Fn9166(m, b+768, b+528, 507920, b+512, 4390656, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bi
	al = Fn10113(m, f+4381, d)
	a = m.M
	w = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(al)
	bj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = w
	Fn9166(m, b+768, b+496, 507984, b+480, 4390800, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bn
	an = Fn10113(m, f+4379, d)
	a = m.M
	x = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(an)
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = x
	Fn9166(m, b+768, b+464, 508168, b+448, 4390872, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bs
	ap = Fn10113(m, f+4391, d)
	a = m.M
	y = 6
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(ap)
	bt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = y
	Fn9166(m, b+768, b+432, 508240, b+416, 4390944, 1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bx
	ar = Fn10113(m, f+4394, d)
	a = m.M
	z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(ar)
	by = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = z
	Fn9166(m, b+768, b+400, 508336, b+384, 4391016, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bC
	at = Fn10113(m, f+4384, d)
	a = m.M
	A = 6
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(at)
	bD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = A
	Fn9166(m, b+768, b+368, 200056, b+352, 4391088, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bH
	av = Fn10113(m, f+4388, d)
	a = m.M
	B = 6
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(av)
	bI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = B
	Fn9166(m, b+768, b+336, 508464, b+320, 4391160, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bM
	ax = Fn10113(m, f+4382, d)
	a = m.M
	C = 6
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(ax)
	bN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = C
	Fn9166(m, b+768, b+304, 508560, b+288, 4391232, 1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	D = int64(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = D
	cv = *(*float64)(unsafe.Add(a, uint32(e)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = cv
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = D
	Fn9166(m, b+768, b+272, 508632, b+256, 4391304, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bU
	aA = Fn10113(m, f+4397, d)
	a = m.M
	E = 6
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(aA)
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	Fn9166(m, b+768, b+240, 508648, b+224, 4391376, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bZ
	aC = Fn10113(m, f+4377, d)
	a = m.M
	F = 6
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(aC)
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = F
	Fn9166(m, b+768, b+208, 508880, b+192, 4391448, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = b4
	aE = Fn10113(m, f+4378, d)
	a = m.M
	G = 6
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(aE)
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	Fn9166(m, b+768, b+176, 509008, b+160, 4391520, 1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = b9
	aG = Fn10113(m, f+4380, d)
	a = m.M
	H = 6
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(aG)
	ca = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	Fn9166(m, b+768, b+144, 509112, b+128, 4391592, 1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ce
	aI = Fn10113(m, f+4383, d)
	a = m.M
	I = 6
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(aI)
	cf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	Fn9166(m, b+768, b+112, 509208, b+96, 4391664, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cj
	aK = Fn10113(m, f+4401, d)
	a = m.M
	J = 6
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(aK)
	ck = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	Fn9166(m, b+768, b+80, 509224, b+64, 4392312, 1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	K = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = K
	cw = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = cw
	cn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	Fn9166(m, b+768, b+48, 509464, b+32, 4392384, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 37
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(n)
	o = h + n
	L = int64(*(*uint8)(unsafe.Add(a, uint32(o)+3408)))
	cx = *(*float64)(unsafe.Add(a, uint32(o)+3400))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = L
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cq
	Fn9881(m, b+768, b+16, b)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	cy = *(*float64)(unsafe.Add(a, uint32(b)+768))
	N = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*uint8)(unsafe.Add(a, uint32(e)+112)) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(e)+104)) = cy
	if uint32(base.I32_wrap_i64(N)) < 3 {
		goto f
	}
	Fn10056(m, d)
	a = m.M
f:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	m.G0 = b + 3136
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(l)
	goto d
e:
	Fn10017(m, 42, 96824)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ax, b, ay, az, aA, aB, aC, d, h, c, aD, aE, aF, i, j, aG int32
	var aH, aI, aJ, aK, k, l, aL, aM, aN, aO, aP, n, aQ, aR, aS, aT int32
	var o, p, aU, aV, aW, aX, q, aY, aZ, a0, r, a1, a2, a3, a4, s int32
	var a5, a6, a7, t, u, a8, a9, ba, bb, v, bc, bd, be, w, bf, bg int32
	var bh, bi, bj, x, bk, bl, bm, bn int32
	var e, y, bo, bp, z, A, bq, br, bs, bt, B, bu, bv, C, D, bw int64
	var bx, E, F, by, bz, G, H, bA, bB, I, J, bC, bD, K, L, bE int64
	var bF, N, O, bG, bH, P, Q, bI, bJ, R, S, bK, bL, T, U, bM int64
	var bN, V, W, bO, bP, X, Y, bQ, bR, Z, aa, bS, bT, ab, ac, bU int64
	var bV, ad, ae, bW, bX, af, ag, bY, bZ, ah, ai, b0, b1, aj, ak, b2 int64
	var b3, al, am, b4, b5, an, b6, b7, b8, b9, ao, ca, cb, ap, aq, ar int64
	var cc, f, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq int64
	var as, at, cr, cs int64
	var au, av, ct, cu, g, aw, cv float64
	ax = m.G0
	b = ax - 3376
	m.G0 = b
	if 33030144 <= uint32(b+1328) {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ay-(b+1328)) < 131073 {
		goto f
	}
	Fn8678(m, b+1328)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto c
	}
f:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = e
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(y+-1) {
		goto g
	}
	au = *(*float64)(unsafe.Add(a, uint32(l4)))
	av = float64(0)
	if base.F64_gt(au, av)|base.F64_lt(au, av) != 1 {
		goto e
	}
h:
	bs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bt
	Fn10157(m, b+1312, b+848, 97528, 2664600)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+1320))
	if d|128 != 195 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	ct = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	c = h + base.I32_trunc_sat_f64_u(ct)
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	switch aD + -7 {
	case 0:
		goto i
	default:
	case 4:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	case 7:
		goto m
	case 8:
		goto n
	case 9:
		goto o
	case 11:
		goto p
	case 12:
		goto q
	case 16:
		goto r
	}
a:
	bn = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bn == 0 {
		goto s
	}
	as = 2
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = as
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	cr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cs
	Fn10004(m, l0, b+48, b+32)
	a = m.M
d:
	m.G0 = b + 3376
	return
c:
	return
e:
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aB == 0 {
		goto t
	}
	z = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = z
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	bq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = br
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto d
g:
	if y == 0 {
		goto e
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bp
	aA = Fn10003(m, b+864)
	a = m.M
	if aA != 0 {
		goto h
	}
	goto e
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
b:
	aq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(aq == 0) == 0 {
		goto u
	}
	g = float64(1)
v:
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = g
	aw = float64(0)
	if base.F64_gt(g, aw)|base.F64_lt(g, aw) != 0 {
		goto w
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 37
	x = h + l1
	cv = *(*float64)(unsafe.Add(a, uint32(x)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = cv
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ar
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cc
	Fn10157(m, b+1264, b+160, 6328, 2664744)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto c
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ci
	Fn9876(m, b+896, b+144, b+128, b+112, b+96)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto c
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ck
w:
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bm == 0 {
		goto x
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = co
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto d
y:
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ao
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cb
	ap = 4681486864849305600
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ao
	bj = Fn10130(m, b+192, b+176)
	a = m.M
	if bj == 0 {
		goto a
	}
	goto b
z:
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = am
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b5
	an = 4681491262895816704
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = am
	bg = Fn10130(m, b+448, b+432)
	a = m.M
	if bg == 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b7
	Fn10157(m, b+1296, b+416, 98312, 2664672)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto c
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b9
	bi = Fn10129(m, b+400, 98232, 14)
	a = m.M
	if bi != 0 {
		goto b
	}
	goto a
l:
	if d != 195 {
		goto A
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	w = bd
B:
	if w != 84 {
		goto a
	}
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ak
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = b3
	al = 4681489613628375040
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ak
	bf = Fn10130(m, b+832, b+816)
	a = m.M
	if bf == 0 {
		goto a
	}
	goto b
r:
	if d != 195 {
		goto C
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	v = ba
D:
	if v != 65 {
		goto a
	}
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ai
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = b1
	aj = 4681460476570238976
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ai
	bc = Fn10130(m, b+800, b+784)
	a = m.M
	if bc == 0 {
		goto a
	}
	goto b
n:
	if d != 195 {
		goto E
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	t = a6
F:
	u = t & 65535
	if u == 67 {
		goto G
	}
	if u != 83 {
		goto a
	}
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ae
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bX
	af = 4681512153616744448
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ae
	a8 = Fn10130(m, b+736, b+720)
	a = m.M
	if a8 == 0 {
		goto a
	}
	goto b
i:
	if d != 195 {
		goto H
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	s = a3
I:
	if s != 80 {
		goto a
	}
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ac
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bV
	ad = 4681488514116747264
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ac
	a5 = Fn10130(m, b+704, b+688)
	a = m.M
	if a5 == 0 {
		goto a
	}
	goto b
p:
	if d != 195 {
		goto J
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	r = aZ
K:
	switch r&65535 + -67 {
	case 0:
		goto L
	default:
		goto a
	case 3:
		goto M
	}
q:
	if d != 195 {
		goto N
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	q = aW
O:
	if q != 70 {
		goto a
	}
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = W
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bP
	X = 4681507205814419456
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = W
	aY = Fn10130(m, b+608, b+592)
	a = m.M
	if aY == 0 {
		goto a
	}
	goto b
k:
	if d != 195 {
		goto P
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	o = aS
Q:
	p = o & 65535
	if p == 79 {
		goto R
	}
	if p != 70 {
		goto a
	}
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = S
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bL
	T = 4681505006791163904
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = S
	aU = Fn10130(m, b+544, b+528)
	a = m.M
	if aU == 0 {
		goto a
	}
	goto b
o:
	if d != 195 {
		goto S
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	n = aO
T:
	switch n&65535 + -67 {
	case 0:
		goto U
	case 1:
		goto V
	default:
		goto a
	}
j:
	if d != 195 {
		goto W
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	k = aJ
X:
	l = k & 65535
	switch l + -80 {
	case 0:
		goto z
	case 1, 2:
		goto a
	case 3:
		goto Y
	default:
	}
	if l != 67 {
		goto a
	}
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = H
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bB
	I = 4681500058988838912
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = H
	aL = Fn10130(m, b+352, b+336)
	a = m.M
	if aL != 0 {
		goto b
	}
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = J
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bD
	K = 4681501158500466688
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = J
	aM = Fn10130(m, b+320, b+304)
	a = m.M
	if aM == 0 {
		goto a
	}
	goto b
m:
	if d != 195 {
		goto Z
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	i = aE
aa:
	j = i & 65535
	switch j + -66 {
	case 0:
		goto y
	case 1, 2, 3:
		goto a
	case 4:
		goto ab
	default:
	}
	if j != 87 {
		goto a
	}
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = B
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bv
	C = 4681496760453955584
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = B
	aG = Fn10130(m, b+288, b+272)
	a = m.M
	if aG == 0 {
		goto a
	}
	goto b
Z:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	i = aF
	goto aa
ab:
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = D
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bx
	E = 4681495111186513920
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = D
	aH = Fn10130(m, b+256, b+240)
	a = m.M
	if aH != 0 {
		goto b
	}
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = F
	by = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bz
	G = 4681498409721397248
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = F
	aI = Fn10130(m, b+224, b+208)
	a = m.M
	if aI == 0 {
		goto a
	}
	goto b
W:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	k = aK
	goto X
Y:
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = L
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bF
	N = 4681502258012094464
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = L
	aN = Fn10130(m, b+384, b+368)
	a = m.M
	if aN == 0 {
		goto a
	}
	goto b
S:
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	n = aP
	goto T
U:
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = Q
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bJ
	R = 4681539091651624960
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Q
	aR = Fn10130(m, b+512, b+496)
	a = m.M
	if aR == 0 {
		goto a
	}
	goto b
V:
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = O
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bH
	P = 4681503357523722240
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = O
	aQ = Fn10130(m, b+480, b+464)
	a = m.M
	if aQ == 0 {
		goto a
	}
	goto b
P:
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	o = aT
	goto Q
R:
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = U
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bN
	V = 4681506106302791680
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = U
	aV = Fn10130(m, b+576, b+560)
	a = m.M
	if aV == 0 {
		goto a
	}
	goto b
N:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	q = aX
	goto O
J:
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	r = a0
	goto K
L:
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aa
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bT
	ab = 4681510504349302784
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aa
	a2 = Fn10130(m, b+672, b+656)
	a = m.M
	if a2 == 0 {
		goto a
	}
	goto b
M:
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = Y
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bR
	Z = 4681508855081861120
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Y
	a1 = Fn10130(m, b+640, b+624)
	a = m.M
	if a1 == 0 {
		goto a
	}
	goto b
H:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	s = a4
	goto I
E:
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	t = a7
	goto F
G:
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ag
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bZ
	ah = 4681537442384183296
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ag
	a9 = Fn10130(m, b+768, b+752)
	a = m.M
	if a9 == 0 {
		goto a
	}
	goto b
C:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	v = bb
	goto D
A:
	be = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	w = be
	goto B
u:
	cu = *(*float64)(unsafe.Add(a, uint32(l5)))
	g = base.F64_convert_i32_u(base.B2i32(aq == 7) & base.B2i32(base.I32_trunc_sat_f64_u(cu) == 0))
	goto v
x:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cq
	goto d
s:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
}
func Fn1869(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var N, a, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aM int32
	var c, aN, aO, aP, aQ, aR, aS, f, aT, aU, aV, aW, aX, aY, aZ, a0 int64
	var a1, a2, a3, a4, a5, a6, g, a7, a8, a9, ba, bb, bc, h, bd, be int64
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int64
	var bv, bw, bx, by, bz, bA, i, j, k, l, bB, bC, bD, bE, bF, bG int64
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, n, bR, bS, o, p, bT int64
	var bU, bV, bW, bX, bY, bZ, b0, q, b1, b2, b3, b4, b5, b6, b7, b8 int64
	var r, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn int64
	var co, d, e, cp, cq, cr, cs, s, t, u, v, ct, cu, cv, cw, cx int64
	var cy, cz, cA, cB, cC, cD, cE, w, cF, cG, cH, cI, cJ, cK, cL, cM int64
	var x int64
	var y, z, A, B, C, D, E, F, G, H, I, J, K, L float64
	N = m.G0
	a = N - 3376
	m.G0 = a
	if 33030144 <= uint32(a+1328) {
		goto g
	}
	O = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(O-(a+1328)) < 131073 {
		goto g
	}
	Fn8678(m, a+1328)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
g:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = c
	aN = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = aO
	Fn10157(m, a+1312, a+992, 104480, 4296480)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = aS
	Fn9881(m, a+1152, a+976, a+960)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	if 1 < uint64(f+-1) {
		goto p
	}
	y = *(*float64)(unsafe.Add(b, uint32(a)+1152))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) == 1 {
		goto h
	}
i:
	a1 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = a2
	Fn10157(m, a+1296, a+880, 101584, 4296624)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = a6
	Fn9881(m, a+1120, a+864, a+848)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	if 1 < uint64(g+-1) {
		goto q
	}
	A = *(*float64)(unsafe.Add(b, uint32(a)+1120))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
		goto j
	}
k:
	bL = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bM
	Fn10157(m, a+1280, a+528, 101488, 4297488)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = bQ
	Fn9881(m, a+1104, a+512, a+496)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	if 1 < uint64(n+-1) {
		goto r
	}
	E = *(*float64)(unsafe.Add(b, uint32(a)+1104))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) == 1 {
		goto l
	}
m:
	cz = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = cA
	Fn10157(m, a+1264, a+96, 101432, 4298064)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = cE
	Fn9881(m, a+1008, a+80, a+64)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	if 1 < uint64(w+-1) {
		goto s
	}
	K = *(*float64)(unsafe.Add(b, uint32(a)+1008))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) == 1 {
		goto c
	}
b:
	x = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(b, uint32(l0))) = x
	m.G0 = a + 3376
	return
a:
	return
h:
	aV = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = aW
	Fn10157(m, a+1296, a+928, 435272, 4296552)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = a0
	Fn9881(m, a+1136, a+912, a+896)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
p:
	if f == 0 {
		goto i
	}
	aT = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = aU
	S = Fn10003(m, a+944)
	b = m.M
	if S == 0 {
		goto i
	}
	goto h
j:
	a9 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = ba
	Fn10157(m, a+1280, a+816, 214592, 4296696)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = bc
	Fn10157(m, a+1264, a+800, 146776, 4296768)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	if 1 < uint64(h+-1) {
		goto t
	}
	C = *(*float64)(unsafe.Add(b, uint32(a)+1264))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto n
	}
o:
	bF = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bG
	Fn10157(m, a+1248, a+576, 435272, 4297416)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = bK
	Fn9881(m, a+1136, a+560, a+544)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
q:
	if g == 0 {
		goto k
	}
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = a8
	X = Fn10003(m, a+832)
	b = m.M
	if X == 0 {
		goto k
	}
	goto j
n:
	bf = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = bg
	Fn10157(m, a+1248, a+768, 214592, 4296840)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bi
	Fn10157(m, a+1232, a+752, 146776, 4296912)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = bm
	Fn10157(m, a+1200, a+736, 214592, 4296984)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bo
	Fn10157(m, a+1184, a+720, 434784, 4297056)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(b, uint32(a)+1224))
	if af == 0 {
		goto u
	}
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = bs
	Fn9166(m, a+1136, a+704, 434784, a+688, 4297128, 1)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = bw
	Fn10157(m, a+1136, a+672, 435256, 4297200)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = bA
	Fn10157(m, a+1136, a+656, 214592, 4297272)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = i
	j = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = i
	Fn10157(m, a+1136, a+640, 146776, 4297344)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = k
	l = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = l
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	bE = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bD
	Fn9870(m, a+1136, a+624, a+608, a+592)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
t:
	if h == 0 {
		goto o
	}
	bd = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = be
	aa = Fn10003(m, a+784)
	b = m.M
	if aa == 0 {
		goto o
	}
	goto n
u:
	Fn10017(m, 42, 96824)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	o = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = o
	p = 4684283197796646912
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = p
	bT = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = o
	Fn9900(m, a+1168, a+464, a+448)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bW
	Fn10157(m, a+1264, a+432, 103928, 4297560)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = b0
	Fn9881(m, a+1072, a+416, a+400)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	if 1 < uint64(q+-1) {
		goto v
	}
	G = *(*float64)(unsafe.Add(b, uint32(a)+1072))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) != 1 {
		goto d
	}
e:
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ce
	Fn10157(m, a+1232, a+304, 214592, 4297704)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = cg
	Fn10157(m, a+1216, a+288, 434784, 4297776)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(b, uint32(a)+1256))
	if aA == 0 {
		goto w
	}
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ck
	Fn9166(m, a+1200, a+272, 434784, a+256, 4297848, 1)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = co
	Fn10157(m, a+1136, a+240, 435256, 4297920)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = d
	e = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = d
	cp = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = cs
	Fn9870(m, a+1136, a+224, a+208, a+192)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
r:
	if n == 0 {
		goto m
	}
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bS
	aq = Fn10003(m, a+480)
	b = m.M
	if aq == 0 {
		goto m
	}
	goto l
f:
	s = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = s
	Fn10157(m, a+1232, a+176, 454800, 4297992)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	u = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = u
	v = 4691878349243416576
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = u
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = cw
	Fn9870(m, a+1040, a+160, a+144, a+128)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = cy
	Fn10015(m, a+112)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = b4
	Fn10157(m, a+1248, a+368, 99080, 4297632)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = b8
	Fn9881(m, a+1056, a+352, a+336)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	if 1 < uint64(r+-1) {
		goto x
	}
	I = *(*float64)(unsafe.Add(b, uint32(a)+1056))
	J = float64(0)
	if base.F64_gt(I, J)|base.F64_lt(I, J) == 1 {
		goto e
	}
	goto f
v:
	if q == 0 {
		goto d
	}
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = b2
	au = Fn10003(m, a+384)
	b = m.M
	if au != 0 {
		goto e
	}
	goto d
x:
	if r == 0 {
		goto f
	}
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = ca
	ax = Fn10003(m, a+320)
	b = m.M
	if ax == 0 {
		goto f
	}
	goto e
w:
	Fn10017(m, 42, 96824)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cH = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = cI
	Fn10157(m, a+1248, a+32, 435272, 4298136)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a))) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = cM
	Fn9881(m, a+1136, a+16, a)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
s:
	if w == 0 {
		goto b
	}
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = cG
	aK = Fn10003(m, a+48)
	b = m.M
	if aK == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn2273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aU, b, aV, aW, aX, aY, H, c, f, aZ, g, x, a0, I, J, K int32
	var a1, a2, L, h, a3, i, y, a4, N, O, P, a5, a6, a7, a8, Q int32
	var j, a9, k, z, ba, R, S, T, bb, bc, U, l, bd, n, A, be int32
	var V, W, X, bf, bg, bh, bi, bj, Y, d, o, bk, p, B, bl, Z int32
	var aa, ab, bm, bn, ac, q, bo, r, C, bp, ad, ae, af, bq, br, ag int32
	var s, bs, t, D, bt, ah, ai, aj, bu, bv, bw, ak, u, v, bx, w int32
	var E, by, al, am, an, bz, bA, bB int32
	var e, bC, bD, ao, bE, bF, bG, bH, bI, bJ, bK, bL, ap, aq, ar, as int64
	var at, au, bM, bN, bO, bP, bQ, bR, bS, bT, F, G, av, aw, bU, bV int64
	var bW, bX, ax, bY, bZ, b0, b1, b2, b3, ay, az, b4, b5, b6, b7, b8 int64
	var b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, aA, cm, cn int64
	var co, cp, cq, cr, cs, ct, aB, aC, aD, aE, aF, aG, cu, cv, cw, cx int64
	var cy, cz, aH, aI, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL int64
	var cM, cN, cO, cP, cQ, cR, cS, cT, aJ, aK, aL, aM, cU, cV, cW, cX int64
	var aN int64
	var aO, aP, cY, cZ, c0, c1, aQ, aR, c2, c3, c4, c5, aS, aT, c6, c7 float64
	var c8, c9, da, db, dc, dd float64
	aU = m.G0
	b = aU - 2880
	m.G0 = b
	if 33030144 <= uint32(b+832) {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aV-(b+832)) < 131073 {
		goto c
	}
	Fn8678(m, b+832)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = e
	bC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bD
	Fn10157(m, b+816, b+624, 151856, 3814800)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if 1 < uint64(ao+-1) {
		goto q
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+816))
	aP = float64(0)
	if base.F64_gt(aO, aP)|base.F64_lt(aO, aP) == 1 {
		goto d
	}
e:
	ck = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cl
	Fn10157(m, b+800, b+288, 141216, 3815304)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if 1 < uint64(aA+-1) {
		goto r
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+800))
	aT = float64(0)
	if base.F64_gt(aS, aT)|base.F64_lt(aS, aT) == 1 {
		goto f
	}
g:
	ak = 0
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	dc = *(*float64)(unsafe.Add(a, uint32(l2)))
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cQ == 7 {
		goto s
	}
	v = ak
t:
	if v == 0 {
		w = ak
		goto u
	}
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(u+v)+6)))
	w = bx
u:
	if w == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(u+w<<2&28)+uint32(_consts[28])))
	if int32(uint32(E)>>16) != w {
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(u+v)+12))
	al = u + by
	am = E & 65535
	an = am << 3
	cR = int64(*(*uint8)(unsafe.Add(a, uint32(al+am+an&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cR
	dd = *(*float64)(unsafe.Add(a, uint32(al+an+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = dd
v:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aK
	aL = 4683283466849091584
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aL
	aM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aJ
	cU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cU
	Fn9870(m, b+736, b+32, b+16, b)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
b:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bB == 0 {
		goto w
	}
	cW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cX
x:
	m.G0 = b + 2880
	return
a:
	return
d:
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bH
	H = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	cY = *(*float64)(unsafe.Add(a, uint32(l2)))
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bI == 7 {
		goto y
	}
	f = H
z:
	if f == 0 {
		g = H
		goto A
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = aZ
A:
	if g == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[29])))
	if int32(uint32(x)>>16) != g {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	I = c + a0
	J = x & 65535
	K = J << 3
	bJ = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bJ
	cZ = *(*float64)(unsafe.Add(a, uint32(I+K+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = cZ
B:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aq
	ar = 4683283466849091584
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ar
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = as
	at = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = at
	au = 2
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ap
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bM
	Fn9876(m, b+736, b+576, b+560, b+544, b+528)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bP
	L = 0
	c0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bQ == 7 {
		goto C
	}
	h = L
D:
	if h == 0 {
		i = L
		goto E
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = a3
E:
	if i == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[30])))
	if int32(uint32(y)>>16) != i {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	N = c + a4
	O = y & 65535
	P = O << 3
	bR = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bR
	c1 = *(*float64)(unsafe.Add(a, uint32(N+P+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = c1
F:
	F = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = F
	av = 4631107791820423168
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = av
	aw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = G
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = av
	Fn9870(m, b+736, b+496, b+480, b+464)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bX
	Fn10157(m, b+800, b+448, 141216, 3815016)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if 1 < uint64(ax+-1) {
		goto G
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+800))
	aR = float64(0)
	if base.F64_gt(aQ, aR)|base.F64_lt(aQ, aR) == 1 {
		goto k
	}
	goto b
q:
	if ao == 0 {
		goto e
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bF
	aY = Fn10003(m, b+608)
	a = m.M
	if aY == 0 {
		goto e
	}
	goto d
y:
	f = base.I32_trunc_sat_f64_u(cY)
	goto z
i:
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bL
	Fn9162(m, b+736, b+592, 444072, 3814872)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto B
C:
	h = base.I32_trunc_sat_f64_u(c0)
	goto D
j:
	bS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bT
	Fn9162(m, b+736, b+512, 444056, 3814944)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto F
k:
	Q = 0
	c2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b0 == 7 {
		goto H
	}
	j = Q
I:
	if j == 0 {
		k = Q
		goto J
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = a9
J:
	if k == 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[31])))
	if int32(uint32(z)>>16) != k {
		goto l
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	R = c + ba
	S = z & 65535
	T = S << 3
	b1 = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = b1
	c3 = *(*float64)(unsafe.Add(a, uint32(R+T+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = c3
K:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ay
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b5
	Fn9881(m, b+736, b+400, b+384)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	U = 0
	c4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b6 == 7 {
		goto L
	}
	l = U
M:
	if l == 0 {
		n = U
		goto N
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = bd
N:
	if n == 0 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[32])))
	if int32(uint32(A)>>16) != n {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	V = c + be
	W = A & 65535
	X = W << 3
	b7 = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = b7
	c5 = *(*float64)(unsafe.Add(a, uint32(V+X+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = c5
O:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cd
	Fn10157(m, b+752, b+352, 141216, 3815232)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ch = *(*int64)(unsafe.Add(a, uint32(l2)))
	ci = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cg
	Fn9870(m, b+736, b+336, b+320, b+304)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto b
G:
	if ax == 0 {
		goto b
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bZ
	a8 = Fn10003(m, b+432)
	a = m.M
	if a8 == 0 {
		goto b
	}
	goto k
H:
	j = base.I32_trunc_sat_f64_u(c2)
	goto I
l:
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b3
	Fn9162(m, b+736, b+416, 444040, 3815088)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto K
L:
	l = base.I32_trunc_sat_f64_u(c4)
	goto M
m:
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b9
	Fn9162(m, b+736, b+368, 443768, 3815160)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto O
f:
	co = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cp
	Y = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	c6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cq == 7 {
		goto P
	}
	o = Y
Q:
	if o == 0 {
		p = Y
		goto R
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(d+o)+6)))
	p = bk
R:
	if p == 0 {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(d+p<<2&28)+uint32(_consts[33])))
	if int32(uint32(B)>>16) != p {
		goto n
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d+o)+12))
	Z = d + bl
	aa = B & 65535
	ab = aa << 3
	cr = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cr
	c7 = *(*float64)(unsafe.Add(a, uint32(Z+ab+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = c7
S:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aC
	aD = 4683283466849091584
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aD
	aE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aE
	aF = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aF
	aG = 2
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aB
	cu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cu
	Fn9876(m, b+736, b+240, b+224, b+208, b+192)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ac = 0
	c8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cw == 7 {
		goto T
	}
	q = ac
U:
	if q == 0 {
		r = ac
		goto V
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(d+q)+6)))
	r = bo
V:
	if r == 0 {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+r<<2&28)+uint32(_consts[34])))
	if int32(uint32(C)>>16) != r {
		goto o
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d+q)+12))
	ad = d + bp
	ae = C & 65535
	af = ae << 3
	cx = int64(*(*uint8)(unsafe.Add(a, uint32(ad+ae+af&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cx
	c9 = *(*float64)(unsafe.Add(a, uint32(ad+af+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = c9
W:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aH
	cA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cB
	Fn9881(m, b+736, b+160, b+144)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ag = 0
	da = *(*float64)(unsafe.Add(a, uint32(l2)))
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cC == 7 {
		goto X
	}
	s = ag
Y:
	if s == 0 {
		t = ag
		goto Z
	}
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(d+s)+6)))
	t = bs
Z:
	if t == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(d+t<<2&28)+uint32(_consts[35])))
	if int32(uint32(D)>>16) != t {
		goto p
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d+s)+12))
	ah = d + bt
	ai = D & 65535
	aj = ai << 3
	cD = int64(*(*uint8)(unsafe.Add(a, uint32(ah+ai+aj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cD
	db = *(*float64)(unsafe.Add(a, uint32(ah+aj+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = db
aa:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cJ
	Fn10157(m, b+752, b+112, 141216, 3815592)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cN = *(*int64)(unsafe.Add(a, uint32(l2)))
	cO = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cM
	Fn9870(m, b+736, b+96, b+80, b+64)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto b
r:
	if aA == 0 {
		goto g
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cn
	bj = Fn10003(m, b+272)
	a = m.M
	if bj == 0 {
		goto g
	}
	goto f
P:
	o = base.I32_trunc_sat_f64_u(c6)
	goto Q
n:
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ct
	Fn9162(m, b+736, b+256, 444072, 3815376)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto S
T:
	q = base.I32_trunc_sat_f64_u(c8)
	goto U
o:
	cy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cz
	Fn9162(m, b+736, b+176, 444040, 3815448)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto W
X:
	s = base.I32_trunc_sat_f64_u(da)
	goto Y
p:
	cE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cF
	Fn9162(m, b+736, b+128, 443768, 3815520)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto aa
s:
	v = base.I32_trunc_sat_f64_u(dc)
	goto t
h:
	cS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cT
	Fn9162(m, b+736, b+48, 444072, 3815664)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto v
w:
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aN
	*(*int64)(unsafe.Add(a, uint32(l0))) = aN
	goto x
}
func Fn3361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var aH, b, aI, aJ, H, I, u, d, aK, J, aL, aM, e, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY int32
	var f, K, L, o, N, O, P, Q, aZ, a0, a1, a2, a3, a4, R, a5 int64
	var a6, a7, a8, a9, S, ba, T, U, bb, v, bc, p, V, W, X, bd int64
	var w, g, Y, Z, aa, be, x, ab, ac, ad, bf, y, bg, bh, bi, bj int64
	var bk, bl, bm, bn, bo, z, bp, q, ae, af, ag, bq, A, ah, ai, aj int64
	var br, B, ak, al, am, an, bs, C, bt, bu, bv, bw, bx, by, bz, bA int64
	var bB, D, bC, r, ao, ap, aq, bD, E, ar, as, at, bE, F, au, av int64
	var aw, ax, bF, G, bG, bH, bI, bJ, bK, bL, bM, bN, bO, ay, az, s int64
	var aA, aB, bP, bQ, bR, bS, bT, bU, bV, bW, bX, aC, aD, t, aE, aF int64
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9 int64
	var ca, aG, cb, h, cc, cd, ce, cf, cg, i, c, ch, j, k, ci, l float64
	var n, cj, ck float64
	aH = m.G0
	b = aH - 2944
	m.G0 = b
	if 33030144 <= uint32(b+896) {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aI-(b+896)) < 131073 {
		goto k
	}
	Fn8678(m, b+896)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
k:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = f
	K = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if base.I32_wrap_i64(K) != 0 {
		o = K
		goto u
	}
	L = 7
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
	o = L
u:
	N = int64(*(*uint32)(unsafe.Add(a, uint32(l7)+8)))
	if N != 0 {
		P = N
		goto v
	}
	O = 2
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l7))) = 0
	P = O
v:
	Q = int64(*(*uint32)(unsafe.Add(a, uint32(l8)+8)))
	if Q == 0 {
		goto w
	}
	ca = *(*float64)(unsafe.Add(a, uint32(l8)))
	H = base.I32_wrap_i64(Q)
	aG = ca
x:
	aZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = a2
	cb = *(*float64)(unsafe.Add(a, uint32(l7)))
	h = *(*float64)(unsafe.Add(a, uint32(l4)))
	I = 6
	Fn9120(m, b+832, I)
	a = m.M
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	cc = *(*float64)(unsafe.Add(a, uint32(b)+832))
	d = u + base.I32_trunc_sat_f64_u(cc)
	cd = *(*float64)(unsafe.Add(a, uint32(b)+864))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = cd
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = h
	aK = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aK)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681507205814419456
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(o)
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(a3)
	ce = *(*float64)(unsafe.Add(a, uint32(b)+848))
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = ce
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(P)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(a4)
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(H)
	*(*float64)(unsafe.Add(a, uint32(d)+64)) = aG
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(I)
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = cb
	J = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[36])))
	if J != 0 {
		goto y
	}
	aL = Fn10115(m, 183160)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(aL)
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = R
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a7
	Fn9394(m, b+784, b+488, 2169528, b+472)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
z:
	e = u + l1
	cf = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = cf
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a9
	S = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = S
	ba = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ba
	Fn10157(m, b+848, b+456, 98528, 2782680)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = U
	bb = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bb
	cg = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = T
	Fn10157(m, b+784, b+440, 111736, 2782752)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = v
	bc = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bc
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = p
	i = *(*float64)(unsafe.Add(a, uint32(b)+848))
	V = v + -1
	if 3 < uint64(V) {
		goto b
	}
	switch base.I32_wrap_i64(V) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto A
	}
	W = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(W) {
		goto B
	}
	X = W
C:
	w = X
l:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = w
	c = *(*float64)(unsafe.Add(a, uint32(b)+880))
	g = *(*int64)(unsafe.Add(a, uint32(b)+888))
	Y = g + -1
	if 3 < uint64(Y) {
		goto c
	}
	switch base.I32_wrap_i64(Y) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto D
	}
	Z = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(Z) {
		goto E
	}
	aa = Z
F:
	x = aa
m:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = -536561674242952
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = x
	ab = o + -1
	if 3 < uint64(ab) {
		goto d
	}
	switch base.I32_wrap_i64(ab) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto G
	}
	ac = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(ac) {
		goto H
	}
	ad = ac
I:
	y = ad
n:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = y
	bg = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bl
	Fn9895(m, b+784, b+424, b+408, b+392, 5, b+712)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bm = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bm
	ch = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = ch
	bn = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bo
	Fn10157(m, b+784, b+376, 135176, 2782824)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = z
	bp = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bp
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = q
	j = *(*float64)(unsafe.Add(a, uint32(b)+848))
	ae = z + -1
	if 3 < uint64(ae) {
		goto e
	}
	switch base.I32_wrap_i64(ae) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto J
	}
	af = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(af) {
		goto K
	}
	ag = af
L:
	A = ag
o:
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = A
	ah = g + -1
	if 3 < uint64(ah) {
		goto f
	}
	switch base.I32_wrap_i64(ah) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto M
	}
	ai = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(ai) {
		goto N
	}
	aj = ai
O:
	B = aj
p:
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = -536561674219512
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = B
	k = *(*float64)(unsafe.Add(a, uint32(l5)))
	ak = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	al = ak + -1
	if 3 < uint64(al) {
		goto g
	}
	switch base.I32_wrap_i64(al) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto P
	}
	am = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(am) {
		goto Q
	}
	an = am
R:
	C = an
q:
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = C
	bt = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = by
	Fn9895(m, b+784, b+360, b+344, b+328, 5, b+640)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bz = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bz
	ci = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = ci
	bA = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bB
	Fn10157(m, b+784, b+312, 127048, 2782896)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = D
	bC = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bC
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = r
	l = *(*float64)(unsafe.Add(a, uint32(b)+848))
	ao = D + -1
	if 3 < uint64(ao) {
		goto h
	}
	switch base.I32_wrap_i64(ao) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto S
	}
	ap = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(ap) {
		goto T
	}
	aq = ap
U:
	E = aq
r:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = E
	ar = g + -1
	if 3 < uint64(ar) {
		goto i
	}
	switch base.I32_wrap_i64(ar) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto V
	}
	as = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(as) {
		goto W
	}
	at = as
X:
	F = at
s:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = -536561674227640
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = F
	n = *(*float64)(unsafe.Add(a, uint32(l6)))
	au = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	av = au + -1
	if 3 < uint64(av) {
		goto j
	}
	switch base.I32_wrap_i64(av) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto Y
	}
	aw = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(aw) {
		goto Z
	}
	ax = aw
aa:
	G = ax
t:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = G
	bG = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bL
	Fn9895(m, b+784, b+296, b+280, b+264, 5, b+568)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bM = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bM
	cj = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = cj
	bN = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bO
	Fn10157(m, b+784, b+248, 135192, 2782968)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = az
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = s
	aA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aA
	aB = 4683885174587392000
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = s
	bP = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ay
	bR = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aB
	bT = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bU
	Fn9924(m, b+784, b+232, b+216, b+200, b+184, b+168, b+152)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bV = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bV
	ck = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = ck
	bW = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bX
	Fn10157(m, b+784, b+136, 135208, 2783040)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aD
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = t
	aE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aE
	aF = 4683885724343205888
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = t
	bY = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aC
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
	b2 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b3
	Fn9924(m, b+784, b+120, b+104, b+88, b+72, b+56, b+40)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aY == 0 {
		goto ab
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b7
	Fn10004(m, l0, b+24, b+8)
	a = m.M
ac:
	m.G0 = b + 2944
	return
a:
	return
w:
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l8))) = 0
	H = 2
	aG = float64(0)
	goto x
y:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(J)
	goto z
b:
	w = v<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto l
A:
	if base.F64_ge(i, float64(0)) == 0 {
		goto ad
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto b
	}
ad:
	bd = Fn9997(m, i)
	a = m.M
	w = bd
	goto l
B:
	X = 9221120237041090560
	goto C
c:
	x = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
D:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ae
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
ae:
	be = Fn9997(m, c)
	a = m.M
	x = be
	goto m
E:
	aa = 9221120237041090560
	goto F
d:
	y = o<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto n
G:
	if base.F64_ge(h, float64(0)) == 0 {
		goto af
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto d
	}
af:
	bf = Fn9997(m, h)
	a = m.M
	y = bf
	goto n
H:
	ad = 9221120237041090560
	goto I
e:
	A = z<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto o
J:
	if base.F64_ge(j, float64(0)) == 0 {
		goto ag
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto e
	}
ag:
	bq = Fn9997(m, j)
	a = m.M
	A = bq
	goto o
K:
	ag = 9221120237041090560
	goto L
f:
	B = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto p
M:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ah
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
ah:
	br = Fn9997(m, c)
	a = m.M
	B = br
	goto p
N:
	aj = 9221120237041090560
	goto O
g:
	C = ak<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto q
P:
	if base.F64_ge(k, float64(0)) == 0 {
		goto ai
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto g
	}
ai:
	bs = Fn9997(m, k)
	a = m.M
	C = bs
	goto q
Q:
	an = 9221120237041090560
	goto R
h:
	E = D<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto r
S:
	if base.F64_ge(l, float64(0)) == 0 {
		goto aj
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto h
	}
aj:
	bD = Fn9997(m, l)
	a = m.M
	E = bD
	goto r
T:
	aq = 9221120237041090560
	goto U
i:
	F = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto s
V:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ak
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto i
	}
ak:
	bE = Fn9997(m, c)
	a = m.M
	F = bE
	goto s
W:
	at = 9221120237041090560
	goto X
j:
	G = au<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto t
Y:
	if base.F64_ge(n, float64(0)) == 0 {
		goto al
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto j
	}
al:
	bF = Fn9997(m, n)
	a = m.M
	G = bF
	goto t
Z:
	ax = 9221120237041090560
	goto aa
ab:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b9
	goto ac
}
func Fn3573(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var aE, b, aF, aG, aH, I, u, d, aI, J, aJ, aK, e, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var g, K, L, N, O, P, o, aX, aY, aZ, a0, v, a1, a2, Q, a3 int64
	var a4, a5, a6, a7, R, a8, S, T, a9, w, ba, p, U, V, W, bb int64
	var x, h, X, Y, Z, bc, y, aa, ab, ac, bd, z, be, bf, bg, bh int64
	var bi, bj, bk, bl, bm, A, bn, q, ad, ae, af, bo, B, ag, ah, ai int64
	var bp, C, aj, ak, al, am, bq, D, br, bs, bt, bu, bv, bw, bx, by int64
	var bz, an, ao, r, ap, aq, bA, bB, bC, bD, bE, bF, bG, bH, bI, ar int64
	var as, s, at, au, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, E, bS, t int64
	var av, aw, ax, bT, F, ay, az, aA, bU, G, aB, aC, aD, bV, H, bW int64
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int64
	var b8, f, b9, i, ca, cb, cc, cd, ce, j, c, cf, k, l, cg, ch float64
	var ci, n float64
	aE = m.G0
	b = aE - 2944
	m.G0 = b
	if 33030144 <= uint32(b+896) {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aF-(b+896)) < 131073 {
		goto k
	}
	Fn8678(m, b+896)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
k:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = g
	aH = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if aH != 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l6))) = 0
u:
	K = int64(*(*uint32)(unsafe.Add(a, uint32(l7)+8)))
	if K != 0 {
		N = K
		goto v
	}
	L = 2
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(l7))) = 0
	N = L
v:
	O = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	if base.I32_wrap_i64(O) == 0 {
		goto w
	}
	b8 = *(*float64)(unsafe.Add(a, uint32(l8)))
	o = O
	f = b8
x:
	aX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = a0
	b9 = *(*float64)(unsafe.Add(a, uint32(l7)))
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	i = *(*float64)(unsafe.Add(a, uint32(l4)))
	I = 6
	Fn9120(m, b+832, I)
	a = m.M
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	ca = *(*float64)(unsafe.Add(a, uint32(b)+832))
	d = u + base.I32_trunc_sat_f64_u(ca)
	cb = *(*float64)(unsafe.Add(a, uint32(b)+864))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = cb
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = i
	aI = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aI)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4682032222616682496
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(v)
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(a1)
	cc = *(*float64)(unsafe.Add(a, uint32(b)+848))
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = cc
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(a2)
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(o)
	*(*float64)(unsafe.Add(a, uint32(d)+64)) = f
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(I)
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = b9
	J = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[37])))
	if J != 0 {
		goto y
	}
	aJ = Fn10115(m, 186808)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(aJ)
	Q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Q
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a5
	Fn9394(m, b+784, b+488, 2173344, b+472)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
z:
	e = u + l1
	cd = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = cd
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a7
	R = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = R
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a8
	Fn10157(m, b+848, b+456, 106168, 2797512)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = T
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a9
	ce = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = S
	Fn10157(m, b+784, b+440, 130592, 2797584)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = w
	ba = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ba
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = p
	j = *(*float64)(unsafe.Add(a, uint32(b)+848))
	U = w + -1
	if 3 < uint64(U) {
		goto b
	}
	switch base.I32_wrap_i64(U) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto A
	}
	V = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(V) {
		goto B
	}
	W = V
C:
	x = W
l:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = x
	c = *(*float64)(unsafe.Add(a, uint32(b)+880))
	h = *(*int64)(unsafe.Add(a, uint32(b)+888))
	X = h + -1
	if 3 < uint64(X) {
		goto c
	}
	switch base.I32_wrap_i64(X) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto D
	}
	Y = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(Y) {
		goto E
	}
	Z = Y
F:
	y = Z
m:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = -536561674224096
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = y
	aa = v + -1
	if 3 < uint64(aa) {
		goto d
	}
	switch base.I32_wrap_i64(aa) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto G
	}
	ab = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(ab) {
		goto H
	}
	ac = ab
I:
	z = ac
n:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = z
	be = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bj
	Fn9895(m, b+784, b+424, b+408, b+392, 5, b+712)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bk = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bk
	cf = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = cf
	bl = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bm
	Fn10157(m, b+784, b+376, 3152, 2797656)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = A
	bn = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bn
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = q
	k = *(*float64)(unsafe.Add(a, uint32(b)+848))
	ad = A + -1
	if 3 < uint64(ad) {
		goto e
	}
	switch base.I32_wrap_i64(ad) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto J
	}
	ae = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(ae) {
		goto K
	}
	af = ae
L:
	B = af
o:
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = B
	ag = h + -1
	if 3 < uint64(ag) {
		goto f
	}
	switch base.I32_wrap_i64(ag) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto M
	}
	ah = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(ah) {
		goto N
	}
	ai = ah
O:
	C = ai
p:
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = -536561674351536
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = C
	l = *(*float64)(unsafe.Add(a, uint32(l5)))
	aj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	ak = aj + -1
	if 3 < uint64(ak) {
		goto g
	}
	switch base.I32_wrap_i64(ak) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto P
	}
	al = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(al) {
		goto Q
	}
	am = al
R:
	D = am
q:
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = D
	br = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bw
	Fn9895(m, b+784, b+360, b+344, b+328, 5, b+640)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bx = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bx
	cg = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = cg
	by = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bz
	Fn10157(m, b+784, b+312, 130528, 2797728)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ao
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = r
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ap
	aq = 4683706229069971456
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	bA = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ao
	bC = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aq
	bE = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bF
	Fn9924(m, b+784, b+296, b+280, b+264, b+248, b+232, b+216)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bG = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bG
	ch = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = ch
	bH = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bI
	Fn10157(m, b+784, b+200, 140296, 2797800)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = as
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = s
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = at
	au = 4684060546692022272
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = s
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = as
	bL = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = au
	bN = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bO
	Fn9924(m, b+784, b+184, b+168, b+152, b+136, b+120, b+104)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bP = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bP
	ci = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = ci
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bR
	Fn10157(m, b+784, b+88, 136208, 2797872)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = E
	bS = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bS
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = t
	n = *(*float64)(unsafe.Add(a, uint32(b)+848))
	av = E + -1
	if 3 < uint64(av) {
		goto h
	}
	switch base.I32_wrap_i64(av) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto S
	}
	aw = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(aw) {
		goto T
	}
	ax = aw
U:
	F = ax
r:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = F
	ay = h + -1
	if 3 < uint64(ay) {
		goto i
	}
	switch base.I32_wrap_i64(ay) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto V
	}
	az = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(az) {
		goto W
	}
	aA = az
X:
	G = aA
s:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = -536561674218480
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = G
	aB = o + -1
	if 3 < uint64(aB) {
		goto j
	}
	switch base.I32_wrap_i64(aB) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto Y
	}
	aC = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(aC) {
		goto Z
	}
	aD = aC
aa:
	H = aD
t:
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = H
	bW = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b1
	Fn9895(m, b+784, b+72, b+56, b+40, 5, b+504)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aW == 0 {
		goto ab
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b5
	Fn10004(m, l0, b+24, b+8)
	a = m.M
ac:
	m.G0 = b + 2944
	return
a:
	return
w:
	P = 7
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(l8))) = 0
	o = P
	f = float64(0)
	goto x
y:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(J)
	goto z
b:
	x = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto l
A:
	if base.F64_ge(j, float64(0)) == 0 {
		goto ad
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto b
	}
ad:
	bb = Fn9997(m, j)
	a = m.M
	x = bb
	goto l
B:
	W = 9221120237041090560
	goto C
c:
	y = h<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
D:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ae
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
ae:
	bc = Fn9997(m, c)
	a = m.M
	y = bc
	goto m
E:
	Z = 9221120237041090560
	goto F
d:
	z = v<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto n
G:
	if base.F64_ge(i, float64(0)) == 0 {
		goto af
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto d
	}
af:
	bd = Fn9997(m, i)
	a = m.M
	z = bd
	goto n
H:
	ac = 9221120237041090560
	goto I
e:
	B = A<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto o
J:
	if base.F64_ge(k, float64(0)) == 0 {
		goto ag
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto e
	}
ag:
	bo = Fn9997(m, k)
	a = m.M
	B = bo
	goto o
K:
	af = 9221120237041090560
	goto L
f:
	C = h<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto p
M:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ah
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
ah:
	bp = Fn9997(m, c)
	a = m.M
	C = bp
	goto p
N:
	ai = 9221120237041090560
	goto O
g:
	D = aj<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto q
P:
	if base.F64_ge(l, float64(0)) == 0 {
		goto ai
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto g
	}
ai:
	bq = Fn9997(m, l)
	a = m.M
	D = bq
	goto q
Q:
	am = 9221120237041090560
	goto R
h:
	F = E<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto r
S:
	if base.F64_ge(n, float64(0)) == 0 {
		goto aj
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto h
	}
aj:
	bT = Fn9997(m, n)
	a = m.M
	F = bT
	goto r
T:
	ax = 9221120237041090560
	goto U
i:
	G = h<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto s
V:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ak
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto i
	}
ak:
	bU = Fn9997(m, c)
	a = m.M
	G = bU
	goto s
W:
	aA = 9221120237041090560
	goto X
j:
	H = o<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto t
Y:
	if base.F64_ge(f, float64(0)) == 0 {
		goto al
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto j
	}
al:
	bV = Fn9997(m, f)
	a = m.M
	H = bV
	goto t
Z:
	aD = 9221120237041090560
	goto aa
ab:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b7
	goto ac
}
func Fn4587(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var aF, b, aG, aH, H, I, t, d, aI, J, aJ, aK, e, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var f, K, L, N, O, aX, aY, aZ, a0, u, a1, a2, P, a3, a4, a5 int64
	var a6, a7, Q, a8, R, S, a9, T, U, o, V, W, ba, bb, bc, bd int64
	var be, bf, bg, bh, bi, v, bj, p, X, Y, Z, bk, w, g, aa, ab int64
	var ac, bl, x, ad, ae, af, ag, bm, y, bn, bo, bp, bq, br, bs, bt int64
	var bu, bv, z, bw, q, ah, ai, aj, bx, A, ak, al, am, by, B, an int64
	var ao, ap, aq, bz, C, bA, bB, bC, bD, bE, bF, bG, bH, bI, D, bJ int64
	var r, ar, as, at, bK, E, au, av, aw, bL, F, ax, ay, az, bM, G int64
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, aA, aB, s, aC, aD, bW, bX int64
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int64
	var b8, aE, h, b9, ca, cb, cc, cd, ce, cf, i, c, j, cg, k, l float64
	var ch, n, ci float64
	aF = m.G0
	b = aF - 2944
	m.G0 = b
	if 33030144 <= uint32(b+896) {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aG-(b+896)) < 131073 {
		goto k
	}
	Fn8678(m, b+896)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
k:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = f
	K = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if K != f {
		N = K
		goto u
	}
	L = 195
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(l4))) = 4684045978162954240
	N = L
u:
	O = int64(*(*uint32)(unsafe.Add(a, uint32(l8)+8)))
	if O == 0 {
		goto v
	}
	b8 = *(*float64)(unsafe.Add(a, uint32(l8)))
	H = base.I32_wrap_i64(O)
	aE = b8
w:
	aX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = a0
	h = *(*float64)(unsafe.Add(a, uint32(l7)))
	u = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	b9 = *(*float64)(unsafe.Add(a, uint32(l4)))
	I = 6
	Fn9120(m, b+832, I)
	a = m.M
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	ca = *(*float64)(unsafe.Add(a, uint32(b)+832))
	d = t + base.I32_trunc_sat_f64_u(ca)
	cb = *(*float64)(unsafe.Add(a, uint32(b)+864))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = cb
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = b9
	aI = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aI)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681510504349302784
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(N)
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(a1)
	cc = *(*float64)(unsafe.Add(a, uint32(b)+848))
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = cc
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(a2)
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(H)
	*(*float64)(unsafe.Add(a, uint32(d)+64)) = aE
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(I)
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = h
	J = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[38])))
	if J != 0 {
		goto x
	}
	aJ = Fn10115(m, 180152)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(aJ)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = P
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a5
	Fn9394(m, b+784, b+488, 2166216, b+472)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
y:
	e = t + l1
	cd = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = cd
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a7
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = Q
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a8
	Fn10157(m, b+848, b+456, 98576, 2769720)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = S
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a9
	ce = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = R
	Fn10157(m, b+784, b+440, 139696, 2769792)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = U
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = o
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = V
	W = 4684039930849001472
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = o
	ba = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = U
	bc = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = W
	be = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bf
	Fn9924(m, b+784, b+424, b+408, b+392, b+376, b+360, b+344)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bg
	cf = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = cf
	bh = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bi
	Fn10157(m, b+784, b+328, 130592, 2769864)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = v
	bj = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bj
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = p
	i = *(*float64)(unsafe.Add(a, uint32(b)+848))
	X = v + -1
	if 3 < uint64(X) {
		goto b
	}
	switch base.I32_wrap_i64(X) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto z
	}
	Y = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(Y) {
		goto A
	}
	Z = Y
B:
	w = Z
l:
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = w
	c = *(*float64)(unsafe.Add(a, uint32(b)+880))
	g = *(*int64)(unsafe.Add(a, uint32(b)+888))
	aa = g + -1
	if 3 < uint64(aa) {
		goto c
	}
	switch base.I32_wrap_i64(aa) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto C
	}
	ab = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(ab) {
		goto D
	}
	ac = ab
E:
	x = ac
m:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = -536561674224096
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = x
	j = *(*float64)(unsafe.Add(a, uint32(l5)))
	ad = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	ae = ad + -1
	if 3 < uint64(ae) {
		goto d
	}
	switch base.I32_wrap_i64(ae) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto F
	}
	af = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(af) {
		goto G
	}
	ag = af
H:
	y = ag
n:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = y
	bn = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bs
	Fn9895(m, b+784, b+312, b+296, b+280, 5, b+680)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bt = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bt
	cg = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = cg
	bu = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bv
	Fn10157(m, b+784, b+264, 135176, 2769936)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = z
	bw = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bw
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = q
	k = *(*float64)(unsafe.Add(a, uint32(b)+848))
	ah = z + -1
	if 3 < uint64(ah) {
		goto e
	}
	switch base.I32_wrap_i64(ah) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto I
	}
	ai = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(ai) {
		goto J
	}
	aj = ai
K:
	A = aj
o:
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = A
	ak = g + -1
	if 3 < uint64(ak) {
		goto f
	}
	switch base.I32_wrap_i64(ak) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto L
	}
	al = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(al) {
		goto M
	}
	am = al
N:
	B = am
p:
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = -536561674219512
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = B
	l = *(*float64)(unsafe.Add(a, uint32(l6)))
	an = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	ao = an + -1
	if 3 < uint64(ao) {
		goto g
	}
	switch base.I32_wrap_i64(ao) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto O
	}
	ap = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(ap) {
		goto P
	}
	aq = ap
Q:
	C = aq
q:
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = C
	bA = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bF
	Fn9895(m, b+784, b+248, b+232, b+216, 5, b+608)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bG = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bG
	ch = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = ch
	bH = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bI
	Fn10157(m, b+784, b+200, 127048, 2770008)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = D
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bJ
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = r
	n = *(*float64)(unsafe.Add(a, uint32(b)+848))
	ar = D + -1
	if 3 < uint64(ar) {
		goto h
	}
	switch base.I32_wrap_i64(ar) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto R
	}
	as = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(as) {
		goto S
	}
	at = as
T:
	E = at
r:
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = E
	au = g + -1
	if 3 < uint64(au) {
		goto i
	}
	switch base.I32_wrap_i64(au) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto U
	}
	av = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(av) {
		goto V
	}
	aw = av
W:
	F = aw
s:
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = -536561674227640
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = F
	ax = u + -1
	if 3 < uint64(ax) {
		goto j
	}
	switch base.I32_wrap_i64(ax) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto X
	}
	ay = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(ay) {
		goto Y
	}
	az = ay
Z:
	G = az
t:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = G
	bN = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bS
	Fn9895(m, b+784, b+184, b+168, b+152, 5, b+536)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bT = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bT
	ci = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = ci
	bU = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bV
	Fn10157(m, b+784, b+136, 124360, 2770080)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aB
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = s
	aC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aC
	aD = 4683282367337463808
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	bW = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	bY = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	b0 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b1
	Fn9924(m, b+784, b+120, b+104, b+88, b+72, b+56, b+40)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aW == 0 {
		goto aa
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b5
	Fn10004(m, l0, b+24, b+8)
	a = m.M
ab:
	m.G0 = b + 2944
	return
a:
	return
v:
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l8))) = 0
	H = 2
	aE = float64(0)
	goto w
x:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(J)
	goto y
b:
	w = v<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto l
z:
	if base.F64_ge(i, float64(0)) == 0 {
		goto ac
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto b
	}
ac:
	bk = Fn9997(m, i)
	a = m.M
	w = bk
	goto l
A:
	Z = 9221120237041090560
	goto B
c:
	x = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
C:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ad
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
ad:
	bl = Fn9997(m, c)
	a = m.M
	x = bl
	goto m
D:
	ac = 9221120237041090560
	goto E
d:
	y = ad<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto n
F:
	if base.F64_ge(j, float64(0)) == 0 {
		goto ae
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto d
	}
ae:
	bm = Fn9997(m, j)
	a = m.M
	y = bm
	goto n
G:
	ag = 9221120237041090560
	goto H
e:
	A = z<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto o
I:
	if base.F64_ge(k, float64(0)) == 0 {
		goto af
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto e
	}
af:
	bx = Fn9997(m, k)
	a = m.M
	A = bx
	goto o
J:
	aj = 9221120237041090560
	goto K
f:
	B = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto p
L:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ag
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
ag:
	by = Fn9997(m, c)
	a = m.M
	B = by
	goto p
M:
	am = 9221120237041090560
	goto N
g:
	C = an<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto q
O:
	if base.F64_ge(l, float64(0)) == 0 {
		goto ah
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto g
	}
ah:
	bz = Fn9997(m, l)
	a = m.M
	C = bz
	goto q
P:
	aq = 9221120237041090560
	goto Q
h:
	E = D<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto r
R:
	if base.F64_ge(n, float64(0)) == 0 {
		goto ai
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto h
	}
ai:
	bK = Fn9997(m, n)
	a = m.M
	E = bK
	goto r
S:
	at = 9221120237041090560
	goto T
i:
	F = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto s
U:
	if base.F64_ge(c, float64(0)) == 0 {
		goto aj
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto i
	}
aj:
	bL = Fn9997(m, c)
	a = m.M
	F = bL
	goto s
V:
	aw = 9221120237041090560
	goto W
j:
	G = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto t
X:
	if base.F64_ge(h, float64(0)) == 0 {
		goto ak
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto j
	}
ak:
	bM = Fn9997(m, h)
	a = m.M
	G = bM
	goto t
Y:
	az = 9221120237041090560
	goto Z
aa:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b7
	goto ab
}
func Fn5514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ap, b, aq, ar, as, c, e, at, au, av, aw, ax, ay, A, az, B int32
	var f, aA, aB, C, aC, aD, aE, aF, aG, aH, D, h, aI, i, t, aJ int32
	var E, F, G, aK, aL, H, j, aM, k, u, aN, I, J, K, aO, aP int32
	var L, l, aQ, n, v, aR, N, O, P, aS, aT, aU, aV, aW, o, aX int32
	var Q, aY, aZ, a0 int32
	var d, a1, a2, a3, a4, R, p, S, a5, a6, a7, a8, a9, ba, bb, bc int64
	var T, bd, be, U, bf, bg, bh, bi, bj, bk, bl, bm, V, W, X, bn int64
	var bo, bp, bq, Y, br, bs, bt, bu, bv, bw, bx, by, bz, Z, aa, ab int64
	var q, bA, bB, bC, bD, ac, ad, bE, bF, ae, bG, bH, bI, bJ, bK, bL int64
	var w, x, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, y, z, bW, bX int64
	var bY, bZ, b0, b1, b2, b3, af, ag, b4, b5, b6, b7, b8, b9, ca, cb int64
	var cc, cd, ah, ce, cf, ai, aj, r, cg, ch, ci, cj, ck, cl, cm, cn int64
	var co, ak, cp, cq, cr, s, cs, ct, cu, cv, cw, cx int64
	var g, cy, cz, al, am, cA, cB, cC, cD, cE, cF, an, ao, cG, cH, cI float64
	var cJ, cK, cL, cM, cN, cO, cP float64
	ap = m.G0
	b = ap - 3232
	m.G0 = b
	if 33030144 <= uint32(b+1184) {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aq-(b+1184)) < 131073 {
		goto c
	}
	Fn8678(m, b+1184)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = d
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = a2
	Fn10157(m, b+1152, b+768, 183536, 5911080)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 37
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	g = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = g
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	e = c + l1
	R = int64(*(*uint8)(unsafe.Add(a, uint32(e)+256)))
	cy = *(*float64)(unsafe.Add(a, uint32(e)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = R
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = a4
	cz = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[39])))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = cz
	S = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[40]))))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = R
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = p
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = S
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a6
	Fn9876(m, b+1088, b+752, b+736, b+720, b+704)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bc
	Fn9886(m, b+944, b+688, b+672)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if 1 < uint64(T+-1) {
		goto j
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+944))
	am = float64(0)
	if base.F64_gt(al, am)|base.F64_lt(al, am) == 1 {
		goto d
	}
b:
	Z = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = g
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(e)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aa
	cE = *(*float64)(unsafe.Add(a, uint32(e)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = cE
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = g
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[41]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ab
	cF = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[42])))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = cF
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aa
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = q
	bB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ab
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bD
	Fn9876(m, b+928, b+496, b+480, b+464, b+448)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ac
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bF
	Fn9886(m, b+832, b+432, b+416)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if 1 < uint64(ae+-1) {
		goto k
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+832))
	ao = float64(0)
	if base.F64_gt(an, ao)|base.F64_lt(an, ao) == 1 {
		goto e
	}
f:
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bR
	H = 0
	cI = *(*float64)(unsafe.Add(a, uint32(l2)))
	bS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bS == 7 {
		goto l
	}
	j = H
m:
	if j == 0 {
		k = H
		goto n
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aM
n:
	if k == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[43])))
	if int32(uint32(u)>>16) != k {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	I = c + aN
	J = u & 65535
	K = J << 3
	bT = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bT
	cJ = *(*float64)(unsafe.Add(a, uint32(I+K+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = cJ
o:
	y = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = y
	bW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bZ
	Fn9870(m, b+976, b+304, b+288, b+272)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	L = 0
	cK = *(*float64)(unsafe.Add(a, uint32(l2)))
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b0 == 7 {
		goto p
	}
	l = L
q:
	if l == 0 {
		n = L
		goto r
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aQ
r:
	if n == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[44])))
	if int32(uint32(v)>>16) != n {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	N = c + aR
	O = v & 65535
	P = O << 3
	b1 = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = b1
	cL = *(*float64)(unsafe.Add(a, uint32(N+P+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = cL
s:
	af = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = af
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b5
	Fn9881(m, b+1136, b+240, b+224)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b7
	Fn10157(m, b+1120, b+208, 726584, 5911512)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cd
	Fn9901(m, b+928, b+192, b+176, b+160)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ah = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = g
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ce
	cM = *(*float64)(unsafe.Add(a, uint32(e)+1592))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = cM
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = g
	cf = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cf
	cN = *(*float64)(unsafe.Add(a, uint32(e)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = cN
	Fn9120(m, b+928, 2)
	a = m.M
	ai = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aj
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aj
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cj
	Fn9876(m, b+1072, b+144, b+128, b+112, b+96)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cl
	Fn9120(m, b+928, 2)
	a = m.M
	cm = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cn
	cO = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	o = c + base.I32_trunc_sat_f64_u(cO)
	co = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(co)
	cP = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	*(*float64)(unsafe.Add(a, uint32(o)+24)) = cP
	aX = 1
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(aX)
	Q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
	if Q != 0 {
		goto t
	}
	aY = Fn10115(m, 871432)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(aY)
	ak = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ak
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cr
	Fn9394(m, b+928, b+80, 2583888, b+64)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
u:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = s
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b))) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cx
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
v:
	m.G0 = b + 3232
	return
a:
	return
d:
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 37
	cA = *(*float64)(unsafe.Add(a, uint32(e)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = cA
	U = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1120)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = U
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bf
	Fn10157(m, b+1040, b+640, 592584, 5911152)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bh
	Fn5507(m, b+1024, b, b+624)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	if bi&4294967167 != 67 {
		goto w
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bk
x:
	V = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = W
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = 4693659077044076544
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = 4695732137498771456
	A = b + 928
	Fn10143(m, A, 3, b+880)
	a = m.M
	cB = *(*float64)(unsafe.Add(a, uint32(b)+928))
	bn = *(*int64)(unsafe.Add(a, uint32(b)+936))
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bp
	Fn10157(m, A, b+592, 128032, 5911224)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	cC = *(*float64)(unsafe.Add(a, uint32(b)+928))
	bq = *(*int64)(unsafe.Add(a, uint32(b)+936))
	B = 4
	Fn9120(m, b+992, B)
	a = m.M
	cD = *(*float64)(unsafe.Add(a, uint32(b)+992))
	f = c + base.I32_trunc_sat_f64_u(cD)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(bq)
	aA = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(aA)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(bn)
	aB = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(aB)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = cB
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4695731450304004096
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = cC
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = 0
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(B)
	C = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[46])))
	if C != 0 {
		goto y
	}
	aC = Fn10115(m, 871384)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(aC)
	Y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Y
	br = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bt
	Fn9394(m, b+928, b+576, 2583816, b+560)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
z:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bz
	Fn9870(m, b+928, b+544, b+528, b+512)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
j:
	if T == 0 {
		goto b
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = be
	av = Fn10003(m, b+656)
	a = m.M
	if av == 0 {
		goto b
	}
	goto d
w:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bm
	Fn9072(m, b+928, b+608)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto x
y:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(C)
	goto z
e:
	D = 0
	cG = *(*float64)(unsafe.Add(a, uint32(l2)))
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bI == 7 {
		goto A
	}
	h = D
B:
	if h == 0 {
		i = D
		goto C
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aI
C:
	if i == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[47])))
	if int32(uint32(t)>>16) != i {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	E = c + aJ
	F = t & 65535
	G = F << 3
	bJ = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bJ
	cH = *(*float64)(unsafe.Add(a, uint32(E+G+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = cH
D:
	w = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = x
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bP
	Fn9870(m, l0, b+368, b+352, b+336)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto v
k:
	if ae == 0 {
		goto f
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bH
	aH = Fn10003(m, b+400)
	a = m.M
	if aH == 0 {
		goto f
	}
	goto e
A:
	h = base.I32_trunc_sat_f64_u(cG)
	goto B
i:
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bL
	Fn9162(m, b+928, b+384, 635120, 5911296)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto D
l:
	j = base.I32_trunc_sat_f64_u(cI)
	goto m
g:
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bV
	Fn9162(m, b+928, b+320, 871136, 5911368)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto o
p:
	l = base.I32_trunc_sat_f64_u(cK)
	goto q
h:
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b3
	Fn9162(m, b+928, b+256, 245536, 5911440)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto s
t:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(Q)
	goto u
}
func Fn7587(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aJ, b, aK, aL, F, c, e, aM, f, v, aN, G, H, I, aO, J int32
	var aP, aQ, K, g, aR, h, w, aS, L, N, O, aT, aU, aV, P, Q int32
	var aW, aX, aY, R, i, aZ, j, x, a0, S, T, U, a1, a2, a3, V int32
	var k, a4, l, y, a5, W, X, Y, a6, a7, Z, n, a8, o, z, a9 int32
	var aa, ab, ac, ba, bb, bc, bd, be, A, ad, bf, bg, bh, bi, ae, p int32
	var bj, q, B, bk, af, ag, ah, bl, bm, ai, r, bn, s, C, bo, aj int32
	var ak, al, bp, am, bq, br, bs int32
	var d, bt, bu, bv, bw, bx, by, bz, an, bA, bB, bC, bD, bE, bF, bG int64
	var bH, bI, bJ, bK, bL, ao, ap, bM, bN, aq, bO, bP, D, bQ, bR, bS int64
	var bT, bU, ar, bV, bW, bX, bY, bZ, b0, as, at, b1, b2, b3, b4, b5 int64
	var b6, b7, b8, au, av, t, u, aw, ax, b9, ca, cb, cc, cd, ce, cf int64
	var cg, ch, ci, cj, ck, cl, cm, ay, az, cn, co, aA, cp, cq, cr, cs int64
	var ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, aB, aC, cG int64
	var cH, cI, cJ, cK, cL, cM, cN, cO, aD, cP, cQ, aE, aF, cR, cS, cT int64
	var cU, cV, cW, aG int64
	var cX, cY, cZ, c0, c1, c2, aH, aI, c3, c4, c5, c6, c7, c8, c9, da float64
	var E, db, dc, dd, de, df float64
	aJ = m.G0
	b = aJ - 2880
	m.G0 = b
	if 33030144 <= uint32(b+832) {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aK-(b+832)) < 131073 {
		goto c
	}
	Fn8678(m, b+832)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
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
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bu
	F = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	cX = *(*float64)(unsafe.Add(a, uint32(l2)))
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bv == 7 {
		goto p
	}
	e = F
q:
	if e == 0 {
		f = F
		goto r
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = aM
r:
	if f == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[48])))
	if int32(uint32(v)>>16) != f {
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	G = c + aN
	H = v & 65535
	I = H << 3
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	J = G + I + v&65528 + 8
	an = bw
s:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = an
	cY = *(*float64)(unsafe.Add(a, uint32(J)))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = cY
	bA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bB
	Fn10157(m, b+784, b+608, 127160, 3800688)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	bG = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bE
	Fn9870(m, b+704, b+592, b+576, b+560)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	K = 0
	cZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bI == 7 {
		goto t
	}
	g = K
u:
	if g == 0 {
		h = K
		goto v
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aR
v:
	if h == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[49])))
	if int32(uint32(w)>>16) != h {
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	L = c + aS
	N = w & 65535
	O = N << 3
	bJ = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bJ
	c0 = *(*float64)(unsafe.Add(a, uint32(L+O+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = c0
w:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ao
	bM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bN
	Fn9881(m, b+704, b+528, b+512)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aq == 0 {
		goto f
	}
	if aq != 7 {
		goto x
	}
	c1 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(c1) == 0 {
		goto f
	}
x:
	bO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bP
	Fn10157(m, b+816, b+496, 131160, 3800832)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = D
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = 0
	P = base.I32_wrap_i64(D)
	if P != 195 {
		goto g
	}
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+768))
	Q = c + base.I32_trunc_sat_f64_u(c2)
	aW = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aW < 1 {
		goto g
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	aI = base.F64_convert_i32_u(aX)
y:
	if base.F64_eq(aI, float64(105)) != 0 {
		goto h
	}
i:
	V = 0
	c5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b5 == 7 {
		goto z
	}
	k = V
A:
	if k == 0 {
		l = V
		goto B
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = a4
B:
	if l == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[50])))
	if int32(uint32(y)>>16) != l {
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	W = c + a5
	X = y & 65535
	Y = X << 3
	b6 = int64(*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = b6
	c6 = *(*float64)(unsafe.Add(a, uint32(W+Y+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = c6
C:
	au = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = av
	t = 2
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = t
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = u
	aw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = t
	ax = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = au
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ax
	Fn9924(m, b+704, b+432, b+416, b+400, b+384, b+368, b+352)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ce
	Z = 0
	c7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cf == 7 {
		goto D
	}
	n = Z
E:
	if n == 0 {
		o = Z
		goto F
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = a8
F:
	if o == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[51])))
	if int32(uint32(z)>>16) != o {
		goto k
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	aa = c + a9
	ab = z & 65535
	ac = ab << 3
	cg = int64(*(*uint8)(unsafe.Add(a, uint32(aa+ab+ac&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cg
	c8 = *(*float64)(unsafe.Add(a, uint32(aa+ac+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = c8
G:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ck
	if P != 72 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 1
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+768))
	bb = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(c9))))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(bb)
	A = b + 752
l:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	da = *(*float64)(unsafe.Add(a, uint32(A)))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_add(da, float64(-1))
I:
	if D&4294967295 != 195 {
		goto b
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if cr != 1 {
		goto b
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+736))
	if base.F64_ge(E, float64(0)) == 0 {
		goto b
	}
	db = *(*float64)(unsafe.Add(a, uint32(b)+768))
	ad = c + base.I32_trunc_sat_f64_u(db)
	bf = *(*int32)(unsafe.Add(a, uint32(ad)))
	if base.F64_lt(E, base.F64_convert_i32_s(bf)) == 0 {
		goto b
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(ad+base.I32_trunc_sat_f64_u(E))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(bg)
J:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cz = *(*int64)(unsafe.Add(a, uint32(l2)))
	cA = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cy
	Fn9870(m, b+704, b+224, b+208, b+192)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
K:
	ae = 0
	dc = *(*float64)(unsafe.Add(a, uint32(l2)))
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cC == 7 {
		goto L
	}
	p = ae
M:
	if p == 0 {
		q = ae
		goto N
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bj
N:
	if q == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[52])))
	if int32(uint32(B)>>16) != q {
		goto m
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	af = c + bk
	ag = B & 65535
	ah = ag << 3
	cD = int64(*(*uint8)(unsafe.Add(a, uint32(af+ag+ah&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cD
	dd = *(*float64)(unsafe.Add(a, uint32(af+ah+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = dd
O:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aB
	cG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cH
	Fn9881(m, b+704, b+96, b+80)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cJ
	ai = 0
	de = *(*float64)(unsafe.Add(a, uint32(l2)))
	cK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cK == 7 {
		goto P
	}
	r = ai
Q:
	if r == 0 {
		s = ai
		goto R
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bn
R:
	if s == 0 {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[53])))
	if int32(uint32(C)>>16) != s {
		goto n
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	aj = c + bo
	ak = C & 65535
	al = ak << 3
	cL = int64(*(*uint8)(unsafe.Add(a, uint32(aj+ak+al&524224))))
	am = aj + al + C&65528 + 8
	aD = cL
S:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aD
	df = *(*float64)(unsafe.Add(a, uint32(am)))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = df
	cP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cQ
	Fn10157(m, b+704, b+48, 131176, 3801264)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aF
	cR = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cT
	Fn9870(m, b+704, b+32, b+16, b)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bs == 0 {
		goto T
	}
	cV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cW
U:
	m.G0 = b + 2880
	return
a:
	return
p:
	e = base.I32_trunc_sat_f64_u(cX)
	goto q
d:
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = by
	Fn9162(m, b+704, b+624, 443768, 3800616)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+712))
	J = b + 704
	an = bz
	goto s
t:
	g = base.I32_trunc_sat_f64_u(cZ)
	goto u
e:
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bL
	Fn9162(m, b+704, b+544, 444040, 3800760)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto w
f:
	Fn10017(m, 42, 96968)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bW
	R = 0
	c3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bX == 7 {
		goto V
	}
	i = R
W:
	if i == 0 {
		j = R
		goto X
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aZ
X:
	if j == 0 {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[54])))
	if int32(uint32(x)>>16) != j {
		goto o
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	S = c + a0
	T = x & 65535
	U = T << 3
	bY = int64(*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bY
	c4 = *(*float64)(unsafe.Add(a, uint32(S+U+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = c4
Y:
	as = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = as
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b1
	Fn9870(m, b+704, b+160, b+144, b+128)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto K
Z:
	if base.I32_wrap_i64(ar) != 1 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(aH) != 105 {
		goto i
	}
	goto h
g:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bU
	Fn9869(m, b+704, b+480, b+464)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+704))
	ar = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if ar != 1 {
		goto Z
	}
	aI = aH
	goto y
V:
	i = base.I32_trunc_sat_f64_u(c3)
	goto W
o:
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b0
	Fn9162(m, b+704, b+176, 444072, 3800904)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto Y
z:
	k = base.I32_trunc_sat_f64_u(c5)
	goto A
j:
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b8
	Fn9162(m, b+704, b+448, 241168, 3800976)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto C
D:
	n = base.I32_trunc_sat_f64_u(c7)
	goto E
k:
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ci
	Fn9162(m, b+704, b+336, 444080, 3801048)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto G
H:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cm
	Fn9872(m, b+752, b+320)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if base.I32_wrap_i64(ay) != 4 {
		goto aa
	}
	az = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = az
	cn = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = co
	aA = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = az
	Fn9070(m, b+736, 1, b+288, b+272)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto I
aa:
	if ay == 1 {
		A = b + 752
		goto l
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cq
	Fn9067(m, b+704, b+304)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	A = b + 704
	goto l
b:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cv
	Fn9869(m, b+720, b+256, b+240)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto J
L:
	p = base.I32_trunc_sat_f64_u(dc)
	goto M
m:
	cE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cF
	Fn9162(m, b+704, b+112, 444040, 3801120)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto O
P:
	r = base.I32_trunc_sat_f64_u(de)
	goto Q
n:
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cN
	Fn9162(m, b+704, b+64, 443768, 3801192)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+712))
	am = b + 704
	aD = cO
	goto S
T:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
	goto U
}
func Fn8004(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, am, b, s, F, x, y, z, G, an, ao, q, k, ap, aq, ar int32
	var H, I, as, at, J, A, B, t, K, au, av, L, aw, N, ax, O int32
	var P, l, n, o, Q, ay, az, aA, aB, aC, aD, aE, aF, aG, c, d int32
	var e, aH, aI, aJ, aK, aL, aM, aN, aO, R, h, aP, S, aQ, aR, aS int32
	var aT, aU, T, i, aV, U, aW, aX, aY, v, w, V, aZ, a0, a1, a2 int32
	var W, j, a3, X, a4, a5, a6, a7, Y, Z, C, aa, ab, a8, D, a9 int32
	var ba, bb, bc int32
	var E, r, bd, ac, ad, p, f, be, bf, bg, bh, bi, bj, bk, bl, bm float64
	var bn, bo, bp float64
	var g, ae, bq, af, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC int64
	var bD, bE, bF, bG, bH, bI, bJ, bK, ag, ah, bL, bM, bN, ai, bO, bP int64
	var bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, aj, b4 int64
	var b5, b6, b7, b8, ak, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj int64
	var al, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv int64
	_, _, _, _, _ = ar, at, au, aD, aF
	u = 0
	am = m.G0
	b = am - 2928
	m.G0 = b
	s = b + 840
	F = -1
	x = u
	y = u
	z = u
	E = float64(0)
	G = u
i:
	if F == 1 {
		l = x
		n = y
		o = z
		p = E
		Q = G
		goto e
	}
	if 33030144 <= uint32(b+848) {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(an-(b+848)) < 131073 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2912)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2916)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+2920)) = E
	Fn8678(m, b+848)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
f:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = g
	r = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 37
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	k = q + l1
	bd = *(*float64)(unsafe.Add(a, uint32(k)+8))
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2912)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2916)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+2920)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ae
	bq = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bq
	Fn10157(m, b+800, b+440, 469552, 5583912)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if 1 < uint64(af+-1) {
		goto j
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+800))
	ad = float64(0)
	if base.F64_gt(ac, ad)|base.F64_lt(ac, ad) != 1 {
		goto c
	}
k:
	ar = 0
	H = *(*int32)(unsafe.Add(a, _consts[55]))
	I = H + 1
	*(*int32)(unsafe.Add(a, _consts[55])) = I
	as = *(*int32)(unsafe.Add(a, _consts[56]))
	if H < as {
		N = I
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2912)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2916)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+2920)) = r
	at = 0
	J = *(*int32)(unsafe.Add(a, _consts[55]))
	A = *(*int32)(unsafe.Add(a, _consts[56]))
	if J <= A {
		K = A
		goto l
	}
	B = A
m:
	if B != 0 {
		goto n
	}
	t = 8
o:
	if t < J {
		B = t
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = t
	K = t
l:
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[57]))
	L = Fn8674(m, av, K*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[57])) = L
	if L != 0 {
		goto p
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cv
	m.G0 = b + 2928
	return
b:
	goto q
a:
	a7 = int32(m.ExcTag)
	ct = int64(m.ExcVals[0])
	m.ExcPending = 0
	if a7 == 0 {
		goto r
	}
	m.ExcPending = 1
s:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+2912)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2916)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2920)) = f
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bE
	Fn10157(m, b+832, b+344, 3152, 5584128)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if aI == 4 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2912)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2916)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2920)) = f
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bG
	Fn10157(m, b+656, b+328, 710344, 5584200)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bI
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if aK != 72 {
		goto t
	}
	be = *(*float64)(unsafe.Add(a, uint32(b)+832))
	aL = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(be))+12))
	if aL == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2912)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2916)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2920)) = f
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bK
	Fn10157(m, b+640, b+200, 111680, 5584272)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2912)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2916)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2920)) = f
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bM
	Fn10157(m, b+624, b+184, 3152, 5584344)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2912)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2916)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2920)) = f
	bN = *(*int64)(unsafe.Add(a, uint32(b)+632))
	bf = *(*float64)(unsafe.Add(a, uint32(b)+624))
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = d
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	bg = *(*float64)(unsafe.Add(a, uint32(d)+24))
	R = 4
	Fn9120(m, b+704, R)
	a = m.M
	bh = *(*float64)(unsafe.Add(a, uint32(b)+704))
	h = c + base.I32_trunc_sat_f64_u(bh)
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(bN)
	aP = 50115
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(aP)
	*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(aO)
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4681376913686528000
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = bf
	*(*float64)(unsafe.Add(a, uint32(h)+48)) = bg
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(R)
	S = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[58])))
	if S != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2912)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2916)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2920)) = f
	aQ = Fn10115(m, 752976)
	a = m.M
	ai = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ai
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(aQ)
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2912)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2916)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2920)) = f
	bO = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ai
	Fn9394(m, b+592, b+168, 2497920, b+152)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2912)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2916)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2920)) = f
	bR = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bW
	Fn9870(m, b+576, b+136, b+120, b+104)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bY
	goto b
c:
	c = q
	d = k
	e = s
	f = r
	goto d
e:
	if Q != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2912)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2916)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+2920)) = p
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bw
	Fn10157(m, b+768, b+408, 3152, 5583984)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2912)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2916)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+2920)) = p
	bx = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = by
	Fn9064(m, b+752, b+392)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+792))
	if aA != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2912)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2916)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+2920)) = p
	Fn10017(m, 42, 96824)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if af == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2912)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2916)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+2920)) = r
	br = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bs
	aq = Fn10003(m, b+424)
	a = m.M
	if aq == 0 {
		goto c
	}
	goto k
g:
	ax = *(*int32)(unsafe.Add(a, _consts[57]))
	O = ax + N*164 + -164
	P = b + 460
	if P == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	l = q
	n = k
	o = s
	p = r
	Q = 0
	goto e
p:
	aw = *(*int32)(unsafe.Add(a, _consts[55]))
	N = aw
	goto g
n:
	t = B << 1
	goto o
z:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = aG + -1
	c = l
	d = n
	e = o
	f = p
	goto d
y:
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2912)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2916)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+2920)) = p
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bC
	Fn9166(m, b+672, b+376, 3152, b+360, 5584056, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = aE + -1
	c = l
	d = n
	e = o
	f = p
	goto d
t:
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2912)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2916)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2920)) = f
	ce = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cf
	Fn10157(m, b+496, b+312, 111680, 6303552)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cg
	bl = *(*float64)(unsafe.Add(a, uint32(b)+496))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2912)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2916)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2920)) = f
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ci
	Fn10157(m, b+704, b+296, 3152, 6303624)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2912)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2916)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2920)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = d
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	bm = *(*float64)(unsafe.Add(a, uint32(d)+24))
	cj = *(*int64)(unsafe.Add(a, uint32(b)+712))
	bn = *(*float64)(unsafe.Add(a, uint32(b)+704))
	W = 4
	Fn9120(m, b+688, W)
	a = m.M
	bo = *(*float64)(unsafe.Add(a, uint32(b)+688))
	j = c + base.I32_trunc_sat_f64_u(bo)
	*(*uint8)(unsafe.Add(a, uint32(j)+18)) = uint8(cj)
	a3 = 50115
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(a3)
	*(*uint8)(unsafe.Add(a, uint32(j)+19)) = uint8(a2)
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4681376913686528000
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = bn
	*(*float64)(unsafe.Add(a, uint32(j)+48)) = bm
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(W)
	X = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	if X != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2912)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2916)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2920)) = f
	a4 = Fn10115(m, 907984)
	a = m.M
	al = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = al
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(a4)
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2912)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2916)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2920)) = f
	ck = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = al
	Fn9394(m, b+464, b+280, 5584488, b+264)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b)+2912)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2916)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2920)) = f
	cn = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cs
	Fn9870(m, b+816, b+248, b+232, b+216)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(b)+2912)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2916)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2920)) = f
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b0
	Fn10157(m, b+784, b+88, 3152, 5584416)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2912)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2916)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2920)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = d
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	bi = *(*float64)(unsafe.Add(a, uint32(d)+24))
	T = 4
	Fn9120(m, b+736, T)
	a = m.M
	bj = *(*float64)(unsafe.Add(a, uint32(b)+736))
	i = c + base.I32_trunc_sat_f64_u(bj)
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4681376913686528000
	aV = 50115
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(aV)
	bk = *(*float64)(unsafe.Add(a, uint32(b)+768))
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = bk
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(b3)
	*(*uint8)(unsafe.Add(a, uint32(i)+19)) = uint8(aU)
	*(*float64)(unsafe.Add(a, uint32(i)+48)) = bi
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(T)
	U = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
	if U != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2912)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2916)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2920)) = f
	aW = Fn10115(m, 753024)
	a = m.M
	aj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aj
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(aW)
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2912)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2916)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2920)) = f
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	Fn9394(m, b+544, b+72, 2497992, b+56)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b)+2912)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2916)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2920)) = f
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	v = Fn10049(m, aY, 72)
	a = m.M
	w = c + v
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = v + 16
	V = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = V
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2916)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2912)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2920)) = f
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b8
	Fn10109(m, v, V, b+40)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w))) = 1
	ak = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(v)
	*(*int32)(unsafe.Add(a, uint32(b)+2908)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2912)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2916)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2920)) = f
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn9301(m, b+528, b+24, b+8)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cd
	goto b
v:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(S)
	goto w
C:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(U)
	goto D
A:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(X)
	goto B
r:
	Y = int32(ct)
	m.G0 = b
	Z = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	C = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = b + 460
	ab = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if ab == 0 {
		goto h
	}
	if aa == 0 {
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if a8 == aa {
		goto E
	}
	D = 0
F:
	if D != 0 {
		bp = *(*float64)(unsafe.Add(a, uint32(b)+2920))
		a9 = *(*int32)(unsafe.Add(a, uint32(b)+2916))
		ba = *(*int32)(unsafe.Add(a, uint32(b)+2912))
		bb = *(*int32)(unsafe.Add(a, uint32(b)+2908))
		F = D
		x = ba
		y = bb
		z = a9
		E = bp
		G = Z
		goto i
	}
	Fn66(m, C, Z)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	D = ab
	goto F
}
func Fn8234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aE, b, aF, aG, E, d, e, aH, f, x, aI, F, G, H, aJ, aK int32
	var I, g, aL, h, y, aM, J, K, L, aN, aO, aP, aQ, aR, N, i int32
	var aS, j, z, aT, O, P, Q, aU, aV, aW, aX, aY, R, k, aZ, l int32
	var A, a0, S, T, U, a1, a2, a3, V, n, a4, o, B, a5, W, X int32
	var Y, a6, a7, a8, p, q, Z, a9, ba, aa, r, bb, s, C, bc, ab int32
	var ac, ad, bd, be, bf, bg, ae, t, bh, u, D, bi, af, ag, ah, bj int32
	var bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var c, bt, bu, bv, bw, ai, aj, ak, bx, by, bz, bA, bB, bC, bD, bE int64
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, al, bP, bQ, bR, bS, bT int64
	var bU, am, an, ao, ap, bV, bW, bX, bY, aq, ar, bZ, b0, b1, b2, b3 int64
	var b4, b5, b6, b7, b8, as, at, b9, ca, au, cb, cc, cd, av, aw, ce int64
	var cf, cg, ch, ax, ay, ci, cj, ck, cl, cm, cn, v, co, cp, cq, cr int64
	var cs, ct, az, aA, aB, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE int64
	var cF, cG, cH, cI, w, cJ, cK int64
	var cL, cM, cN, cO, cP, aC, aD, cQ, cR, cS, cT, cU, cV, cW, cX, cY float64
	var cZ, c0, c1 float64
	aE = m.G0
	b = aE - 3040
	m.G0 = b
	if 33030144 <= uint32(b+992) {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aF-(b+992)) < 131073 {
		goto c
	}
	Fn8678(m, b+992)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
c:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
	E = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	cL = *(*float64)(unsafe.Add(a, uint32(l1)))
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bt == 7 {
		goto o
	}
	e = E
p:
	if e == 0 {
		f = E
		goto q
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = aH
q:
	if f == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[62])))
	if int32(uint32(x)>>16) != f {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	F = d + aI
	G = x & 65535
	H = G << 3
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bu
	cM = *(*float64)(unsafe.Add(a, uint32(F+H+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = cM
r:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ai
	Fn10157(m, b+960, b+640, 263016, 3190704)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if ak == 0 {
		goto e
	}
	if ak != 7 {
		goto s
	}
	cN = *(*float64)(unsafe.Add(a, uint32(b)+960))
	if base.I32_trunc_sat_f64_u(cN) == 0 {
		goto e
	}
s:
	I = 0
	cO = *(*float64)(unsafe.Add(a, uint32(l1)))
	bx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bx == 7 {
		goto t
	}
	g = I
u:
	if g == 0 {
		h = I
		goto v
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = aL
v:
	if h == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[63])))
	if int32(uint32(y)>>16) != h {
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	J = d + aM
	K = y & 65535
	L = K << 3
	by = int64(*(*uint8)(unsafe.Add(a, uint32(J+K+L&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = by
	cP = *(*float64)(unsafe.Add(a, uint32(J+L+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = cP
w:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bE
	Fn10157(m, b+928, b+608, 128016, 3190848)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bI = *(*int64)(unsafe.Add(a, uint32(l1)))
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bH
	Fn9870(m, b+912, b+592, b+576, b+560)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bO
	Fn9889(m, b+720, b+544, b+528)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if 1 < uint64(al+-1) {
		goto x
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+720))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) == 1 {
		goto g
	}
h:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = w
	cJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cK
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn9881(m, l0, b+16, b)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
b:
	m.G0 = b + 3040
	return
a:
	return
o:
	e = base.I32_trunc_sat_f64_u(cL)
	goto p
d:
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bw
	Fn9162(m, b+736, b+656, 245536, 3190632)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto r
e:
	Fn10017(m, 42, 97192)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	g = base.I32_trunc_sat_f64_u(cO)
	goto u
f:
	bz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bA
	Fn9162(m, b+736, b+624, 262328, 3190776)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto w
g:
	N = 0
	cQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	bR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bR == 7 {
		goto y
	}
	i = N
z:
	if i == 0 {
		j = N
		goto A
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(d+i)+6)))
	j = aS
A:
	if j == 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(d+j<<2&28)+uint32(_consts[64])))
	if int32(uint32(z)>>16) != j {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d+i)+12))
	O = d + aT
	P = z & 65535
	Q = P << 3
	bS = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bS
	cR = *(*float64)(unsafe.Add(a, uint32(O+Q+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = cR
B:
	am = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = am
	Fn10157(m, b+880, b+480, 263016, 3190992)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+888))
	if aW != 72 {
		goto C
	}
	cS = *(*float64)(unsafe.Add(a, uint32(b)+880))
	aX = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(cS))+12))
	if aX == 0 {
		goto D
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ao
	Fn10157(m, b+848, b+368, 111680, 3191064)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	R = 0
	cT = *(*float64)(unsafe.Add(a, uint32(l1)))
	bV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bV == 7 {
		goto E
	}
	k = R
F:
	if k == 0 {
		l = R
		goto G
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(d+k)+6)))
	l = aZ
G:
	if l == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(d+l<<2&28)+uint32(_consts[65])))
	if int32(uint32(A)>>16) != l {
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d+k)+12))
	S = d + a0
	T = A & 65535
	U = T << 3
	bW = int64(*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bW
	cU = *(*float64)(unsafe.Add(a, uint32(S+U+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = cU
H:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aq
	Fn10157(m, b+816, b+336, 128016, 3191208)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b4
	Fn9870(m, b+736, b+320, b+304, b+288)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
k:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = v
	co = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	Fn9881(m, l0, b+192, b+176)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ae = 0
	cZ = *(*float64)(unsafe.Add(a, uint32(l1)))
	cq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cq == 7 {
		goto I
	}
	t = ae
J:
	if t == 0 {
		u = ae
		goto K
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(d+t)+6)))
	u = bh
K:
	if u == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(d+u<<2&28)+uint32(_consts[66])))
	if int32(uint32(D)>>16) != u {
		goto l
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d+t)+12))
	af = d + bi
	ag = D & 65535
	ah = ag << 3
	cr = int64(*(*uint8)(unsafe.Add(a, uint32(af+ag+ah&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cr
	c0 = *(*float64)(unsafe.Add(a, uint32(af+ah+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = c0
L:
	az = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = az
	Fn10157(m, b+736, b+144, 263016, 3191496)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aB
	cu = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cu
	if base.I32_wrap_i64(aB) != 72 {
		goto M
	}
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+880))
	bl = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(c1))+12))
	if bl == 0 {
		goto N
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cw
	Fn10157(m, b+864, b+80, 212544, 3191568)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cA
	Fn9881(m, b+736, b+64, b+48)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto b
x:
	if al == 0 {
		goto h
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bQ
	aR = Fn10003(m, b+512)
	a = m.M
	if aR == 0 {
		goto h
	}
	goto g
y:
	i = base.I32_trunc_sat_f64_u(cQ)
	goto z
i:
	bT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bU
	Fn9162(m, b+736, b+496, 245536, 3190920)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto B
C:
	av = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = av
	Fn10157(m, b+784, b+464, 111680, 6202464)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	aa = 0
	cX = *(*float64)(unsafe.Add(a, uint32(l1)))
	ce = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ce == 7 {
		goto O
	}
	r = aa
P:
	if r == 0 {
		s = aa
		goto Q
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(d+r)+6)))
	s = bb
Q:
	if s == 0 {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+s<<2&28)+uint32(_consts[67])))
	if int32(uint32(C)>>16) != s {
		goto m
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d+r)+12))
	ab = d + bc
	ac = C & 65535
	ad = ac << 3
	cf = int64(*(*uint8)(unsafe.Add(a, uint32(ab+ac+ad&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cf
	cY = *(*float64)(unsafe.Add(a, uint32(ab+ad+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = cY
R:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ax
	Fn10157(m, b+752, b+432, 128016, 6202608)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cn
	Fn9870(m, b+736, b+416, b+400, b+384)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto k
D:
	V = 0
	cV = *(*float64)(unsafe.Add(a, uint32(l1)))
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if b5 == 7 {
		goto S
	}
	n = V
T:
	if n == 0 {
		o = V
		goto U
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(d+n)+6)))
	o = a4
U:
	if o == 0 {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(d+o<<2&28)+uint32(_consts[68])))
	if int32(uint32(B)>>16) != o {
		goto n
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d+n)+12))
	W = d + a5
	X = B & 65535
	Y = X << 3
	b6 = int64(*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = b6
	cW = *(*float64)(unsafe.Add(a, uint32(W+Y+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = cW
V:
	as = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = as
	Fn10157(m, b+848, b+256, 128016, 3191352)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	p = Fn10049(m, a8, 72)
	a = m.M
	q = d + p
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = p + 16
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ca
	Fn10109(m, p, Z, b+240)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(p)
	au = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = au
	cb = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cd
	Fn9301(m, b+736, b+224, b+208)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto k
E:
	k = base.I32_trunc_sat_f64_u(cT)
	goto F
j:
	bX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bY
	Fn9162(m, b+736, b+352, 245536, 3191136)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto H
S:
	n = base.I32_trunc_sat_f64_u(cV)
	goto T
n:
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b8
	Fn9162(m, b+736, b+272, 245536, 3191280)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto V
O:
	r = base.I32_trunc_sat_f64_u(cX)
	goto P
m:
	cg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ch
	Fn9162(m, b+736, b+448, 245536, 6202536)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto R
I:
	t = base.I32_trunc_sat_f64_u(cZ)
	goto J
l:
	cs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ct
	Fn9162(m, b+736, b+160, 245536, 3191424)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto L
M:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cE
	Fn10157(m, b+800, b+128, 212544, 6202680)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cI
	Fn9881(m, b+736, b+112, b+96)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto b
N:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cC
	Fn8734(m, b+736, b+32)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8238(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aO, b, aP, aQ, aR, c, w, x, e, aS, f, y, aT, N, O, P int32
	var aU, aV, aW, Q, g, aX, h, z, aY, R, S, T, aZ, a0, a1, U int32
	var a2, V, i, a3, j, A, a4, W, X, Y, a5, a6, a7, Z, k, a8 int32
	var l, B, a9, aa, ab, ac, ba, bb, ad, n, bc, o, C, bd, ae, af int32
	var ag, be, bf, bg, bh, bi, bj, bk, p, bl, q, D, bm, ah, ai, aj int32
	var bn, bo, ak, r, bp, s, E, bq, al, am, an, br, bs, bt, bu, ao int32
	var t, bv, u, F, bw, ap, aq, ar, bx, by, bz, bA int32
	var d, as, bB, bC, bD, bE, bF, bG, G, H, at, v, au, bH, bI, av int64
	var bJ, bK, bL, bM, bN, bO, bP, bQ, aw, ax, ay, bR, bS, bT, bU, bV int64
	var az, aA, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, aB, aC int64
	var b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, aD, aE, aF, ci, cj, ck int64
	var cl, cm, cn, co, cp, cq, cr, cs, ct, cu, I, J, aG, aH, cv, cw int64
	var cx, cy, cz, cA, cB, cC, aI, aJ, cD, cE, cF, cG, cH, cI, cJ, cK int64
	var cL, cM, K, L, aK, aL, cN, cO, cP, cQ int64
	var cR, cS, cT, aM, aN, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4 float64
	var c5, c6, c7, c8 float64
	aO = m.G0
	b = aO - 2912
	m.G0 = b
	if 33030144 <= uint32(b+864) {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aP-(b+864)) < 131073 {
		goto c
	}
	Fn8678(m, b+864)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
c:
	d = 0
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
	aR = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	w = Fn10114(m, l1, 1)
	a = m.M
	x = c + w
	cR = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(x)+8)) = cR
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(x)+16)) = uint8(as)
	if uint32(base.I32_wrap_i64(as)) < 3 {
		goto n
	}
	Fn10056(m, w)
	a = m.M
n:
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bC
	cS = *(*float64)(unsafe.Add(a, uint32(l2)))
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bD == 7 {
		goto o
	}
	e = 0
p:
	if e == 0 {
		f = aR
		goto q
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = aS
q:
	if f == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[69])))
	if int32(uint32(y)>>16) != f {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	N = c + aT
	O = y & 65535
	P = O << 3
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bE
	cT = *(*float64)(unsafe.Add(a, uint32(N+P+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = cT
r:
	G = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = G
	at = 4687665020685778944
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = at
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = v
	au = 4689030064371662848
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = H
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bH
	Fn9876(m, b+656, b+560, b+544, b+528, b+512)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if 1 < uint64(av+-1) {
		goto s
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+656))
	aN = float64(0)
	if base.F64_gt(aM, aN)|base.F64_lt(aM, aN) == 1 {
		goto e
	}
b:
	Z = 0
	cZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b4 == 7 {
		goto t
	}
	k = Z
u:
	if k == 0 {
		l = Z
		goto v
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = a8
v:
	if l == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[70])))
	if int32(uint32(B)>>16) != l {
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	aa = c + a9
	ab = B & 65535
	ac = ab << 3
	b5 = int64(*(*uint8)(unsafe.Add(a, uint32(aa+ab+ac&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = b5
	c0 = *(*float64)(unsafe.Add(a, uint32(aa+ac+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = c0
w:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aB
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b9
	Fn9881(m, b+688, b+336, b+320)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cd
	ad = 0
	c1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ce = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ce == 7 {
		goto x
	}
	n = ad
y:
	if n == 0 {
		o = ad
		goto z
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bc
z:
	if o == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[71])))
	if int32(uint32(C)>>16) != o {
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	ae = c + bd
	af = C & 65535
	ag = af << 3
	cf = int64(*(*uint8)(unsafe.Add(a, uint32(ae+af+ag&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cf
	c2 = *(*float64)(unsafe.Add(a, uint32(ae+ag+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = c2
A:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aD
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[26]))
	bh = Fn10113(m, bg+2296, w)
	a = m.M
	aF = 6
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aF
	ci = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ci
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(bh)
	cj = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aF
	cm = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ck
	Fn9870(m, b+768, b+288, b+272, b+256)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+856))
	if bj == 0 {
		goto B
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cq
	Fn9166(m, b+672, b+240, 127912, b+224, 3531768, 1)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	c3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cr == 7 {
		goto C
	}
	p = 0
D:
	if p == 0 {
		q = bf
		goto E
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bl
E:
	if q == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[72])))
	if int32(uint32(D)>>16) != q {
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	ah = c + bm
	ai = D & 65535
	aj = ai << 3
	cs = int64(*(*uint8)(unsafe.Add(a, uint32(ah+ai+aj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cs
	c4 = *(*float64)(unsafe.Add(a, uint32(ah+aj+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = c4
F:
	I = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = I
	aG = 4631952216750555136
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aG
	aH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = J
	cv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aG
	Fn9870(m, b+672, b+192, b+176, b+160)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cy
	ak = 0
	c5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cz == 7 {
		goto G
	}
	r = ak
H:
	if r == 0 {
		s = ak
		goto I
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bp
I:
	if s == 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[73])))
	if int32(uint32(E)>>16) != s {
		goto i
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	al = c + bq
	am = E & 65535
	an = am << 3
	cA = int64(*(*uint8)(unsafe.Add(a, uint32(al+am+an&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cA
	c6 = *(*float64)(unsafe.Add(a, uint32(al+an+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = c6
J:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aI
	cD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cE
	Fn9881(m, b+816, b+128, b+112)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+856))
	if bt == 0 {
		goto K
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cI
	Fn9166(m, b+800, b+96, 133880, b+80, 3531984, 1)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	ao = 0
	c7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cJ == 7 {
		goto L
	}
	t = ao
M:
	if t == 0 {
		u = ao
		goto N
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = bv
N:
	if u == 0 {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[74])))
	if int32(uint32(F)>>16) != u {
		goto j
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	ap = c + bw
	aq = F & 65535
	ar = aq << 3
	cK = int64(*(*uint8)(unsafe.Add(a, uint32(ap+aq+ar&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cK
	c8 = *(*float64)(unsafe.Add(a, uint32(ap+ar+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = c8
k:
	K = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = L
	aK = 4681734804721369088
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aK
	aL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	cN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b))) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aL
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	by = m.ExcPending
	if by == 0 {
		m.G0 = b + 2912
		return
	}
a:
	return
o:
	e = base.I32_trunc_sat_f64_u(cS)
	goto p
d:
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bG
	Fn9162(m, b+672, b+576, 244760, 3531120)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto r
e:
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bM
	Q = 0
	cU = *(*float64)(unsafe.Add(a, uint32(l2)))
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bN == 7 {
		goto O
	}
	g = Q
P:
	if g == 0 {
		h = Q
		goto Q
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aX
Q:
	if h == 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[75])))
	if int32(uint32(z)>>16) != h {
		goto l
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	R = c + aY
	S = z & 65535
	T = S << 3
	bO = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bO
	cV = *(*float64)(unsafe.Add(a, uint32(R+T+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = cV
R:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aw
	a0 = *(*int32)(unsafe.Add(a, uint32(x)))
	a1 = *(*int32)(unsafe.Add(a, uint32(c+a0)))
	U = c + a1
	cW = *(*float64)(unsafe.Add(a, uint32(U)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = cW
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(U)+1232)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ay
	bR = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bR
	Fn10157(m, b+736, b+464, 302712, 3531264)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	V = 0
	cX = *(*float64)(unsafe.Add(a, uint32(l2)))
	bS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bS == 7 {
		goto S
	}
	i = V
T:
	if i == 0 {
		j = V
		goto U
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = a3
U:
	if j == 0 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[76])))
	if int32(uint32(A)>>16) != j {
		goto m
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	W = c + a4
	X = A & 65535
	Y = X << 3
	bT = int64(*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bT
	cY = *(*float64)(unsafe.Add(a, uint32(W+Y+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = cY
V:
	az = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = az
	Fn10157(m, b+704, b+432, 262944, 3531408)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bY
	Fn9876(m, b+672, b+416, b+400, b+384, b+368)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
s:
	if av == 0 {
		goto b
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bK
	aW = Fn10003(m, b+496)
	a = m.M
	if aW == 0 {
		goto b
	}
	goto e
O:
	g = base.I32_trunc_sat_f64_u(cU)
	goto P
l:
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bQ
	Fn9162(m, b+672, b+480, 245448, 3531192)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto R
S:
	i = base.I32_trunc_sat_f64_u(cX)
	goto T
m:
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bV
	Fn9162(m, b+672, b+448, 245536, 3531336)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto V
t:
	k = base.I32_trunc_sat_f64_u(cZ)
	goto u
f:
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b7
	Fn9162(m, b+672, b+352, 244960, 3531480)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto w
x:
	n = base.I32_trunc_sat_f64_u(c1)
	goto y
g:
	cg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ch
	Fn9162(m, b+672, b+304, 307448, 3531552)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto A
K:
	Fn10017(m, 42, 96824)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn10017(m, 42, 96824)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	p = base.I32_trunc_sat_f64_u(c3)
	goto D
h:
	ct = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cu
	Fn9162(m, b+672, b+208, 268080, 3531840)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto F
G:
	r = base.I32_trunc_sat_f64_u(c5)
	goto H
i:
	cB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cC
	Fn9162(m, b+672, b+144, 290040, 3531912)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto J
L:
	t = base.I32_trunc_sat_f64_u(c7)
	goto M
j:
	cL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cM
	Fn9162(m, b+672, b+64, 245008, 3532056)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn9169(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var O, d, n, b, e, P, o, p, Q, R, q, r, S, s, t, T int32
	var U, V, u, W, X, h, Y, Z, aa, i, ab, ac, v, ad, ae, af int32
	var c, w, x, y, ag, ah, ai, z, A, aj, B, C, ak, al, am, an int32
	var ao, f, g float64
	var D, E, F, G, ap, j, H, aq, ar, as, k, I, J, K, at, l int64
	var au, av, L, N int64
	O = m.G0
	d = O - 32
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	ao = *(*float64)(unsafe.Add(a, uint32(l1)))
	b = base.I32_trunc_sat_f64_u(ao)
	e = n + b
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	if P != 0 {
		goto e
	}
	o = e + 8
	f = *(*float64)(unsafe.Add(a, uint32(l2)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	E = D + -1
	if 3 < uint64(E) {
		goto b
	}
	switch base.I32_wrap_i64(E) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto i
	}
	F = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(F) {
		goto j
	}
	G = F
k:
	j = G
f:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = H
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = H
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(Q)
	*(*int64)(unsafe.Add(a, uint32(e))) = j
	if b == 0 {
		goto a
	}
	R = 0
	q = *(*int32)(unsafe.Add(a, _consts[77]))
	if q == R {
		goto a
	}
	r = int32(uint32(b) >> 4)
	if uint32(b) < uint32(q) {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, _consts[78]))
	s = int32(uint32(b) >> 5)
	t = S + s&134217472 + s&224
	aq = *(*int64)(unsafe.Add(a, uint32(t)))
	ar = *(*int64)(unsafe.Add(a, uint32(t)+16))
	if aq&(int64(1)<<(uint(base.I64_extend_i32_u(r))%64))&(ar^-1) == 0 {
		goto m
	}
l:
	T = *(*int32)(unsafe.Add(a, _consts[79]))
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(b)>>9)))) = uint8(U)
m:
	V = *(*int32)(unsafe.Add(a, _consts[80]))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(V+r))))
	if u == 32 {
		goto a
	}
	if u == 246 {
		goto a
	}
	W = 32
	X = *(*int32)(unsafe.Add(a, _consts[81]))
	h = int32(uint32(b) >> 13)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+h))))
	switch Y + -1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
a:
	if p == 0 {
		goto e
	}
	c = p
p:
	w = n + c
	x = *(*int32)(unsafe.Add(a, uint32(w)+24))
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = 0
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(d))) = as
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = k
	y = d + 16
	g = *(*float64)(unsafe.Add(a, uint32(d)))
	I = k + -1
	if 3 < uint64(I) {
		goto c
	}
	switch base.I32_wrap_i64(I) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto q
	}
	J = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(J) {
		goto r
	}
	K = J
s:
	l = K
g:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(ah+c)+16)) = l
	if c == ag {
		goto d
	}
	ai = 0
	z = *(*int32)(unsafe.Add(a, _consts[77]))
	if z == ai {
		goto d
	}
	A = int32(uint32(c) >> 4)
	if uint32(c) < uint32(z) {
		goto t
	}
	aj = *(*int32)(unsafe.Add(a, _consts[78]))
	B = int32(uint32(c) >> 5)
	C = aj + B&134217472 + B&224
	au = *(*int64)(unsafe.Add(a, uint32(C)))
	av = *(*int64)(unsafe.Add(a, uint32(C)+16))
	if au&(int64(1)<<(uint(base.I64_extend_i32_u(A))%64))&(av^-1) == 0 {
		goto u
	}
t:
	ak = *(*int32)(unsafe.Add(a, _consts[79]))
	al = 1
	*(*uint8)(unsafe.Add(a, uint32(ak+int32(uint32(c)>>9)))) = uint8(al)
u:
	am = *(*int32)(unsafe.Add(a, _consts[80]))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am+A))))
	switch an + -246 {
	case 0, 2:
		goto d
	default:
	}
	Fn10053(m, c, 248)
	a = m.M
d:
	Fn10000(m, c)
	a = m.M
	L = 0
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(y))) = L
	if x != 0 {
		c = x
		goto p
	}
e:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	m.G0 = d + 32
	return
b:
	j = D<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto f
i:
	if base.F64_ge(f, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	ap = Fn9997(m, f)
	a = m.M
	j = ap
	goto f
j:
	G = 9221120237041090560
	goto k
h:
	af = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*uint8)(unsafe.Add(a, uint32(af+int32(uint32(b)>>4)))) = uint8(W)
	goto a
o:
	if b&8191 != 0 {
		goto a
	}
	goto h
n:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[82]))
	i = aa + h*12
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if ab&8 == Z {
		v = h
		goto w
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)+8))
	v = ac
w:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	ae = base.I32_rem_u_s(b-v<<13, ad)
	if ae == 0 {
		goto h
	}
	goto a
c:
	l = k<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto g
q:
	if base.F64_ge(g, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto c
	}
x:
	at = Fn9997(m, g)
	a = m.M
	l = at
	goto g
r:
	K = 9221120237041090560
	goto s
}
func Fn9373(m *base.Module) int32 {
	b := m.M
	var aO, a, p, aP, aQ, aR, c, o, q, r, s, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, t int32
	var u, v, w, x, y, d, bg, z, A, B, C, bh, bi, D, E, F int64
	var G, e, bj, bk, H, I, J, K, f, bl, bm, L, N, O, P, g int64
	var bn, bo, Q, R, S, T, h, bp, bq, U, V, W, X, i, br, bs int64
	var Y, Z, aa, ab, j, bt, bu, ac, ad, ae, af, k, bv, bw, ag, ah int64
	var ai, aj, l, bx, by, ak, al, am, an, n, bz, bA, ao, ap, aq, ar int64
	var bB, bC, as, at, au, av, bD, bE, aw, ax, ay, az, bF, bG, aA, aB int64
	var aC, aD, bH, bI, aE, aF, bJ, bK, bL, bM, aG, aH, bN, bO, bP, bQ int64
	var aI, aJ, bR, bS, bT, bU, aK, aL, bV, bW, bX, bY, aM, aN, bZ, b0 int64
	var b1, b2 int64
	_ = bc
	aO = m.G0
	a = aO - 1888
	m.G0 = a
	p = *(*int32)(unsafe.Add(b, _consts[83]))
	if p != 0 {
		t = p
		goto b
	}
	aP = 0
	aQ = *(*int32)(unsafe.Add(b, _consts[1]))
	aR = int32(*(*uint8)(unsafe.Add(b, _consts[84])))
	c = Fn10049(m, aR, 7)
	b = m.M
	o = aQ + c
	*(*int32)(unsafe.Add(b, uint32(o)+8)) = aP
	*(*int64)(unsafe.Add(b, uint32(o))) = 281474978283520
	q = c + 16
	r = 2147483647
	if uint32(q) < uint32(r) {
		goto c
	}
	s = r
d:
	*(*int32)(unsafe.Add(b, uint32(o)+12)) = s
	*(*int32)(unsafe.Add(b, _consts[83])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+1872)) = base.F64_convert_i32_u(c)
	u = 4676594587861516288
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = u
	v = 4681246621558636544
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = v
	w = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = w
	x = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = x
	y = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = y
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = y
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = d
	Fn9341(m, a+1808, a+1104, a+1088, a+1072, a+1056, 3)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	z = 4679167445070512128
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = z
	A = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = A
	B = 4681245522047008768
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = B
	C = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = C
	bh = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = bi
	Fn9338(m, a+1808, a+1040, a+1024, a+1008, 10)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	D = 4676596786884771840
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = D
	E = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = E
	F = 4681243323023753216
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = F
	G = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = G
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = e
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = bk
	Fn9341(m, a+1808, a+992, a+976, a+960, a+944, 3)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	H = 4677012402280071168
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = H
	I = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = I
	J = 4681243872779567104
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = J
	K = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = K
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = f
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = bm
	Fn9341(m, a+1808, a+928, a+912, a+896, a+880, 3)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	L = 4677014601303326720
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = L
	N = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = N
	O = 4681244972291194880
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = O
	P = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = P
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = g
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bo
	Fn9341(m, a+1808, a+864, a+848, a+832, a+816, 3)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Q = 4677016800326582272
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = Q
	R = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = R
	S = 4681246071802822656
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = S
	T = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = T
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = h
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = bq
	Fn9341(m, a+1808, a+800, a+784, a+768, a+752, 3)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	U = 4677018999349837824
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = U
	V = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = V
	W = 4681242223512125440
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = W
	X = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = X
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = i
	br = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = bs
	Fn9341(m, a+1808, a+736, a+720, a+704, a+688, 3)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Y = 4677021198373093376
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = Y
	Z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = Z
	aa = 4681248820581892096
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = aa
	ab = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = ab
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = j
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = bu
	Fn9341(m, a+1808, a+672, a+656, a+640, a+624, 3)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ac = 4677025596419604480
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = ac
	ad = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = ad
	ae = 4681247171314450432
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = ae
	af = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = af
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = k
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bw
	Fn9341(m, a+1808, a+608, a+592, a+576, a+560, 3)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	ag = 4677010203256815616
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = ag
	ah = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = ah
	ai = 4681244422535380992
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = ai
	aj = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = aj
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = l
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = by
	Fn9341(m, a+1808, a+544, a+528, a+512, a+496, 3)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ak = 4677023397396348928
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = ak
	al = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = al
	am = 4681249370337705984
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = am
	an = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = an
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = n
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = bA
	Fn9341(m, a+1808, a+480, a+464, a+448, a+432, 3)
	b = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ao = 4658604378607845376
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = ao
	ap = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = ap
	aq = 4681248270826078208
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = aq
	ar = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = ar
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bC
	Fn9338(m, a+1808, a+416, a+400, a+384, 10)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	as = 4676441755745255424
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = as
	at = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = at
	au = 4681242773267939328
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = au
	av = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = av
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bE
	Fn9338(m, a+1808, a+368, a+352, a+336, 10)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	aw = 4679170743605395456
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = aw
	ax = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = ax
	ay = 4681241673756311552
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = ay
	az = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = az
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bG
	Fn9338(m, a+1808, a+320, a+304, a+288, 10)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	aA = 4679172942628651008
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = aA
	aB = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = aB
	aC = 4681247721070264320
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = aC
	aD = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aD
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bI
	Fn9338(m, a+1808, a+272, a+256, a+240, 10)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	aE = 4681239474733056000
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = aE
	aF = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aF
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bK
	bL = *(*int64)(unsafe.Add(b, _consts[85]))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bL
	bM = *(*int64)(unsafe.Add(b, _consts[86]))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bM
	Fn9338(m, a+1808, a+224, a+208, a+192, 10)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	aG = 4681240574244683776
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = aG
	aH = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aH
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bO
	bP = *(*int64)(unsafe.Add(b, _consts[87]))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bP
	bQ = *(*int64)(unsafe.Add(b, _consts[88]))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bQ
	Fn9338(m, a+1808, a+176, a+160, a+144, 10)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	aI = 4681240024488869888
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = aI
	aJ = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aJ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bS
	bT = *(*int64)(unsafe.Add(b, _consts[89]))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bT
	bU = *(*int64)(unsafe.Add(b, _consts[90]))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bU
	Fn9338(m, a+1808, a+128, a+112, a+96, 10)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	aK = 4681241124000497664
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = aK
	aL = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aL
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bW
	bX = *(*int64)(unsafe.Add(b, _consts[91]))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bX
	bY = *(*int64)(unsafe.Add(b, _consts[92]))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bY
	Fn9338(m, a+1808, a+80, a+64, a+48, 10)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = 4635329916471083008
	bb = *(*int32)(unsafe.Add(b, _consts[93]))
	if bb != 0 {
		goto e
	}
	bc = Fn9372(m)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
e:
	aM = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = aM
	aN = 4680774381314506752
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = aN
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = b2
	*(*int64)(unsafe.Add(b, uint32(a))) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aM
	Fn9338(m, a+1808, a+32, a+16, a, 10)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(b, _consts[83]))
	t = bf
b:
	m.G0 = a + 1888
	return t
c:
	s = q
	goto d
a:
	return 0
}
func Fn9802(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var X, a, Y, Z, aa, ab, ac, ad, ae, af, ag, i, p, g, h, ah int32
	var ai, aj, ak, al, q, e, am, an, ao, r, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, j, aC, aD, aE, aF, s, aG int32
	var c, t, u, aH, aI, k, aJ, aK, aL, v, w, aM, aN, aO, aP, aQ int64
	var aR, aS, l, aT, aU, aV, aW, aX, aY, aZ, a0, x, y, a1, a2, n int64
	var a3, a4, a5, a6, z, a7, a8, A, a9, ba, bb, bc, B, C, bd, be int64
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, f, bp, bq, br, bs, bt int64
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, D, E, bF, F, bG int64
	var bH, bI, bJ, bK, o, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV int64
	var G, bW, bX, bY, H, I, J, K, L, bZ, b0, N, b1, b2, O, P int64
	var b3, b4, Q, R, b5, b6, b7, b8, b9, S, ca, cb, cc, cd, ce, T int64
	var cf, cg, ch, ci, cj, ck int64
	var cl, cm, cn, co, cp, d, cq, cr, cs, U, V, W, ct, cu, cv, cw float64
	var cx, cy, cz float64
	_ = ah
	X = m.G0
	a = X - 3136
	m.G0 = a
	if 33030144 <= uint32(a+1088) {
		goto h
	}
	Y = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(Y-(a+1088)) < 131073 {
		goto h
	}
	Fn8678(m, a+1088)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
h:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = c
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
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = c
	t = 195
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = t
	u = 4697522692184604672
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = u
	aH = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = u
	Fn9879(m, a+1072, a+688, a+672)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = k
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = aJ
	if k == 1 {
		goto u
	}
	if base.I32_wrap_i64(k) == 1 {
		goto i
	}
v:
	v = 1
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = v
	w = 0
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = w
	aM = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = v
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = aP
	Fn9874(m, a+1024, a+656, a+640, a+624)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
w:
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = aS
	l = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = l
	if l == 1 {
		goto x
	}
	if base.I32_wrap_i64(l) == 1 {
		goto j
	}
y:
	aT = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = aW
	Fn9877(m, a+832, a+608, a+592)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = aY
z:
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = a0
	x = 4697529495412801536
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = x
	y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = y
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = y
	Fn9879(m, a+992, a+576, a+560)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = n
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = a3
	if n == 1 {
		goto A
	}
	if base.I32_wrap_i64(n) == 1 {
		goto k
	}
B:
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	if a6 != 1 {
		goto C
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = 1
	co = *(*float64)(unsafe.Add(b, uint32(a)+992))
	*(*float64)(unsafe.Add(b, uint32(a)+1040)) = base.F64_add(co, float64(3))
D:
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = bc
	Fn9877(m, a+976, a+512, a+496)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	B = 195
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = B
	C = 4697520424441872384
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = B
	bd = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = be
	Fn9644(m, a+960, a+480, a+464)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	cp = *(*float64)(unsafe.Add(b, uint32(a)+960))
	p = base.I32_trunc_sat_f64_u(cp)
	g = i + p
	h = *(*int32)(unsafe.Add(b, uint32(a)+968))
	ah = base.B2i32(h != 72)
	d = float64(0)
E:
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1040)) = d
	if h != 72 {
		goto F
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = 1
	ai = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*float64)(unsafe.Add(b, uint32(a)+1024)) = base.F64_convert_i32_u(ai)
G:
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	if bj != 1 {
		goto l
	}
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	if bk != 1 {
		goto l
	}
	cq = *(*float64)(unsafe.Add(b, uint32(a)+1040))
	cr = *(*float64)(unsafe.Add(b, uint32(a)+1024))
	if base.F64_lt(cq, cr) != 0 {
		goto m
	}
b:
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1040)) = d
	if h != 72 {
		goto H
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = 1
	aw = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*float64)(unsafe.Add(b, uint32(a)+1024)) = base.F64_convert_i32_u(aw)
I:
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	if bQ != 1 {
		goto n
	}
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	if bR != 1 {
		goto n
	}
	ct = *(*float64)(unsafe.Add(b, uint32(a)+1040))
	cu = *(*float64)(unsafe.Add(b, uint32(a)+1024))
	if base.F64_lt(ct, cu) != 0 {
		goto o
	}
J:
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = 0
K:
	Q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = Q
	R = 1
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = R
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = b6
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = R
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+952))
	cw = *(*float64)(unsafe.Add(b, uint32(a)+944))
	Fn9874(m, a+832, a+96, a+80, a+64)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = S
	ca = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = ca
	if S != 1 {
		goto p
	}
	if b9 != 1 {
		goto p
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = 1
	cx = *(*float64)(unsafe.Add(b, uint32(a)+1040))
	*(*float64)(unsafe.Add(b, uint32(a)+1024)) = base.F64_add(cx, cw)
	s = 1
L:
	if s == 0 {
		goto q
	}
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	if cg != 1 {
		goto q
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 1
	cy = *(*float64)(unsafe.Add(b, uint32(a)+1024))
	cz = *(*float64)(unsafe.Add(b, uint32(a)+1008))
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_add(cy, cz)
c:
	m.G0 = a + 3136
	return
a:
	return
i:
	aK = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = aL
	goto w
u:
	cl = *(*float64)(unsafe.Add(b, uint32(a)+1040))
	if base.F64_ne(cl, float64(-1)) != 0 {
		goto v
	}
	goto i
j:
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = 0
	goto z
x:
	cm = *(*float64)(unsafe.Add(b, uint32(a)+1040))
	if base.F64_ne(cm, float64(-1)) != 0 {
		goto y
	}
	goto j
k:
	a4 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = a5
	goto c
A:
	cn = *(*float64)(unsafe.Add(b, uint32(a)+1040))
	if base.F64_ne(cn, float64(-1)) != 0 {
		goto B
	}
	goto k
C:
	z = 1
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = z
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = a8
	A = 4613937818241073152
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = z
	Fn9558(m, a+1040, a+544, a+528)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto D
F:
	bf = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = bg
	Fn9872(m, a+832, a+448)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = bi
	goto G
m:
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+944)) = d
	if h != 72 {
		goto M
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto r
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto r
	}
	e = base.I32_trunc_sat_f64_u(d)
N:
	if 2147483646 < uint32(e) {
		goto s
	}
	if base.F64_ne(d, base.F64_convert_i32_u(e)) != 0 {
		goto s
	}
	am = *(*int32)(unsafe.Add(b, uint32(g)))
	if uint32(am) <= uint32(e) {
		goto d
	}
	an = *(*int32)(unsafe.Add(b, uint32(g)+8))
	if uint32(an) <= uint32(e) {
		goto d
	}
	ao = *(*int32)(unsafe.Add(b, uint32(g)+4))
	f = *(*int64)(unsafe.Add(b, uint32(i+ao+e<<3)))
	if f == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(f) {
		goto O
	}
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = f
e:
	E = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = E
	bF = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = bF
	if base.I32_wrap_i64(E) != 0 {
		goto P
	}
	*(*float64)(unsafe.Add(b, uint32(a)+768)) = base.F64_convert_i32_u(p)
	F = 72
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = F
	bG = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bG
	Fn9424(m, a+912, a+304, e)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
P:
	bH = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = bI
f:
	at = *(*int32)(unsafe.Add(b, uint32(a)+936))
	if at != 72 {
		goto Q
	}
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = 1
	cs = *(*float64)(unsafe.Add(b, uint32(a)+928))
	au = *(*int32)(unsafe.Add(b, uint32(i+base.I32_trunc_sat_f64_u(cs))))
	U = base.F64_convert_i32_u(au)
	*(*float64)(unsafe.Add(b, uint32(a)+912)) = U
	W = U
R:
	if base.F64_eq(W, float64(1)) != 0 {
		goto b
	}
t:
	d = base.F64_add(d, float64(1))
	goto E
l:
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bo
	ak = Fn10149(m, a+432, a+416)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != -1 {
		goto b
	}
	goto m
d:
	D = 0
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = D
	goto e
M:
	if h&-129 != 67 {
		goto S
	}
	bt = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bw
	Fn9060(m, a+832, a+368, a+352)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = by
	goto f
r:
	if base.F64_gt(d, float64(0)) != 0 {
		goto T
	}
	q = 0
U:
	e = q
	goto N
T:
	q = -1
	goto U
s:
	bp = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bs
	Fn9878(m, a+928, a+336, a+320)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto f
O:
	if f&4398046511104 != 0 {
		r = a + 832
		*(*int64)(unsafe.Add(b, uint32(r)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(r))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+832)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto e
S:
	bz = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bC
	Fn9878(m, a+832, a+400, a+384)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = bE
	goto f
V:
	if base.I32_wrap_i64(o) != 1 {
		goto t
	}
	if base.I32_trunc_sat_f64_u(V) == 1 {
		goto b
	}
	goto t
Q:
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bK
	Fn9872(m, a+832, a+288)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = o
	bL = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = bL
	V = *(*float64)(unsafe.Add(b, uint32(a)+912))
	if o != 1 {
		goto V
	}
	W = V
	goto R
H:
	bM = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bN
	Fn9872(m, a+832, a+272)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = bP
	goto I
o:
	*(*float64)(unsafe.Add(b, uint32(a)+928)) = d
	G = 1
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = G
	bW = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bX
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = G
	bY = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bY
	Fn9877(m, a+832, a+224, a+208)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = I
	J = 4697520424441872384
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = J
	K = 195
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = H
	Fn9799(m, a+896, a+192, a+176)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(a)+904))
	if j < 6 {
		goto g
	}
	cv = *(*float64)(unsafe.Add(b, uint32(a)+896))
	if base.B2i32(j == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cv) == 0) != 0 {
		goto g
	}
	if j|128 == 195 {
		goto g
	}
	L = 195
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = L
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = b0
	N = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = L
	Fn9293(m, a+880, a+160, a+144)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
W:
	O = 195
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = O
	P = 4697520424441872384
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = O
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = b4
	Fn9233(m, a+944, a+128, a+112)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto K
n:
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bV
	ay = Fn10149(m, a+256, a+240)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != -1 {
		goto J
	}
	goto o
g:
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = b2
	goto W
p:
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ce
	Fn9558(m, a+832, a+48, a+32)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = T
	cf = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = cf
	s = base.B2i32(T == 1)
	goto L
q:
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a))) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ck
	Fn9558(m, l0, a+16, a)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto c
	goto c
}
