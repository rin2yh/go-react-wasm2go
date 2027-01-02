package p177

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p176"
	"unsafe"
)

func Fn313(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bu, b, bv, bw, aa, c, h, bx, i, F, by, ab, ac, ad, bz, ae int32
	var j, bA, k, G, bB, af, ag, ah, bC, bD, bE, bF, ai, bG, bH, bI int32
	var aj, l, bJ, n, H, bK, ak, al, am, bL, an, o, bM, p, I, bN int32
	var ao, ap, aq, bO, bP, bQ, bR, ar, bS, bT, bU, as, bV, at, q, bW int32
	var r, J, bX, au, av, aw, bY, bZ, b0, b1, b2, b3, ax, s, b4, t int32
	var K, b5, ay, az, aA, b6, b7, b8, b9, aB, u, ca, v, L, cb, aC int32
	var aD, aE, cc, cd, ce, aF, w, cf, x, N, cg, aG, aH, aI, ch, ci int32
	var aJ, y, cj, z, O, ck, aK, aL, aM, cl, cm, cn, co, cp, aN, cq int32
	var cr, cs, aO, A, ct, B, P, cu, aP, aQ, aR, cv, cw, cx int32
	var d, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, aS, aT, cI, aU, cJ int64
	var cK, aV, cL, aW, cM, cN, cO, cP, cQ, g, cR, cS, cT, cU, cV, cW int64
	var cX, cY, cZ, c0, aX, aY, aZ, c1, a0, a1, c2, c3, c4, c5, c6, a2 int64
	var c7, c8, c9, da, a3, db, e, dc, dd, de, df, Q, R, a4, C, a5 int64
	var dg, dh, a6, di, dj, dk, dl, a7, a8, dm, dn, do, dp, dq, a9, dr int64
	var ba, bb, ds, dt, bc, du, bd, dv, dw, be, dx, dy, dz, dA, dB, dC int64
	var dD, dE, S, T, bf, bg, dF, dG, dH, dI, dJ, dK, U, V, bh, D int64
	var bi, dL, dM, dN, dO, dP, dQ, bj, bk, bl, bm, dR, dS, dT, dU, bn int64
	var bo, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, W int64
	var X, bp, bq, d9, ea, br int64
	var eb, ec, ed, ee, ef, Y, eg, bs, eh, E, ei, ej, ek, el, em, Z float64
	var en, bt, eo, f, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA float64
	var eB, eC, eD float64
	_ = bV
	bu = m.G0
	b = bu - 3200
	m.G0 = b
	if 33030144 <= uint32(b+1120) {
		goto h
	}
	bv = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bv-(b+1120)) < 131073 {
		goto h
	}
	Fn8678(m, b+1120)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
h:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = d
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
	aa = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	eb = *(*float64)(unsafe.Add(a, uint32(l1)))
	cy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cy == 7 {
		goto y
	}
	h = aa
z:
	if h == 0 {
		i = aa
		goto A
	}
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = bx
A:
	if i == 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[2])))
	if int32(uint32(F)>>16) != i {
		goto i
	}
	by = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	ab = c + by
	ac = F & 65535
	ad = ac << 3
	cz = int64(*(*uint8)(unsafe.Add(a, uint32(ab+ac+ad&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = cz
	ec = *(*float64)(unsafe.Add(a, uint32(ab+ad+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = ec
B:
	cC = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cD
	ae = 0
	ed = *(*float64)(unsafe.Add(a, uint32(l1)))
	cE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cE == 7 {
		goto C
	}
	j = ae
D:
	if j == 0 {
		k = ae
		goto E
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = bA
E:
	if k == 0 {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[3])))
	if int32(uint32(G)>>16) != k {
		goto j
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	af = c + bB
	ag = G & 65535
	ah = ag << 3
	cF = int64(*(*uint8)(unsafe.Add(a, uint32(af+ag+ah&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = cF
	ee = *(*float64)(unsafe.Add(a, uint32(af+ah+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = ee
F:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aS
	Fn10157(m, b+1072, b+768, 125312, 3038424)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if cI != 1 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 1
	ef = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_add(ef, float64(1))
H:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+1112))
	if bF != 195 {
		goto b
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if cL != 1 {
		goto b
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	if base.F64_ge(Y, float64(0)) == 0 {
		goto b
	}
	eg = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	ai = c + base.I32_trunc_sat_f64_u(eg)
	bG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if base.F64_lt(Y, base.F64_convert_i32_s(bG)) == 0 {
		goto b
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(ai+base.I32_trunc_sat_f64_u(Y))+4)))
	aW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aW
	bs = base.F64_convert_i32_u(bH)
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = bs
	g = aW
	E = bs
I:
	aj = 0
	ei = *(*float64)(unsafe.Add(a, uint32(l1)))
	cR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cR == 7 {
		goto J
	}
	l = aj
K:
	if l == 0 {
		n = aj
		goto L
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = bJ
L:
	if n == 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[4])))
	if int32(uint32(H)>>16) != n {
		goto k
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	ak = c + bK
	al = H & 65535
	am = al << 3
	cS = int64(*(*uint8)(unsafe.Add(a, uint32(ak+al+am&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = cS
	ej = *(*float64)(unsafe.Add(a, uint32(ak+am+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = ej
M:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cW
	an = 0
	ek = *(*float64)(unsafe.Add(a, uint32(l1)))
	cX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cX == 7 {
		goto N
	}
	o = an
O:
	if o == 0 {
		p = an
		goto P
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = bM
P:
	if p == 0 {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[5])))
	if int32(uint32(I)>>16) != p {
		goto l
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	ao = c + bN
	ap = I & 65535
	aq = ap << 3
	cY = int64(*(*uint8)(unsafe.Add(a, uint32(ao+ap+aq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = cY
	el = *(*float64)(unsafe.Add(a, uint32(ao+aq+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = el
Q:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aX
	Fn10157(m, b+3184, b+656, 125312, 3038640)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aZ
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c1
	if aZ != 1 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 1
	em = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_add(em, float64(2))
S:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+1112))
	if bR != 195 {
		goto c
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if c6 != 1 {
		goto c
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	if base.F64_ge(Z, float64(0)) == 0 {
		goto c
	}
	en = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	ar = c + base.I32_trunc_sat_f64_u(en)
	bS = *(*int32)(unsafe.Add(a, uint32(ar)))
	if base.F64_lt(Z, base.F64_convert_i32_s(bS)) == 0 {
		goto c
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(ar+base.I32_trunc_sat_f64_u(Z))+4)))
	a2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = a2
	bt = base.F64_convert_i32_u(bT)
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = bt
	e = a2
	f = bt
T:
	if g != 1 {
		goto U
	}
	if base.F64_eq(E, float64(63)) != 0 {
		goto m
	}
	if base.F64_eq(E, float64(46)) != 0 {
		goto n
	}
d:
	aJ = 0
	ey = *(*float64)(unsafe.Add(a, uint32(l1)))
	dN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dN == 7 {
		goto V
	}
	y = aJ
W:
	if y == 0 {
		z = aJ
		goto X
	}
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = cj
X:
	if z == 0 {
		goto o
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[6])))
	if int32(uint32(O)>>16) != z {
		goto o
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	aK = c + ck
	aL = O & 65535
	aM = aL << 3
	dO = int64(*(*uint8)(unsafe.Add(a, uint32(aK+aL+aM&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = dO
	ez = *(*float64)(unsafe.Add(a, uint32(aK+aM+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = ez
Y:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bj
	Fn10157(m, b+3184, b+496, 125312, 3039144)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bl
	Fn9067(m, b+1088, b+480)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dU
	co = *(*int32)(unsafe.Add(a, uint32(b)+1096))
	if co != 4 {
		goto Z
	}
	bn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bn
	bo = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bn
	Fn9085(m, b+1024, b+464)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	aN = base.B2i32(dV == 1)
aa:
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if dW != 1 {
		goto p
	}
	if aN == 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 1
	eA = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	eB = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_add(eA, eB)
ab:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+1064))
	if cr == 0 {
		goto ac
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d4
	Fn9166(m, b+3184, b+416, 125312, b+400, 3039216, 1)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	aO = 0
	eC = *(*float64)(unsafe.Add(a, uint32(l1)))
	d5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if d5 == 7 {
		goto ad
	}
	A = aO
ae:
	if A == 0 {
		B = aO
		goto af
	}
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = ct
af:
	if B == 0 {
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[7])))
	if int32(uint32(P)>>16) != B {
		goto q
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	aP = c + cu
	aQ = P & 65535
	aR = aQ << 3
	d6 = int64(*(*uint8)(unsafe.Add(a, uint32(aP+aQ+aR&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = d6
	eD = *(*float64)(unsafe.Add(a, uint32(aP+aR+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = eD
r:
	W = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = W
	bp = 4625478292286210048
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bp
	bq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = X
	d9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bp
	Fn9870(m, b+3184, b+368, b+352, b+336)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
e:
	br = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = br
	*(*int64)(unsafe.Add(a, uint32(l0))) = br
	m.G0 = b + 3200
	return
a:
	return
y:
	h = base.I32_trunc_sat_f64_u(eb)
	goto z
i:
	cA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cB
	Fn9162(m, b+3184, b+800, 45304, 3038280)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto B
C:
	j = base.I32_trunc_sat_f64_u(ed)
	goto D
j:
	cG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cH
	Fn9162(m, b+3184, b+784, 245536, 3038352)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto F
G:
	aU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aU
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cK
	aV = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aU
	Fn9558(m, b+1056, b+752, b+736)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto H
b:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cP
	Fn9869(m, b+1040, b+720, b+704)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	eh = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	g = cQ
	E = eh
	goto I
J:
	l = base.I32_trunc_sat_f64_u(ei)
	goto K
k:
	cT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cU
	Fn9162(m, b+3184, b+688, 45304, 3038496)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto M
N:
	o = base.I32_trunc_sat_f64_u(ek)
	goto O
l:
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c0
	Fn9162(m, b+3184, b+672, 245536, 3038568)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto Q
R:
	a0 = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = a0
	a1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = a1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a1
	Fn9558(m, b+3184, b+640, b+624)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = c5
	goto S
c:
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = da
	Fn9869(m, b+3184, b+608, b+592)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = a3
	db = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = db
	eo = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	e = a3
	f = eo
	goto T
ac:
	Fn10017(m, 42, 96824)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aF = 0
	ew = *(*float64)(unsafe.Add(a, uint32(l1)))
	dH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dH == 7 {
		goto ag
	}
	w = aF
ah:
	if w == 0 {
		x = aF
		goto ai
	}
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = cf
ai:
	if x == 0 {
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[8])))
	if int32(uint32(N)>>16) != x {
		goto s
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	aG = c + cg
	aH = N & 65535
	aI = aH << 3
	dI = int64(*(*uint8)(unsafe.Add(a, uint32(aG+aH+aI&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = dI
	ex = *(*float64)(unsafe.Add(a, uint32(aG+aI+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = ex
aj:
	U = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = U
	bh = 4630826316843712512
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bh
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = D
	bi = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = V
	dL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bi
	Fn9876(m, b+3184, b+128, b+112, b+96, b+80)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto e
n:
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = 4631952216750555136
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = e
	a6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = a6
	if e != a6 {
		goto ak
	}
	if base.F64_ge(f, float64(48)) == 0 {
		goto g
	}
	if base.F64_le(f, float64(57)) != 0 {
		goto d
	}
g:
	ax = 0
	er = *(*float64)(unsafe.Add(a, uint32(l1)))
	dn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dn == 7 {
		goto al
	}
	s = ax
am:
	if s == 0 {
		t = ax
		goto an
	}
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = b4
an:
	if t == 0 {
		goto t
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[9])))
	if int32(uint32(K)>>16) != t {
		goto t
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	ay = c + b5
	az = K & 65535
	aA = az << 3
	do = int64(*(*uint8)(unsafe.Add(a, uint32(ay+az+aA&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = do
	es = *(*float64)(unsafe.Add(a, uint32(ay+aA+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = es
ao:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = a9
	dr = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dr
	if base.I32_wrap_i64(a9) == 0 {
		goto ap
	}
	ba = 4683347788279316480
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ba
	bb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bb
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bb
	Fn9303(m, b+3184, b+304, b+288, 1558171334)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bc
	du = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = du
	if bc != 1 {
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
	et = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_add(et, float64(2))
ar:
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dA
	Fn9166(m, b+1088, b+240, 125312, b+224, 3038928, 1)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aB = 0
	eu = *(*float64)(unsafe.Add(a, uint32(l1)))
	dB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dB == 7 {
		goto as
	}
	u = aB
at:
	if u == 0 {
		v = aB
		goto au
	}
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = ca
au:
	if v == 0 {
		goto u
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[10])))
	if int32(uint32(L)>>16) != v {
		goto u
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	aC = c + cb
	aD = L & 65535
	aE = aD << 3
	dC = int64(*(*uint8)(unsafe.Add(a, uint32(aC+aD+aE&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = dC
	ev = *(*float64)(unsafe.Add(a, uint32(aC+aE+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = ev
av:
	S = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = S
	bf = 4625759767262920704
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bf
	bg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = T
	dF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bf
	Fn9870(m, b+3184, b+192, b+176, b+160)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto e
v:
	if base.I32_wrap_i64(g) != 1 {
		goto d
	}
	if as != 46 {
		goto d
	}
	goto n
m:
	if e != 1 {
		goto aw
	}
	if base.F64_eq(f, float64(61)) != 0 {
		goto w
	}
	goto f
U:
	as = base.I32_trunc_sat_f64_u(E)
	bV = base.B2i32(base.I32_wrap_i64(g) != 1)
	if base.I32_wrap_i64(g) != 1 {
		goto v
	}
	if as != 63 {
		goto v
	}
	goto m
w:
	at = 0
	ep = *(*float64)(unsafe.Add(a, uint32(l1)))
	dc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dc == 7 {
		goto ax
	}
	q = at
ay:
	if q == 0 {
		r = at
		goto az
	}
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = bW
az:
	if r == 0 {
		goto x
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[11])))
	if int32(uint32(J)>>16) != r {
		goto x
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	au = c + bX
	av = J & 65535
	aw = av << 3
	dd = int64(*(*uint8)(unsafe.Add(a, uint32(au+av+aw&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = dd
	eq = *(*float64)(unsafe.Add(a, uint32(au+aw+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = eq
aA:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = Q
	a4 = 4629137466983448576
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = a4
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = C
	a5 = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	dg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(b))) = a5
	Fn9876(m, b+3184, b+48, b+32, b+16, b)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto e
aw:
	if base.I32_wrap_i64(e) != 1 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(f) != 61 {
		goto f
	}
	goto w
ax:
	q = base.I32_trunc_sat_f64_u(ep)
	goto ay
x:
	de = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = df
	Fn9162(m, b+3184, b+64, 265416, 3038712)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto aA
ak:
	di = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dl
	b0 = Fn10149(m, b+576, b+560)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if 2 <= uint32(b0) {
		goto g
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	a7 = 4633218854145753088
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a7
	a8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = a7
	dm = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dm
	b2 = Fn10149(m, b+544, b+528)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 < 1 {
		goto d
	}
	goto g
al:
	s = base.I32_trunc_sat_f64_u(er)
	goto am
t:
	dp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dq
	Fn9162(m, b+3184, b+320, 245536, 3038856)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto ao
ap:
	Fn10017(m, 42, 96824)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	bd = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bd
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dw
	be = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bd
	Fn9558(m, b+880, b+272, b+256)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto ar
as:
	u = base.I32_trunc_sat_f64_u(eu)
	goto at
u:
	dD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dE
	Fn9162(m, b+3184, b+208, 264992, 3039000)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto av
ag:
	w = base.I32_trunc_sat_f64_u(ew)
	goto ah
s:
	dJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dK
	Fn9162(m, b+3184, b+144, 265416, 3038784)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto aj
V:
	y = base.I32_trunc_sat_f64_u(ey)
	goto W
o:
	dP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dQ
	Fn9162(m, b+3184, b+512, 245536, 3039072)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto Y
Z:
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = 4607182418800017408
	aN = 1
	goto aa
p:
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d0
	Fn9558(m, b+1008, b+448, b+432)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto ab
ad:
	A = base.I32_trunc_sat_f64_u(eC)
	goto ae
q:
	d7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d8
	Fn9162(m, b+3184, b+384, 264992, 3039288)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto r
	goto r
}
func Fn1295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bo, b, bp, bq, br, bs, d, ak, C, al, t, Q, am, bt, bu, an int32
	var bv, bw, bx, by, u, bz, ao, g, ap, R, bA, bB, bC, aq, bD, bE int32
	var bF, bG, bH, ar, h, as, S, bI, bJ, bK, at, bL, bM, bN, bO, au int32
	var av, i, aw, T, bP, bQ, bR, ax, bS, bT, bU, bV, bW, bX, U, bY int32
	var ay, D, bZ, b0, b1, az, E, aA, aB, V, b2, b3, v, aC, aD, b4 int32
	var b5, b6, aE, aF, aG, aH, aI, b7, aJ, aK, b8, b9, ca, cb, aL, aM int32
	var j, aN, W, cc, cd, ce, aO, cf, cg, ch, ci, X, cj, aP, F, ck int32
	var cl, cm, aQ, G, aR, aS, Y, cn, co, w, aT, aU, cp, cq, cr, aV int32
	var aW, aX, aY, aZ, cs, a0, a1, ct, cu, a2, a3, cv, cw int32
	var e, cx, cy, k, cz, Z, a4, cA, cB, f, cC, cD, cE, cF, cG, cH int64
	var H, l, cI, aa, a5, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT int64
	var cU, cV, cW, I, cX, cY, n, cZ, ab, a6, c0, c1, c2, c3, c4, c5 int64
	var c6, c7, c8, c9, da, db, dc, dd, ac, o, de, ad, a7, df, dg, dh int64
	var di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, s, a8, dt, du, dv int64
	var dw, dx, dy, a9, dz, dA, dB, dC, dD, dE, dF, dG, dH, J, dI, dJ int64
	var dK, dL, dM, dN, dO, dP, K, dQ, dR, dS, dT, dU, dV, dW, dX, dY int64
	var dZ, d0, d1, d2, x, d3, d4, d5, L, p, d6, ae, ba, d7, d8, d9 int64
	var ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, y, bb, el, em, en int64
	var eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD int64
	var eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT int64
	var eU, bc int64
	var eV, eW, bd, eX, c, eY, eZ, be, e0, af, ag, bf, e1, e2, bg, e3 float64
	var ah, e4, e5, bh, e6, N, O, bi, e7, z, e8, e9, q, A, fa, fb float64
	var bj, ai, bk, fc, fd, P, fe, ff, bl, fg, B, fh, fi, r, fj, fk float64
	var bm, aj, bn float64
	_ = bz
	bo = m.G0
	b = bo - 3232
	m.G0 = b
	if 33030144 <= uint32(b+1168) {
		goto v
	}
	bp = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bp-(b+1168)) < 131073 {
		goto v
	}
	Fn8678(m, b+1168)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
v:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = e
	cx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cy
	Fn9551(m, b+3216, b+960)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	eV = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	ak = base.I32_trunc_sat_f64_u(eV)
	C = d + ak
	al = *(*int32)(unsafe.Add(a, uint32(C)))
	if al < 1 {
		goto w
	}
	t = bs
	Q = d
	am = al
R:
	if uint32(am) <= uint32(t) {
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(bt) <= uint32(t) {
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(C)+4))
	k = *(*int64)(unsafe.Add(a, uint32(Q+bu)))
	if k == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(k) {
		goto S
	}
	c = base.F64_reinterpret_i64(k)
	f = 1
x:
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = f
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cC
	bw = Fn10129(m, b+928, 484624, 10)
	a = m.M
	if bw != 0 {
		goto m
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cE
	bx = Fn10129(m, b+912, 484640, 13)
	a = m.M
	if bx != 0 {
		goto m
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cG
	by = Fn10129(m, b+896, 484664, 11)
	a = m.M
	if by != 0 {
		goto m
	}
	cH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	L = cH
n:
	aL = base.I32_wrap_i64(L)
	if aL != 72 {
		goto T
	}
	if f != 1 {
		goto o
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto y
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto y
	}
	j = base.I32_trunc_sat_f64_u(c)
U:
	if 2147483646 < uint32(j) {
		goto z
	}
	if base.F64_ne(c, base.F64_convert_i32_u(j)) != 0 {
		goto z
	}
	fe = *(*float64)(unsafe.Add(a, uint32(l5)))
	aN = base.I32_trunc_sat_f64_u(fe)
	W = d + aN
	cc = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(cc) <= uint32(j) {
		goto d
	}
	cd = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if uint32(cd) <= uint32(j) {
		goto d
	}
	ce = *(*int32)(unsafe.Add(a, uint32(W)+4))
	p = *(*int64)(unsafe.Add(a, uint32(d+ce+j<<3)))
	if p == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(p) {
		goto V
	}
	y = 1
	B = base.F64_reinterpret_i64(p)
A:
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = y
	if base.I32_wrap_i64(y) != 0 {
		goto W
	}
	if base.I32_trunc_sat_f64_u(B) == 0 {
		goto b
	}
W:
	bb = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if base.I32_wrap_i64(f) != 1 {
		goto X
	}
	X = base.I32_wrap_i64(bb)
	if X == 72 {
		goto Y
	}
	if X == 81 {
		goto Z
	}
	if X != 0 {
		goto aa
	}
	Fn10017(m, 42, 96824)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
ab:
	Fn10017(m, 42, 96824)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	cv = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cv == 0 {
		goto ac
	}
	eT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eU
ad:
	m.G0 = b + 3232
	return
c:
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(ak)
	a4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = a4
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cA
	Fn9424(m, b+3216, b+944, t)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	eX = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	c = eX
	f = cB
	goto x
S:
	if k&4398046511104 == 0 {
		goto ae
	}
	an = b + 3216
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(an))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
	cz = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	eW = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	bd = eW
	Z = cz
af:
	if base.I32_wrap_i64(Z) != 0 {
		c = bd
		f = Z
		goto x
	}
	goto c
ae:
	bd = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	Z = int64(uint64(k)>>43) & 255
	goto af
b:
	a2 = t + 1
	a3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if a2 < a3 {
		t = a2
		Q = Q + 8
		am = a3
		goto R
	}
	goto w
m:
	H = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	u = base.I32_wrap_i64(H)
	bz = base.B2i32(u != 72)
	if u != 72 {
		goto ag
	}
	if f != 1 {
		goto p
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto B
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto B
	}
	g = base.I32_trunc_sat_f64_u(c)
ah:
	if 2147483646 < uint32(g) {
		goto C
	}
	if base.F64_ne(c, base.F64_convert_i32_u(g)) != 0 {
		goto C
	}
	eY = *(*float64)(unsafe.Add(a, uint32(l5)))
	ap = base.I32_trunc_sat_f64_u(eY)
	R = d + ap
	bA = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(bA) <= uint32(g) {
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if uint32(bB) <= uint32(g) {
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(R)+4))
	l = *(*int64)(unsafe.Add(a, uint32(d+bC+g<<3)))
	if l == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(l) {
		goto ai
	}
	ag = base.F64_reinterpret_i64(l)
aj:
	bf = float64(0)
	if base.F64_gt(ag, bf)|base.F64_lt(ag, bf) != 1 {
		L = H
		goto n
	}
ak:
	if u != 72 {
		goto al
	}
	if f != 1 {
		goto q
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto D
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto D
	}
	h = base.I32_trunc_sat_f64_u(c)
am:
	if 2147483646 < uint32(h) {
		goto E
	}
	if base.F64_ne(c, base.F64_convert_i32_u(h)) != 0 {
		goto E
	}
	e1 = *(*float64)(unsafe.Add(a, uint32(l5)))
	as = base.I32_trunc_sat_f64_u(e1)
	S = d + as
	bI = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(bI) <= uint32(h) {
		goto f
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if uint32(bJ) <= uint32(h) {
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, uint32(S)+4))
	n = *(*int64)(unsafe.Add(a, uint32(d+bK+h<<3)))
	if n == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(n) {
		goto an
	}
	ac = 1
	ah = base.F64_reinterpret_i64(n)
F:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = ah
	au = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if au != 72 {
		goto ao
	}
	if f != 1 {
		goto r
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto G
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto G
	}
	i = base.I32_trunc_sat_f64_u(c)
ap:
	if 2147483646 < uint32(i) {
		goto H
	}
	if base.F64_ne(c, base.F64_convert_i32_u(i)) != 0 {
		goto H
	}
	e4 = *(*float64)(unsafe.Add(a, uint32(l4)))
	aw = base.I32_trunc_sat_f64_u(e4)
	T = d + aw
	bP = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(bP) <= uint32(i) {
		goto g
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if uint32(bQ) <= uint32(i) {
		goto g
	}
	bR = *(*int32)(unsafe.Add(a, uint32(T)+4))
	o = *(*int64)(unsafe.Add(a, uint32(d+bR+i<<3)))
	if o == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(o) {
		goto aq
	}
	O = base.F64_reinterpret_i64(o)
	a8 = 1
ar:
	bi = float64(0)
	if base.F64_gt(O, bi)|base.F64_lt(O, bi) != 1 {
		goto s
	}
	P = O
	x = a8
t:
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = x
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d5
	Fn1296(m, b+3216, b+320, b+304)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto b
as:
	if I == 0 {
		L = H
		goto n
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cY
	bH = Fn10003(m, b+768)
	a = m.M
	if bH == 0 {
		L = H
		goto n
	}
	goto ak
I:
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = I
	if 1 < uint64(I+-1) {
		goto as
	}
	ag = af
	goto aj
h:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	e0 = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	I = cW
	af = e0
	goto I
p:
	cS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cV
	Fn9878(m, b+3216, b+848, b+832)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto h
ag:
	if u&-129 != 67 {
		goto p
	}
	if f != 1 {
		goto p
	}
	cO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cR
	Fn9060(m, b+3216, b+880, b+864)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto h
B:
	if base.F64_gt(c, float64(0)) != 0 {
		goto at
	}
	ao = 0
au:
	g = ao
	goto ah
at:
	ao = -1
	goto au
C:
	cK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cN
	Fn9878(m, b+3216, b+816, b+800)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto h
e:
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(ap)
	a5 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = a5
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cJ
	Fn9424(m, b+3216, b+784, g)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto h
ai:
	if l&4398046511104 == 0 {
		goto av
	}
	aq = b + 3216
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aq))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
	cI = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	eZ = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	aa = cI
	be = eZ
aw:
	if base.I32_wrap_i64(aa) != 0 {
		I = aa
		af = be
		goto I
	}
	goto e
av:
	aa = int64(uint64(l)>>43) & 255
	be = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto aw
i:
	dd = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	e3 = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	ac = dd
	ah = e3
	goto F
q:
	c9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dc
	Fn9878(m, b+3216, b+720, b+704)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto i
al:
	if u&-129 != 67 {
		goto q
	}
	if f != 1 {
		goto q
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c8
	Fn9060(m, b+3216, b+752, b+736)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto i
D:
	if base.F64_gt(c, float64(0)) != 0 {
		goto ax
	}
	ar = 0
ay:
	h = ar
	goto am
ax:
	ar = -1
	goto ay
E:
	c1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c4
	Fn9878(m, b+3216, b+688, b+672)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto i
f:
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(as)
	a6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a6
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c0
	Fn9424(m, b+3216, b+656, h)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto i
an:
	if n&4398046511104 == 0 {
		goto az
	}
	at = b + 3216
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(at))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	e2 = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	ab = cZ
	bg = e2
aA:
	if base.I32_wrap_i64(ab) != 0 {
		ac = ab
		ah = bg
		goto F
	}
	goto f
az:
	ab = int64(uint64(n)>>43) & 255
	bg = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto aA
aB:
	Fn10017(m, 42, 96824)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dy
	Fn9120(m, b+1072, 2)
	a = m.M
	a9 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1112)))
	bX = *(*int32)(unsafe.Add(a, uint32(b)+1096))
	if bX != 1 {
		goto aC
	}
	U = base.I32_wrap_i64(a9)
	if U == 72 {
		goto aD
	}
	if U == 81 {
		goto aE
	}
	if U != 0 {
		goto aF
	}
	Fn10017(m, 42, 96824)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	if s == 0 {
		goto s
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = du
	bW = Fn10003(m, b+528)
	a = m.M
	if bW != 0 {
		P = N
		x = s
		goto t
	}
	goto s
J:
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = s
	if 1 < uint64(s+-1) {
		goto aG
	}
	O = N
	a8 = s
	goto ar
j:
	ds = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	e6 = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	N = e6
	s = ds
	goto J
r:
	do = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dr
	Fn9878(m, b+3216, b+608, b+592)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto j
ao:
	if au&-129 != 67 {
		goto r
	}
	if f != 1 {
		goto r
	}
	dk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dn
	Fn9060(m, b+3216, b+640, b+624)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto j
G:
	if base.F64_gt(c, float64(0)) != 0 {
		goto aH
	}
	av = 0
aI:
	i = av
	goto ap
aH:
	av = -1
	goto aI
H:
	dg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dj
	Fn9878(m, b+3216, b+576, b+560)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto j
g:
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(aw)
	a7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a7
	df = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = df
	Fn9424(m, b+3216, b+544, i)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto j
aq:
	if o&4398046511104 == 0 {
		goto aJ
	}
	ax = b + 3216
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ax))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
	de = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	e5 = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	bh = e5
	ad = de
aK:
	if base.I32_wrap_i64(ad) != 0 {
		N = bh
		s = ad
		goto J
	}
	goto g
aJ:
	bh = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	ad = int64(uint64(o)>>43) & 255
	goto aK
u:
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	fd = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	P = fd
	x = d2
	goto t
aC:
	if a9 == 0 {
		goto aB
	}
	dW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d1
	Fn9292(m, b+3216, b+512, b+496, b+480)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto u
aF:
	dQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dV
	Fn9292(m, b+3216, b+368, b+352, b+336)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto u
k:
	fc = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	P = fc
	x = K
	goto t
aE:
	J = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if J != 1 {
		goto aL
	}
	e8 = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	q = e8
aM:
	A = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	if base.F64_gt(A, float64(-1)) == 0 {
		goto K
	}
	if base.F64_lt(A, float64(4.294967296e+09)) == 0 {
		goto K
	}
	E = base.I32_trunc_sat_f64_u(A)
aN:
	if base.F64_ne(A, base.F64_convert_i32_u(E)) != 0 {
		K = J
		goto k
	}
	fa = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	aA = d + base.I32_trunc_sat_f64_u(fa)
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if aB != -1 {
		aI = aB
		goto aO
	}
	dM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dN
	V = b + 448
	b2 = 0
	b3 = m.G0
	v = b3 - 16
	m.G0 = v
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	fb = *(*float64)(unsafe.Add(a, uint32(V)))
	aD = aC + base.I32_trunc_sat_f64_u(fb)
	b4 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(b4-b5+aC)))
	if b6&2147483647 == 2147483646 {
		aH = b2
		goto aP
	}
	dO = *(*int64)(unsafe.Add(a, uint32(V)+8))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(v))) = dP
	aE = Fn9061(m, v)
	a = m.M
	aF = 0
	if aF < aE {
		goto aQ
	}
	aG = aF
aR:
	aH = aG
aP:
	m.G0 = v + 16
	aI = aH
aO:
	if uint32(aI) <= uint32(E) {
		K = J
		goto k
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto aS
	}
	aK = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
aT:
	*(*uint8)(unsafe.Add(a, uint32(d+b7+E)+4)) = uint8(aK)
	K = J
	goto k
aD:
	e7 = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	z = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	if base.F64_gt(z, float64(-1)) == 0 {
		goto L
	}
	if base.F64_lt(z, float64(4.294967296e+09)) == 0 {
		goto L
	}
	D = base.I32_trunc_sat_f64_u(z)
aU:
	if 2147483646 < uint32(D) {
		goto M
	}
	if base.F64_ne(z, base.F64_convert_i32_u(D)) != 0 {
		goto M
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dA
	Fn10112(m, base.I32_trunc_sat_f64_u(e7), D, b+384)
	a = m.M
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	K = dB
	goto k
L:
	if base.F64_gt(z, float64(0)) != 0 {
		goto aV
	}
	ay = 0
aW:
	D = ay
	goto aU
aV:
	ay = -1
	goto aW
M:
	dC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dH
	Fn9292(m, b+3216, b+432, b+416, b+400)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto u
aL:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	if b0 != 1 {
		goto aX
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = dJ
aY:
	e9 = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	q = e9
	goto aM
aX:
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dL
	Fn9062(m, b+3216, b+464)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto aY
K:
	if base.F64_gt(A, float64(0)) != 0 {
		goto aZ
	}
	az = 0
a0:
	E = az
	goto aN
aZ:
	az = -1
	goto a0
aQ:
	aG = aE
	goto aR
aS:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		aJ = 0
		goto a1
	}
	bj = float64(4.294967296e+09)
	ai = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), bj)), q)
	if base.F64_lt(ai, float64(0)) != 0 {
		goto a2
	}
	bk = ai
a3:
	aJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bk))
a1:
	aK = aJ
	goto aT
a2:
	bk = base.F64_add(ai, bj)
	goto a3
l:
	ek = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	fg = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	y = ek
	B = fg
	goto A
o:
	eg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ej
	Fn9878(m, b+3216, b+256, b+240)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto l
T:
	if aL&-129 != 67 {
		goto o
	}
	if f != 1 {
		goto o
	}
	ec = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ef
	Fn9060(m, b+3216, b+288, b+272)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto l
y:
	if base.F64_gt(c, float64(0)) != 0 {
		goto a4
	}
	aM = 0
a5:
	j = aM
	goto U
a4:
	aM = -1
	goto a5
z:
	d8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eb
	Fn9878(m, b+3216, b+224, b+208)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto l
d:
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(aN)
	ba = 72
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ba
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d7
	Fn9424(m, b+3216, b+192, j)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto l
V:
	if p&4398046511104 == 0 {
		goto a6
	}
	aO = b + 3216
	*(*int64)(unsafe.Add(a, uint32(aO)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aO))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	ff = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	ae = d6
	bl = ff
a7:
	if base.I32_wrap_i64(ae) != 0 {
		y = ae
		B = bl
		goto A
	}
	goto d
a6:
	ae = int64(uint64(p)>>43) & 255
	bl = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto a7
X:
	if bb == 0 {
		goto ab
	}
	eN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eS
	Fn9292(m, b+3216, b+176, b+160, b+144)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto b
aa:
	eH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b))) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eM
	Fn9292(m, b+1104, b+32, b+16, b)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto b
Z:
	if y == 1 {
		r = B
		goto a8
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b)+1064))
	if cl != 1 {
		goto a9
	}
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = ey
ba:
	fi = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	r = fi
a8:
	if base.F64_gt(c, float64(-1)) == 0 {
		goto N
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto N
	}
	G = base.I32_trunc_sat_f64_u(c)
bb:
	if base.F64_ne(c, base.F64_convert_i32_u(G)) != 0 {
		goto O
	}
	fj = *(*float64)(unsafe.Add(a, uint32(l4)))
	aR = d + base.I32_trunc_sat_f64_u(fj)
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if aS != -1 {
		aZ = aS
		goto bc
	}
	eB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eC
	Y = b + 112
	cn = 0
	co = m.G0
	w = co - 16
	m.G0 = w
	aT = *(*int32)(unsafe.Add(a, _consts[0]))
	fk = *(*float64)(unsafe.Add(a, uint32(Y)))
	aU = aT + base.I32_trunc_sat_f64_u(fk)
	cp = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(cp-cq+aT)))
	if cr&2147483647 == 2147483646 {
		aY = cn
		goto bd
	}
	eD = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(w))) = eE
	aV = Fn9061(m, w)
	a = m.M
	aW = 0
	if aW < aV {
		goto be
	}
	aX = aW
bf:
	aY = aX
bd:
	m.G0 = w + 16
	aZ = aY
bc:
	if uint32(aZ) <= uint32(G) {
		goto O
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) == 0 {
		goto bg
	}
	a1 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
bh:
	*(*uint8)(unsafe.Add(a, uint32(d+cs+G)+4)) = uint8(a1)
O:
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = eG
	goto b
Y:
	fh = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_gt(c, float64(-1)) == 0 {
		goto P
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto P
	}
	F = base.I32_trunc_sat_f64_u(c)
bi:
	if 2147483646 < uint32(F) {
		goto Q
	}
	if base.F64_ne(c, base.F64_convert_i32_u(F)) != 0 {
		goto Q
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = em
	Fn10112(m, base.I32_trunc_sat_f64_u(fh), F, b+48)
	a = m.M
	en = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = eo
bj:
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ew
	goto b
P:
	if base.F64_gt(c, float64(0)) != 0 {
		goto bk
	}
	aP = 0
bl:
	F = aP
	goto bi
bk:
	aP = -1
	goto bl
Q:
	ep = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eu
	Fn9292(m, b+1088, b+96, b+80, b+64)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto bj
a9:
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eA
	Fn9062(m, b+3216, b+128)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto ba
N:
	if base.F64_gt(c, float64(0)) != 0 {
		goto bm
	}
	aQ = 0
bn:
	G = aQ
	goto bb
bm:
	aQ = -1
	goto bn
be:
	aX = aV
	goto bf
bg:
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		a0 = 0
		goto bo
	}
	bm = float64(4.294967296e+09)
	aj = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), bm)), r)
	if base.F64_lt(aj, float64(0)) != 0 {
		goto bp
	}
	bn = aj
bq:
	a0 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bn))
bo:
	a1 = a0
	goto bh
bp:
	bn = base.F64_add(aj, bm)
	goto bq
ac:
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bc
	*(*int64)(unsafe.Add(a, uint32(l0))) = bc
	goto ad
}
func Fn1711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Y, b, Z, aa, n, o, ab, e, i, ac, c, p, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int32
	var q, ax, ay, az, aA, r, aB, aC, aD, aE, aF, aG, aH int32
	var d, aI, aJ, aK, s, aL, aM, aN, aO, aP, aQ, aR, aS, t, aT, aU int64
	var aV, aW, aX, aY, aZ, a0, u, v, w, a1, j, x, y, z, A, a2 int64
	var k, B, C, D, E, a3, l, F, G, a4, a5, a6, a7, a8, a9, ba int64
	var bb, H, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp int64
	var bq, br, I, bs, bt, bu, J, K, L, bv, bw, bx, by, bz, bA, bB int64
	var bC, N, O, P, bD, bE, bF, bG, bH, bI, bJ, Q, R, S, bK, bL int64
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, T int64
	var bW, f, bX, U, V, g, h, W, X, bY, bZ, b0, b1, b2, b3 float64
	Y = m.G0
	b = Y - 2752
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Z-(b+704)) < 131073 {
		goto f
	}
	Fn8678(m, b+704)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 37
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	o = n + l1
	bW = *(*float64)(unsafe.Add(a, uint32(o)+24))
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(o)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aK
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = bW
	f = *(*float64)(unsafe.Add(a, uint32(l3)))
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aM
	Fn10157(m, b+640, b+448, 151160, 4353288)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aO
	e = b + 576
	i = b + 432
	ac = m.G0
	c = ac - 48
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if p == 6 {
		goto p
	}
	if p != 33 {
		goto q
	}
	aP = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aQ
	Fn8721(m, c+32, c+16)
	a = m.M
	aR = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = aS
	Fn8779(m, e, c)
	a = m.M
g:
	m.G0 = c + 48
	t = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(t+-1) {
		goto r
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+576))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) == 1 {
		goto h
	}
i:
	Fn10017(m, 42, 243456)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
p:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	bX = *(*float64)(unsafe.Add(a, uint32(i)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+base.I32_trunc_sat_f64_u(bX))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[12]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(af)>>4) & 1)
	goto g
q:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto g
h:
	Fn9120(m, b+624, 4)
	a = m.M
	aV = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aW
	Fn10157(m, b+608, b+400, 376, 4353360)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a0
	Fn9306(m, b+560, b+384, b+368)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	u = s + -1
	if 3 < uint64(u) {
		goto b
	}
	switch base.I32_wrap_i64(u) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto s
	}
	v = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(v) {
		goto t
	}
	w = v
u:
	j = w
j:
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = j
	g = *(*float64)(unsafe.Add(a, uint32(b)+640))
	x = *(*int64)(unsafe.Add(a, uint32(b)+648))
	y = x + -1
	if 3 < uint64(y) {
		goto c
	}
	switch base.I32_wrap_i64(y) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto v
	}
	z = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(z) {
		goto w
	}
	A = z
x:
	k = A
k:
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = -2190227162529792
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = k
	h = *(*float64)(unsafe.Add(a, uint32(l2)))
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	C = B + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto y
	}
	D = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(D) {
		goto z
	}
	E = D
A:
	l = E
l:
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = l
	F = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = G
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = G
	Fn9895(m, b+592, b+352, b+336, b+320, 4, b+528)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if ak == 0 {
		goto B
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a9
	Fn9166(m, b+560, b+304, 151160, b+288, 4353432, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bb
	Fn10157(m, b+688, b+272, 487888, 4353504)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(H+-1) {
		goto C
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+688))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) != 1 {
		goto e
	}
m:
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ar != 72 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 1
	bY = *(*float64)(unsafe.Add(a, uint32(l2)))
	as = *(*int32)(unsafe.Add(a, uint32(n+base.I32_trunc_sat_f64_u(bY))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(as)
E:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bp
	Fn9067(m, b+560, b+176)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = br
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = I
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bs
	if base.I32_wrap_i64(I) != 72 {
		goto F
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bu
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+656))
	av = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if av != 4 {
		goto G
	}
	J = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = J
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	Fn9085(m, b+560, b+80)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = L
	bv = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bv
	q = base.B2i32(L == 1)
H:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if bw != 1 {
		goto n
	}
	if q == 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 1
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+640))
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_add(b0, b1)
I:
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bZ))
	N = 72
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = N
	O = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = O
	P = 2
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	bD = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bE
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	bF = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bF
	Fn9083(m, b+560, b+32, b+16, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
J:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	m.G0 = b + 2752
	return
r:
	if t == 0 {
		goto i
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aU
	ag = Fn10003(m, b+416)
	a = m.M
	if ag == 0 {
		goto i
	}
	goto h
b:
	j = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto j
s:
	if base.F64_ge(f, float64(0)) == 0 {
		goto K
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto b
	}
K:
	a1 = Fn9997(m, f)
	a = m.M
	j = a1
	goto j
t:
	w = 9221120237041090560
	goto u
c:
	k = x<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto k
v:
	if base.F64_ge(g, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto c
	}
L:
	a2 = Fn9997(m, g)
	a = m.M
	k = a2
	goto k
w:
	A = 9221120237041090560
	goto x
d:
	l = B<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto l
y:
	if base.F64_ge(h, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto d
	}
M:
	a3 = Fn9997(m, h)
	a = m.M
	l = a3
	goto l
z:
	E = 9221120237041090560
	goto A
N:
	Fn10017(m, 42, 96824)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn10017(m, 42, 96824)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn10017(m, 42, 96824)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bh
	Fn10157(m, b+656, b+240, 151160, 4353576)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if ap == 0 {
		goto O
	}
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bl
	Fn9166(m, b+560, b+224, 487888, b+208, 4353648, 1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto m
C:
	if H == 0 {
		goto e
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bd
	an = Fn10003(m, b+256)
	a = m.M
	if an != 0 {
		goto m
	}
	goto e
D:
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bn
	Fn9872(m, b+672, b+192)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto E
F:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bJ
	az = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if az != 4 {
		goto P
	}
	Q = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = Q
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = R
	Fn9085(m, b+560, b+160)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = S
	bK = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bK
	r = base.B2i32(S == 1)
Q:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if bL != 1 {
		goto o
	}
	if r == 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 1
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+608))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_add(b2, b3)
R:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+648))
	if aC == 0 {
		goto N
	}
	bS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bV
	Fn9166(m, b+560, b+112, 352, b+96, 4353720, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto J
G:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = 4607182418800017408
	q = 1
	goto H
n:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bA
	Fn9558(m, b+560, b+64, b+48)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bC
	goto I
P:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = 4607182418800017408
	r = 1
	goto Q
o:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bP
	Fn9558(m, b+560, b+144, b+128)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bR
	goto R
}
func Fn3081(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var a4, b, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, v, bh int32
	var bi, bj, bk, bl, bm, O, c, i, bn, j, w, bo, P, Q, R, bp int32
	var bq, br, bs, bt, x, S, T, y, U, bu, bv, bw, bx, by, bz, bA int32
	var bB, bC, k, l, V, bD, bE, n, z, bF, W, X, Y, bG, bH, bI int32
	var Z, o, bJ, p, A, bK, aa, ab, ac, bL, ad, q, bM, r, B, bN int32
	var ae, af, ag, bO, ah, C, bP, bQ, ai, s, bR, t, D, bS, aj, ak int32
	var al, bT, am, an, E, bU, bV, bW, ao, h, bX, ap, e, bY, bZ, b0 int32
	var aq, b1, b2, b3, b4, b5 int32
	var d, b6, b7, F, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ar, as int64
	var at, ci, cj, ck, cl, cm, au, av, cn, co, cp, cq, cr, aw, cs, ct int64
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, ax, ay, cH int64
	var cI, az, cJ, cK, cL, cM, cN, cO, aA, aB, cP, cQ, aC, cR, cS, aD int64
	var aE, cT, cU, cV, cW, cX, cY, aF, aG, cZ, c0, c1, c2, c3, c4, c5 int64
	var c6, c7, c8, c9, da, db, dc, dd, de, df, aH, dg, dh, di, dj, dk int64
	var dl, dm, dn, do, dp, G, H, dq, dr, ds, dt, du, dv, dw, dx, dy int64
	var dz, dA, dB, aI, aJ, dC, dD, dE, dF, dG, dH, I, dI, aK, dJ, dK int64
	var dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, u, aL, dY int64
	var dZ, d0, d1, d2, d3, d4, d5, d6, d7, aM, aN, aO, aP, d8, d9, f int64
	var ea, eb, ec, ed, ee, aQ, J, ef, aR, eg, eh, aS, K, ei, ej, ek int64
	var el, em, en, eo, ep, aT, eq, er, es, et, eu, ev, ew, ex int64
	var ey, ez, eA, eB, eC, eD, aU, eE, eF, eG, eH, eI, eJ, eK, eL, aV float64
	var eM, eN, aW, eO, eP, L, aX, aY, eQ, eR, eS, eT, eU, eV, eW, eX float64
	var aZ, a0, eY, N, a1, eZ, e0, g, e1, e2, a2, e3, a3, e4 float64
	a4 = m.G0
	b = a4 - 3072
	m.G0 = b
	if 33030144 <= uint32(b+1008) {
		goto i
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(a5-(b+1008)) < 131073 {
		goto i
	}
	Fn8678(m, b+1008)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
i:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = d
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
	b6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = b7
	F = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if F != 72 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 1
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
	ey = *(*float64)(unsafe.Add(a, uint32(l3)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+base.I32_trunc_sat_f64_u(ey))))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(a8)
D:
	ca = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if ca != 1 {
		goto j
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if cb != 1 {
		goto j
	}
	ez = *(*float64)(unsafe.Add(a, uint32(l4)))
	eA = *(*float64)(unsafe.Add(a, uint32(b)+976))
	if base.F64_gt(ez, eA) != 0 {
		goto k
	}
l:
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = 0
	av = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = av
	cn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if cn != av {
		goto E
	}
	eE = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_lt(eE, float64(0)) != 0 {
		goto m
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = 0
	O = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	eI = *(*float64)(unsafe.Add(a, uint32(l3)))
	cD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cD == 7 {
		goto F
	}
	i = O
G:
	if i == 0 {
		j = O
		goto H
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = bn
H:
	if j == 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[13])))
	if int32(uint32(w)>>16) != j {
		goto n
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	P = c + bo
	Q = w & 65535
	R = Q << 3
	cE = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = cE
	eJ = *(*float64)(unsafe.Add(a, uint32(P+R+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = eJ
I:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ax
	eK = *(*float64)(unsafe.Add(a, uint32(l4)))
	cH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	eL = *(*float64)(unsafe.Add(a, uint32(b)+944))
	cI = *(*int64)(unsafe.Add(a, uint32(b)+952))
	az = cI
	aV = eL
J:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+936))
	if bq != 7 {
		goto K
	}
	eM = *(*float64)(unsafe.Add(a, uint32(b)+928))
	if base.I32_trunc_sat_f64_u(eM) == 0 {
		goto o
	}
K:
	if az != 1 {
		goto p
	}
	if cH != 1 {
		goto p
	}
	if base.F64_lt(aV, eK) != 0 {
		goto q
	}
o:
	x = 0
	S = Fn10106(m, x, 2)
	a = m.M
	T = c + S
	*(*int32)(unsafe.Add(a, uint32(T))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(S)
	eO = *(*float64)(unsafe.Add(a, uint32(l3)))
	cR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cR == 7 {
		goto L
	}
	y = x
M:
	U = c + y
	bu = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	eP = *(*float64)(unsafe.Add(a, uint32(l5)))
	cS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	L = float64(0)
N:
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = L
	aD = *(*int64)(unsafe.Add(a, uint32(b)+936))
	aE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aE
	if uint64(aE) < uint64(aD+-1) {
		goto O
	}
	aX = *(*float64)(unsafe.Add(a, uint32(b)+928))
	aY = float64(0)
	if base.F64_gt(aX, aY)|base.F64_lt(aX, aY) == 1 {
		goto r
	}
e:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+936))
	if bI != 7 {
		goto s
	}
	eT = *(*float64)(unsafe.Add(a, uint32(b)+928))
	if base.I32_trunc_sat_f64_u(eT) != 0 {
		goto s
	}
	Z = 0
	eU = *(*float64)(unsafe.Add(a, uint32(l3)))
	dy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dy == 7 {
		goto P
	}
	o = Z
Q:
	if o == 0 {
		p = Z
		goto R
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = bJ
R:
	if p == 0 {
		goto t
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[15])))
	if int32(uint32(A)>>16) != p {
		goto t
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	aa = c + bK
	ab = A & 65535
	ac = ab << 3
	dz = int64(*(*uint8)(unsafe.Add(a, uint32(aa+ab+ac&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = dz
	eV = *(*float64)(unsafe.Add(a, uint32(aa+ac+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = eV
S:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aI
s:
	dC = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dD
	ad = 0
	eW = *(*float64)(unsafe.Add(a, uint32(l3)))
	dE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dE == 7 {
		goto T
	}
	q = ad
U:
	if q == 0 {
		r = ad
		goto V
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = bM
V:
	if r == 0 {
		goto u
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[16])))
	if int32(uint32(B)>>16) != r {
		goto u
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	ae = c + bN
	af = B & 65535
	ag = af << 3
	dF = int64(*(*uint8)(unsafe.Add(a, uint32(ae+af+ag&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = dF
	eX = *(*float64)(unsafe.Add(a, uint32(ae+ag+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = eX
W:
	I = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = I
	dI = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dI
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+928))
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+976))
	aK = *(*int64)(unsafe.Add(a, uint32(b)+936))
	if aK != 1 {
		goto X
	}
	if I != 1 {
		goto c
	}
	if base.F64_ne(aZ, a0) != 0 {
		goto c
	}
b:
	aO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aO
	aP = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aO
	eZ = *(*float64)(unsafe.Add(a, uint32(b)+992))
	e0 = *(*float64)(unsafe.Add(a, uint32(l6)))
	ao = base.I32_trunc_sat_f64_u(e0)
	h = c + ao
	bX = *(*int32)(unsafe.Add(a, uint32(h)))
	if base.F64_lt(eZ, base.F64_convert_i32_u(bX)) == 0 {
		goto Y
	}
	g = float64(2)
Z:
	d8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = d9
	if base.F64_gt(g, float64(-1)) == 0 {
		goto v
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto v
	}
	e = base.I32_trunc_sat_f64_u(g)
aa:
	if 2147483646 < uint32(e) {
		goto w
	}
	if base.F64_ne(g, base.F64_convert_i32_u(e)) != 0 {
		goto w
	}
	bY = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(bY) <= uint32(e) {
		goto g
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(bZ) <= uint32(e) {
		goto g
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f = *(*int64)(unsafe.Add(a, uint32(c+b0+e<<3)))
	if f == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(f) {
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = f
h:
	J = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = J
	ef = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ef
	if base.I32_wrap_i64(J) != 0 {
		aS = J
		goto ac
	}
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(ao)
	aR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	eg = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eg
	Fn9424(m, b+896, b+80, e)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+904))
	aS = eh
ac:
	e2 = *(*float64)(unsafe.Add(a, uint32(b)+896))
	K = aS
	a2 = e2
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = a2
	ei = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	Fn3082(m, b+3056, l1, b+64, b+48, b+32)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = en
	e3 = *(*float64)(unsafe.Add(a, uint32(b)+976))
	a3 = base.F64_add(e3, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = a3
	eo = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ep
	aT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aT
	eq = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aT
	e4 = *(*float64)(unsafe.Add(a, uint32(b)+992))
	b4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if base.F64_lt(e4, base.F64_convert_i32_u(b4)) != 0 {
		g = a3
		goto Z
	}
Y:
	b5 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if b5 == 0 {
		goto ae
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ev
	Fn10004(m, l0, b+16, b)
	a = m.M
af:
	m.G0 = b + 3072
	return
a:
	return
C:
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b9
	Fn9872(m, b+976, b+816)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto D
k:
	if F != 72 {
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 1
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	eB = *(*float64)(unsafe.Add(a, uint32(l3)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc+base.I32_trunc_sat_f64_u(eB))))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(bd)
	v = b + 960
x:
	eD = *(*float64)(unsafe.Add(a, uint32(v)))
	au = 1
	aU = base.F64_add(eD, float64(-1))
ah:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = au
	*(*float64)(unsafe.Add(a, uint32(l4))) = aU
	goto l
j:
	cc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cf
	ba = Fn10149(m, b+800, b+784)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba != 1 {
		goto l
	}
	goto k
ag:
	cg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ch
	Fn9872(m, b+960, b+768)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if base.I32_wrap_i64(ar) != 4 {
		goto ai
	}
	as = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = as
	at = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = at
	ci = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = at
	Fn9070(m, b+3056, 1, b+736, b+720)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	eC = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	au = ck
	aU = eC
	goto ah
ai:
	if ar == 1 {
		v = b + 960
		goto x
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cm
	Fn9067(m, b+3056, b+752)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	v = b + 3056
	goto x
m:
	if F != 72 {
		goto aj
	}
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	eF = *(*float64)(unsafe.Add(a, uint32(l3)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj+base.I32_trunc_sat_f64_u(eF))))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(bk)
	aw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aw
	cs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if cs == aw {
		goto y
	}
z:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cA
	Fn9558(m, b+3056, b+656, b+640)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(l4))) = cC
	goto f
E:
	co = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cr
	bh = Fn10149(m, b+704, b+688)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh != -1 {
		goto f
	}
	goto m
y:
	eG = *(*float64)(unsafe.Add(a, uint32(b)+992))
	eH = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(l4))) = base.F64_add(eG, eH)
	goto f
aj:
	ct = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cu
	Fn9872(m, b+992, b+672)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if cv != 1 {
		goto z
	}
	cw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if cw != 1 {
		goto z
	}
	goto y
F:
	i = base.I32_trunc_sat_f64_u(eI)
	goto G
n:
	cF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cG
	Fn9162(m, b+3056, b+624, 487888, 4362936)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto I
q:
	cN = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cO
	Fn10157(m, b+3056, b+576, 5336, 4363008)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aB
	cP = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aB
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+952))
	aC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cQ
	eN = *(*float64)(unsafe.Add(a, uint32(b)+992))
	aW = base.F64_add(eN, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = aW
	az = aC
	aV = aW
	goto J
p:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cM
	br = Fn10149(m, b+608, b+592)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br != -1 {
		goto o
	}
	goto q
L:
	y = base.I32_trunc_sat_f64_u(eO)
	goto M
r:
	if cS != 1 {
		goto ak
	}
	if base.F64_lt(L, eP) == 0 {
		goto e
	}
al:
	by = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if by == 0 {
		goto am
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aF
	Fn10157(m, b+3056, b+512, 111680, 4363080)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cZ
	eQ = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = eQ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c1
	Fn10157(m, b+880, b+496, 3152, 4363152)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c7
	Fn9870(m, b+3056, b+480, b+464, b+448)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c9
an:
	dl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dm
	if y != 0 {
		goto ao
	}
	n = 0
ap:
	if n == 0 {
		goto A
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+4363296+n<<2&28)))
	if int32(uint32(z)>>16) != n {
		goto A
	}
	bF = *(*int32)(unsafe.Add(a, uint32(U)+12))
	W = c + bF
	X = z & 65535
	Y = X << 3
	dn = int64(*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = dn
	eR = *(*float64)(unsafe.Add(a, uint32(W+Y+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = eR
aq:
	G = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = G
	dq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dt
	Fn9870(m, b+3056, b+352, b+336, b+320)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dx
	eS = *(*float64)(unsafe.Add(a, uint32(b)+992))
	L = base.F64_add(eS, float64(1))
	goto N
O:
	if aD == 0 {
		goto e
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cU
	bv = Fn10003(m, b+560)
	a = m.M
	if bv == 0 {
		goto e
	}
	goto r
ak:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cY
	bw = Fn10149(m, b+544, b+528)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw != -1 {
		goto e
	}
	goto al
am:
	da = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = db
	Fn10157(m, b+3056, b+432, 3152, 4363224)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dd
	k = Fn10049(m, bu, 72)
	a = m.M
	l = c + k
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k + 16
	V = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	de = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = df
	Fn10109(m, k, V, b+416)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(k)
	aH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aH
	dg = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = di
	Fn9301(m, b+3056, b+400, b+384)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dk
	goto an
ao:
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(U)+6)))
	n = bE
	goto ap
A:
	do = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dp
	Fn9162(m, b+3056, b+368, 487976, 4363296)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto aq
P:
	o = base.I32_trunc_sat_f64_u(eU)
	goto Q
t:
	dA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dB
	Fn9162(m, b+3056, b+304, 151160, 4363368)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto S
T:
	q = base.I32_trunc_sat_f64_u(eW)
	goto U
u:
	dG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dH
	Fn9162(m, b+3056, b+288, 487888, 4363440)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto W
c:
	dR = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dS
	ai = 0
	eY = *(*float64)(unsafe.Add(a, uint32(l3)))
	dT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dT == 7 {
		goto ar
	}
	s = ai
as:
	if s == 0 {
		t = ai
		goto at
	}
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = bR
at:
	if t == 0 {
		goto B
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[17])))
	if int32(uint32(D)>>16) != t {
		goto B
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	aj = c + bS
	ak = D & 65535
	al = ak << 3
	dU = int64(*(*uint8)(unsafe.Add(a, uint32(aj+ak+al&524224))))
	am = aj + al + D&65528 + 8
	u = dU
au:
	N = *(*float64)(unsafe.Add(a, uint32(am)))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = N
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+928))
	aL = *(*int64)(unsafe.Add(a, uint32(b)+936))
	if aL != 1 {
		goto av
	}
	if u != 1 {
		goto d
	}
	if base.F64_ne(a1, N) != 0 {
		goto d
	}
	goto b
X:
	ah = base.I32_wrap_i64(I)
	C = base.I32_wrap_i64(aK)
	if C&-129 != 67 {
		goto aw
	}
	if ah&-129 == 67 {
		goto ax
	}
aw:
	if C != ah {
		goto c
	}
	if C != 4 {
		goto ay
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dM
	bP = Fn10146(m, b+272, b+256)
	a = m.M
	if bP != 0 {
		goto c
	}
	goto b
ax:
	dN = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dQ
	bQ = Fn10130(m, b+240, b+224)
	a = m.M
	if bQ != 0 {
		goto b
	}
	goto c
ay:
	if base.I32_trunc_sat_f64_u(aZ) != base.I32_trunc_sat_f64_u(a0) {
		goto c
	}
	goto b
ar:
	s = base.I32_trunc_sat_f64_u(eY)
	goto as
B:
	dV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dW
	Fn9162(m, b+3056, b+208, 151160, 4363512)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	am = b + 3056
	u = dX
	goto au
d:
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d7
	Fn10157(m, b+3056, b+128, 487968, 4363584)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aM
	goto b
av:
	an = base.I32_wrap_i64(u)
	E = base.I32_wrap_i64(aL)
	if E&-129 != 67 {
		goto az
	}
	if an&-129 == 67 {
		goto aA
	}
az:
	if E != an {
		goto d
	}
	if E != 4 {
		goto aB
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d1
	bU = Fn10146(m, b+192, b+176)
	a = m.M
	if bU != 0 {
		goto d
	}
	goto b
aA:
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d5
	bV = Fn10130(m, b+160, b+144)
	a = m.M
	if bV != 0 {
		goto b
	}
	goto d
aB:
	if base.I32_trunc_sat_f64_u(a1) != base.I32_trunc_sat_f64_u(N) {
		goto d
	}
	goto b
v:
	if base.F64_gt(g, float64(0)) != 0 {
		goto aC
	}
	ap = 0
aD:
	e = ap
	goto aa
aC:
	ap = -1
	goto aD
g:
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = aQ
	goto h
w:
	ea = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ed
	Fn9290(m, b+3056, b+112, b+96)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	e1 = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	K = ee
	a2 = e1
	goto ad
ab:
	if f&4398046511104 != 0 {
		aq = b + 3056
		*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aq))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto h
ae:
	ew = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ex
	goto af
}
func Fn3300(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bf, b, bg, bh, S, f, T, bi, U, n, bj, V, bk, bl, bm, W int32
	var q, t, bn, bo, bp, X, e, bq, br, Y, bs, bt, bu, bv, bw, bx int32
	var by, Z, u, d, aa, bz, bA, ab, bB, v, bC, bD, bE, ac, bF, bG int32
	var bH, g, h, bI, ad, ae, w, bJ, bK, bL, af, bM, bN, bO, ag, x int32
	var bP, bQ, bR, ah, bS, bT, bU, bV, bW, y, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, b7, b8, b9, ca, cb int32
	var c, ai, aj, ak, cc, al, cd, ce, cf, cg, ch, ci, cj, ck, cl, am int64
	var an, ao, ap, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, aq, ar int64
	var o, as, cx, cy, cz, cA, at, cB, au, av, cC, cD, aw, ax, i, cE int64
	var cF, cG, cH, j, ay, az, cI, cJ, cK, cL, cM, cN, aA, z, cO, aB int64
	var cP, cQ, aC, A, B, aD, cR, cS, aE, aF, C, aG, p, k, cT, D int64
	var aH, cU, E, aI, aJ, cV, cW, aK, aL, cX, cY, F, cZ, G, s, l int64
	var c0, H, aM, c1, aN, aO, c2, c3, aP, aQ, c4, c5, c6, aR, c7, c8 int64
	var c9, da, db, dc, I, J, dd, de, df, dg, K, dh, di, dj, dk, aS int64
	var dl, dm, aT, aU, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy int64
	var dz, dA, dB, dC, L, dD, dE, dF, dG, aV, dH, dI, dJ, dK, aW, dL int64
	var dM, aX, aY, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ int64
	var d0, d1, d2, d3, d4 int64
	var aZ, d5, d6, r, a0, a1, d7, d8, d9, a2, a3, ea, N, eb, ec, a4 float64
	var ed, O, ee, a5, ef, a6, eg, eh, P, Q, a7, a8, a9, R, ba, bb float64
	var bc, bd, be float64
	bf = m.G0
	b = bf - 3568
	m.G0 = b
	if 33030144 <= uint32(b+1504) {
		goto n
	}
	bg = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bg-(b+1504)) < 131073 {
		goto n
	}
	Fn8678(m, b+1504)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
n:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = c
	S = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	T = Fn10106(m, S, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+T))) = S
	ai = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 72
	aj = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aj
	ak = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ak
	aZ = base.F64_convert_i32_u(T)
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = c
	Fn9121(m, b+1456, b+976, b+960, b+944)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	U = 2
	Fn9120(m, b+1440, U)
	a = m.M
	d5 = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	n = f + base.I32_trunc_sat_f64_u(d5)
	bj = 72
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(bj)
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = aZ
	d6 = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	*(*float64)(unsafe.Add(a, uint32(n)+32)) = d6
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*uint8)(unsafe.Add(a, uint32(n)+17)) = uint8(cc)
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(U)
	V = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[18])))
	if V != 0 {
		goto y
	}
	bk = Fn10115(m, 592136)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(bk)
	al = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = al
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cf
	Fn9394(m, b+3552, b+928, 2346216, b+912)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
z:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cl
	Fn10157(m, b+3552, b+896, 217536, 4539264)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = am
	W = f + l1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[19]))))
	r = *(*float64)(unsafe.Add(a, uint32(W)+uint32(_consts[20])))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = base.I64_extend_i32_u(q) & 255
	t = *(*int32)(unsafe.Add(a, _consts[21]))
	bn = Fn10113(m, t+7697, l1)
	a = m.M
	ao = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ao
	a0 = base.F64_convert_i32_u(bn)
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = a0
	bo = Fn10113(m, t+7698, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ao
	a1 = base.F64_convert_i32_u(bo)
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = a1
	bp = Fn10113(m, t+7699, l1)
	a = m.M
	X = 7
	Fn9120(m, b+1360, X)
	a = m.M
	d7 = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	e = f + base.I32_trunc_sat_f64_u(d7)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(q)
	bq = 6
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(bq)
	br = 1542
	*(*uint16)(unsafe.Add(a, uint32(e)+21)) = uint16(br)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = r
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = r
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = r
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = r
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = a0
	*(*float64)(unsafe.Add(a, uint32(e)+64)) = a1
	*(*float64)(unsafe.Add(a, uint32(e)+72)) = base.F64_convert_i32_u(bp)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(X)
	Y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[22])))
	if Y != 0 {
		goto A
	}
	bs = Fn10115(m, 592904)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(bs)
	ap = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ap
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = co
	Fn9394(m, b+3552, b+880, 2346720, b+864)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
B:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cs = *(*int64)(unsafe.Add(a, uint32(l2)))
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cr
	Fn9876(m, b+3552, b+848, b+832, b+816, b+800)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	aq = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aq
	ar = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ar
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = o
	as = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = o
	Fn8869(m, l0, b+784, b+768, b+752)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cy
	Fn10157(m, b+1472, b+736, 592120, 2346792)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cA
	Fn9934(m, b+3552, b+720)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = at
	cB = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = cB
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = au
	av = at & 4294967295
	if av == 72 {
		goto C
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cD
	Fn9115(m, b+3552, b+704)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aw
	Fn10116(m, b+688)
	a = m.M
C:
	d8 = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	Z = base.I32_trunc_sat_f64_u(d8)
	u = f + Z
	d = 0
b:
	if av != 72 {
		goto D
	}
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	if aa <= d {
		goto e
	}
	if uint32(aa) <= uint32(d) {
		goto f
	}
	bz = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(bz) <= uint32(d) {
		goto f
	}
	bA = *(*int32)(unsafe.Add(a, uint32(u)+4))
	i = *(*int64)(unsafe.Add(a, uint32(f+bA+d<<3)))
	if i == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(i) {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = i
g:
	z = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = z
	cO = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cO
	if base.I32_wrap_i64(z) != 0 {
		aC = z
		goto F
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(Z)
	aB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aB
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cP
	Fn9424(m, b+1424, b+624, d)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	aC = cQ
F:
	g = d + 1
	A = aC
G:
	N = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = N
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = A
	h = base.I32_wrap_i64(A)
	if uint32(h+-80) < 12 {
		E = B
		goto o
	}
	aD = 0
	if h == 72 {
		p = aD
		goto p
	}
	if h == 195 {
		p = aD
		goto p
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cS
	Fn9115(m, b+3552, b+608)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aE
	Fn10116(m, b+592)
	a = m.M
	eb = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	ad = base.I32_trunc_sat_f64_u(eb)
	C = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	aG = C & 4294967295
	if aG != 0 {
		goto q
	}
	if ad != 0 {
		goto q
	}
	p = C
p:
	if h != 72 {
		E = p
		goto o
	}
	ae = base.I32_trunc_sat_f64_u(N)
	w = f + ae
	bJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if bJ == 0 {
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if bK == 0 {
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(w)+4))
	k = *(*int64)(unsafe.Add(a, uint32(f+bL)))
	if k == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(k) {
		goto H
	}
	O = base.F64_reinterpret_i64(k)
	G = 1
	s = p
r:
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = O
	if h != 72 {
		goto I
	}
	ag = base.I32_trunc_sat_f64_u(N)
	x = f + ag
	bP = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(bP) < 2 {
		goto d
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if uint32(bQ) < 2 {
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(x)+4))
	l = *(*int64)(unsafe.Add(a, uint32(f+bR)+8))
	if l == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(l) {
		goto J
	}
	a6 = base.F64_reinterpret_i64(l)
	aR = 1
K:
	y = 0
	P = a6
	I = aR
	J = s
s:
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = P
	if J != 0 {
		goto L
	}
	if y == 0 {
		goto M
	}
L:
	Fn10117(m)
	a = m.M
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = de
	Fn9116(m, b+3552, b+384)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
M:
	df = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dg
	Fn10157(m, b+3552, b+368, 592184, 4542792)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	K = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = Q
	if 1 < uint64(K+-1) {
		goto N
	}
	a7 = float64(0)
	if base.F64_gt(Q, a7)|base.F64_lt(Q, a7) == 1 {
		goto t
	}
u:
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dC
	Fn10157(m, b+3552, b+192, 592168, 4542864)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	L = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = R
	if 1 < uint64(L+-1) {
		goto O
	}
	ba = float64(0)
	if base.F64_gt(R, ba)|base.F64_lt(R, ba) != 1 {
		d = g
		goto b
	}
P:
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dG
	Fn10157(m, b+1408, b+160, 592880, 4542936)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	if 1 < uint64(aV+-1) {
		goto Q
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	bc = float64(0)
	if base.F64_gt(bb, bc)|base.F64_lt(bb, bc) != 1 {
		d = g
		goto b
	}
R:
	dJ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dK
	Fn8778(m, b+1008, b+128)
	a = m.M
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if 1 < uint64(aW+-1) {
		goto S
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	be = float64(0)
	if base.F64_gt(bd, be)|base.F64_lt(bd, be) == 1 {
		goto h
	}
v:
	dZ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b))) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d2
	Fn8871(m, b+3552, b+16, b)
	a = m.M
	cb = m.ExcPending
	if cb == 0 {
		d3 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
		*(*int64)(unsafe.Add(a, uint32(b)+1416)) = d3
		d4 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
		*(*int64)(unsafe.Add(a, uint32(b)+1408)) = d4
		d = g
		goto b
	}
a:
	return
y:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(V)
	goto z
A:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(Y)
	goto B
f:
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = aA
	goto g
e:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	if cL != 0 {
		goto T
	}
	ea = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	if base.I32_trunc_sat_f64_u(ea) == 0 {
		goto U
	}
T:
	Fn10117(m)
	a = m.M
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cN
	Fn9116(m, b+3552, b+640)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
U:
	m.G0 = b + 3568
	return
D:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cF
	Fn9207(m, b+3552, b+672)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cH
	d9 = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	v = f + base.I32_trunc_sat_f64_u(d9)
	bC = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(bC) < 3 {
		goto i
	}
	bD = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(bD) <= 2 {
		goto i
	}
	bE = *(*int32)(unsafe.Add(a, uint32(v)+4))
	j = *(*int64)(unsafe.Add(a, uint32(f+bE)+16))
	if j == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(j) {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = j
j:
	az = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	if 1 < uint64(az+-1) {
		goto W
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	a3 = float64(0)
	if base.F64_gt(a2, a3)|base.F64_lt(a2, a3) != 1 {
		goto k
	}
	goto e
E:
	if i&4398046511104 != 0 {
		ab = b + 3552
		*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ab))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto g
i:
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ay
	goto j
V:
	if j&4398046511104 != 0 {
		ac = b + 1152
		*(*int64)(unsafe.Add(a, uint32(ac)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ac))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto j
k:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	g = d
	A = cK
	goto G
W:
	if az == 0 {
		goto k
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cJ
	bF = Fn10003(m, b+656)
	a = m.M
	if bF != 0 {
		goto e
	}
	goto k
q:
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c8
	Fn9207(m, b+3552, b+560)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = c9
	eg = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = eg
	da = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = db
	Fn9207(m, b+3552, b+544)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	eh = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	y = base.B2i32(aG == 0) | base.B2i32(ad != 0)
	P = eh
	I = dc
	J = C
	goto s
l:
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	ed = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	O = ed
	G = cZ
	s = F
	goto r
o:
	if h&-129 != 67 {
		goto X
	}
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = aI
	aJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aJ
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aJ
	Fn9060(m, b+3552, b+496, b+480)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	F = E
	goto l
c:
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(ae)
	aH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aH
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cU
	Fn9424(m, b+3552, b+576, 0)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	F = p
	goto l
H:
	if k&4398046511104 == 0 {
		goto Y
	}
	af = b + 3552
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(af))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
	cT = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	ec = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	a4 = ec
	D = cT
Z:
	if base.I32_wrap_i64(D) != 0 {
		O = a4
		G = D
		s = p
		goto r
	}
	goto c
Y:
	a4 = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	D = int64(uint64(k)>>43) & 255
	goto Z
X:
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aK
	aL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aL
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aL
	Fn9878(m, b+3552, b+528, b+512)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	F = E
	goto l
m:
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	ef = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	a6 = ef
	aR = c6
	goto K
I:
	if h&-129 != 67 {
		goto aa
	}
	aN = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aN
	aO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aO
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aO
	Fn9060(m, b+3552, b+432, b+416)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto m
d:
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(ag)
	aM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aM
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c1
	Fn9424(m, b+3552, b+400, 1)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto m
J:
	if l&4398046511104 == 0 {
		goto ab
	}
	ah = b + 3552
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ah))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	ee = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	a5 = ee
	H = c0
ac:
	if base.I32_wrap_i64(H) != 0 {
		y = 0
		P = a5
		I = H
		J = s
		goto s
	}
	goto d
ab:
	a5 = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	H = int64(uint64(l)>>43) & 255
	goto ac
aa:
	aP = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aP
	aQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aQ
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aQ
	Fn9878(m, b+3552, b+464, b+448)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto m
t:
	dj = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dk
	Fn8778(m, b+1040, b+336)
	a = m.M
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if 1 < uint64(aS+-1) {
		goto ad
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	a9 = float64(0)
	if base.F64_gt(a8, a9)|base.F64_lt(a8, a9) == 1 {
		goto w
	}
x:
	dx = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dA
	Fn8871(m, b+3552, b+224, b+208)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	d = g
	goto b
N:
	if K == 0 {
		goto u
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = di
	bZ = Fn10003(m, b+352)
	a = m.M
	if bZ == 0 {
		goto u
	}
	goto t
w:
	aT = 4676515423024316416
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aT
	aU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aU
	dn = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aU
	Fn9303(m, b+1392, b+304, b+288, -130334799)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	du = *(*int64)(unsafe.Add(a, uint32(l0)))
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dt
	Fn9870(m, b+3552, b+272, b+256, b+240)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	d = g
	goto b
ad:
	if aS == 0 {
		goto x
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dm
	b0 = Fn10003(m, b+320)
	a = m.M
	if b0 == 0 {
		goto x
	}
	goto w
O:
	if L == 0 {
		d = g
		goto b
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dE
	b5 = Fn10003(m, b+176)
	a = m.M
	if b5 == 0 {
		d = g
		goto b
	}
	goto P
Q:
	if aV == 0 {
		d = g
		goto b
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dI
	b7 = Fn10003(m, b+144)
	a = m.M
	if b7 == 0 {
		d = g
		goto b
	}
	goto R
h:
	aX = 4676515423024316416
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aX
	aY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aY
	dN = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aY
	Fn9303(m, b+1376, b+96, b+80, -130334799)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	dU = *(*int64)(unsafe.Add(a, uint32(l0)))
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dT
	Fn9870(m, b+3552, b+64, b+48, b+32)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dY
	d = g
	goto b
S:
	if aW == 0 {
		goto v
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dM
	b8 = Fn10003(m, b+112)
	a = m.M
	if b8 == 0 {
		goto v
	}
	goto h
	goto h
}
func Fn3716(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var a9, b, ba, bb, J, d, n, bc, o, v, bd, K, L, N, be, bf int32
	var bg, bh, bi, bj, bk, O, p, bl, q, w, bm, P, Q, R, bn, bo int32
	var bp, bq, br, bs, bt, bu, S, T, x, e, U, bv, bw, V, bx, y int32
	var by, bz, bA, W, bB, bC, bD, g, h, bE, X, Y, z, bF, bG, bH int32
	var Z, bI, bJ, bK, bL, bM, aa, A, bN, bO, bP, ab, bQ, bR, bS, ac int32
	var bT, bU, bV, bW, bX, bY, bZ, ad, r, b0, s, B, b1, ae, af, ag int32
	var b2, b3, b4, t, b5, ah, b6, b7, b8 int32
	var c, b9, ca, cb, cc, ai, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm int64
	var cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, aj, ak, cA int64
	var cB, cC, cD, al, f, cE, cF, cG, am, cH, an, ao, cI, cJ, ap, aq int64
	var i, cK, cL, cM, cN, j, ar, as, cO, cP, cQ, cR, cS, at, au, av int64
	var cT, aw, cU, ax, C, D, ay, cV, cW, az, aA, E, aB, u, k, F int64
	var aC, cX, cY, aD, aE, aF, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8 int64
	var c9, da, aG, aH, db, aI, dc, dd, de, G, aJ, aK, l, aL, aM, df int64
	var dg, dh, di, aN, aO, dj, dk, dl, dm, aP, aQ, dn, aR, do, dp, dq int64
	var dr, ds, aS, dt, du, aT, dv, dw, dx, dy, aU, aV, dz, dA, aW, dB int64
	var dC, dD, dE, aX, aY, dF, dG, dH, dI, dJ, dK, dL, dM, H, I, aZ int64
	var dN, dO, a0, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1 int64
	var d2, d3, d4, d5, d6, a1, d7, d8, a2, a3, d9, a4, ea, a5, a6, a7 float64
	var a8, eb, ec, ed, ee, ef float64
	a9 = m.G0
	b = a9 - 3424
	m.G0 = b
	if 33030144 <= uint32(b+1376) {
		goto m
	}
	ba = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ba-(b+1376)) < 131073 {
		goto m
	}
	Fn8678(m, b+1376)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
m:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = c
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
	J = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	d2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b9 == 7 {
		goto y
	}
	n = J
z:
	if n == 0 {
		o = J
		goto A
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(d+n)+6)))
	o = bc
A:
	if o == 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+o<<2&28)+uint32(_consts[23])))
	if int32(uint32(v)>>16) != o {
		goto n
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d+n)+12))
	K = d + bd
	L = v & 65535
	N = L << 3
	ca = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ca
	d3 = *(*float64)(unsafe.Add(a, uint32(K+N+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = d3
B:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ai
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cd
	if base.I32_wrap_i64(ai) != 72 {
		goto C
	}
	d4 = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	bf = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(d4))+12))
	if bf == 0 {
		goto D
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cf
	Fn10157(m, b+1312, b+816, 212544, 3072984)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cj
	Fn9881(m, b+1328, b+800, b+784)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
E:
	co = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cp
F:
	O = 0
	d5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cw == 7 {
		goto G
	}
	p = O
H:
	if p == 0 {
		q = O
		goto I
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(d+p)+6)))
	q = bl
I:
	if q == 0 {
		goto o
	}
	w = *(*int32)(unsafe.Add(a, uint32(d+q<<2&28)+uint32(_consts[24])))
	if int32(uint32(w)>>16) != q {
		goto o
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d+p)+12))
	P = d + bm
	Q = w & 65535
	R = Q << 3
	cx = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cx
	d6 = *(*float64)(unsafe.Add(a, uint32(P+R+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = d6
J:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aj
	cA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cB
	Fn9881(m, b+1296, b+736, b+720)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cD
	Fn10157(m, b+1360, b+704, 266776, 3073128)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, _consts[25]))
	if bq != 0 {
		a1 = float64(87744)
		goto K
	}
	br = Fn9340(m)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	a1 = base.F64_convert_i32_u(br)
K:
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = a1
	al = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = al
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = al
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cG
	Fn9128(m, b+1104, b+688, b+672, b+656, b+640)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = am
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cH
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = an
	ao = am & 4294967295
	if ao == 72 {
		goto L
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cJ
	Fn9115(m, b+1104, b+624)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ap
	Fn10116(m, b+608)
	a = m.M
L:
	S = d + l1
	d7 = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	T = base.I32_trunc_sat_f64_u(d7)
	x = d + T
	e = 0
b:
	if ao != 72 {
		goto M
	}
	U = *(*int32)(unsafe.Add(a, uint32(x)))
	if U <= e {
		goto c
	}
	if uint32(U) <= uint32(e) {
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if uint32(bv) <= uint32(e) {
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(x)+4))
	i = *(*int64)(unsafe.Add(a, uint32(d+bw+e<<3)))
	if i == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(i) {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = i
e:
	av = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = av
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cT
	if base.I32_wrap_i64(av) != 0 {
		goto O
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(T)
	aw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aw
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cU
	Fn9424(m, b+1264, b+544, e)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
O:
	g = e + 1
f:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ax
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = D
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	h = base.I32_wrap_i64(D)
	if uint32(h+-80) < 12 {
		F = C
		goto p
	}
	ay = 0
	if h == 72 {
		u = ay
		goto q
	}
	if h == 195 {
		u = ay
		goto q
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cW
	Fn9115(m, b+1104, b+528)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = az
	Fn10116(m, b+512)
	a = m.M
	ea = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	X = base.I32_trunc_sat_f64_u(ea)
	E = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	aB = E & 4294967295
	if aB != 0 {
		goto r
	}
	if X != 0 {
		goto r
	}
	u = E
q:
	if h != 72 {
		F = u
		goto p
	}
	Y = base.I32_trunc_sat_f64_u(a4)
	z = d + Y
	bF = *(*int32)(unsafe.Add(a, uint32(z)))
	if bF == 0 {
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if bG == 0 {
		goto g
	}
	bH = *(*int32)(unsafe.Add(a, uint32(z)+4))
	k = *(*int64)(unsafe.Add(a, uint32(d+bH)))
	if k == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(k) {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = k
h:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aH
	db = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = db
	if base.I32_wrap_i64(aH) != 0 {
		goto Q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(Y)
	aI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aI
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dc
	Fn9424(m, b+1200, b+496, 0)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
Q:
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = de
	G = u
s:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aJ
	if h != 72 {
		goto R
	}
	aa = base.I32_trunc_sat_f64_u(a4)
	A = d + aa
	bN = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(bN) < 2 {
		goto i
	}
	bO = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(bO) <= 1 {
		goto i
	}
	bP = *(*int32)(unsafe.Add(a, uint32(A)+4))
	l = *(*int64)(unsafe.Add(a, uint32(d+bP)+8))
	if l == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(l) {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = l
j:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aQ
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dn
	if base.I32_wrap_i64(aQ) != 0 {
		goto T
	}
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(aa)
	aR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aR
	do = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = do
	Fn9424(m, b+1184, b+320, 1)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
T:
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dq
t:
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ds
	ac = 0
	aS = G
U:
	if aS != 0 {
		goto V
	}
	if ac == 0 {
		goto W
	}
V:
	Fn10117(m)
	a = m.M
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = du
	Fn9116(m, b+1104, b+304)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
W:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	if 1 < uint64(aT+-1) {
		goto X
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	a6 = float64(0)
	if base.F64_gt(a5, a6)|base.F64_lt(a5, a6) == 1 {
		goto u
	}
v:
	ad = 0
	eb = *(*float64)(unsafe.Add(a, uint32(l2)))
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dJ == 7 {
		goto Y
	}
	r = ad
Z:
	if r == 0 {
		s = ad
		goto aa
	}
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(d+r)+6)))
	s = b0
aa:
	if s == 0 {
		goto w
	}
	B = *(*int32)(unsafe.Add(a, uint32(d+3073344+s<<2&28)))
	if int32(uint32(B)>>16) != s {
		goto w
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d+r)+12))
	ae = d + b1
	af = B & 65535
	ag = af << 3
	dK = int64(*(*uint8)(unsafe.Add(a, uint32(ae+af+ag&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dK
	ec = *(*float64)(unsafe.Add(a, uint32(ae+ag+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = ec
ab:
	H = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	Fn10157(m, b+1168, b+128, 245448, 3073416)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	ed = *(*float64)(unsafe.Add(a, uint32(S)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = ed
	aZ = int64(*(*uint8)(unsafe.Add(a, uint32(S)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aZ
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dN
	Fn10157(m, b+1136, b+112, 235888, 3073488)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	ee = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	Fn9120(m, b+1120, 2)
	a = m.M
	ef = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	t = d + base.I32_trunc_sat_f64_u(ef)
	*(*uint8)(unsafe.Add(a, uint32(t)+16)) = uint8(dO)
	*(*float64)(unsafe.Add(a, uint32(t)+24)) = ee
	b5 = 1
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(b5)
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[26])))
	if ah != 0 {
		goto ac
	}
	b6 = Fn10115(m, 266872)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(b6)
	a0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a0
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dR
	Fn9394(m, b+1104, b+96, 2213232, b+80)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
ad:
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b))) = d1
	Fn9933(m, b+1104, b+64, b+48, b+32, b+16, b)
	a = m.M
	b8 = m.ExcPending
	if b8 == 0 {
		e = g
		goto b
	}
a:
	return
y:
	n = base.I32_trunc_sat_f64_u(d2)
	goto z
n:
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cc
	Fn9162(m, b+1104, b+880, 97064, 3072912)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto B
C:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cr
	Fn10157(m, b+1280, b+864, 212544, 6199944)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cv
	Fn9881(m, b+1344, b+848, b+832)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto F
D:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cl
	Fn8734(m, b+1104, b+768)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cn
	goto E
G:
	p = base.I32_trunc_sat_f64_u(d5)
	goto H
o:
	cy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cz
	Fn9162(m, b+1104, b+752, 266856, 3073056)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto J
d:
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = au
	goto e
c:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	if cQ != 0 {
		goto ae
	}
	d9 = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	if base.I32_trunc_sat_f64_u(d9) == 0 {
		goto af
	}
ae:
	Fn10117(m)
	a = m.M
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cS
	Fn9116(m, b+1104, b+560)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
af:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
	m.G0 = b + 3424
	return
M:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cL
	Fn9207(m, b+1104, b+592)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cN
	d8 = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	y = d + base.I32_trunc_sat_f64_u(d8)
	by = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(by) < 3 {
		goto k
	}
	bz = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(bz) <= 2 {
		goto k
	}
	bA = *(*int32)(unsafe.Add(a, uint32(y)+4))
	j = *(*int64)(unsafe.Add(a, uint32(d+bA)+16))
	if j == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(j) {
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = j
l:
	as = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	if 1 < uint64(as+-1) {
		goto ah
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	a3 = float64(0)
	if base.F64_gt(a2, a3)|base.F64_lt(a2, a3) != 1 {
		g = e
		goto f
	}
	goto c
N:
	if i&4398046511104 != 0 {
		V = b + 1104
		*(*int64)(unsafe.Add(a, uint32(V)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(V))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto e
k:
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ar
	goto l
ag:
	if j&4398046511104 != 0 {
		W = b + 1024
		*(*int64)(unsafe.Add(a, uint32(W)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(W))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto l
ah:
	if as == 0 {
		g = e
		goto f
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cP
	bB = Fn10003(m, b+576)
	a = m.M
	if bB == 0 {
		g = e
		goto f
	}
	goto c
g:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aG
	goto h
r:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c4
	Fn9207(m, b+1232, b+480)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c8
	Fn9207(m, b+1104, b+464)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = da
	ac = base.B2i32(aB == 0) | base.B2i32(X != 0)
	aS = E
	goto U
p:
	if h&-129 != 67 {
		goto ai
	}
	aC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aC
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cY
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aC
	Fn9060(m, b+1216, b+416, b+400)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	G = F
	goto s
P:
	if k&4398046511104 != 0 {
		Z = b + 1104
		*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto h
ai:
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aE
	aF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aF
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aF
	Fn9878(m, b+1104, b+448, b+432)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c2
	G = F
	goto s
i:
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aP
	goto j
R:
	if h&-129 != 67 {
		goto aj
	}
	aL = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aL
	aM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aM
	df = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aM
	Fn9060(m, b+1104, b+352, b+336)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = di
	goto t
S:
	if l&4398046511104 != 0 {
		ab = b + 1104
		*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ab))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto j
aj:
	aN = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aN
	aO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aO
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aO
	Fn9878(m, b+1104, b+384, b+368)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dm
	goto t
u:
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dy
	Fn10157(m, b+1104, b+272, 266776, 3073200)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aU
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dA
	Fn9886(m, b+912, b+256, b+240)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if 1 < uint64(aW+-1) {
		goto ak
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+912))
	a8 = float64(0)
	if base.F64_gt(a7, a8)|base.F64_lt(a7, a8) == 1 {
		e = g
		goto b
	}
x:
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dE
	Fn10157(m, b+1104, b+208, 266776, 3073272)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aX
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dI
	Fn9901(m, b+1104, b+192, b+176, b+160)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	e = g
	goto b
X:
	if aT == 0 {
		goto v
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dw
	bU = Fn10003(m, b+288)
	a = m.M
	if bU == 0 {
		goto v
	}
	goto u
ak:
	if aW == 0 {
		goto x
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dC
	bX = Fn10003(m, b+224)
	a = m.M
	if bX != 0 {
		e = g
		goto b
	}
	goto x
Y:
	r = base.I32_trunc_sat_f64_u(eb)
	goto Z
w:
	dL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dM
	Fn9162(m, b+1104, b+144, 221424, 3073344)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto ab
ac:
	*(*uint16)(unsafe.Add(a, uint32(t)+6)) = uint16(ah)
	goto ad
}
func Fn4272(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bz, b, bA, bB, ad, c, e, bC, f, D, bD, ae, af, ag, bE, bF int32
	var bG, ah, g, bH, h, E, bI, ai, aj, ak, bJ, bK, bL, bM, bN, al int32
	var i, bO, j, F, bP, am, an, ao, bQ, bR, ap, k, bS, l, G, bT int32
	var aq, ar, as, bU, H, at, bV, bW, bX, au, n, bY, o, I, bZ, av int32
	var aw, ax, b0, b1, ay, b2, az, p, b3, q, J, b4, aA, aB, aC, b5 int32
	var b6, b7, aD, r, b8, s, K, b9, aE, aF, aG, ca, cb, cc, cd, aH int32
	var t, ce, u, L, cf, aI, aJ, aK, cg, ch, ci, aL, v, cj, w, N int32
	var ck, aM, aN, aO, cl, cm, cn, co, cp, cq, aP, x, cr, y, O, cs int32
	var aQ, aR, aS, ct, cu, cv, cw, aT, z, cx, A, P, cy, aU, aV, aW int32
	var cz, cA, aX, B, cB, C, Q, cC, aY, aZ, a0, cD, cE, cF, cG int32
	var d, cH, cI, cJ, cK, cL, cM, R, S, a1, a2, cN, cO, a3, cP, cQ int64
	var cR, cS, cT, cU, cV, cW, T, U, a4, a5, cX, cY, cZ, c0, c1, c2 int64
	var c3, c4, c5, c6, c7, c8, a6, a7, c9, da, db, dc, dd, de, a8, a9 int64
	var df, dg, dh, di, ba, dj, dk, dl, dm, dn, do, V, W, bb, bc, bd int64
	var dp, dq, dr, ds, dt, du, dv, X, Y, Z, aa, be, bf, dw, dx, dy int64
	var dz, dA, dB, dC, dD, bg, bh, dE, dF, dG, dH, dI, dJ, dK, dL, dM int64
	var dN, dO, dP, dQ, dR, bi, bj, bk, bl, dS, dT, dU, dV, dW, dX, bm int64
	var bn, bo, bp, dY, dZ, d0, d1, d2, d3, d4, d5, bq, br, d6, d7, d8 int64
	var d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, bs, ek, el, em, en int64
	var eo, ep, eq, er, es, et, eu, ev, ew, ab, ac, bt, bu, ex, ey, ez int64
	var eA int64
	var eB, eC, bv, bw, eD, eE, eF, eG, eH, eI, bx, by, eJ, eK, eL, eM float64
	var eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ float64
	bz = m.G0
	b = bz - 3088
	m.G0 = b
	if 33030144 <= uint32(b+1040) {
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bA-(b+1040)) < 131073 {
		goto c
	}
	Fn8678(m, b+1040)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d
	cH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cI
	ad = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	eB = *(*float64)(unsafe.Add(a, uint32(l2)))
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cJ == 7 {
		goto t
	}
	e = ad
u:
	if e == 0 {
		f = ad
		goto v
	}
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = bC
v:
	if f == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[27])))
	if int32(uint32(D)>>16) != f {
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	ae = c + bD
	af = D & 65535
	ag = af << 3
	cK = int64(*(*uint8)(unsafe.Add(a, uint32(ae+af+ag&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cK
	eC = *(*float64)(unsafe.Add(a, uint32(ae+ag+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = eC
w:
	R = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = R
	a1 = 4688753537197277184
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = a1
	a2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = S
	cN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = a1
	Fn9870(m, b+928, b+832, b+816, b+800)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(a3+-1) {
		goto x
	}
	bv = *(*float64)(unsafe.Add(a, uint32(l4)))
	bw = float64(0)
	if base.F64_gt(bv, bw)|base.F64_lt(bv, bw) == 1 {
		goto e
	}
b:
	bL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bL == 0 {
		goto y
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c2
	Fn9166(m, b+1024, b+704, 135208, b+688, 3321528, 1)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c4
	Fn9907(m, b+928, b+672)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	al = 0
	eF = *(*float64)(unsafe.Add(a, uint32(l2)))
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c5 == 7 {
		goto z
	}
	i = al
A:
	if i == 0 {
		j = al
		goto B
	}
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = bO
B:
	if j == 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[28])))
	if int32(uint32(F)>>16) != j {
		goto f
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	am = c + bP
	an = F & 65535
	ao = an << 3
	c6 = int64(*(*uint8)(unsafe.Add(a, uint32(am+an+ao&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c6
	eG = *(*float64)(unsafe.Add(a, uint32(am+ao+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = eG
C:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a6
	Fn10157(m, b+1008, b+640, 263216, 3321672)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = da
	ap = 0
	eH = *(*float64)(unsafe.Add(a, uint32(l2)))
	db = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if db == 7 {
		goto D
	}
	k = ap
E:
	if k == 0 {
		l = ap
		goto F
	}
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = bS
F:
	if l == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[29])))
	if int32(uint32(G)>>16) != l {
		goto g
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	aq = c + bT
	ar = G & 65535
	as = ar << 3
	dc = int64(*(*uint8)(unsafe.Add(a, uint32(aq+ar+as&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dc
	eI = *(*float64)(unsafe.Add(a, uint32(aq+as+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = eI
G:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = a8
	H = 0
	at = Fn10106(m, H, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+at))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(at)
	bV = *(*int32)(unsafe.Add(a, uint32(b)+1016))
	if bV == H {
		goto H
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = di
	Fn9166(m, b+960, b+608, 263216, b+592, 3321816, 1)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(ba+-1) {
		goto I
	}
	bx = *(*float64)(unsafe.Add(a, uint32(l4)))
	by = float64(0)
	if base.F64_gt(bx, by)|base.F64_lt(bx, by) == 1 {
		goto h
	}
i:
	d0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = d1
	aP = 0
	eU = *(*float64)(unsafe.Add(a, uint32(l2)))
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d2 == 7 {
		goto J
	}
	x = aP
K:
	if x == 0 {
		y = aP
		goto L
	}
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = cr
L:
	if y == 0 {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[30])))
	if int32(uint32(O)>>16) != y {
		goto j
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	aQ = c + cs
	aR = O & 65535
	aS = aR << 3
	d3 = int64(*(*uint8)(unsafe.Add(a, uint32(aQ+aR+aS&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d3
	eV = *(*float64)(unsafe.Add(a, uint32(aQ+aS+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = eV
M:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bq
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d7
	Fn9881(m, b+928, b+176, b+160)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = d9
	cv = *(*int32)(unsafe.Add(a, uint32(b)+1032))
	if cv == 0 {
		goto N
	}
	ea = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ed
	Fn9166(m, b+928, b+144, 127048, b+128, 3322680, 1)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ef
O:
	aT = 0
	eW = *(*float64)(unsafe.Add(a, uint32(l2)))
	eg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eg == 7 {
		goto P
	}
	z = aT
Q:
	if z == 0 {
		A = aT
		goto R
	}
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = cx
R:
	if A == 0 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[31])))
	if int32(uint32(P)>>16) != A {
		goto k
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	aU = c + cy
	aV = P & 65535
	aW = aV << 3
	eh = int64(*(*uint8)(unsafe.Add(a, uint32(aU+aV+aW&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = eh
	eX = *(*float64)(unsafe.Add(a, uint32(aU+aW+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = eX
S:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bs
	ek = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ek
	if base.I32_wrap_i64(bs) == 0 {
		goto T
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eo
	Fn9166(m, b+928, b+96, 263216, b+80, 3322824, 1)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = es
	aX = 0
	eY = *(*float64)(unsafe.Add(a, uint32(l2)))
	et = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if et == 7 {
		goto U
	}
	B = aX
V:
	if B == 0 {
		C = aX
		goto W
	}
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = cB
W:
	if C == 0 {
		goto l
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[32])))
	if int32(uint32(Q)>>16) != C {
		goto l
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	aY = c + cC
	aZ = Q & 65535
	a0 = aZ << 3
	eu = int64(*(*uint8)(unsafe.Add(a, uint32(aY+aZ+a0&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = eu
	eZ = *(*float64)(unsafe.Add(a, uint32(aY+a0+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = eZ
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ac
	bt = 4681662236953935872
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bt
	bu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	ex = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eA
	*(*int64)(unsafe.Add(a, uint32(b))) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bu
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	cE = m.ExcPending
	if cE == 0 {
		m.G0 = b + 3088
		return
	}
a:
	return
t:
	e = base.I32_trunc_sat_f64_u(eB)
	goto u
d:
	cL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cM
	Fn9162(m, b+928, b+848, 265360, 3321384)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto w
e:
	cR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cS
	ah = 0
	eD = *(*float64)(unsafe.Add(a, uint32(l2)))
	cT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cT == 7 {
		goto X
	}
	g = ah
Y:
	if g == 0 {
		h = ah
		goto Z
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = bH
Z:
	if h == 0 {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[33])))
	if int32(uint32(E)>>16) != h {
		goto n
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	ai = c + bI
	aj = E & 65535
	ak = aj << 3
	cU = int64(*(*uint8)(unsafe.Add(a, uint32(ai+aj+ak&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cU
	eE = *(*float64)(unsafe.Add(a, uint32(ai+ak+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = eE
aa:
	T = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = T
	a4 = 4688753949514137600
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = a4
	a5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = U
	cX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a4
	Fn9870(m, b+928, b+752, b+736, b+720)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto b
x:
	if a3 == 0 {
		goto b
	}
	cP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cQ
	bG = Fn10003(m, b+784)
	a = m.M
	if bG == 0 {
		goto b
	}
	goto e
X:
	g = base.I32_trunc_sat_f64_u(eD)
	goto Y
n:
	cV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cW
	Fn9162(m, b+928, b+768, 265360, 3321456)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto aa
T:
	Fn10017(m, 42, 96824)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn10017(m, 42, 96824)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Fn10017(m, 42, 96824)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn10017(m, 42, 96824)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn10017(m, 42, 96824)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	i = base.I32_trunc_sat_f64_u(eF)
	goto A
f:
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c8
	Fn9162(m, b+928, b+656, 245536, 3321600)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto C
D:
	k = base.I32_trunc_sat_f64_u(eH)
	goto E
g:
	dd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = de
	Fn9162(m, b+928, b+624, 245536, 3321744)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto G
h:
	au = 0
	eJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	dl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dl == 7 {
		goto ac
	}
	n = au
ad:
	if n == 0 {
		o = au
		goto ae
	}
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bY
ae:
	if o == 0 {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[34])))
	if int32(uint32(I)>>16) != o {
		goto o
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	av = c + bZ
	aw = I & 65535
	ax = aw << 3
	dm = int64(*(*uint8)(unsafe.Add(a, uint32(av+aw+ax&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dm
	eK = *(*float64)(unsafe.Add(a, uint32(av+ax+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = eK
af:
	V = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = V
	Fn10157(m, b+992, b+544, 214544, 3321960)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bc
	ay = c + l1
	eL = *(*float64)(unsafe.Add(a, uint32(ay)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = eL
	bd = int64(*(*uint8)(unsafe.Add(a, uint32(ay)+1120)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bb
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bd
	dr = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dr
	Fn9870(m, b+928, b+528, b+512, b+496)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	az = 0
	eM = *(*float64)(unsafe.Add(a, uint32(l2)))
	ds = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ds == 7 {
		goto ag
	}
	p = az
ah:
	if p == 0 {
		q = az
		goto ai
	}
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = b3
ai:
	if q == 0 {
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[35])))
	if int32(uint32(J)>>16) != q {
		goto p
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	aA = c + b4
	aB = J & 65535
	aC = aB << 3
	dt = int64(*(*uint8)(unsafe.Add(a, uint32(aA+aB+aC&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dt
	eN = *(*float64)(unsafe.Add(a, uint32(aA+aC+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = eN
aj:
	X = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = X
	Fn10157(m, b+928, b+464, 214544, 3322104)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aa
	be = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = be
	bf = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Z
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dx
	Fn9870(m, b+928, b+448, b+432, b+416)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dz
	aD = 0
	eO = *(*float64)(unsafe.Add(a, uint32(l2)))
	dA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dA == 7 {
		goto ak
	}
	r = aD
al:
	if r == 0 {
		s = aD
		goto am
	}
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = b8
am:
	if s == 0 {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[36])))
	if int32(uint32(K)>>16) != s {
		goto q
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	aE = c + b9
	aF = K & 65535
	aG = aF << 3
	dB = int64(*(*uint8)(unsafe.Add(a, uint32(aE+aF+aG&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dB
	eP = *(*float64)(unsafe.Add(a, uint32(aE+aG+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = eP
an:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bg
	dE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dF
	Fn9881(m, b+928, b+384, b+368)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dH
	cc = *(*int32)(unsafe.Add(a, uint32(b)+1032))
	if cc == 0 {
		goto ab
	}
	dI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dL
	Fn9166(m, b+928, b+352, 127048, b+336, 3322248, 1)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dN
	aH = 0
	eQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	dO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dO == 7 {
		goto ao
	}
	t = aH
ap:
	if t == 0 {
		u = aH
		goto aq
	}
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = ce
aq:
	if u == 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[37])))
	if int32(uint32(L)>>16) != u {
		goto r
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	aI = c + cf
	aJ = L & 65535
	aK = aJ << 3
	dP = int64(*(*uint8)(unsafe.Add(a, uint32(aI+aJ+aK&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dP
	eR = *(*float64)(unsafe.Add(a, uint32(aI+aK+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = eR
ar:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bi
	Fn10157(m, b+928, b+304, 214584, 3322392)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bk
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dT
	Fn9881(m, b+928, b+288, b+272)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aL = 0
	eS = *(*float64)(unsafe.Add(a, uint32(l2)))
	dU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dU == 7 {
		goto as
	}
	v = aL
at:
	if v == 0 {
		w = aL
		goto au
	}
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = cj
au:
	if w == 0 {
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[38])))
	if int32(uint32(N)>>16) != w {
		goto s
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	aM = c + ck
	aN = N & 65535
	aO = aN << 3
	dV = int64(*(*uint8)(unsafe.Add(a, uint32(aM+aN+aO&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dV
	eT = *(*float64)(unsafe.Add(a, uint32(aM+aO+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = eT
av:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bm
	Fn10157(m, b+928, b+240, 214584, 3322536)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bo
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dZ
	Fn9881(m, b+928, b+224, b+208)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto O
I:
	if ba == 0 {
		goto i
	}
	dj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dk
	bX = Fn10003(m, b+576)
	a = m.M
	if bX == 0 {
		goto i
	}
	goto h
ac:
	n = base.I32_trunc_sat_f64_u(eJ)
	goto ad
o:
	dn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = do
	Fn9162(m, b+928, b+560, 268152, 3321888)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto af
ag:
	p = base.I32_trunc_sat_f64_u(eM)
	goto ah
p:
	du = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dv
	Fn9162(m, b+928, b+480, 268136, 3322032)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto aj
ak:
	r = base.I32_trunc_sat_f64_u(eO)
	goto al
q:
	dC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dD
	Fn9162(m, b+928, b+400, 291664, 3322176)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto an
ao:
	t = base.I32_trunc_sat_f64_u(eQ)
	goto ap
r:
	dQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dR
	Fn9162(m, b+928, b+320, 268136, 3322320)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto ar
as:
	v = base.I32_trunc_sat_f64_u(eS)
	goto at
s:
	dW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dX
	Fn9162(m, b+928, b+256, 268152, 3322464)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto av
J:
	x = base.I32_trunc_sat_f64_u(eU)
	goto K
j:
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d5
	Fn9162(m, b+928, b+192, 291664, 3322608)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto M
P:
	z = base.I32_trunc_sat_f64_u(eW)
	goto Q
k:
	ei = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ej
	Fn9162(m, b+928, b+112, 245536, 3322752)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto S
U:
	B = base.I32_trunc_sat_f64_u(eY)
	goto V
l:
	ev = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ew
	Fn9162(m, b+928, b+64, 245008, 3322896)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn5027(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var be, b, bf, bg, H, c, g, bh, h, y, bi, I, J, K, bj, bk int32
	var bl, bm, bn, bo, bp, L, i, bq, j, z, br, N, O, P, bs, bt int32
	var k, Q, R, bu, bv, S, l, bw, n, A, bx, T, U, V, by, W int32
	var o, bz, p, B, bA, X, Y, Z, bB, bC, bD, bE, bF, bG, bH, q int32
	var r, aa, bI, bJ, bK, bL, bM, bN, bO, ab, s, bP, t, C, bQ, ac int32
	var ad, ae, bR, af, ag, bS, bT, bU, ah, u, bV, v, D, bW, ai, aj int32
	var ak, bX, bY, bZ, al, w, b0, x, E, b1, am, an, ao, b2, b3, b4 int32
	var d, b5, b6, b7, b8, ap, aq, b9, ca, ar, as, cb, cc, at, cd, ce int64
	var au, av, cf, cg, aw, ch, ci, cj, ck, cl, cm, cn, co, ax, ay, cp int64
	var cq, az, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, aA int64
	var aB, cE, cF, cG, cH, aC, cI, cJ, cK, aD, cL, cM, aE, aF, cN, cO int64
	var cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4 int64
	var c5, c6, aG, c7, c8, c9, da, db, dc, dd, de, df, aH, aI, aJ, aK int64
	var aL, dg, F, aM, aN, aO, aP, dh, G, di, dj, dk, dl, dm, dn, do int64
	var dp, dq, dr, ds, dt, du, dv, aQ, dw, dx, dy, aR, dz, dA, dB, dC int64
	var dD, dE, dF, dG, aS, aT, dH, aU, aV, dI, dJ, dK, dL, dM, dN, dO int64
	var dP, aW, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, aX, aY, aZ int64
	var a0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, a1, a2, a3 int64
	var a4, ed, ee, ef, eg int64
	var eh, ei, a5, a6, a7, a8, ej, ek, el, em, en, eo, ep, a9, ba, e float64
	var f, eq, bb, bc, bd, er, es, et, eu, ev, ew, ex, ey float64
	be = m.G0
	b = be - 3408
	m.G0 = b
	if 33030144 <= uint32(b+1360) {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bf-(b+1360)) < 131073 {
		goto h
	}
	Fn8678(m, b+1360)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
h:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = d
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
	H = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	eh = *(*float64)(unsafe.Add(a, uint32(l2)))
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b5 == 7 {
		goto v
	}
	g = H
w:
	if g == 0 {
		h = H
		goto x
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = bh
x:
	if h == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[39])))
	if int32(uint32(y)>>16) != h {
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	I = c + bi
	J = y & 65535
	K = J << 3
	b6 = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = b6
	ei = *(*float64)(unsafe.Add(a, uint32(I+K+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = ei
y:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ap
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ca
	Fn9881(m, b+1344, b+920, b+904)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	ar = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ar
	as = 4631811479262199808
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = as
	cb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ar
	Fn9906(m, b+1136, b+888, b+872)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	if 1 < uint64(at+-1) {
		goto z
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	a6 = float64(0)
	if base.F64_gt(a5, a6)|base.F64_lt(a5, a6) != 1 {
		goto b
	}
c:
	cj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ck
	Fn9907(m, b+1152, b+792)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
A:
	Fn9120(m, b+1328, 2)
	a = m.M
	el = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	k = c + base.I32_trunc_sat_f64_u(el)
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(Q)
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = -4616189618054758400
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(Q)
	R = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	if R != 0 {
		goto B
	}
	bu = Fn10115(m, 305968)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(bu)
	az = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = az
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ct
	Fn9394(m, b+1152, b+728, 2223528, b+712)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
C:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cz
	S = 0
	em = *(*float64)(unsafe.Add(a, uint32(l2)))
	cA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cA == 7 {
		goto D
	}
	l = S
E:
	if l == 0 {
		n = S
		goto F
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = bw
F:
	if n == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[41])))
	if int32(uint32(A)>>16) != n {
		goto j
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	T = c + bx
	U = A & 65535
	V = U << 3
	cB = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cB
	en = *(*float64)(unsafe.Add(a, uint32(T+V+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = en
G:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aA
	W = 0
	eo = *(*float64)(unsafe.Add(a, uint32(l2)))
	cE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cE == 7 {
		goto H
	}
	o = W
I:
	if o == 0 {
		p = W
		goto J
	}
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = bz
J:
	if p == 0 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[42])))
	if int32(uint32(B)>>16) != p {
		goto k
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	X = c + bA
	Y = B & 65535
	Z = Y << 3
	cF = int64(*(*uint8)(unsafe.Add(a, uint32(X+Y+Z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cF
	ep = *(*float64)(unsafe.Add(a, uint32(X+Z+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = ep
K:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aC
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cI
	if base.I32_wrap_i64(aC) != 6 {
		goto L
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cK
	Fn8778(m, b+1056, b+584)
	a = m.M
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if 1 < uint64(aD+-1) {
		goto M
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	ba = float64(0)
	if base.F64_gt(a9, ba)|base.F64_lt(a9, ba) == 1 {
		goto l
	}
m:
	bH = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	q = Fn10049(m, bH, 72)
	a = m.M
	r = c + q
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = q + 16
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = aa
	c5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c6
	Fn10109(m, q, aa, b+472)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	aG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aG
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(q)
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	da = *(*int64)(unsafe.Add(a, uint32(l2)))
	db = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c9
	Fn9302(m, b+1152, b+456, b+440, b+424)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dd
N:
	de = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = df
O:
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = -536561674049304
	e = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	aJ = aI + -1
	if 3 < uint64(aJ) {
		goto d
	}
	switch base.I32_wrap_i64(aJ) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto P
	}
	aK = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(aK) {
		goto Q
	}
	aL = aK
R:
	F = aL
n:
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = -2234207627640831
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = -2234207627640832
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = F
	f = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	aN = aM + -1
	if 3 < uint64(aN) {
		goto e
	}
	switch base.I32_wrap_i64(aN) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto S
	}
	aO = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(aO) {
		goto T
	}
	aP = aO
U:
	G = aP
o:
	di = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = G
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dl = *(*int64)(unsafe.Add(a, uint32(l2)))
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dk
	Fn9895(m, b+1152, b+408, b+392, b+376, 5, b+984)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dp
	bK = *(*int32)(unsafe.Add(a, uint32(b)+1336))
	if bK == 0 {
		goto V
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dt
	Fn9166(m, b+1200, b+360, 135176, b+344, 3498288, 1)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dv
	Fn10157(m, b+1152, b+328, 135176, 3498360)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aQ
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dw
	if base.I32_wrap_i64(aQ) != 72 {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 1
	eq = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	bN = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(eq))))
	bb = base.F64_convert_i32_u(bN)
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = bb
	bd = bb
X:
	if base.F64_eq(bd, float64(0)) != 0 {
		goto p
	}
f:
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dP
	Fn10157(m, b+1152, b+200, 3152, 2223600)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aW
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dQ
	if aW != 1 {
		goto Y
	}
	eu = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	if base.F64_eq(eu, float64(-1)) != 0 {
		goto Z
	}
Y:
	dR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dS
	ah = 0
	ev = *(*float64)(unsafe.Add(a, uint32(l2)))
	dT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dT == 7 {
		goto aa
	}
	u = ah
ab:
	if u == 0 {
		v = ah
		goto ac
	}
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = bV
ac:
	if v == 0 {
		goto q
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[43])))
	if int32(uint32(D)>>16) != v {
		goto q
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	ai = c + bW
	aj = D & 65535
	ak = aj << 3
	dU = int64(*(*uint8)(unsafe.Add(a, uint32(ai+aj+ak&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dU
	ew = *(*float64)(unsafe.Add(a, uint32(ai+ak+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = ew
ad:
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d0
	Fn10157(m, b+1152, b+168, 3152, 2223672)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aY
	aZ = 4688762058412392448
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aZ
	a0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = a0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aX
	Fn9933(m, b+1152, b+152, b+136, b+120, b+104, b+88)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
Z:
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = d8
	al = 0
	ex = *(*float64)(unsafe.Add(a, uint32(l2)))
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d9 == 7 {
		goto ae
	}
	w = al
af:
	if w == 0 {
		x = al
		goto ag
	}
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = b0
ag:
	if x == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[44])))
	if int32(uint32(E)>>16) != x {
		goto r
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	am = c + b1
	an = E & 65535
	ao = an << 3
	ea = int64(*(*uint8)(unsafe.Add(a, uint32(am+an+ao&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ea
	ey = *(*float64)(unsafe.Add(a, uint32(am+ao+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = ey
s:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = a2
	a3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = a3
	a4 = 4682324692709670912
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a1
	ed = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ee = *(*int64)(unsafe.Add(a, uint32(l2)))
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ed
	Fn9876(m, l0, b+56, b+40, b+24, b+8)
	a = m.M
	b3 = m.ExcPending
	if b3 == 0 {
		m.G0 = b + 3408
		return
	}
a:
	return
v:
	g = base.I32_trunc_sat_f64_u(eh)
	goto w
i:
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = b8
	Fn9162(m, b+1152, b+936, 244960, 3497928)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto y
g:
	L = 0
	ej = *(*float64)(unsafe.Add(a, uint32(l2)))
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cl == 7 {
		goto ah
	}
	i = L
ai:
	if i == 0 {
		j = L
		goto aj
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = bq
aj:
	if j == 0 {
		goto t
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[45])))
	if int32(uint32(z)>>16) != j {
		goto t
	}
	br = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	N = c + br
	O = z & 65535
	P = O << 3
	cm = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cm
	ek = *(*float64)(unsafe.Add(a, uint32(N+P+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = ek
ak:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ax
	cp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cq
	Fn9881(m, b+1152, b+760, b+744)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto A
b:
	au = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = au
	av = 4639270566145032192
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = av
	cf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = au
	Fn9906(m, b+1104, b+840, b+824)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if 1 < uint64(aw+-1) {
		goto al
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	a8 = float64(0)
	if base.F64_gt(a7, a8)|base.F64_lt(a7, a8) == 1 {
		goto c
	}
	goto g
z:
	if at == 0 {
		goto b
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ce
	bm = Fn10003(m, b+856)
	a = m.M
	if bm != 0 {
		goto c
	}
	goto b
al:
	if aw == 0 {
		goto g
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ci
	bo = Fn10003(m, b+808)
	a = m.M
	if bo == 0 {
		goto g
	}
	goto c
ah:
	i = base.I32_trunc_sat_f64_u(ej)
	goto ai
t:
	cn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = co
	Fn9162(m, b+1152, b+776, 227976, 3498000)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto ak
B:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(R)
	goto C
D:
	l = base.I32_trunc_sat_f64_u(em)
	goto E
j:
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cD
	Fn9162(m, b+1152, b+696, 305520, 3498072)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto G
H:
	o = base.I32_trunc_sat_f64_u(eo)
	goto I
k:
	cG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cH
	Fn9162(m, b+1152, b+680, 305824, 3498144)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto K
L:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cW
	Fn10157(m, b+1168, b+664, 207472, 6207504)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c4
	Fn9876(m, b+1232, b+648, b+632, b+616, b+600)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto O
l:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aE
	Fn10157(m, b+1184, b+552, 207472, 3498216)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cU
	Fn9876(m, b+1216, b+536, b+520, b+504, b+488)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto N
M:
	if aD == 0 {
		goto m
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cM
	bC = Fn10003(m, b+568)
	a = m.M
	if bC == 0 {
		goto m
	}
	goto l
d:
	F = aI<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto n
P:
	if base.F64_ge(e, float64(0)) == 0 {
		goto am
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto d
	}
am:
	dg = Fn9997(m, e)
	a = m.M
	F = dg
	goto n
Q:
	aL = 9221120237041090560
	goto R
e:
	G = aM<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto o
S:
	if base.F64_ge(f, float64(0)) == 0 {
		goto an
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto e
	}
an:
	dh = Fn9997(m, f)
	a = m.M
	G = dh
	goto o
T:
	aP = 9221120237041090560
	goto U
V:
	Fn10017(m, 42, 96824)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	dz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dA
	ab = 0
	er = *(*float64)(unsafe.Add(a, uint32(l2)))
	dB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dB == 7 {
		goto ao
	}
	s = ab
ap:
	if s == 0 {
		t = ab
		goto aq
	}
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = bP
aq:
	if t == 0 {
		goto u
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[46])))
	if int32(uint32(C)>>16) != t {
		goto u
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	ac = c + bQ
	ad = C & 65535
	ae = ad << 3
	dC = int64(*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dC
	es = *(*float64)(unsafe.Add(a, uint32(ac+ae+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = es
ar:
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dG
	aS = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aS
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(l1)
	af = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_u(af)
	ag = c + af
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(ag)+1232)))
	et = *(*float64)(unsafe.Add(a, uint32(ag)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aT
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dH
	Fn10157(m, b+1152, b+280, 301696, 3498504)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aV
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dK
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dN
	Fn9876(m, b+1152, b+264, b+248, b+232, b+216)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto f
as:
	if base.I32_wrap_i64(aR) != 1 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(bc) != 0 {
		goto f
	}
	goto p
W:
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dy
	Fn9872(m, b+1296, b+312)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bc = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	if aR != 1 {
		goto as
	}
	bd = bc
	goto X
ao:
	s = base.I32_trunc_sat_f64_u(er)
	goto ap
u:
	dD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dE
	Fn9162(m, b+1152, b+296, 245448, 3498432)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto ar
aa:
	u = base.I32_trunc_sat_f64_u(ev)
	goto ab
q:
	dV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dW
	Fn9162(m, b+1152, b+184, 267784, 3498576)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto ad
ae:
	w = base.I32_trunc_sat_f64_u(ex)
	goto af
r:
	eb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ec
	Fn9162(m, b+1152, b+72, 245008, 3498648)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto s
	goto s
}
func Fn5474(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bc, b, bd, be, V, d, v, bf, W, bg, bh, bi, bj, w, bk, bl int32
	var bm, bn, bo, bp, bq, br, bs, bt, bu, J, K, X, L, e, Y, bv int32
	var bw, Z, bx, by, bz, bA, aa, bB, bC, bD, ab, x, ac, ad, N, ae int32
	var af, O, ag, r, bE, bF, ah, bG, bH, ai, aj, P, y, bI, bJ, bK int32
	var bL, f, ak, bM, z, al, g, bN, bO, bP, am, bQ, bR, bS, bT, bU int32
	var bV, an, ao, bW, p, bX, bY, bZ, ap, aq, Q, A, b0, b1, b2, b3 int32
	var h, ar, b4, B, as, at, i, au, R, b5, b6, b7, av, b8, b9, ca int32
	var cb, cc, cd, ce, cf int32
	var c, aw, cg, ch, ci, ax, ay, cj, ck, cl, cm, az, cn, C, co, cp int64
	var cq, cr, aA, D, cs, aB, E, ct, cu, cv, aC, aD, q, aE, cw, cx int64
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, aF, aG, cI, cJ, cK, cL int64
	var F, cM, cN, cO, cP, aH, cQ, aI, aJ, cR, cS, cT, cU, j, cV, cW int64
	var cX, cY, k, aK, aL, cZ, c0, c1, c2, c3, c4, c5, c6, c7, aM, l int64
	var aN, aO, c8, aP, c9, da, db, dc, dd, de, S, n, df, dg, dh, di int64
	var dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, aQ, aR, dv, aS int64
	var dw, dx, dy, dz, dA, aT, dB, G, aU, dC, dD, dE, dF, dG, aV, aW int64
	var aX, dH, aY, dI, T, s, aZ, a0, a1, dJ, dK, a2, dL, dM, o, dN int64
	var dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, a3 int64
	var a4, d3, a5, d4, d5, d6, d7, d8, a6, d9, H, a7, ea, eb, ec, ed int64
	var ee int64
	var ef, eg, eh, ei, ej, ek, I, a8, a9, el, em, en, U, t, u, ba float64
	var bb, eo, ep float64
	bc = m.G0
	b = bc - 3520
	m.G0 = b
	if 33030144 <= uint32(b+1472) {
		goto s
	}
	bd = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bd-(b+1472)) < 131073 {
		goto s
	}
	Fn8678(m, b+1472)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
s:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = c
	V = 2
	Fn9120(m, b+1440, V)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	ef = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	v = d + base.I32_trunc_sat_f64_u(ef)
	*(*uint8)(unsafe.Add(a, uint32(v)+16)) = uint8(V)
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = 4607182418800017408
	bf = 1
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(bf)
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[47])))
	if W != 0 {
		goto z
	}
	bg = Fn10115(m, 449576)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(bg)
	aw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aw
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ci
	Fn9394(m, b+1456, b+928, 2265216, b+912)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
A:
	ax = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ax
	ay = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ay
	cj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ax
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cm
	Fn9304(m, b+1456, b+896, b+880, b+864)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = az
	cn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = cn
	if base.I32_wrap_i64(az) == 0 {
		goto B
	}
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = C
	co = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = C
	Fn9166(m, b+1232, b+848, 449600, b+832, 3982704, 1)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cr
	w = d + l1
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(w)+2240)))
	eg = *(*float64)(unsafe.Add(a, uint32(w)+2232))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = eg
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = D
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cs
	Fn9881(m, b+1424, b+816, b+800)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(w)+2256)))
	eh = *(*float64)(unsafe.Add(a, uint32(w)+2248))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = eh
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = E
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ct
	Fn9881(m, b+1408, b+784, b+768)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = cv
	aC = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aC
	aD = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aD
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = q
	aE = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = q
	Fn9121(m, b+1232, b+752, b+736, b+720)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cx
	bn = *(*int32)(unsafe.Add(a, uint32(b)+1464))
	if bn == 0 {
		goto C
	}
	cy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cB
	Fn9166(m, b+1376, b+704, 449600, b+688, 3982776, 1)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cF
	Fn9551(m, b+1456, b+672)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	ei = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	bq = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(ei))+12))
	if bq == 0 {
		goto D
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cH
	Fn10157(m, b+1232, b+656, 435952, 3982848)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aF
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cJ
	Fn9881(m, b+1232, b+640, b+624)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cL
E:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aH
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = cQ
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aI
	aJ = aH & 4294967295
	if aJ == 72 {
		J = 0
		goto F
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cS
	Fn9115(m, b+1360, b+576)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cU
	Fn10116(m, b+560)
	a = m.M
	ej = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	J = base.I32_trunc_sat_f64_u(ej)
F:
	K = d + J
	ek = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	X = base.I32_trunc_sat_f64_u(ek)
	L = d + X
	e = 0
	I = float64(0)
b:
	if aJ != 72 {
		goto G
	}
	Y = *(*int32)(unsafe.Add(a, uint32(L)))
	if Y <= e {
		goto c
	}
	if uint32(Y) <= uint32(e) {
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if uint32(bv) <= uint32(e) {
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(L)+4))
	j = *(*int64)(unsafe.Add(a, uint32(d+bw+e<<3)))
	if j == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(j) {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = j
e:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aX
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dH
	if base.I32_wrap_i64(aX) != 0 {
		goto I
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(X)
	aY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aY
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dI
	Fn9424(m, b+1312, b+256, e)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
I:
	p = e + 1
f:
	T = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = T
	s = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = s
	aZ = 4686476173738246144
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aZ
	a0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aZ
	u = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	Fn9903(m, b+1072, b+240, b+224)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if 1 < uint64(a1+-1) {
		goto J
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	bb = float64(0)
	if base.F64_gt(ba, bb)|base.F64_lt(ba, bb) == 1 {
		e = p
		goto b
	}
t:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	if a2 == 0 {
		goto u
	}
	if a2 != 7 {
		goto K
	}
	eo = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	if base.I32_trunc_sat_f64_u(eo) == 0 {
		goto u
	}
K:
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dM
	bZ = 3
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(ap<<1)+uint32(_consts[49]))))
	Q = ap * 12
	A = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[50])))
	b0 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[51])))
	if uint32(b0) <= uint32(A) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[50]))) = A + aq
	b1 = *(*int32)(unsafe.Add(a, _consts[52]))
	b2 = 72
	*(*uint8)(unsafe.Add(a, uint32(b1+int32(uint32(A)>>4)))) = uint8(b2)
	h = A
M:
	ar = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[0]))
	B = b4 + h
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = bZ
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(B))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(b)+1432))
	if as != 72 {
		goto N
	}
	if s != 1 {
		goto g
	}
	if base.F64_gt(u, float64(-1)) == 0 {
		goto v
	}
	if base.F64_lt(u, float64(4.294967296e+09)) == 0 {
		goto v
	}
	i = base.I32_trunc_sat_f64_u(u)
O:
	if 2147483646 < uint32(i) {
		goto w
	}
	if base.F64_ne(u, base.F64_convert_i32_u(i)) != 0 {
		goto w
	}
	ep = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	au = base.I32_trunc_sat_f64_u(ep)
	R = d + au
	b5 = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(b5) <= uint32(i) {
		goto h
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if uint32(b6) <= uint32(i) {
		goto h
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	o = *(*int64)(unsafe.Add(a, uint32(d+b7+i<<3)))
	if o == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(o) {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = o
i:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = a4
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = d3
	if base.I32_wrap_i64(a4) != 0 {
		goto Q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(au)
	a5 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a5
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d4
	Fn9424(m, b+1280, b+96, i)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
Q:
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = d6
j:
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d8
	Fn10112(m, h, 0, b+80)
	a = m.M
	a6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a6
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = I
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d9
	Fn10112(m, h, 1, b+64)
	a = m.M
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	Fn10112(m, h, 2, b+48)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(h)
	a7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a7
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b))) = ee
	Fn9901(m, b+1232, b+32, b+16, b)
	a = m.M
	cd = m.ExcPending
	if cd == 0 {
		e = p
		I = base.F64_add(I, float64(1))
		goto b
	}
a:
	return
z:
	*(*uint16)(unsafe.Add(a, uint32(v)+6)) = uint16(W)
	goto A
B:
	Fn10017(m, 42, 96824)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn10017(m, 42, 96824)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = F
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = F
	Fn8739(m, b+1232, b+608, b+592)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cP
	goto E
d:
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aW
	goto e
c:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	if c1 != 0 {
		goto R
	}
	if J == 0 {
		goto S
	}
R:
	Fn10117(m)
	a = m.M
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c3
	Fn9116(m, b+1232, b+512)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
S:
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c5
	Fn9551(m, b+1232, b+496)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = c7
	el = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	ab = base.I32_trunc_sat_f64_u(el)
	x = d + ab
	ac = *(*int32)(unsafe.Add(a, uint32(x)))
	if ac < 1 {
		goto T
	}
	em = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	ad = base.I32_trunc_sat_f64_u(em)
	N = d + ad
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	en = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	ae = 0
	af = *(*int32)(unsafe.Add(a, uint32(b)+1416))
	O = d
	ag = ac
	r = ae
	U = I
U:
	if uint32(ag) <= uint32(r) {
		goto k
	}
	bE = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if uint32(bE) <= uint32(r) {
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(x)+4))
	l = *(*int64)(unsafe.Add(a, uint32(O+bF)))
	if l == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(l) {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = l
l:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aO
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = c8
	if base.I32_wrap_i64(aO) != 0 {
		goto W
	}
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(ab)
	aP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aP
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c9
	Fn9424(m, b+1232, b+480, r)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = db
W:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = dd
	if base.B2i32(aM == 0)|base.B2i32(aM == 7)&base.B2i32(base.I32_trunc_sat_f64_u(en) == ae) != 0 {
		goto X
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	de = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = de
	S = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = S
	bH = 3
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(ai<<1)+uint32(_consts[49]))))
	P = ai * 12
	y = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[50])))
	bI = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[51])))
	if uint32(bI) <= uint32(y) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[50]))) = y + aj
	bJ = *(*int32)(unsafe.Add(a, _consts[52]))
	bK = 72
	*(*uint8)(unsafe.Add(a, uint32(bJ+int32(uint32(y)>>4)))) = uint8(bK)
	f = y
Z:
	ak = 0
	bM = *(*int32)(unsafe.Add(a, _consts[0]))
	z = bM + f
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bH
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(z))) = ak
	if af != 72 {
		goto aa
	}
	if S != 1 {
		goto m
	}
	if base.F64_gt(t, float64(-1)) == 0 {
		goto x
	}
	if base.F64_lt(t, float64(4.294967296e+09)) == 0 {
		goto x
	}
	g = base.I32_trunc_sat_f64_u(t)
ab:
	if 2147483646 < uint32(g) {
		goto y
	}
	if base.F64_ne(t, base.F64_convert_i32_u(g)) != 0 {
		goto y
	}
	bN = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(bN) <= uint32(g) {
		goto n
	}
	bO = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if uint32(bO) <= uint32(g) {
		goto n
	}
	bP = *(*int32)(unsafe.Add(a, uint32(N)+4))
	n = *(*int64)(unsafe.Add(a, uint32(d+bP+g<<3)))
	if n == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(n) {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = n
o:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aR
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dv
	if base.I32_wrap_i64(aR) != 0 {
		goto ad
	}
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(ad)
	aS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aS
	dw = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dw
	Fn9424(m, b+1328, b+368, g)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
ad:
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dy
p:
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dA
	Fn10112(m, f, 0, b+352)
	a = m.M
	aT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aT
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = U
	dB = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dB
	Fn10112(m, f, 1, b+336)
	a = m.M
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = G
	Fn10112(m, f, 2, b+320)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(f)
	aU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aU
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dG
	Fn9901(m, b+1232, b+304, b+288, b+272)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	an = r + 1
	ao = *(*int32)(unsafe.Add(a, uint32(x)))
	if an < ao {
		O = O + 8
		ag = ao
		r = an
		U = base.F64_add(U, float64(1))
		goto U
	}
T:
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	*(*int64)(unsafe.Add(a, uint32(l0))) = aV
	m.G0 = b + 3520
	return
G:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cW
	Fn9207(m, b+1232, b+544)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cY
	by = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(by) < 3 {
		goto q
	}
	bz = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if uint32(bz) <= 2 {
		goto q
	}
	bA = *(*int32)(unsafe.Add(a, uint32(K)+4))
	k = *(*int64)(unsafe.Add(a, uint32(d+bA)+16))
	if k == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(k) {
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = k
r:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if 1 < uint64(aL+-1) {
		goto af
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	a9 = float64(0)
	if base.F64_gt(a8, a9)|base.F64_lt(a8, a9) != 1 {
		p = e
		goto f
	}
	goto c
H:
	if j&4398046511104 != 0 {
		Z = b + 1232
		*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto e
q:
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aK
	goto r
ae:
	if k&4398046511104 != 0 {
		aa = b + 1088
		*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aa))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto r
af:
	if aL == 0 {
		p = e
		goto f
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c0
	bB = Fn10003(m, b+528)
	a = m.M
	if bB == 0 {
		p = e
		goto f
	}
	goto c
k:
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aN
	goto l
V:
	if l&4398046511104 != 0 {
		ah = b + 1232
		*(*int64)(unsafe.Add(a, uint32(ah)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ah))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto l
n:
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aQ
	goto o
X:
	Fn10017(m, 42, 97192)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	bL = Fn10019(m, aj, 72)
	a = m.M
	f = bL
	goto Z
m:
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ds
	Fn9878(m, b+1232, b+432, b+416)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = du
	goto p
aa:
	if af&-129 != 67 {
		goto m
	}
	if S != 1 {
		goto m
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dm
	Fn9060(m, b+1232, b+464, b+448)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = do
	goto p
x:
	if base.F64_gt(t, float64(0)) != 0 {
		goto ag
	}
	al = 0
ah:
	g = al
	goto ab
ag:
	al = -1
	goto ah
y:
	df = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = di
	Fn9878(m, b+1344, b+400, b+384)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto p
ac:
	if n&4398046511104 != 0 {
		am = b + 1232
		*(*int64)(unsafe.Add(a, uint32(am)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(am))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto o
J:
	if a1 == 0 {
		goto t
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dK
	bY = Fn10003(m, b+208)
	a = m.M
	if bY != 0 {
		e = p
		goto b
	}
	goto t
h:
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = a3
	goto i
u:
	Fn10017(m, 42, 97192)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	b3 = Fn10019(m, aq, 72)
	a = m.M
	h = b3
	goto M
g:
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d0
	Fn9878(m, b+1232, b+160, b+144)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = d2
	goto j
N:
	if as&-129 != 67 {
		goto g
	}
	if s != 1 {
		goto g
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dU
	Fn9060(m, b+1232, b+192, b+176)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dW
	goto j
v:
	if base.F64_gt(u, float64(0)) != 0 {
		goto ai
	}
	at = 0
aj:
	i = at
	goto O
ai:
	at = -1
	goto aj
w:
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dQ
	Fn9878(m, b+1296, b+128, b+112)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto j
P:
	if o&4398046511104 != 0 {
		av = b + 1232
		*(*int64)(unsafe.Add(a, uint32(av)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(av))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto i
}
func Fn7472(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bA, b, bB, bC, X, c, e, bD, f, E, bE, Y, Z, aa, bF, bG int32
	var bH, bI, ab, g, bJ, h, F, bK, ac, ad, ae, bL, af, ag, ah, bM int32
	var bN, bO, ai, i, bP, j, G, bQ, aj, ak, al, bR, bS, am, k, bT int32
	var l, H, bU, an, ao, ap, bV, bW, bX, bY, aq, n, bZ, o, I, b0 int32
	var ar, as, at, b1, b2, au, b3, b4, av, p, b5, q, J, b6, aw, ax int32
	var ay, b7, b8, az, r, b9, s, K, ca, aA, aB, aC, cb, cc, aD, t int32
	var cd, u, L, ce, aE, aF, aG, cf, cg, ch, aH, v, ci, w, N, cj int32
	var aI, aJ, aK, ck, cl, cm, cn, aL, x, co, y, O, cp, aM, aN, aO int32
	var cq, cr, cs, aP, z, ct, A, P, cu, aQ, aR, aS, cv, cw, cx, cy int32
	var cz, aT, B, cA, C, Q, cB, aU, aV, aW, cC, D, cD, cE int32
	var d, cF, cG, cH, cI, aX, aY, cJ, cK, aZ, a0, cL, cM, a1, cN, cO int64
	var cP, cQ, cR, cS, cT, cU, a2, a3, a4, a5, cV, cW, cX, cY, cZ, c0 int64
	var c1, c2, c3, c4, c5, c6, c7, R, S, a6, a7, c8, c9, da, db, dc int64
	var dd, de, df, a8, a9, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq int64
	var dr, ba, bb, bc, ds, bd, be, dt, du, dv, dw, dx, dy, dz, dA, bf int64
	var dB, bg, dC, dD, bh, dE, dF, dG, dH, T, U, bi, bj, dI, dJ, dK int64
	var dL, dM, dN, bk, bl, dO, dP, dQ, dR, dS, dT, bm, bn, dU, dV, dW int64
	var dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, V, W, bo, bp, d8 int64
	var d9, bq, ea, eb, ec, ed, ee, ef, br, bs, eg, eh, ei, ej, ek, el int64
	var em, en, eo, ep, bt, bu, eq, er, es, et, eu, ev, ew, ex int64
	var ey, ez, bv, bw, eA, eB, bx, eC, eD, eE, eF, eG, eH, eI, eJ, eK float64
	var eL, eM, eN, eO, eP, eQ, eR, eS, eT, by, bz, eU, eV, eW, eX float64
	bA = m.G0
	b = bA - 3200
	m.G0 = b
	if 33030144 <= uint32(b+1152) {
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bB-(b+1152)) < 131073 {
		goto b
	}
	Fn8678(m, b+1152)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = d
	X = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ey = *(*float64)(unsafe.Add(a, uint32(l2)))
	cF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cF == 7 {
		goto t
	}
	e = X
u:
	if e == 0 {
		f = X
		goto v
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = bD
v:
	if f == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[53])))
	if int32(uint32(E)>>16) != f {
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	Y = c + bE
	Z = E & 65535
	aa = Z << 3
	cG = int64(*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cG
	ez = *(*float64)(unsafe.Add(a, uint32(Y+aa+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = ez
w:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aX
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cK
	Fn9881(m, b+1136, b+832, b+816)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	aZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aZ
	a0 = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = a0
	cL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aZ
	Fn9906(m, b+992, b+800, b+784)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if 1 < uint64(a1+-1) {
		goto x
	}
	bv = *(*float64)(unsafe.Add(a, uint32(b)+992))
	bw = float64(0)
	if base.F64_gt(bv, bw)|base.F64_lt(bv, bw) == 1 {
		goto d
	}
e:
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dP
	aH = 0
	eQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	dQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dQ == 7 {
		goto y
	}
	v = aH
z:
	if v == 0 {
		w = aH
		goto A
	}
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = ci
A:
	if w == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[54])))
	if int32(uint32(N)>>16) != w {
		goto f
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	aI = c + cj
	aJ = N & 65535
	aK = aJ << 3
	dR = int64(*(*uint8)(unsafe.Add(a, uint32(aI+aJ+aK&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dR
	eR = *(*float64)(unsafe.Add(a, uint32(aI+aK+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = eR
B:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bm
	dU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dV
	Fn9881(m, b+1088, b+288, b+272)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)+1128))
	if cm == 0 {
		goto C
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dZ
	Fn9166(m, b+1072, b+256, 368, b+240, 3263280, 1)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d3
	aL = 0
	eS = *(*float64)(unsafe.Add(a, uint32(l2)))
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d4 == 7 {
		goto D
	}
	x = aL
E:
	if x == 0 {
		y = aL
		goto F
	}
	co = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = co
F:
	if y == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[55])))
	if int32(uint32(O)>>16) != y {
		goto g
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	aM = c + cp
	aN = O & 65535
	aO = aN << 3
	d5 = int64(*(*uint8)(unsafe.Add(a, uint32(aM+aN+aO&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = d5
	eT = *(*float64)(unsafe.Add(a, uint32(aM+aO+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = eT
G:
	V = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = V
	bo = 4628855992006737920
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bo
	bp = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = V
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d8
	Fn9870(m, b+896, b+208, b+192, b+176)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if 1 < uint64(bq+-1) {
		goto H
	}
	by = *(*float64)(unsafe.Add(a, uint32(b)+896))
	bz = float64(0)
	if base.F64_gt(by, bz)|base.F64_lt(by, bz) == 1 {
		goto h
	}
i:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = 0
I:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+1128))
	if cy == 0 {
		goto J
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = el
	Fn9166(m, b+1040, b+96, 3152, b+80, 3263496, 1)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	aT = 0
	eW = *(*float64)(unsafe.Add(a, uint32(l2)))
	em = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if em == 7 {
		goto K
	}
	B = aT
L:
	if B == 0 {
		C = aT
		goto M
	}
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = cA
M:
	if C == 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[56])))
	if int32(uint32(Q)>>16) != C {
		goto j
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	aU = c + cB
	aV = Q & 65535
	aW = aV << 3
	en = int64(*(*uint8)(unsafe.Add(a, uint32(aU+aV+aW&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = en
	eX = *(*float64)(unsafe.Add(a, uint32(aU+aW+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = eX
k:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = 4681900830977163264
	D = b + 864
N:
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 195
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	et = *(*int64)(unsafe.Add(a, uint32(l2)))
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = es
	ew = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ex
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	cD = m.ExcPending
	if cD == 0 {
		m.G0 = b + 3200
		return
	}
a:
	return
t:
	e = base.I32_trunc_sat_f64_u(ey)
	goto u
c:
	cH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cI
	Fn9162(m, b+1008, b+848, 244960, 3262344)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto w
J:
	Fn10017(m, 42, 96824)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cQ
	ab = 0
	eA = *(*float64)(unsafe.Add(a, uint32(l2)))
	cR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cR == 7 {
		goto O
	}
	g = ab
P:
	if g == 0 {
		h = ab
		goto Q
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = bJ
Q:
	if h == 0 {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[57])))
	if int32(uint32(F)>>16) != h {
		goto l
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	ac = c + bK
	ad = F & 65535
	ae = ad << 3
	cS = int64(*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cS
	eB = *(*float64)(unsafe.Add(a, uint32(ac+ae+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = eB
R:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = a3
	a4 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = a4
	bx = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = bx
	af = c + l1
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(ag)
	ah = c + ag
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(ah)+320)))
	eC = *(*float64)(unsafe.Add(a, uint32(ah)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = a5
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cV
	Fn10157(m, b+1024, b+736, 245976, 3262488)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cY
	Fn9870(m, b+1008, b+720, b+704, b+688)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c3
	Fn9907(m, b+1008, b+672)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	ai = 0
	eD = *(*float64)(unsafe.Add(a, uint32(l2)))
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c4 == 7 {
		goto S
	}
	i = ai
T:
	if i == 0 {
		j = ai
		goto U
	}
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = bP
U:
	if j == 0 {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[58])))
	if int32(uint32(G)>>16) != j {
		goto m
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	aj = c + bQ
	ak = G & 65535
	al = ak << 3
	c5 = int64(*(*uint8)(unsafe.Add(a, uint32(aj+ak+al&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = c5
	eE = *(*float64)(unsafe.Add(a, uint32(aj+al+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = eE
V:
	R = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = R
	a6 = 4626604192193052672
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = a6
	a7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = S
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a6
	Fn9870(m, b+1008, b+640, b+624, b+608)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = db
	am = 0
	eF = *(*float64)(unsafe.Add(a, uint32(l2)))
	dc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dc == 7 {
		goto W
	}
	k = am
X:
	if k == 0 {
		l = am
		goto Y
	}
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = bT
Y:
	if l == 0 {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[59])))
	if int32(uint32(H)>>16) != l {
		goto n
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	an = c + bU
	ao = H & 65535
	ap = ao << 3
	dd = int64(*(*uint8)(unsafe.Add(a, uint32(an+ao+ap&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dd
	eG = *(*float64)(unsafe.Add(a, uint32(an+ap+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = eG
Z:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a8
	dg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dh
	Fn9881(m, b+1088, b+576, b+560)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b)+1128))
	if bX == 0 {
		goto aa
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dl
	Fn9166(m, b+1072, b+544, 141216, b+528, 3262704, 1)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dn
	aq = 0
	eH = *(*float64)(unsafe.Add(a, uint32(l2)))
	do = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if do == 7 {
		goto ab
	}
	n = aq
ac:
	if n == 0 {
		o = aq
		goto ad
	}
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bZ
ad:
	if o == 0 {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[60])))
	if int32(uint32(I)>>16) != o {
		goto o
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	ar = c + b0
	as = I & 65535
	at = as << 3
	dp = int64(*(*uint8)(unsafe.Add(a, uint32(ar+as+at&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dp
	eI = *(*float64)(unsafe.Add(a, uint32(ar+at+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = eI
ae:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = bx
	b2 = *(*int32)(unsafe.Add(a, uint32(af)))
	au = c + b2
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(au)+320)))
	eJ = *(*float64)(unsafe.Add(a, uint32(au)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bc
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ds
	Fn10157(m, b+1008, b+496, 245992, 3262848)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = be
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dv
	Fn9870(m, b+1008, b+480, b+464, b+448)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	av = 0
	eK = *(*float64)(unsafe.Add(a, uint32(l2)))
	dx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dx == 7 {
		goto af
	}
	p = av
ag:
	if p == 0 {
		q = av
		goto ah
	}
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = b5
ah:
	if q == 0 {
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[61])))
	if int32(uint32(J)>>16) != q {
		goto p
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	aw = c + b6
	ax = J & 65535
	ay = ax << 3
	dy = int64(*(*uint8)(unsafe.Add(a, uint32(aw+ax+ay&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dy
	eL = *(*float64)(unsafe.Add(a, uint32(aw+ay+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = eL
ai:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bf
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dB
	if base.I32_wrap_i64(bf) == 0 {
		goto aj
	}
	bg = 2
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bg
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dD
	bh = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bg
	Fn9166(m, b+1104, b+416, 263568, b+400, 3262992, 1)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	az = 0
	eM = *(*float64)(unsafe.Add(a, uint32(l2)))
	dE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dE == 7 {
		goto ak
	}
	r = az
al:
	if r == 0 {
		s = az
		goto am
	}
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = b9
am:
	if s == 0 {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[62])))
	if int32(uint32(K)>>16) != s {
		goto q
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	aA = c + ca
	aB = K & 65535
	aC = aB << 3
	dF = int64(*(*uint8)(unsafe.Add(a, uint32(aA+aB+aC&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dF
	eN = *(*float64)(unsafe.Add(a, uint32(aA+aC+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = eN
an:
	T = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = T
	bi = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bi
	bj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = U
	dI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bi
	Fn9870(m, b+1008, b+368, b+352, b+336)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	aD = 0
	eO = *(*float64)(unsafe.Add(a, uint32(l2)))
	dK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dK == 7 {
		goto ao
	}
	t = aD
ap:
	if t == 0 {
		u = aD
		goto aq
	}
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = cd
aq:
	if u == 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[63])))
	if int32(uint32(L)>>16) != u {
		goto r
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	aE = c + ce
	aF = L & 65535
	aG = aF << 3
	dL = int64(*(*uint8)(unsafe.Add(a, uint32(aE+aF+aG&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dL
	eP = *(*float64)(unsafe.Add(a, uint32(aE+aG+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = eP
ar:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = 4681953607535296512
	D = b + 912
	goto N
x:
	if a1 == 0 {
		goto e
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cO
	bI = Fn10003(m, b+768)
	a = m.M
	if bI == 0 {
		goto e
	}
	goto d
O:
	g = base.I32_trunc_sat_f64_u(eA)
	goto P
l:
	cT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cU
	Fn9162(m, b+1008, b+752, 289144, 3262416)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto R
S:
	i = base.I32_trunc_sat_f64_u(eD)
	goto T
m:
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c7
	Fn9162(m, b+1008, b+656, 268080, 3262560)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto V
W:
	k = base.I32_trunc_sat_f64_u(eF)
	goto X
n:
	de = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = df
	Fn9162(m, b+1008, b+592, 269568, 3262632)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto Z
aj:
	Fn10017(m, 42, 96824)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	Fn10017(m, 42, 96824)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	n = base.I32_trunc_sat_f64_u(eH)
	goto ac
o:
	dq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dr
	Fn9162(m, b+1008, b+512, 289144, 3262776)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto ae
af:
	p = base.I32_trunc_sat_f64_u(eK)
	goto ag
p:
	dz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dA
	Fn9162(m, b+1008, b+432, 245536, 3262920)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto ai
ak:
	r = base.I32_trunc_sat_f64_u(eM)
	goto al
q:
	dG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dH
	Fn9162(m, b+1008, b+384, 268080, 3263064)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto an
ao:
	t = base.I32_trunc_sat_f64_u(eO)
	goto ap
r:
	dM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dN
	Fn9162(m, b+1008, b+320, 245008, 3263136)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto ar
y:
	v = base.I32_trunc_sat_f64_u(eQ)
	goto z
f:
	dS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dT
	Fn9162(m, b+1008, b+304, 289056, 3263208)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto B
C:
	Fn10017(m, 42, 96824)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	x = base.I32_trunc_sat_f64_u(eS)
	goto E
g:
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d7
	Fn9162(m, b+1008, b+224, 264544, 3263352)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto G
h:
	aP = 0
	eU = *(*float64)(unsafe.Add(a, uint32(l2)))
	ec = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ec == 7 {
		goto as
	}
	z = aP
at:
	if z == 0 {
		A = aP
		goto au
	}
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = ct
au:
	if A == 0 {
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[64])))
	if int32(uint32(P)>>16) != A {
		goto s
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	aQ = c + cu
	aR = P & 65535
	aS = aR << 3
	ed = int64(*(*uint8)(unsafe.Add(a, uint32(aQ+aR+aS&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ed
	eV = *(*float64)(unsafe.Add(a, uint32(aQ+aS+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = eV
av:
	br = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = br
	eg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eh
	Fn9881(m, b+1056, b+128, b+112)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto I
H:
	if bq == 0 {
		goto i
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eb
	cs = Fn10003(m, b+160)
	a = m.M
	if cs == 0 {
		goto i
	}
	goto h
as:
	z = base.I32_trunc_sat_f64_u(eU)
	goto at
s:
	ee = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ef
	Fn9162(m, b+1008, b+144, 289112, 3263424)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto av
K:
	B = base.I32_trunc_sat_f64_u(eW)
	goto L
j:
	eo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ep
	Fn9162(m, b+1008, b+64, 245008, 3263568)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn7496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var aK, a, aL, aM, n, f, aN, h, o, aO, d, z, aP, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, A, B, g, C, aY, aZ, i, p, a0, e, D int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, E, bo, bp, bq, F, br, bs, bt, bu int32
	var bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV int32
	var c, G, bW, H, I, bX, bY, bZ, b0, J, b1, b2, b3, b4, b5, b6 int64
	var b7, b8, K, L, N, O, b9, u, P, Q, ca, cb, cc, cd, ce, R int64
	var S, cf, cg, T, U, ch, ci, V, cj, ck, cl, cm, cn, co, cp, cq int64
	var cr, W, cs, ct, cu, cv, cw, cx, cy, cz, X, Y, Z, aa, cA, v int64
	var ab, ac, cB, cC, ad, ae, cD, cE, cF, cG, cH, cI, cJ, cK, af, ag int64
	var ah, ai, cL, cM, aj, ak, cN, cO, cP, cQ, cR, cS, q, al, cT, cU int64
	var cV, cW, j, am, an, ao, cX, cY, cZ, c0, c1, c2, c3, c4, r, c5 int64
	var c6, c7, c8, c9, da, db, dc, dd, de, ap, df, dg, aq, ar, dh, di int64
	var dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy int64
	var s, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN int64
	var dO, dP, dQ, as, dR, w, x, t, dS, dT, dU, dV, dW, dX, dY, dZ int64
	var d0, d1, d2, d3, at, d4, d5, au, av, aw, ax, d6, d7, ay, az, d8 int64
	var d9, ea, eb, ec, ed, ee, ef int64
	var y, eg, eh, aA, aB, k, ei, l, ej, ek, el, aC, aD, aE, aF, em float64
	var aG, aH, en, aI, aJ float64
	_ = a8
	aK = m.G0
	a = aK - 5520
	m.G0 = a
	if 33030144 <= uint32(a+1424) {
		goto g
	}
	aL = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(aL-(a+1424)) < 131073 {
		goto g
	}
	Fn8678(m, a+1424)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
g:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = c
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
	y = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+1392)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = 37
	n = *(*int32)(unsafe.Add(b, _consts[0]))
	f = n + l1
	G = int64(*(*uint8)(unsafe.Add(b, uint32(f)+368)))
	eg = *(*float64)(unsafe.Add(b, uint32(f)+360))
	*(*float64)(unsafe.Add(b, uint32(a)+1376)) = eg
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = G
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = bW
	Fn10157(m, a+1360, a+1072, 438432, 3766560)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = H
	h = a + 1200
	o = a + 1056
	aO = m.G0
	d = aO - 48
	m.G0 = d
	z = *(*int32)(unsafe.Add(b, uint32(o)+8))
	if z == 6 {
		goto A
	}
	if z != 33 {
		goto B
	}
	bX = *(*int64)(unsafe.Add(b, uint32(o)+8))
	*(*int64)(unsafe.Add(b, uint32(d)+24)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(o)))
	*(*int64)(unsafe.Add(b, uint32(d)+16)) = bY
	Fn8721(m, d+32, d+16)
	b = m.M
	bZ = *(*int64)(unsafe.Add(b, uint32(d)+40))
	*(*int64)(unsafe.Add(b, uint32(d)+8)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(d)+32))
	*(*int64)(unsafe.Add(b, uint32(d))) = b0
	Fn8779(m, h, d)
	b = m.M
h:
	m.G0 = d + 48
	J = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	if 1 < uint64(J+-1) {
		goto C
	}
	aA = *(*float64)(unsafe.Add(b, uint32(a)+1200))
	aB = float64(0)
	if base.F64_gt(aA, aB)|base.F64_lt(aA, aB) == 1 {
		goto i
	}
j:
	Fn10017(m, 42, 243456)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
A:
	*(*int64)(unsafe.Add(b, uint32(h)+8)) = 2
	aP = *(*int32)(unsafe.Add(b, _consts[0]))
	eh = *(*float64)(unsafe.Add(b, uint32(o)))
	aQ = *(*int32)(unsafe.Add(b, uint32(aP+base.I32_trunc_sat_f64_u(eh))))
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(aQ)+uint32(_consts[12]))))
	*(*float64)(unsafe.Add(b, uint32(h))) = base.F64_convert_i32_u(int32(uint32(aR)>>4) & 1)
	goto h
B:
	*(*int64)(unsafe.Add(b, uint32(h)+8)) = 2
	*(*int64)(unsafe.Add(b, uint32(h))) = 0
	goto h
i:
	Fn9120(m, a+1328, 4)
	b = m.M
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = b4
	Fn10157(m, a+1312, a+1024, 376, 3766632)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = b8
	Fn9306(m, a+3472, a+1008, a+992)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	k = *(*float64)(unsafe.Add(b, uint32(l4)))
	K = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	L = K + -1
	if 3 < uint64(L) {
		goto b
	}
	switch base.I32_wrap_i64(L) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto D
	}
	N = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(N) {
		goto E
	}
	O = N
F:
	u = O
k:
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = u
	P = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = Q
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = cb
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = Q
	Fn9895(m, a+1408, a+976, a+960, a+944, 1, a+1192)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1392)) = y
	cc = int64(*(*uint8)(unsafe.Add(b, uint32(f)+160)))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = cc
	ei = *(*float64)(unsafe.Add(b, uint32(f)+152))
	*(*float64)(unsafe.Add(b, uint32(a)+1376)) = ei
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = ce
	Fn10157(m, a+3472, a+928, 182856, 3766704)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = R
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = cg
	Fn10157(m, a+3472, a+912, 437960, 3766776)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = T
	A = 2
	Fn9120(m, a+1280, A)
	b = m.M
	l = *(*float64)(unsafe.Add(b, uint32(a)+1280))
	B = base.I32_trunc_sat_f64_u(l)
	g = n + B
	ej = *(*float64)(unsafe.Add(b, uint32(a)+1344))
	*(*float64)(unsafe.Add(b, uint32(g)+24)) = ej
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*uint8)(unsafe.Add(b, uint32(g)+16)) = uint8(ch)
	ek = *(*float64)(unsafe.Add(b, uint32(a)+1312))
	*(*float64)(unsafe.Add(b, uint32(g)+32)) = ek
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*uint8)(unsafe.Add(b, uint32(g)+17)) = uint8(ci)
	*(*uint16)(unsafe.Add(b, uint32(g))) = uint16(A)
	C = *(*int32)(unsafe.Add(b, uint32(n)+uint32(_consts[65])))
	if C != 0 {
		goto G
	}
	aY = Fn10115(m, 439992)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1176)) = base.F64_convert_i32_u(aY)
	V = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = V
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = cl
	Fn9394(m, a+3472, a+896, 2259672, a+880)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
H:
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = cn
	i = a + 1160
	p = a + 864
	a0 = m.G0
	e = a0 - 48
	m.G0 = e
	D = *(*int32)(unsafe.Add(b, uint32(p)+8))
	if D == 6 {
		goto I
	}
	if D != 33 {
		goto J
	}
	co = *(*int64)(unsafe.Add(b, uint32(p)+8))
	*(*int64)(unsafe.Add(b, uint32(e)+24)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(p)))
	*(*int64)(unsafe.Add(b, uint32(e)+16)) = cp
	Fn8721(m, e+32, e+16)
	b = m.M
	cq = *(*int64)(unsafe.Add(b, uint32(e)+40))
	*(*int64)(unsafe.Add(b, uint32(e)+8)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(e)+32))
	*(*int64)(unsafe.Add(b, uint32(e))) = cr
	Fn8779(m, i, e)
	b = m.M
l:
	m.G0 = e + 48
	W = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	if 1 < uint64(W+-1) {
		goto K
	}
	aC = *(*float64)(unsafe.Add(b, uint32(a)+1160))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) == 1 {
		goto m
	}
n:
	Fn10017(m, 42, 243456)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	if J == 0 {
		goto j
	}
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = b2
	aS = Fn10003(m, a+1040)
	b = m.M
	if aS == 0 {
		goto j
	}
	goto i
b:
	u = K<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto k
D:
	if base.F64_ge(k, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto b
	}
L:
	b9 = Fn9997(m, k)
	b = m.M
	u = b9
	goto k
E:
	O = 9221120237041090560
	goto F
G:
	*(*uint16)(unsafe.Add(b, uint32(g)+6)) = uint16(C)
	goto H
I:
	*(*int64)(unsafe.Add(b, uint32(i)+8)) = 2
	a1 = *(*int32)(unsafe.Add(b, _consts[0]))
	el = *(*float64)(unsafe.Add(b, uint32(p)))
	a2 = *(*int32)(unsafe.Add(b, uint32(a1+base.I32_trunc_sat_f64_u(el))))
	a3 = int32(*(*uint8)(unsafe.Add(b, uint32(a2)+uint32(_consts[12]))))
	*(*float64)(unsafe.Add(b, uint32(i))) = base.F64_convert_i32_u(int32(uint32(a3)>>4) & 1)
	goto l
J:
	*(*int64)(unsafe.Add(b, uint32(i)+8)) = 2
	*(*int64)(unsafe.Add(b, uint32(i))) = 0
	goto l
m:
	Fn9120(m, a+1264, 4)
	b = m.M
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = cv
	Fn10157(m, a+1248, a+832, 376, 3766848)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = cz
	Fn9306(m, a+3472, a+816, a+800)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	Y = X + -1
	if 3 < uint64(Y) {
		goto c
	}
	switch base.I32_wrap_i64(Y) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto M
	}
	Z = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(Z) {
		goto N
	}
	aa = Z
O:
	v = aa
o:
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = v
	ab = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = ac
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = cC
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = ac
	Fn9895(m, a+1296, a+784, a+768, a+752, 1, a+1152)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = base.B2i32(33030144 <= uint32(a+3472))
	if 33030144 <= uint32(a+3472) {
		goto p
	}
	a9 = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(a9-(a+3472)) < 131073 {
		goto p
	}
	Fn8678(m, a+3472)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
p:
	ad = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = ad
	Fn10157(m, a+1376, a+736, 439800, 3766920)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = cG
	Fn10157(m, a+1344, a+720, 261248, 3766992)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = cK
	Fn7497(m, a+3472, a, a+704, a+688)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if 33030144 <= uint32(a+3472) {
		goto q
	}
	be = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(be-(a+3472)) < 131073 {
		goto q
	}
	Fn8678(m, a+3472)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
q:
	af = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = af
	Fn10157(m, a+3472, a+672, 439760, 3767064)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = ah
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = cM
	Fn10157(m, a+3472, a+656, 437744, 3767136)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = ak
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = cO
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = aj
	Fn7497(m, a+3472, a, a+640, a+624)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if 33030144 <= uint32(a+3472) {
		goto r
	}
	bj = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(bj-(a+3472)) < 131073 {
		goto r
	}
	Fn8678(m, a+3472)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
r:
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = cS
	Fn10157(m, a+3472, a+608, 437976, 3767208)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = q
	al = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = q
	if 1 < uint64(q+-1) {
		goto P
	}
	aE = *(*float64)(unsafe.Add(b, uint32(a)+1376))
	aF = float64(0)
	if base.F64_gt(aE, aF)|base.F64_lt(aE, aF) != 1 {
		goto d
	}
s:
	bC = *(*int32)(unsafe.Add(b, uint32(a)+1400))
	if bC == 0 {
		goto Q
	}
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = dM
	Fn9166(m, a+3472, a+240, 439776, a+224, 3767496, 1)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = dO
	if 33030144 <= uint32(a+3472) {
		goto t
	}
	bE = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(bE-(a+3472)) < 131073 {
		goto t
	}
	Fn8678(m, a+3472)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
t:
	dP = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = dQ
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1376)) = y
	as = int64(*(*uint8)(unsafe.Add(b, uint32(f)+368)))
	en = *(*float64)(unsafe.Add(b, uint32(f)+360))
	*(*float64)(unsafe.Add(b, uint32(a)+1360)) = en
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = as
	dR = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = dR
	Fn10157(m, a+3472, a+208, 438496, 3767568)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = w
	t = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = w
	dS = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = dT
	Fn9870(m, a+3472, a+192, a+176, a+160)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = dV
	bI = *(*int32)(unsafe.Add(b, uint32(a)+1400))
	if bI == 0 {
		goto R
	}
	dW = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = dZ
	Fn9166(m, a+3472, a+144, 439744, a+128, 3767640, 1)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = d3
	Fn10157(m, a+1392, a+112, 438000, 3767712)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	if 1 < uint64(at+-1) {
		goto S
	}
	aI = *(*float64)(unsafe.Add(b, uint32(a)+1392))
	aJ = float64(0)
	if base.F64_gt(aI, aJ)|base.F64_lt(aI, aJ) == 1 {
		goto u
	}
e:
	bR = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if bR == 0 {
		goto T
	}
	ea = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ed
	Fn10004(m, l0, a+16, a)
	b = m.M
U:
	m.G0 = a + 5520
	return
K:
	if W == 0 {
		goto n
	}
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = ct
	a4 = Fn10003(m, a+848)
	b = m.M
	if a4 == 0 {
		goto n
	}
	goto m
c:
	v = X<<43 | base.I64_extend_i32_u(B) | -2251799813685248
	goto o
M:
	if base.F64_ge(l, float64(0)) == 0 {
		goto V
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto c
	}
V:
	cA = Fn9997(m, l)
	b = m.M
	v = cA
	goto o
N:
	aa = 9221120237041090560
	goto O
d:
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = cW
	Fn10157(m, a+3472, a+576, 437744, 3767280)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = j
	am = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = am
	if j == 0 {
		goto v
	}
	em = *(*float64)(unsafe.Add(b, uint32(a)+1328))
	E = base.I32_trunc_sat_f64_u(em)
	if j != 7 {
		goto W
	}
	if E == 0 {
		goto v
	}
W:
	bo = 0
	bp = *(*int32)(unsafe.Add(b, _consts[21]))
	bq = Fn10113(m, bp+2904, bo)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+1312)) = base.F64_convert_i32_u(bq)
	F = base.I32_wrap_i64(j)
	if F == 81 {
		goto X
	}
	if F != 72 {
		goto Y
	}
	br = *(*int32)(unsafe.Add(b, uint32(n+E)+12))
	if br == 0 {
		goto Z
	}
	an = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = an
	Fn10157(m, a+1232, a+416, 97256, 3767352)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = c2
	Fn9870(m, a+3472, a+400, a+384, a+368)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = c4
aa:
	db = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = dc
w:
	dH = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = dI
	goto s
P:
	if q == 0 {
		goto d
	}
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = cU
	bm = Fn10003(m, a+592)
	b = m.M
	if bm != 0 {
		goto s
	}
	goto d
x:
	dF = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = dG
	goto w
f:
	s = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = s
	dz = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = dC
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = s
	Fn9106(m, a+3472, a+464, a+448, a+432)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = dE
	goto x
v:
	Fn10017(m, 42, 97192)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = dq
	Fn10157(m, a+1216, a+304, 97256, 6217008)
	b = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = dw
	Fn9870(m, a+3472, a+288, a+272, a+256)
	b = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = dy
	goto w
X:
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = de
	Fn8778(m, a+1120, a+560)
	b = m.M
	ap = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	if 1 < uint64(ap+-1) {
		goto ab
	}
	aG = *(*float64)(unsafe.Add(b, uint32(a)+1120))
	aH = float64(0)
	if base.F64_gt(aG, aH)|base.F64_lt(aG, aH) == 1 {
		goto y
	}
	goto f
Z:
	r = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = r
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = c8
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = r
	Fn8733(m, a+3472, a+352, a+336, a+320)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = da
	goto aa
y:
	aq = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = aq
	Fn10157(m, a+1232, a+528, 97256, 3767424)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = dm
	Fn9870(m, a+3472, a+512, a+496, a+480)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = do
	goto x
ab:
	if ap == 0 {
		goto f
	}
	df = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = dg
	bv = Fn10003(m, a+544)
	b = m.M
	if bv == 0 {
		goto f
	}
	goto y
R:
	Fn10017(m, 42, 96824)
	b = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn10017(m, 42, 96824)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	if 33030144 <= uint32(a+3472) {
		goto z
	}
	bM = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(bM-(a+3472)) < 131073 {
		goto z
	}
	Fn8678(m, a+3472)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
z:
	au = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = au
	Fn10157(m, a+3472, a+80, 440024, 3767784)
	b = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = aw
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d7
	Fn10157(m, a+3472, a+64, 438000, 3767856)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = az
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = d9
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ay
	Fn7497(m, a+3472, a, a+48, a+32)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto e
S:
	if at == 0 {
		goto e
	}
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = d5
	bL = Fn10003(m, a+96)
	b = m.M
	if bL == 0 {
		goto e
	}
	goto u
T:
	ee = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(l0))) = ef
	goto U
}
func Fn7548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var ax, a, ay, az, aA, x, y, aB, z, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, A, aQ, aR, aS, aT, aU, aV, aW, f int32
	var B, o, h, aX, aY, aZ, a0, a1, C, i, a2, a3, a4, D, a5, a6 int32
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, r int32
	var E, s, F, j, bm, bn, bo, G, bp, bq, br, bs, H, t, bt int32
	var c, bu, bv, u, I, J, K, bw, bx, by, bz, bA, p, bB, bC, bD int64
	var bE, bF, bG, bH, bI, bJ, bK, L, bL, bM, N, O, P, bN, bO, bP int64
	var bQ, bR, bS, bT, Q, R, bU, bV, bW, bX, bY, bZ, q, b0, b1, b2 int64
	var b3, b4, b5, b6, b7, S, b8, T, b9, ca, U, V, cb, cc, cd, ce int64
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu int64
	var cv, cw, cx, cy, cz, cA, k, cB, cC, cD, cE, cF, cG, cH, cI, cJ int64
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, W, X, cT, Y, cU, cV, cW int64
	var cX, cY, Z, cZ, c0, c1, aa, ab, c2, c3, c4, c5, ac, ad, c6, ae int64
	var af, ag, ah, n, ai, c7, c8, d, aj, ak, c9, da, db, dc, dd, de int64
	var df, dg, v, dh, al, am, di, dj, dk, dl, dm, dn, l, do, dp, dq int64
	var dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, an int64
	var ao, dG, ap, dH, dI, dJ, dK, dL, dM, dN, dO, dP, aq, dQ, dR, dS int64
	var dT, dU, ar, as, dV, dW, dX, e, dY, dZ, d0, at, au, d1, d2, d3 float64
	var av, w, d4, g, aw float64
	_, _ = aX, bg
	ax = m.G0
	a = ax - 3600
	m.G0 = a
	if 33030144 <= uint32(a+1520) {
		goto i
	}
	ay = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(ay-(a+1520)) < 131073 {
		goto i
	}
	Fn8678(m, a+1520)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
i:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = c
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = c
	bu = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = bv
	Fn7547(m, a+1488, a+1072)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	if u == 0 {
		goto j
	}
	dT = *(*float64)(unsafe.Add(b, uint32(a)+1488))
	x = base.I32_trunc_sat_f64_u(dT)
	if u != 7 {
		goto v
	}
	if x == 0 {
		goto j
	}
v:
	y = *(*int32)(unsafe.Add(b, _consts[21]))
	aB = Fn10113(m, y+4727, l1)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+1472)) = base.F64_convert_i32_u(aB)
	z = base.I32_wrap_i64(u)
	if z == 81 {
		goto w
	}
	if z != 72 {
		goto x
	}
	aC = 0
	aD = *(*int32)(unsafe.Add(b, _consts[0]))
	aE = *(*int32)(unsafe.Add(b, uint32(aD+x)+12))
	if aE == aC {
		goto y
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = I
	Fn10157(m, a+3584, a+912, 97256, 4459776)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	dU = *(*float64)(unsafe.Add(b, uint32(a)+3584))
	*(*float64)(unsafe.Add(b, uint32(a)+1408)) = dU
	K = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = K
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = bA
	Fn9870(m, a+1440, a+896, a+880, a+864)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
z:
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = bI
k:
	S = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = S
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = b8
	T = S & 4294967295
	if T != 72 {
		goto A
	}
	aP = 0
	A = *(*int32)(unsafe.Add(b, _consts[0]))
	dW = *(*float64)(unsafe.Add(b, uint32(a)+1504))
	aQ = *(*int32)(unsafe.Add(b, uint32(A+base.I32_trunc_sat_f64_u(dW))+12))
	if aQ == aP {
		goto B
	}
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = ca
	Fn10157(m, a+3584, a+688, 212544, 4459920)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = U
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = cc
	Fn9881(m, a+1472, a+672, a+656)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
C:
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = ci
	f = A
D:
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = cq
	dX = *(*float64)(unsafe.Add(b, uint32(a)+1504))
	B = base.I32_trunc_sat_f64_u(dX)
	o = f + B
	h = base.I32_wrap_i64(T)
	aX = base.B2i32(h != 72)
	e = float64(0)
E:
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1488)) = e
	if h != 72 {
		goto F
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = 1
	aY = *(*int32)(unsafe.Add(b, uint32(o)))
	*(*float64)(unsafe.Add(b, uint32(a)+1472)) = base.F64_convert_i32_u(aY)
G:
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	if cv != 1 {
		goto l
	}
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	if cw != 1 {
		goto l
	}
	dY = *(*float64)(unsafe.Add(b, uint32(a)+1488))
	dZ = *(*float64)(unsafe.Add(b, uint32(a)+1472))
	if base.F64_lt(dY, dZ) != 0 {
		goto m
	}
H:
	bg = Fn10113(m, y+4728, l1)
	b = m.M
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = d
	aj = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = d
	ak = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = d
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = de
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = ak
	Fn7549(m, l0, a+576, l1, a+560, a+544, a+528, a+512, a+496, a+480)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if h != 72 {
		goto I
	}
	d1 = *(*float64)(unsafe.Add(b, uint32(a)+1504))
	bi = *(*int32)(unsafe.Add(b, uint32(f+base.I32_trunc_sat_f64_u(d1))))
	*(*float64)(unsafe.Add(b, uint32(a)+1488)) = base.F64_convert_i32_u(bi)
	r = a + 1488
n:
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = 1
	d3 = *(*float64)(unsafe.Add(b, uint32(r)))
	av = base.F64_add(d3, float64(-1))
	*(*float64)(unsafe.Add(b, uint32(a)+1472)) = av
	w = av
J:
	if base.F64_ge(w, float64(0)) == 0 {
		goto K
	}
	d4 = *(*float64)(unsafe.Add(b, uint32(a)+1504))
	E = base.I32_trunc_sat_f64_u(d4)
	s = f + E
	g = w
L:
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1488)) = g
	if h != 72 {
		goto M
	}
	if base.F64_gt(g, float64(-1)) == 0 {
		goto o
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto o
	}
	j = base.I32_trunc_sat_f64_u(g)
N:
	if 2147483646 < uint32(j) {
		goto p
	}
	if base.F64_ne(g, base.F64_convert_i32_u(j)) != 0 {
		goto p
	}
	bm = *(*int32)(unsafe.Add(b, uint32(s)))
	if uint32(bm) <= uint32(j) {
		goto b
	}
	bn = *(*int32)(unsafe.Add(b, uint32(s)+8))
	if uint32(bn) <= uint32(j) {
		goto b
	}
	bo = *(*int32)(unsafe.Add(b, uint32(s)+4))
	l = *(*int64)(unsafe.Add(b, uint32(f+bo+j<<3)))
	if l == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(l) {
		goto O
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = l
c:
	ao = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = ao
	dG = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = dG
	if base.I32_wrap_i64(ao) != 0 {
		goto P
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1088)) = base.F64_convert_i32_u(E)
	ap = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ap
	dH = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = dH
	Fn9424(m, a+3584, a+304, j)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = dJ
P:
	dK = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = dL
d:
	dM = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = dN
	H = 0
	t = Fn10106(m, H, 2)
	b = m.M
	dO = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = dP
	Fn10109(m, t, H, a+288)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(f+t))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1440)) = base.F64_convert_i32_u(t)
	aq = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aq
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = dS
	Fn7544(m, l0, a, a+272, a+256)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	aw = base.F64_add(g, float64(-1))
	if base.F64_ge(aw, float64(0)) != 0 {
		g = aw
		goto L
	}
K:
	m.G0 = a + 3600
	return
a:
	return
q:
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = b7
	goto k
e:
	q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = q
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = q
	Fn9106(m, a+3584, a+960, a+944, a+928)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = b5
	goto q
j:
	Fn10017(m, 42, 97192)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Q = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = Q
	Fn10157(m, a+1376, a+800, 97256, 6253008)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = bZ
	Fn9870(m, a+1456, a+784, a+768, a+752)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto k
w:
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = bK
	Fn8778(m, a+1328, a+1056)
	b = m.M
	L = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	if 1 < uint64(L+-1) {
		goto Q
	}
	ar = *(*float64)(unsafe.Add(b, uint32(a)+1328))
	as = float64(0)
	if base.F64_gt(ar, as)|base.F64_lt(ar, as) == 1 {
		goto r
	}
	goto e
y:
	p = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = p
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = p
	Fn8733(m, a+3584, a+848, a+832, a+816)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = bG
	goto z
r:
	N = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = N
	Fn10157(m, a+3584, a+1024, 97256, 4459848)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	dV = *(*float64)(unsafe.Add(b, uint32(a)+3584))
	*(*float64)(unsafe.Add(b, uint32(a)+1408)) = dV
	P = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = P
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = bR
	Fn9870(m, a+3584, a+1008, a+992, a+976)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = bT
	goto q
Q:
	if L == 0 {
		goto e
	}
	bL = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = bM
	aI = Fn10003(m, a+1040)
	b = m.M
	if aI == 0 {
		goto e
	}
	goto r
A:
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = ck
	Fn10157(m, a+1408, a+736, 212544, 6253080)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = co
	Fn9881(m, a+1488, a+720, a+704)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(b, _consts[0]))
	f = aW
	goto D
B:
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = ce
	Fn8734(m, a+3584, a+640)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = cg
	goto C
R:
	*(*float64)(unsafe.Add(b, uint32(a)+1408)) = e
	ac = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = ac
	ad = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = 4692854303252021248
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = 4692854509410451456
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = c6
	Fn10143(m, a+3584, 3, a+1248)
	b = m.M
	ae = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = af
	ag = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = ag
	ah = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = ah
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = n
	ai = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = n
	Fn9118(m, a+1232, a+64, a+48, a+32, a+16)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a))) = c8
	Fn10015(m, a)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = cs
	Fn9872(m, a+3584, a+624)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = cu
	goto G
m:
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = e
	if h != 72 {
		goto S
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto s
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto s
	}
	i = base.I32_trunc_sat_f64_u(e)
T:
	if 2147483646 < uint32(i) {
		goto t
	}
	if base.F64_ne(e, base.F64_convert_i32_u(i)) != 0 {
		goto t
	}
	a2 = *(*int32)(unsafe.Add(b, uint32(o)))
	if uint32(a2) <= uint32(i) {
		goto f
	}
	a3 = *(*int32)(unsafe.Add(b, uint32(o)+8))
	if uint32(a3) <= uint32(i) {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(b, uint32(o)+4))
	k = *(*int64)(unsafe.Add(b, uint32(f+a4+i<<3)))
	if k == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(k) {
		goto U
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = k
g:
	X = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = X
	cT = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = cT
	if base.I32_wrap_i64(X) != 0 {
		goto V
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1296)) = base.F64_convert_i32_u(B)
	Y = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = Y
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = cU
	Fn9424(m, a+1424, a+144, i)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
V:
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = cW
h:
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = cY
	Fn10157(m, a+3584, a+128, 437744, 4459992)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = Z
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = cZ
	if base.I32_wrap_i64(Z) != 72 {
		goto W
	}
	d0 = *(*float64)(unsafe.Add(b, uint32(a)+1424))
	ba = *(*int32)(unsafe.Add(b, uint32(f+base.I32_trunc_sat_f64_u(d0))))
	au = base.F64_convert_i32_u(ba)
X:
	if base.F64_gt(au, float64(1)) == 0 {
		goto u
	}
Y:
	goto R
l:
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = cA
	a0 = Fn10149(m, a+608, a+592)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 != -1 {
		goto H
	}
	goto m
f:
	W = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = W
	goto g
S:
	if h&-129 != 67 {
		goto Z
	}
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = cK
	Fn9060(m, a+3584, a+208, a+192)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = cM
	goto h
s:
	if base.F64_gt(e, float64(0)) != 0 {
		goto aa
	}
	C = 0
ab:
	i = C
	goto T
aa:
	C = -1
	goto ab
t:
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = cE
	Fn9878(m, a+3584, a+176, a+160)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = cG
	goto h
U:
	if k&4398046511104 != 0 {
		D = a + 3584
		*(*int64)(unsafe.Add(b, uint32(D)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(D))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3584)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto g
Z:
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = cQ
	Fn9878(m, a+3584, a+240, a+224)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = cS
	goto h
u:
	e = base.F64_add(e, float64(1))
	goto E
ac:
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c5
	bc = Fn10149(m, a+96, a+80)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc == 1 {
		goto Y
	}
	goto u
W:
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c1
	Fn9872(m, a+3584, a+112)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	at = *(*float64)(unsafe.Add(b, uint32(a)+3584))
	aa = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = aa
	*(*float64)(unsafe.Add(b, uint32(a)+3568)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = 4607182418800017408
	ab = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = ab
	if aa != ab {
		goto ac
	}
	au = at
	goto X
I:
	df = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = dg
	Fn9872(m, a+3584, a+464)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = v
	dh = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = dh
	if base.I32_wrap_i64(v) != 4 {
		goto ad
	}
	al = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = al
	am = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = am
	di = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = dj
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = am
	Fn9070(m, a+3584, 1, a+432, a+416)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = dl
	d2 = *(*float64)(unsafe.Add(b, uint32(a)+1472))
	w = d2
	goto J
ad:
	if v == 1 {
		r = a + 1488
		goto n
	}
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = dn
	Fn9067(m, a+3584, a+448)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	r = a + 3584
	goto n
b:
	an = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = an
	goto c
M:
	if h&-129 != 67 {
		goto ae
	}
	du = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = dx
	Fn9060(m, a+3584, a+368, a+352)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = dz
	goto d
o:
	if base.F64_gt(g, float64(0)) != 0 {
		goto af
	}
	F = 0
ag:
	j = F
	goto N
af:
	F = -1
	goto ag
p:
	do = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = dr
	Fn9878(m, a+3584, a+336, a+320)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = dt
	goto d
O:
	if l&4398046511104 != 0 {
		G = a + 3584
		*(*int64)(unsafe.Add(b, uint32(G)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(G))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3584)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto c
ae:
	dA = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = dD
	Fn9878(m, a+3584, a+400, a+384)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = dF
	goto d
}
func Fn8071(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aw, b, ax, ay, az, aA, aB, A, k, l, aC, B, aD, aE, aF, aG int32
	var aH, aI, aJ, d, g, aK, C, f, aL, aM, D, aN, aO, aP, aQ, o int32
	var aR, aS, E, aT, aU, aV, aW, aX, aY, F, j, aZ, G, a0, a1, a2 int32
	var H, e, a3, I, a4, a5, J, n, a6, K, a7, a8, L, a9, p, ba int32
	var bb, N, bc, bd, be, O, h, P, Q, bf, bg, bh, bi, bj, bk, bl int32
	var q, r, R, bm, bn, bo, s, bp, t, bq, br, S, bs, bt, bu, T int32
	var i, U, V, bv, bw int32
	var c, bx, by, bz, bA, bB, bC, W, bD, bE, bF, bG, bH, bI, bJ, X int64
	var bK, bL, bM, bN, bO, bP, bQ, bR, Y, bS, bT, bU, bV, bW, Z, aa int64
	var bX, bY, bZ, b0, u, b1, b2, b3, b4, b5, b6, ab, b7, b8, b9, v int64
	var ca, cb, cc, cd, ce, cf, cg, ch, ac, ci, cj, ck, cl, cm, ad, cn int64
	var co, cp, cq, cr, cs, ct, cu, cv, ae, cw, cx, cy, cz, cA, cB, cC int64
	var af, cD, cE, cF, cG, cH, cI, ag, ah, w, cJ, cK, cL, cM, cN, cO int64
	var cP, cQ, ai, cR, cS, cT, x, cU, cV, cW, cX, cY, cZ, c0, aj, c1 int64
	var c2, c3, c4, c5, c6, c7, c8, c9, ak, al, da, db, dc, dd, de, df int64
	var am, dg, dh, di, dj, dk, an, ao, dl, dm, dn, do, dp, dq, dr, y int64
	var ds, dt, du, dv, dw, dx, ap, dy, dz, dA, z, dB, dC, dD, dE, dF int64
	var dG, dH, aq, dI, dJ, dK, dL, dM int64
	var ar, dN, dO, dP, dQ, dR, as, dS, dT, at, dU, au, dV, dW, dX, dY float64
	var av, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9 float64
	aw = m.G0
	b = aw - 3760
	m.G0 = b
	if 33030144 <= uint32(b+1648) {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ax-(b+1648)) < 131073 {
		goto c
	}
	Fn8678(m, b+1648)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = c
	bx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = by
	Fn10157(m, b+1632, b+1088, 139696, 5260056)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bA
	aA = Fn10129(m, b+1072, 603816, 10)
	a = m.M
	if aA != 0 {
		goto d
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bC
	aB = Fn10129(m, b+224, 102208, 10)
	a = m.M
	if aB == 0 {
		goto b
	}
	A = 2
	Fn9120(m, b+1600, A)
	a = m.M
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	l = k + base.I32_trunc_sat_f64_u(ar)
	aC = 50115
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(aC)
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4681438486337683456
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[66])))
	if B != 0 {
		goto e
	}
	aD = Fn10115(m, 691904)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(aD)
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = W
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bF
	Fn9394(m, b+3744, b+208, 2453424, b+192)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
f:
	s = k + l1
	dp = int64(*(*uint8)(unsafe.Add(a, uint32(s)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = dp
	d5 = *(*float64)(unsafe.Add(a, uint32(s)+1592))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = d5
	dq = int64(*(*uint8)(unsafe.Add(a, uint32(s)+1616)))
	d6 = *(*float64)(unsafe.Add(a, uint32(s)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	Fn9120(m, b+1504, 2)
	a = m.M
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dx
	Fn9876(m, b+1488, b+176, b+160, b+144, b+128)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	Fn9120(m, b+1472, 2)
	a = m.M
	d7 = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	t = k + base.I32_trunc_sat_f64_u(d7)
	bq = 195
	*(*uint8)(unsafe.Add(a, uint32(t)+16)) = uint8(bq)
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = 4693811153246093312
	br = 1
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(br)
	S = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[67])))
	if S != 0 {
		goto g
	}
	bs = Fn10115(m, 691936)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(bs)
	ap = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ap
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dA
	Fn9394(m, b+3744, b+112, 2453496, b+96)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
h:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = z
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dG
	Fn9876(m, b+3744, b+80, b+64, b+48, b+32)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	d8 = *(*float64)(unsafe.Add(a, uint32(b)+3744))
	dH = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	T = 4
	Fn9120(m, b+1456, T)
	a = m.M
	d9 = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	i = k + base.I32_trunc_sat_f64_u(d9)
	U = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(dr)
	*(*uint8)(unsafe.Add(a, uint32(i)+19)) = uint8(dH)
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = ar
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4682032222616682496
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = 4682411554128265216
	*(*float64)(unsafe.Add(a, uint32(i)+48)) = d8
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(T)
	V = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[68])))
	if V != 0 {
		goto i
	}
	bv = Fn10115(m, 691960)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(bv)
	aq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b))) = dK
	Fn9394(m, b+3744, b+16, 2453568, b)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
j:
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dM
b:
	m.G0 = b + 3760
	return
a:
	return
e:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(B)
	goto f
d:
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bH
	Fn10157(m, b+1600, b+1056, 316048, 5260128)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bJ
	X = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	dN = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	Fn10157(m, b+1584, b+1040, 3152, 5260200)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bL
	Fn10157(m, b+1568, b+1024, 128032, 5260272)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3696)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = X
	bM = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bM
	Fn10157(m, b+3744, b+1008, 621792, 4642224)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bQ
	Fn2987(m, b+3728, l1, b+992, b+976)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	dO = *(*float64)(unsafe.Add(a, uint32(b)+3728))
	bR = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	g = d + l1
	dP = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[69])))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[70]))))
	C = 5
	Fn9120(m, b+1376, C)
	a = m.M
	dQ = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	f = d + base.I32_trunc_sat_f64_u(dQ)
	aL = 49922
	*(*uint16)(unsafe.Add(a, uint32(f)+18)) = uint16(aL)
	aM = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(aM)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(bR)
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(aK)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = dO
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = 4693342142817370112
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = dP
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(C)
	D = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71])))
	if D != 0 {
		goto k
	}
	aN = Fn10115(m, 621816)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3728)) = base.F64_convert_i32_u(aN)
	Y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = Y
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bU
	Fn9394(m, b+3712, b+960, 2378112, b+944)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
l:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bW
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = Z
	aa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aa
	Fn3492(m, b+3744, l1, b+928)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = bY
	bZ = int64(*(*uint8)(unsafe.Add(a, uint32(g)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bZ
	dR = *(*float64)(unsafe.Add(a, uint32(g)+1592))
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = dR
	as = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = as
	b0 = int64(*(*uint8)(unsafe.Add(a, uint32(g)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = b0
	dS = *(*float64)(unsafe.Add(a, uint32(g)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = dS
	Fn9120(m, b+1520, 2)
	a = m.M
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = u
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = b6
	Fn9876(m, b+1504, b+912, b+896, b+880, b+864)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Fn9120(m, b+1488, 2)
	a = m.M
	dT = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	o = d + base.I32_trunc_sat_f64_u(dT)
	aR = 195
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(aR)
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = 4693897258750443520
	aS = 1
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(aS)
	E = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[72])))
	if E != 0 {
		goto m
	}
	aT = Fn10115(m, 691680)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(aT)
	ab = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ab
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = b9
	Fn9394(m, b+3744, b+848, 2452992, b+832)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
n:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = v
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = v
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cf
	Fn9876(m, b+1472, b+816, b+800, b+784, b+768)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ch
	Fn10157(m, b+3744, b+752, 368, 5260344)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ac
	at = *(*float64)(unsafe.Add(a, uint32(b)+3744))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = at
	ci = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cj
	Fn10157(m, b+1440, b+736, 3152, 5260416)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cl
	Fn10157(m, b+3744, b+720, 128032, 5260488)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	dU = *(*float64)(unsafe.Add(a, uint32(b)+3744))
	cm = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	F = 3
	Fn9120(m, b+1424, F)
	a = m.M
	au = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	j = d + base.I32_trunc_sat_f64_u(au)
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(ac)
	aZ = 195
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(aZ)
	*(*uint8)(unsafe.Add(a, uint32(j)+18)) = uint8(cm)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4693366194634227712
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = at
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = dU
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(F)
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[73])))
	if G != 0 {
		goto o
	}
	a0 = Fn10115(m, 691704)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(a0)
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ad
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cp
	Fn9394(m, b+3744, b+704, 2453064, b+688)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
p:
	cq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	Fn10157(m, b+1408, b+672, 128032, 5260560)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	dV = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	H = 5
	Fn9120(m, b+1392, H)
	a = m.M
	dW = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	e = d + base.I32_trunc_sat_f64_u(dW)
	dX = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = dX
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(cu)
	dY = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = dY
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	a3 = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(a3)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(cv)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(cs)
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(ct)
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = au
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = dV
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(H)
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[74])))
	if I != 0 {
		goto q
	}
	a4 = Fn10115(m, 691744)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(a4)
	ae = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ae
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cy
	Fn9394(m, b+3744, b+656, 2453136, b+640)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
r:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cA
	J = 2
	Fn9120(m, b+3744, J)
	a = m.M
	cB = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = cC
	av = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	n = d + base.I32_trunc_sat_f64_u(av)
	a6 = 50115
	*(*uint16)(unsafe.Add(a, uint32(n)+16)) = uint16(a6)
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = 4681438486337683456
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(J)
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[75])))
	if K != 0 {
		goto s
	}
	a7 = Fn10115(m, 691800)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(a7)
	af = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = af
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cF
	Fn9394(m, b+3744, b+624, 2453208, b+608)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
t:
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 37
	cG = int64(*(*uint8)(unsafe.Add(a, uint32(g)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = cG
	dZ = *(*float64)(unsafe.Add(a, uint32(g)+1592))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = dZ
	cH = int64(*(*uint8)(unsafe.Add(a, uint32(g)+1616)))
	d0 = *(*float64)(unsafe.Add(a, uint32(g)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	L = b + 3744
	Fn9120(m, L, 2)
	a = m.M
	ag = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ah
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = w
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ah
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cM
	Fn9876(m, L, b+592, b+576, b+560, b+544)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = cO
	Fn9120(m, b+3744, 2)
	a = m.M
	cP = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cQ
	d1 = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	p = d + base.I32_trunc_sat_f64_u(d1)
	ba = 195
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(ba)
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = 4693811153246093312
	bb = 1
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(bb)
	N = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[76])))
	if N != 0 {
		goto u
	}
	bc = Fn10115(m, 691832)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(bc)
	ai = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ai
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cT
	Fn9394(m, b+3744, b+528, 2453280, b+512)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
v:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = x
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = x
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cZ
	Fn9876(m, b+3744, b+496, b+480, b+464, b+448)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	d2 = *(*float64)(unsafe.Add(a, uint32(b)+3744))
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	O = 4
	Fn9120(m, b+1456, O)
	a = m.M
	d3 = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	h = d + base.I32_trunc_sat_f64_u(d3)
	P = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(P)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(P)
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(cI)
	*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(c0)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = av
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4682032222616682496
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = 4682411554128265216
	*(*float64)(unsafe.Add(a, uint32(h)+48)) = d2
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(O)
	Q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[77])))
	if Q != 0 {
		goto w
	}
	bf = Fn10115(m, 691856)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(bf)
	aj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aj
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c3
	Fn9394(m, b+3744, b+432, 2453352, b+416)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
x:
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c5
	bh = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if bh != 72 {
		goto y
	}
	d4 = *(*float64)(unsafe.Add(a, uint32(l4)))
	bi = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(d4))+12))
	if bi == 0 {
		goto z
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c9
	Fn10157(m, b+3744, b+336, 111680, 5260632)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ak
	da = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	db = *(*int64)(unsafe.Add(a, uint32(l4)))
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = da
	Fn9870(m, b+3744, b+320, b+304, b+288)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
k:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(D)
	goto l
m:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(E)
	goto n
o:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(G)
	goto p
q:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(I)
	goto r
s:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(K)
	goto t
u:
	*(*uint16)(unsafe.Add(a, uint32(p)+6)) = uint16(N)
	goto v
w:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(Q)
	goto x
y:
	dj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dk
	Fn10157(m, b+3744, b+400, 111680, 6283824)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = an
	dl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	dm = *(*int64)(unsafe.Add(a, uint32(l4)))
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dl
	Fn9870(m, b+3744, b+384, b+368, b+352)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto b
z:
	bl = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	q = Fn10049(m, bl, 72)
	a = m.M
	r = d + q
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = q + 16
	R = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = R
	de = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = df
	Fn10109(m, q, R, b+272)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	am = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = am
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(q)
	dg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	dh = *(*int64)(unsafe.Add(a, uint32(l4)))
	di = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dg
	Fn9301(m, b+3744, b+256, b+240)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto b
g:
	*(*uint16)(unsafe.Add(a, uint32(t)+6)) = uint16(S)
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(V)
	goto j
}
