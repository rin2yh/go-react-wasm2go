package p181

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p180"
	"unsafe"
)

func Fn714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bp, b, bq, br, bs, c, C, e, bt, O, bu, g, bv, h, D, bw int32
	var P, Q, R, bx, by, S, T, bz, U, i, bA, j, E, bB, V, W int32
	var X, bC, bD, bE, bF, Y, bG, Z, k, bH, l, F, bI, aa, ab, ac int32
	var bJ, bK, bL, ad, ae, bM, af, n, bN, o, G, bO, ag, ah, ai, bP int32
	var bQ, bR, bS, aj, bT, ak, p, bU, q, H, bV, al, am, an, bW, bX int32
	var bY, ao, ap, bZ, aq, r, b0, s, I, b1, ar, as, at, b2, b3, b4 int32
	var b5, au, t, b6, u, J, b7, av, aw, ax, b8, b9, ca, ay, v, cb int32
	var w, K, cc, az, aA, aB, cd, ce, cf, aC, x, cg, y, L, ch, aD int32
	var aE, aF, ci, z, cj, ck, cl, cm, cn, co, cp, cq, cr int32
	var d, aG, cs, ct, cu, cv, cw, aH, aI, f, A, aJ, cx, cy, cz, cA int64
	var aK, cB, cC, cD, cE, cF, cG, cH, aL, aM, cI, cJ, cK, cL, aN, cM int64
	var cN, aO, cO, cP, cQ, cR, cS, cT, cU, aP, aQ, cV, cW, cX, cY, aR int64
	var cZ, c0, aS, c1, c2, c3, c4, c5, aT, aU, c6, c7, c8, c9, aV, da int64
	var db, aW, dc, aX, aY, dd, de, df, dg, aZ, a0, dh, di, dj, dk, a1 int64
	var dl, dm, a2, dn, do, dp, dq, dr, ds, dt, a3, a4, du, dv, dw, dx int64
	var dy, dz, a5, dA, dB, dC, dD, dE, dF, a6, a7, a8, a9, dG, dH, N int64
	var dI, dJ, dK, dL, ba, bb, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV int64
	var bc, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, B, d6, d7, d8, d9 int64
	var ea, eb, bd int64
	var ec, ed, ee, ef, eg, eh, be, bf, ei, ej, ek, bg, bh, el, em, en float64
	var bi, bj, eo, ep, eq, bk, bl, er, es, et, bm, bn, eu, ev, bo, ew float64
	var ex, ey, ez, eA, eB float64
	bp = m.G0
	b = bp - 3328
	m.G0 = b
	if 33030144 <= uint32(b+1280) {
		goto f
	}
	bq = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bq-(b+1280)) < 131073 {
		goto f
	}
	Fn8678(m, b+1280)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = d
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
	bs = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	C = Fn10114(m, l1, 1)
	a = m.M
	e = c + C
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	O = c + bt
	ec = *(*float64)(unsafe.Add(a, uint32(O)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = ec
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(O)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aG
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cs
	Fn10157(m, b+1216, b+880, 217448, 4056504)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	ed = *(*float64)(unsafe.Add(a, uint32(l3)))
	ct = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ct == 7 {
		goto t
	}
	g = 0
u:
	if g == 0 {
		h = bs
		goto v
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = bv
v:
	if h == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[2])))
	if int32(uint32(D)>>16) != h {
		goto g
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	P = c + bw
	Q = D & 65535
	R = Q << 3
	cu = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cu
	ee = *(*float64)(unsafe.Add(a, uint32(P+R+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = ee
w:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aI
	f = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = f
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = f
	aJ = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aJ
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aJ
	Fn9924(m, b+1264, b+848, b+832, b+816, b+800, b+784, b+768)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(S)
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 37
	T = c + S
	ef = *(*float64)(unsafe.Add(a, uint32(T)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = ef
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(T)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aK
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cB
	Fn10157(m, b+1040, b+752, 217832, 4056648)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cD
	U = 0
	eg = *(*float64)(unsafe.Add(a, uint32(l3)))
	cE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cE == 7 {
		goto x
	}
	i = U
y:
	if i == 0 {
		j = U
		goto z
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = bA
z:
	if j == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[3])))
	if int32(uint32(E)>>16) != j {
		goto h
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	V = c + bB
	W = E & 65535
	X = W << 3
	cF = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cF
	eh = *(*float64)(unsafe.Add(a, uint32(V+X+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = eh
A:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aM
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aL
	Fn9870(m, b+976, b+720, b+704, b+688)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if 1 < uint64(aN+-1) {
		goto B
	}
	be = *(*float64)(unsafe.Add(a, uint32(b)+976))
	bf = float64(0)
	if base.F64_gt(be, bf)|base.F64_lt(be, bf) != 1 {
		goto e
	}
c:
	au = 0
	eu = *(*float64)(unsafe.Add(a, uint32(l3)))
	dC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dC == 7 {
		goto C
	}
	t = au
D:
	if t == 0 {
		u = au
		goto E
	}
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = b6
E:
	if u == 0 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[4])))
	if int32(uint32(J)>>16) != u {
		goto i
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	av = c + b7
	aw = J & 65535
	ax = aw << 3
	dD = int64(*(*uint8)(unsafe.Add(a, uint32(av+aw+ax&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dD
	ev = *(*float64)(unsafe.Add(a, uint32(av+ax+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = ev
F:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a6
	Fn10157(m, b+1040, b+240, 433000, 4057512)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a8
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dH
	Fn9881(m, b+1040, b+224, b+208)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if N == 0 {
		goto j
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	if N != 7 {
		goto G
	}
	if base.I32_trunc_sat_f64_u(bo) == 0 {
		goto j
	}
G:
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = bo
	z = b + 1152
k:
	eA = *(*float64)(unsafe.Add(a, uint32(z)))
	bc = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(bc)
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = eA
	if uint32(base.I32_wrap_i64(bc)) < 3 {
		goto H
	}
	Fn10056(m, C)
	a = m.M
H:
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dX
	Fn9551(m, b+1248, b+112)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = 0
	cl = *(*int32)(unsafe.Add(a, _consts[5]))
	cm = Fn10113(m, cl+3500, C)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(cm)
	eB = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	cn = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(eB))+12))
	if cn == ck {
		goto I
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dZ
	Fn10157(m, b+1200, b+96, 167048, 4057872)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d5
	Fn9870(m, b+1040, b+80, b+64, b+48)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
J:
	cr = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cr == 0 {
		goto K
	}
	ea = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eb
L:
	m.G0 = b + 3328
	return
a:
	return
t:
	g = base.I32_trunc_sat_f64_u(ed)
	goto u
g:
	cv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cw
	Fn9162(m, b+1040, b+864, 214592, 4056576)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto w
x:
	i = base.I32_trunc_sat_f64_u(eg)
	goto y
h:
	cG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cH
	Fn9162(m, b+1040, b+736, 214592, 4056720)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto A
b:
	aC = 0
	ey = *(*float64)(unsafe.Add(a, uint32(l3)))
	dQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dQ == 7 {
		goto M
	}
	x = aC
N:
	if x == 0 {
		y = aC
		goto O
	}
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = cg
O:
	if y == 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[6])))
	if int32(uint32(L)>>16) != y {
		goto l
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	aD = c + ch
	aE = L & 65535
	aF = aE << 3
	dR = int64(*(*uint8)(unsafe.Add(a, uint32(aD+aE+aF&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dR
	ez = *(*float64)(unsafe.Add(a, uint32(aD+aF+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = ez
P:
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dV
	z = b + 1184
	goto k
e:
	bF = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = c + bF
	ei = *(*float64)(unsafe.Add(a, uint32(Y)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = ei
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(Y)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aO
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cO
	Fn10157(m, b+1168, b+656, 111360, 4056792)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cQ
	Z = 0
	ej = *(*float64)(unsafe.Add(a, uint32(l3)))
	cR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cR == 7 {
		goto Q
	}
	k = Z
R:
	if k == 0 {
		l = Z
		goto S
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = bH
S:
	if l == 0 {
		goto m
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[7])))
	if int32(uint32(F)>>16) != l {
		goto m
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	aa = c + bI
	ab = F & 65535
	ac = ab << 3
	cS = int64(*(*uint8)(unsafe.Add(a, uint32(aa+ab+ac&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cS
	ek = *(*float64)(unsafe.Add(a, uint32(aa+ac+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = ek
T:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aQ
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aP
	Fn9870(m, b+960, b+624, b+608, b+592)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if 1 < uint64(aR+-1) {
		goto U
	}
	bg = *(*float64)(unsafe.Add(a, uint32(b)+960))
	bh = float64(0)
	if base.F64_gt(bg, bh)|base.F64_lt(bg, bh) == 1 {
		goto n
	}
d:
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	aj = c + bS
	eo = *(*float64)(unsafe.Add(a, uint32(aj)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = eo
	aW = int64(*(*uint8)(unsafe.Add(a, uint32(aj)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aW
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dc
	Fn10157(m, b+1040, b+464, 103888, 4057080)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aX
	ak = 0
	ep = *(*float64)(unsafe.Add(a, uint32(l3)))
	dd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dd == 7 {
		goto V
	}
	p = ak
W:
	if p == 0 {
		q = ak
		goto X
	}
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bU
X:
	if q == 0 {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[8])))
	if int32(uint32(H)>>16) != q {
		goto o
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	al = c + bV
	am = H & 65535
	an = am << 3
	de = int64(*(*uint8)(unsafe.Add(a, uint32(al+am+an&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = de
	eq = *(*float64)(unsafe.Add(a, uint32(al+an+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = eq
Y:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = a0
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aZ
	Fn9870(m, b+928, b+432, b+416, b+400)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	if 1 < uint64(a1+-1) {
		goto Z
	}
	bk = *(*float64)(unsafe.Add(a, uint32(b)+928))
	bl = float64(0)
	if base.F64_gt(bk, bl)|base.F64_lt(bk, bl) == 1 {
		goto p
	}
	goto b
B:
	if aN == 0 {
		goto e
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cN
	bE = Fn10003(m, b+672)
	a = m.M
	if bE != 0 {
		goto c
	}
	goto e
Q:
	k = base.I32_trunc_sat_f64_u(ej)
	goto R
m:
	cT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cU
	Fn9162(m, b+1040, b+640, 214592, 4056864)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto T
n:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(ad)
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 37
	ae = c + ad
	el = *(*float64)(unsafe.Add(a, uint32(ae)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = el
	aS = int64(*(*uint8)(unsafe.Add(a, uint32(ae)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aS
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c1
	Fn10157(m, b+1088, b+560, 217832, 4056936)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	af = 0
	em = *(*float64)(unsafe.Add(a, uint32(l3)))
	c2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if c2 == 7 {
		goto aa
	}
	n = af
ab:
	if n == 0 {
		o = af
		goto ac
	}
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bN
ac:
	if o == 0 {
		goto q
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[9])))
	if int32(uint32(G)>>16) != o {
		goto q
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	ag = c + bO
	ah = G & 65535
	ai = ah << 3
	c3 = int64(*(*uint8)(unsafe.Add(a, uint32(ag+ah+ai&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c3
	en = *(*float64)(unsafe.Add(a, uint32(ag+ai+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = en
ad:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aU
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aT
	Fn9870(m, b+944, b+528, b+512, b+496)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if 1 < uint64(aV+-1) {
		goto ae
	}
	bi = *(*float64)(unsafe.Add(a, uint32(b)+944))
	bj = float64(0)
	if base.F64_gt(bi, bj)|base.F64_lt(bi, bj) != 1 {
		goto d
	}
	goto c
U:
	if aR == 0 {
		goto d
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c0
	bL = Fn10003(m, b+576)
	a = m.M
	if bL == 0 {
		goto d
	}
	goto n
aa:
	n = base.I32_trunc_sat_f64_u(em)
	goto ab
q:
	c4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c5
	Fn9162(m, b+1040, b+544, 317016, 4057008)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto ad
ae:
	if aV == 0 {
		goto d
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = db
	bR = Fn10003(m, b+480)
	a = m.M
	if bR != 0 {
		goto c
	}
	goto d
V:
	p = base.I32_trunc_sat_f64_u(ep)
	goto W
o:
	df = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dg
	Fn9162(m, b+1040, b+448, 214592, 4057152)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto Y
p:
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(ao)
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 37
	ap = c + ao
	er = *(*float64)(unsafe.Add(a, uint32(ap)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = er
	a2 = int64(*(*uint8)(unsafe.Add(a, uint32(ap)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a2
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dn
	Fn10157(m, b+1040, b+368, 217832, 4057224)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dp
	aq = 0
	es = *(*float64)(unsafe.Add(a, uint32(l3)))
	dq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dq == 7 {
		goto af
	}
	r = aq
ag:
	if r == 0 {
		s = aq
		goto ah
	}
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = b0
ah:
	if s == 0 {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[10])))
	if int32(uint32(I)>>16) != s {
		goto r
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	ar = c + b1
	as = I & 65535
	at = as << 3
	dr = int64(*(*uint8)(unsafe.Add(a, uint32(ar+as+at&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dr
	et = *(*float64)(unsafe.Add(a, uint32(ar+at+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = et
ai:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a3
	Fn10157(m, b+1056, b+336, 127160, 4057368)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dz
	Fn9870(m, b+912, b+320, b+304, b+288)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if 1 < uint64(a5+-1) {
		goto aj
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+912))
	bn = float64(0)
	if base.F64_gt(bm, bn)|base.F64_lt(bm, bn) != 1 {
		goto b
	}
	goto c
Z:
	if a1 == 0 {
		goto b
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dm
	bY = Fn10003(m, b+384)
	a = m.M
	if bY == 0 {
		goto b
	}
	goto p
af:
	r = base.I32_trunc_sat_f64_u(es)
	goto ag
r:
	ds = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dt
	Fn9162(m, b+1040, b+352, 214592, 4057296)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto ai
aj:
	if a5 == 0 {
		goto b
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dB
	b5 = Fn10003(m, b+272)
	a = m.M
	if b5 == 0 {
		goto b
	}
	goto c
C:
	t = base.I32_trunc_sat_f64_u(eu)
	goto D
i:
	dE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dF
	Fn9162(m, b+1040, b+256, 268120, 4057440)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto F
j:
	ay = 0
	ew = *(*float64)(unsafe.Add(a, uint32(l3)))
	dI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dI == 7 {
		goto ak
	}
	v = ay
al:
	if v == 0 {
		w = ay
		goto am
	}
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = cb
am:
	if w == 0 {
		goto s
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[11])))
	if int32(uint32(K)>>16) != w {
		goto s
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	az = c + cc
	aA = K & 65535
	aB = aA << 3
	dJ = int64(*(*uint8)(unsafe.Add(a, uint32(az+aA+aB&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dJ
	ex = *(*float64)(unsafe.Add(a, uint32(az+aB+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = ex
an:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ba
	Fn10157(m, b+1120, b+176, 433024, 4057656)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dP
	Fn9881(m, b+1152, b+160, b+144)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	z = b + 1152
	goto k
ak:
	v = base.I32_trunc_sat_f64_u(ew)
	goto al
s:
	dK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dL
	Fn9162(m, b+1040, b+192, 268120, 4057584)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto an
M:
	x = base.I32_trunc_sat_f64_u(ey)
	goto N
l:
	dS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dT
	Fn9162(m, b+1040, b+128, 268120, 4057728)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto P
I:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = B
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d9
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn9190(m, b+1040, b+32, b+16, b)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto J
K:
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bd
	*(*int64)(unsafe.Add(a, uint32(l0))) = bd
	goto L
}
func Fn1536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var aL, a, aM, aN, j, e, y, z, t, A, B, aO, aP, C, aQ, aR int32
	var aS, aT, aU, aV, aW, k, D, u, E, F, G, H, d, I, aX, aY int32
	var J, aZ, v, a0, a1, a2, K, L, a3, a4, a5, a6, a7, a8, a9, ba int32
	var f, i, bb, bc, bd, be, bf, bg, bh, N, l, n, O, bi, bj, P int32
	var bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, Q, o, p, R int32
	var S, bw int32
	var c, bx, by, T, bz, bA, bB, U, V, W, X, bC, bD, bE, bF, bG int64
	var bH, bI, bJ, bK, bL, Y, bM, Z, aa, bN, bO, bP, bQ, g, bR, bS int64
	var h, ab, ac, bT, bU, bV, bW, bX, ad, ae, af, ag, ah, ai, bY, bZ int64
	var b0, b1, b2, b3, aj, ak, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int64
	var al, am, ce, an, cf, w, x, ao, ap, aq, ar, cg, ch, ci, cj, ck int64
	var cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, as int64
	var cA, cB, cC, cD, cE, at, au, cF, cG, cH, cI, av, cJ, cK, cL, cM int64
	var cN, cO, cP, q, cQ, aw, cR, cS, cT, cU, cV, cW, ax, cX, cY, cZ int64
	var c0, c1, c2, ay, az, c3, c4, c5, r, c6, c7, c8, c9, da, db, dc int64
	var dd, de, aA, aB, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, s int64
	var dq, dr, ds, dt, aC, du, dv, dw, dx, aD, aE, dy, dz, dA, dB, aF int64
	var dC, dD, dE, dF, dG int64
	var aG, dH, dI, aH, aI, dJ, dK, dL, aJ, aK, dM, dN, dO, dP float64
	aL = m.G0
	a = aL - 3616
	m.G0 = a
	if 33030144 <= uint32(a+1552) {
		goto i
	}
	aM = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(aM-(a+1552)) < 131073 {
		goto i
	}
	Fn8678(m, a+1552)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
i:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = c
	j = 0
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	y = 2
	z = Fn10106(m, j, y)
	b = m.M
	t = e + z
	*(*int32)(unsafe.Add(b, uint32(t))) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+1536)) = base.F64_convert_i32_u(z)
	A = Fn10106(m, j, y)
	b = m.M
	B = e + A
	*(*int32)(unsafe.Add(b, uint32(B))) = j
	bx = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = by
	Fn10157(m, a+1520, a+880, 710344, 5494848)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aG = base.F64_convert_i32_u(A)
	*(*float64)(unsafe.Add(b, uint32(a)+1264)) = aG
	T = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = T
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bB
	Fn9212(m, a+3600, a+864, a+848)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+1504)) = aG
	C = 0
	aQ = *(*int32)(unsafe.Add(b, _consts[5]))
	aR = Fn10113(m, aQ+5981, C)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+1488)) = base.F64_convert_i32_u(aR)
	aS = *(*int32)(unsafe.Add(b, uint32(B)+12))
	if aS == C {
		goto l
	}
	U = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = U
	Fn10157(m, a+1440, a+832, 435952, 5495064)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = W
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = bF
	Fn9870(m, a+1472, a+816, a+800, a+784)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
m:
	Y = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = Y
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = bM
	Z = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = Z
	aa = Y & 4294967295
	if aa == 72 {
		goto n
	}
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bO
	Fn9115(m, a+1504, a+736)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bQ
	Fn10116(m, a+720)
	b = m.M
n:
	k = e + l1
	dH = *(*float64)(unsafe.Add(b, uint32(a)+1520))
	D = base.I32_trunc_sat_f64_u(dH)
	u = e + D
	E = a + 976
	F = a + 1056
	G = int32(*(*uint8)(unsafe.Add(b, _consts[12])))
	H = a + 1136
	d = 0
b:
	if aa != 72 {
		goto o
	}
	I = *(*int32)(unsafe.Add(b, uint32(u)))
	if I <= d {
		goto c
	}
	if uint32(I) <= uint32(d) {
		goto d
	}
	aX = *(*int32)(unsafe.Add(b, uint32(u)+8))
	if uint32(aX) <= uint32(d) {
		goto d
	}
	aY = *(*int32)(unsafe.Add(b, uint32(u)+4))
	g = *(*int64)(unsafe.Add(b, uint32(e+aY+d<<3)))
	if g == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(g) {
		goto p
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = g
e:
	am = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = am
	ce = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = ce
	if base.I32_wrap_i64(am) != 0 {
		goto q
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1248)) = base.F64_convert_i32_u(D)
	an = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = an
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = cf
	Fn9424(m, a+1456, a+512, d)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
q:
	f = d + 1
	i = a + 1456
f:
	w = *(*int64)(unsafe.Add(b, uint32(i)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = w
	x = *(*int64)(unsafe.Add(b, uint32(i)))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = w
	bb = *(*int32)(unsafe.Add(b, uint32(t)+12))
	if bb == 0 {
		goto r
	}
	ao = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = ap
	aq = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = aq
	ar = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = ar
	Fn9303(m, a+3600, a+496, a+480, -378767545)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = cj
	Fn10157(m, a+1392, a+464, 392, 5495136)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	if ck&4294967167 != 67 {
		goto s
	}
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = cm
t:
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = 0
	cp = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = cp
	dK = *(*float64)(unsafe.Add(b, uint32(a)+3600))
	*(*float64)(unsafe.Add(b, uint32(a)+1184)) = dK
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = 67
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = 4694482061497466880
	Fn10143(m, a+1376, 3, a+1168)
	b = m.M
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = cv
	Fn9870(m, a+3600, a+432, a+416, a+400)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = cx
u:
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = cP
	Fn10157(m, a+3600, a+304, 430584, 5495280)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = q
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = cQ
	if q == 0 {
		goto v
	}
	dL = *(*float64)(unsafe.Add(b, uint32(a)+1456))
	P = base.I32_trunc_sat_f64_u(dL)
	if q != 7 {
		goto j
	}
	if P != 0 {
		goto j
	}
v:
	aw = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = aw
w:
	ax = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	if 1 < uint64(ax+-1) {
		goto x
	}
	aJ = *(*float64)(unsafe.Add(b, uint32(a)+1440))
	aK = float64(0)
	if base.F64_gt(aJ, aK)|base.F64_lt(aJ, aK) != 1 {
		d = f
		goto b
	}
y:
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = c0
	dM = *(*float64)(unsafe.Add(b, uint32(a)+1424))
	bn = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(dM))+12))
	if bn == 0 {
		goto z
	}
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c2
	Fn10157(m, a+3600, a+256, 111680, 5495352)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = ay
	dN = *(*float64)(unsafe.Add(b, uint32(k)+uint32(_consts[13])))
	c3 = int64(*(*uint8)(unsafe.Add(b, uint32(k)+uint32(_consts[14]))))
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c5
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = c3
	*(*float64)(unsafe.Add(b, uint32(a)+1344)) = dN
	Fn10157(m, a+1328, a+240, 430584, 5495856)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	r = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = r
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c9
	Fn9870(m, a+1312, a+224, a+208, a+192)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	if da&4294967167 != 67 {
		goto A
	}
	db = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = dc
B:
	aA = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = aB
	*(*int64)(unsafe.Add(b, uint32(F))) = aB
	*(*int64)(unsafe.Add(b, uint32(F)+8)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = 67
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = 4694482130216943616
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = 0
	Fn10143(m, a+1280, 3, a+1040)
	b = m.M
	df = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = dk
	Fn9870(m, a+3600, a+160, a+144, a+128)
	b = m.M
	bs = m.ExcPending
	if bs == 0 {
		dl = *(*int64)(unsafe.Add(b, uint32(a)+3608))
		*(*int64)(unsafe.Add(b, uint32(a)+1400)) = dl
		dm = *(*int64)(unsafe.Add(b, uint32(a)+3600))
		*(*int64)(unsafe.Add(b, uint32(a)+1392)) = dm
		d = f
		goto b
	}
a:
	return
l:
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = bJ
	Fn8739(m, a+3600, a+768, a+752)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = bL
	goto m
d:
	al = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = al
	goto e
c:
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	if bV != 0 {
		goto C
	}
	dJ = *(*float64)(unsafe.Add(b, uint32(a)+1504))
	if base.I32_trunc_sat_f64_u(dJ) == 0 {
		goto D
	}
C:
	Fn10117(m)
	b = m.M
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = bX
	Fn9116(m, a+3600, a+672)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
D:
	a5 = *(*int32)(unsafe.Add(b, uint32(t)+12))
	if a5 == 0 {
		goto E
	}
	ad = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = ae
	af = 4681420344395825152
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = af
	ag = 195
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = ag
	Fn9303(m, a+1488, a+656, a+640, -2121884290)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	ah = 4681420894151639040
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = ah
	ai = 195
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = ai
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = b1
	Fn9870(m, a+3600, a+624, a+608, a+592)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = b3
F:
	a9 = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if a9 == 0 {
		goto G
	}
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = cb
	Fn10004(m, l0, a+544, a+528)
	b = m.M
H:
	m.G0 = a + 3616
	return
o:
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bS
	Fn9207(m, a+1424, a+704)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	dI = *(*float64)(unsafe.Add(b, uint32(a)+1504))
	v = e + base.I32_trunc_sat_f64_u(dI)
	a0 = *(*int32)(unsafe.Add(b, uint32(v)))
	if uint32(a0) < 3 {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(b, uint32(v)+8))
	if uint32(a1) <= 2 {
		goto g
	}
	a2 = *(*int32)(unsafe.Add(b, uint32(v)+4))
	h = *(*int64)(unsafe.Add(b, uint32(e+a2)+16))
	if h == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(h) {
		goto I
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = h
h:
	ac = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	if 1 < uint64(ac+-1) {
		goto J
	}
	aH = *(*float64)(unsafe.Add(b, uint32(a)+1232))
	aI = float64(0)
	if base.F64_gt(aH, aI)|base.F64_lt(aH, aI) != 1 {
		f = d
		i = a + 1424
		goto f
	}
	goto c
p:
	if g&4398046511104 != 0 {
		J = a + 3600
		*(*int64)(unsafe.Add(b, uint32(J)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(J))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3600)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto e
g:
	ab = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = ab
	goto h
I:
	if h&4398046511104 != 0 {
		K = a + 1232
		*(*int64)(unsafe.Add(b, uint32(K)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(K))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1232)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto h
J:
	L = a + 1424
	if ac == 0 {
		f = d
		i = L
		goto f
	}
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = bU
	a3 = Fn10003(m, a+688)
	b = m.M
	if a3 == 0 {
		f = d
		i = L
		goto f
	}
	goto c
E:
	aj = 4681420894151639040
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = aj
	ak = 195
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = ak
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = ak
	Fn9192(m, a+3600, a+576, a+560)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = b7
	goto F
G:
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(l0))) = cd
	goto H
r:
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = cz
	Fn10157(m, a+3600, a+384, 392, 5495208)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = as
	cA = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = cA
	if as&4294967167 != 67 {
		goto K
	}
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = cC
L:
	at = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = au
	*(*int64)(unsafe.Add(b, uint32(H))) = au
	*(*int64)(unsafe.Add(b, uint32(H)+8)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = 67
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = 4694482061497466880
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = 0
	N = a + 3600
	Fn10143(m, N, 3, a+1120)
	b = m.M
	cF = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = cG
	l = Fn10049(m, G, 72)
	b = m.M
	n = e + l
	*(*int64)(unsafe.Add(b, uint32(n)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(n)+4)) = l + 16
	O = 0
	*(*int32)(unsafe.Add(b, uint32(n))) = O
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = cI
	Fn10109(m, l, O, a+352)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(n))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1104)) = base.F64_convert_i32_u(l)
	av = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = av
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = cL
	Fn9301(m, N, a+336, a+320)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = cN
	goto u
s:
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = co
	Fn9072(m, a+3600, a+448)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto t
K:
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = cE
	Fn9072(m, a+3600, a+368)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto L
j:
	if base.I32_wrap_i64(q) != 72 {
		goto M
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = 1
	bk = *(*int32)(unsafe.Add(b, uint32(e+P)))
	*(*float64)(unsafe.Add(b, uint32(a)+1424)) = base.F64_convert_i32_u(bk)
N:
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = cW
	goto w
M:
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = cS
	Fn9872(m, a+3600, a+288)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = cU
	goto N
x:
	if ax == 0 {
		d = f
		goto b
	}
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = cY
	bm = Fn10003(m, a+272)
	b = m.M
	if bm == 0 {
		d = f
		goto b
	}
	goto y
z:
	dn = int64(*(*uint8)(unsafe.Add(b, uint32(k)+uint32(_consts[14]))))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = dn
	dO = *(*float64)(unsafe.Add(b, uint32(k)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(b, uint32(a)+1376)) = dO
	do = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = dp
	Fn10157(m, a+1360, a+112, 430584, 5495928)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	s = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = s
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = dt
	Fn9870(m, a+3600, a+96, a+80, a+64)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	dP = *(*float64)(unsafe.Add(b, uint32(a)+3600))
	aC = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = aC
	*(*float64)(unsafe.Add(b, uint32(a)+3600)) = dP
	if aC&4294967167 != 67 {
		goto O
	}
	du = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = dv
k:
	aD = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = aE
	*(*int64)(unsafe.Add(b, uint32(E))) = aD
	*(*int64)(unsafe.Add(b, uint32(E)+8)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = 67
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = 4694482130216943616
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = 0
	Q = a + 3600
	Fn10143(m, Q, 3, a+960)
	b = m.M
	dy = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = dz
	o = Fn10049(m, G, 72)
	b = m.M
	p = e + o
	*(*int64)(unsafe.Add(b, uint32(p)+8)) = 2
	R = 16
	*(*int32)(unsafe.Add(b, uint32(p)+4)) = o + R
	S = 0
	*(*int32)(unsafe.Add(b, uint32(p))) = S
	dA = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = dB
	Fn10109(m, o, S, a+32)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(p))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+944)) = base.F64_convert_i32_u(o)
	aF = 72
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aF
	dC = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a))) = dE
	Fn9301(m, Q, a+R, a)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = dG
	d = f
	goto b
A:
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = de
	Fn9072(m, a+3600, a+176)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto B
O:
	dw = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = dx
	Fn9072(m, a+1008, a+48)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn2025(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var K, bp, b, ab, d, u, ac, bq, br, bs, bt, L, bu, bv, ad, ae int32
	var bw, bx, af, N, O, v, ag, by, bz, ah, bA, ai, bB, aj, ak, k int32
	var al, am, s, an, A, bC, B, P, bD, ao, ap, aq, bE, w, C, bF int32
	var n, ar, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, f int32
	var g, l, as, D, bT, E, Q, bU, at, au, av, bV, bW, bX, bY, bZ int32
	var aw, F, b0, G, R, b1, ax, ay, az, b2, aA, S, t, q, aB, T int32
	var b3, b4, b5, aC, b6, b7, b8, b9, p, aD, H, ca, I, U, cb, aE int32
	var aF, aG, cc, cd, ce, cf, cg, ch, aH, aI, V, aJ, aK, ci, W, cj int32
	var ck, cl int32
	var aL, c, e, h, aM, cm, cn, aN, aO, co, cp, cq, cr, cs, ct, cu int64
	var cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, aP, cF, cG, aQ, aR, cH int64
	var cI, cJ, cK, cL, cM, cN, cO, aS, aT, aU, aV, aW, x, X, aX, aY int64
	var aZ, a0, a1, J, Y, a2, a3, cP, cQ, cR, cS, i, j, cT, cU, cV int64
	var cW, a4, cX, cY, cZ, Z, a5, c0, c1, c2, c3, c4, c5, c6, c7, a6 int64
	var c8, r, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm int64
	var dn, do, dp, dq, a7, a8, dr, a9, ds, dt, du, dv, dw, dx, dy, dz int64
	var dA, dB, dC, ba, bb, dD, dE, dF, dG, bc, dH, dI, bd, be, dJ, dK int64
	var bf, bg, dL, dM, dN, dO, dP int64
	var bh, bi, dQ, dR, dS, dT, dU, bj, bk, y, z, o, dV, dW, dX, bl float64
	var aa, bm, dY, dZ, d0, d1, d2, bn, bo float64
	_, _, _, _ = bv, bx, by, bR
	K = 0
	aL = 0
	bp = m.G0
	b = bp - 3120
	m.G0 = b
	ab = -1
	c = aL
	d = K
	e = aL
	u = K
	ac = K
z:
	if ab == 1 {
		k = u
		al = ac
		goto j
	}
	if 33030144 <= uint32(b+992) {
		goto k
	}
	bq = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bq-(b+992)) < 131073 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3092)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = u
	Fn8678(m, b+992)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
k:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = h
	aM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(aM+-1) {
		goto A
	}
	bh = *(*float64)(unsafe.Add(a, uint32(l4)))
	bi = float64(0)
	if base.F64_gt(bh, bi)|base.F64_lt(bh, bi) != 1 {
		goto c
	}
B:
	L = l4 + 8
	cq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if cq&4294967167 == 67 {
		goto C
	}
	bu = *(*int32)(unsafe.Add(a, _consts[0]))
	f = bu
	i = c
	j = e
	g = L
D:
	l = d
	o = float64(0)
E:
	as = 0
	dV = *(*float64)(unsafe.Add(a, uint32(l3)))
	cT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cT == 7 {
		goto F
	}
	D = as
G:
	if D == 0 {
		E = as
		goto H
	}
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(f+D)+6)))
	E = bT
H:
	if E == 0 {
		goto l
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f+4233984+E<<2&28)))
	if int32(uint32(Q)>>16) != E {
		goto l
	}
	bU = *(*int32)(unsafe.Add(a, uint32(f+D)+12))
	at = f + bU
	au = Q & 65535
	av = au << 3
	cU = int64(*(*uint8)(unsafe.Add(a, uint32(at+au+av&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cU
	dW = *(*float64)(unsafe.Add(a, uint32(at+av+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = dW
I:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = a4
	cX = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cX
	if base.I32_wrap_i64(a4) != 72 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = 1
	dX = *(*float64)(unsafe.Add(a, uint32(b)+976))
	bW = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(dX))))
	bl = base.F64_convert_i32_u(bW)
	*(*float64)(unsafe.Add(a, uint32(b)+968)) = bl
	bm = bl
K:
	if base.F64_lt(o, bm) != 0 {
		goto m
	}
L:
	cg = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cg == 0 {
		goto M
	}
	bf = 2
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bf
	bg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+3092)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bg
	dL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dM
	Fn10004(m, l0, b+264, b+248)
	a = m.M
b:
	m.G0 = b + 3120
	return
M:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
a:
	ch = int32(m.ExcTag)
	dN = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ch == 0 {
		goto N
	}
	m.ExcPending = 1
O:
	return
j:
	if al != 0 {
		goto P
	}
	am = 0
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	an = s + l1
	cr = int64(*(*uint8)(unsafe.Add(a, uint32(an)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cr
	dQ = *(*float64)(unsafe.Add(a, uint32(an)+56))
	dR = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(b)+968)) = dR
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = dQ
	cs = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cs
	dS = *(*float64)(unsafe.Add(a, uint32(l3)))
	ct = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ct == 7 {
		goto Q
	}
	A = am
R:
	if A == 0 {
		B = am
		goto S
	}
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(s+A)+6)))
	B = bC
S:
	if B == 0 {
		goto n
	}
	P = *(*int32)(unsafe.Add(a, uint32(s+B<<2&28)+uint32(_consts[15])))
	if int32(uint32(P)>>16) != B {
		goto n
	}
	bD = *(*int32)(unsafe.Add(a, uint32(s+A)+12))
	ao = s + bD
	ap = P & 65535
	aq = ap << 3
	cu = int64(*(*uint8)(unsafe.Add(a, uint32(ao+ap+aq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cu
	dT = *(*float64)(unsafe.Add(a, uint32(ao+aq+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = dT
T:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+3092)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = k
	cz = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cA
	w = b + 816
	C = b + 456
	bF = m.G0
	n = bF - 48
	m.G0 = n
	ar = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if ar == 6 {
		goto U
	}
	if ar != 33 {
		goto V
	}
	cB = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = cC
	Fn8721(m, n+32, n+16)
	a = m.M
	cD = *(*int64)(unsafe.Add(a, uint32(n)+40))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(n)+32))
	*(*int64)(unsafe.Add(a, uint32(n))) = cE
	Fn8779(m, w, n)
	a = m.M
o:
	m.G0 = n + 48
	aP = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if 1 < uint64(aP+-1) {
		goto W
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+816))
	bk = float64(0)
	if base.F64_gt(bj, bk)|base.F64_lt(bj, bk) != 1 {
		goto d
	}
X:
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3092)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = k
	Fn9120(m, b+928, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3092)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = k
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cK
	Fn10157(m, b+912, b+424, 376, 4233912)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3092)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = k
	cL = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cO
	Fn9306(m, b+800, b+408, b+392)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+968))
	aS = *(*int64)(unsafe.Add(a, uint32(b)+960))
	aT = aS + -1
	if 3 < uint64(aT) {
		goto e
	}
	switch base.I32_wrap_i64(aT) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto Y
	}
	aU = base.I64_reinterpret_f64(y)
	if 18444492273895866367 < uint64(aU) {
		goto Z
	}
	aV = aU
aa:
	x = e
	X = aV
p:
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = X
	z = *(*float64)(unsafe.Add(a, uint32(b)+944))
	aX = *(*int64)(unsafe.Add(a, uint32(b)+952))
	aY = aX + -1
	if 3 < uint64(aY) {
		goto f
	}
	switch base.I32_wrap_i64(aY) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto ab
	}
	aZ = base.I64_reinterpret_f64(z)
	if 18444492273895866367 < uint64(aZ) {
		goto ac
	}
	a0 = aZ
ad:
	J = c
	Y = a0
q:
	*(*int32)(unsafe.Add(a, uint32(b)+3092)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = k
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a3
	cP = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a2
	Fn9895(m, b+784, b+376, b+360, b+344, 2, b+768)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(l4))) = cS
	bR = 0
	bS = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = bS + -1
	f = s
	i = J
	j = x
	g = k
	goto D
c:
	bt = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bt == 0 {
		goto ae
	}
	aN = 2
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aN
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+3092)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aO
	co = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cp
	Fn10004(m, l0, b+536, b+520)
	a = m.M
	goto b
A:
	if aM == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3092)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = u
	cm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cn
	bs = Fn10003(m, b+552)
	a = m.M
	if bs != 0 {
		goto B
	}
	goto c
ae:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
C:
	bv = 0
	ad = *(*int32)(unsafe.Add(a, _consts[16]))
	ae = ad + 1
	*(*int32)(unsafe.Add(a, _consts[16])) = ae
	bw = *(*int32)(unsafe.Add(a, _consts[17]))
	if ad < bw {
		ai = ae
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3092)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = L
	bx = 0
	af = *(*int32)(unsafe.Add(a, _consts[16]))
	N = *(*int32)(unsafe.Add(a, _consts[17]))
	if af <= N {
		ag = N
		goto af
	}
	O = N
ag:
	if O != 0 {
		goto ah
	}
	v = 8
ai:
	if v < af {
		O = v
		goto ag
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = v
	ag = v
af:
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[18]))
	ah = Fn8674(m, bz, ag*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[18])) = ah
	if ah != 0 {
		goto aj
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bB = *(*int32)(unsafe.Add(a, _consts[18]))
	aj = bB + ai*164 + -164
	ak = b + 572
	if ak == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	k = L
	al = 0
	goto j
aj:
	bA = *(*int32)(unsafe.Add(a, _consts[16]))
	ai = bA
	goto r
ah:
	v = O << 1
	goto ai
ak:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	bL = 0
	bM = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = bM + -1
	bN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bN == bL {
		goto al
	}
	aQ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aQ
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+3092)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aR
	cH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cI
	Fn10004(m, l0, b+504, b+488)
	a = m.M
	goto b
Q:
	A = base.I32_trunc_sat_f64_u(dS)
	goto R
n:
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3092)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = k
	cv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cw
	Fn9162(m, b+832, b+472, 149184, 4233840)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto T
U:
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 2
	bG = *(*int32)(unsafe.Add(a, _consts[0]))
	dU = *(*float64)(unsafe.Add(a, uint32(C)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+base.I32_trunc_sat_f64_u(dU))))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+uint32(_consts[19]))))
	*(*float64)(unsafe.Add(a, uint32(w))) = base.F64_convert_i32_u(int32(uint32(bI)>>4) & 1)
	goto o
V:
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(w))) = 0
	goto o
d:
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3092)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = k
	Fn10017(m, 42, 243456)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	if aP == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3092)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = k
	cF = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cG
	bJ = Fn10003(m, b+440)
	a = m.M
	if bJ != 0 {
		goto X
	}
	goto d
al:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
e:
	x = e
	X = aS<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(y)) | -2251799813685248
	goto p
Y:
	if base.F64_ge(y, float64(0)) == 0 {
		goto am
	}
	if base.F64_lt(y, float64(4.294967296e+09)) != 0 {
		goto e
	}
am:
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3092)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = k
	aW = Fn9997(m, y)
	a = m.M
	x = aW
	X = aW
	goto p
Z:
	aV = 9221120237041090560
	goto aa
f:
	J = c
	Y = aX<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(z)) | -2251799813685248
	goto q
ab:
	if base.F64_ge(z, float64(0)) == 0 {
		goto an
	}
	if base.F64_lt(z, float64(4.294967296e+09)) != 0 {
		goto f
	}
an:
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3092)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = k
	a1 = Fn9997(m, z)
	a = m.M
	J = a1
	Y = a1
	goto q
ac:
	a0 = 9221120237041090560
	goto ad
F:
	D = base.I32_trunc_sat_f64_u(dV)
	goto G
l:
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3092)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = g
	cV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cW
	Fn9162(m, b+736, b+328, 3128, 4233984)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto I
m:
	aw = 0
	dY = *(*float64)(unsafe.Add(a, uint32(l3)))
	c4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if c4 == 7 {
		goto ao
	}
	F = aw
ap:
	if F == 0 {
		G = aw
		goto aq
	}
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(f+F)+6)))
	G = b0
aq:
	if G == 0 {
		goto s
	}
	R = *(*int32)(unsafe.Add(a, uint32(f+4235064+G<<2&28)))
	if int32(uint32(R)>>16) != G {
		goto s
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(f+F)+12))
	ax = f + b1
	ay = R & 65535
	az = ay << 3
	c5 = int64(*(*uint8)(unsafe.Add(a, uint32(ax+ay+az&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c5
	dZ = *(*float64)(unsafe.Add(a, uint32(ax+az+R&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = dZ
ar:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = a6
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = o
	aA = base.I32_wrap_i64(a6)
	if aA != 72 {
		goto as
	}
	if base.F64_gt(o, float64(-1)) == 0 {
		goto t
	}
	if base.F64_lt(o, float64(4.294967296e+09)) == 0 {
		goto t
	}
	t = l
	q = base.I32_trunc_sat_f64_u(o)
at:
	if 2147483646 < uint32(q) {
		goto u
	}
	if base.F64_ne(o, base.F64_convert_i32_u(q)) != 0 {
		goto u
	}
	d0 = *(*float64)(unsafe.Add(a, uint32(b)+944))
	aB = base.I32_trunc_sat_f64_u(d0)
	T = f + aB
	b3 = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(b3) <= uint32(q) {
		goto g
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if uint32(b4) <= uint32(q) {
		goto g
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	r = *(*int64)(unsafe.Add(a, uint32(f+b5+q<<3)))
	if r == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(r) {
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = r
h:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = a8
	dr = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dr
	if base.I32_wrap_i64(a8) != 0 {
		goto av
	}
	a9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+3092)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(aB)
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a9
	ds = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ds
	Fn9424(m, b+896, b+120, q)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
av:
	dt = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = du
	p = t
i:
	dv = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dy
	aD = 0
	d1 = *(*float64)(unsafe.Add(a, uint32(l3)))
	dz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dz == 7 {
		goto aw
	}
	H = aD
ax:
	if H == 0 {
		I = aD
		goto ay
	}
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(f+H)+6)))
	I = ca
ay:
	if I == 0 {
		goto v
	}
	U = *(*int32)(unsafe.Add(a, uint32(f+4235136+I<<2&28)))
	if int32(uint32(U)>>16) != I {
		goto v
	}
	cb = *(*int32)(unsafe.Add(a, uint32(f+H)+12))
	aE = f + cb
	aF = U & 65535
	aG = aF << 3
	dA = int64(*(*uint8)(unsafe.Add(a, uint32(aE+aF+aG&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dA
	d2 = *(*float64)(unsafe.Add(a, uint32(aE+aG+U&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = d2
az:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+3092)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = g
	dD = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ba
	Fn2026(m, b+3072, l1, b+88, b+72, b+56)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	if 1 < uint64(bc+-1) {
		goto aA
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	bo = float64(0)
	if base.F64_gt(bn, bo)|base.F64_lt(bn, bo) == 1 {
		goto w
	}
x:
	l = p
	o = base.F64_add(o, float64(1))
	goto E
aB:
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3092)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = g
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c3
	bY = Fn10149(m, b+296, b+280)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if bY != -1 {
		goto L
	}
	goto m
J:
	*(*int32)(unsafe.Add(a, uint32(b)+3092)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = g
	cY = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cZ
	Fn9872(m, b+720, b+312)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+720))
	*(*float64)(unsafe.Add(a, uint32(b)+968)) = aa
	Z = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = aa
	a5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = a5
	if Z != a5 {
		goto aB
	}
	bm = aa
	goto K
ao:
	F = base.I32_trunc_sat_f64_u(dY)
	goto ap
s:
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3092)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = g
	c6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c7
	Fn9162(m, b+704, b+232, 3128, 4235064)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto ar
g:
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a7
	goto h
as:
	if aA&-129 != 67 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3092)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = g
	df = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = di
	Fn9060(m, b+640, b+184, b+168)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dk
	p = l
	goto i
t:
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3092)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = g
	if base.F64_gt(o, float64(0)) != 0 {
		goto aD
	}
	S = 0
aE:
	t = S
	q = S
	goto at
aD:
	S = -1
	goto aE
u:
	*(*int32)(unsafe.Add(a, uint32(b)+3092)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = g
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dc
	Fn9878(m, b+656, b+152, b+136)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = de
	p = t
	goto i
au:
	if r&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+3096)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+3092)) = t
		*(*int64)(unsafe.Add(a, uint32(b)+3104)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+3116)) = g
		aC = b + 688
		*(*int64)(unsafe.Add(a, uint32(aC)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aC))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto h
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+3092)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = g
	dl = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = do
	Fn9878(m, b+624, b+216, b+200)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dq
	p = l
	goto i
aw:
	H = base.I32_trunc_sat_f64_u(d1)
	goto ax
v:
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3092)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = g
	dB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dC
	Fn9162(m, b+608, b+104, 149184, 4235136)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto az
w:
	cf = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cf == 0 {
		goto aF
	}
	bd = 2
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bd
	be = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+3092)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = be
	dJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dK
	Fn10004(m, l0, b+24, b+8)
	a = m.M
	goto b
aA:
	if bc == 0 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3092)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = g
	dH = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dI
	ce = Fn10003(m, b+40)
	a = m.M
	if ce == 0 {
		goto x
	}
	goto w
aF:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
N:
	aH = int32(dN)
	m.G0 = b
	aI = *(*int32)(unsafe.Add(a, uint32(aH+4)))
	V = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = b + 572
	aK = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if aK == 0 {
		goto y
	}
	if aJ == 0 {
		goto y
	}
	ci = *(*int32)(unsafe.Add(a, uint32(V)))
	if ci == aJ {
		goto aG
	}
	W = 0
aH:
	if W != 0 {
		cj = *(*int32)(unsafe.Add(a, uint32(b)+3116))
		dO = *(*int64)(unsafe.Add(a, uint32(b)+3104))
		dP = *(*int64)(unsafe.Add(a, uint32(b)+3096))
		ck = *(*int32)(unsafe.Add(a, uint32(b)+3092))
		ab = W
		c = dP
		d = ck
		e = dO
		u = cj
		ac = aI
		goto z
	}
	Fn66(m, V, aI)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	W = aK
	goto aH
}
func Fn2064(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bB, b, bC, bD, bE, bF, ab, ac, ad, bG, bH, bI, bJ, ae, af, ag int32
	var ah, l, p, bK, q, C, bL, ai, aj, ak, bM, bN, al, e, r, bO int32
	var s, D, bP, am, an, ao, bQ, bR, bS, ap, t, bT, u, E, bU, aq int32
	var ar, as, bV, bW, at, n, v, bX, w, F, bY, au, av, aw, bZ, b0 int32
	var b1, ax, ay, az, b2, d, g, f, aA, b3, x, G, b4, aB, aC, aD int32
	var b5, b6, b7, b8, y, H, b9, aE, aF, aG, ca, cb, cc, cd, ce, z int32
	var I, cf, aH, aI, aJ, cg, ch, ci, aK, aL, aM, cj, ck, cl, cm, A int32
	var J, cn, aN, aO, aP, co, cp, cq, cr int32
	var c, o, B, aQ, aR, cs, ct, cu, cv, aS, aT, cw, cx, aU, cy, cz int64
	var aV, aW, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, K, L, aX, aY int64
	var cK, cL, cM, cN, cO, cP, aZ, a0, cQ, cR, cS, cT, cU, cV, cW, cX int64
	var cY, cZ, N, O, a1, a2, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9 int64
	var da, db, a3, a4, a5, a6, dc, dd, de, df, dg, dh, di, dj, dk, dl int64
	var dm, dn, do, dp, dq, dr, ds, a7, a8, a9, ba, dt, du, bb, dv, dw int64
	var dx, dy, dz, dA, dB, bc, bd, dC, dD, dE, dF, dG, dH, dI, dJ, dK int64
	var dL, dM, dN, dO, dP, dQ, dR, dS, be, bf, dT, dU, dV, dW, dX, dY int64
	var dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, P, Q, bg, bh int64
	var eb, ec, ed, ee, ef, eg int64
	var eh, h, bi, R, bj, bk, S, bl, bm, bn, ei, i, bo, T, bp, bq float64
	var U, br, ej, ek, el, em, en, eo, ep, eq, er, j, bs, V, bt, bu float64
	var W, X, bv, es, et, bw, bx, eu, ev, ew, k, by, Y, bz, Z, aa float64
	var bA, ex float64
	bB = m.G0
	b = bB - 3264
	m.G0 = b
	if 33030144 <= uint32(b+1216) {
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bC-(b+1216)) < 131073 {
		goto c
	}
	Fn8678(m, b+1216)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
c:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = c
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	B = o & 4294967295
	if B != 4 {
		goto q
	}
	aQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aQ
	aR = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aR
	cs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aQ
	Fn9070(m, b+1200, 6, b+832, b+816)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	eh = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	S = eh
r:
	bl = float64(0)
	if base.F64_gt(S, bl)|base.F64_lt(S, bl) != 1 {
		goto b
	}
	aS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aS
	aT = 4635189178982727680
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aT
	cw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aS
	Fn9906(m, b+1008, b+800, b+784)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if 1 < uint64(aU+-1) {
		goto s
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	bn = float64(0)
	if base.F64_gt(bm, bn)|base.F64_lt(bm, bn) == 1 {
		goto d
	}
b:
	c6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = c7
	at = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	ep = *(*float64)(unsafe.Add(a, uint32(l1)))
	c8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if c8 == 7 {
		goto t
	}
	v = at
u:
	if v == 0 {
		w = at
		goto v
	}
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(n+v)+6)))
	w = bX
v:
	if w == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(n+w<<2&28)+uint32(_consts[20])))
	if int32(uint32(F)>>16) != w {
		goto e
	}
	bY = *(*int32)(unsafe.Add(a, uint32(n+v)+12))
	au = n + bY
	av = F & 65535
	aw = av << 3
	c9 = int64(*(*uint8)(unsafe.Add(a, uint32(au+av+aw&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = c9
	eq = *(*float64)(unsafe.Add(a, uint32(au+aw+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = eq
w:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = a3
	if B != 4 {
		goto x
	}
	a5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a5
	a6 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = a6
	dc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a5
	Fn9070(m, b+1136, 6, b+464, b+448)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	er = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	W = er
y:
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 2
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) != 0 {
		goto z
	}
	bv = X
A:
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = bv
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	dj = *(*int64)(unsafe.Add(a, uint32(l1)))
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = di
	Fn9870(m, b+1024, b+432, b+416, b+400)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dm
	d = n
f:
	es = *(*float64)(unsafe.Add(a, uint32(l1)))
	dn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dn == 7 {
		goto B
	}
	g = 0
C:
	f = d + g
D:
	do = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dp
	aA = 0
	if g == aA {
		x = aA
		goto E
	}
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	x = b3
E:
	if x == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(d+3495048+x<<2&28)))
	if int32(uint32(G)>>16) != x {
		goto g
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aB = d + b4
	aC = G & 65535
	aD = aC << 3
	dq = int64(*(*uint8)(unsafe.Add(a, uint32(aB+aC+aD&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dq
	et = *(*float64)(unsafe.Add(a, uint32(aB+aD+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = et
F:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = a8
	a9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = a9
	ba = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a7
	dt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	du = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dt
	Fn9870(m, b+912, b+368, b+352, b+336)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if 1 < uint64(bb+-1) {
		goto G
	}
	bw = *(*float64)(unsafe.Add(a, uint32(b)+912))
	bx = float64(0)
	if base.F64_gt(bw, bx)|base.F64_lt(bw, bx) == 1 {
		goto h
	}
i:
	m.G0 = b + 3264
	return
a:
	return
q:
	if o == 1 {
		ab = l2
		goto H
	}
	cu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cv
	Fn9067(m, b+1024, b+848)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	ab = b + 1024
H:
	h = *(*float64)(unsafe.Add(a, uint32(ab)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto I
	}
	ad = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
J:
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 1
	bk = base.F64_convert_i32_u(ad & 1)
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = bk
	S = bk
	goto r
I:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		ac = 0
		goto K
	}
	bi = float64(4.294967296e+09)
	R = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), bi)), h)
	if base.F64_lt(R, float64(0)) != 0 {
		goto L
	}
	bj = R
M:
	ac = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bj))
K:
	ad = ac
	goto J
L:
	bj = base.F64_add(R, bi)
	goto M
d:
	if B != 4 {
		goto N
	}
	aV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aV
	aW = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aW
	cA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aV
	Fn9070(m, b+1184, 6, b+736, b+720)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	ei = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	U = ei
O:
	br = float64(0)
	if base.F64_gt(U, br)|base.F64_lt(U, br) != 1 {
		goto P
	}
	cE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cF
	ah = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	ej = *(*float64)(unsafe.Add(a, uint32(l1)))
	cG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cG == 7 {
		goto Q
	}
	p = ah
R:
	if p == 0 {
		q = ah
		goto S
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(l+p)+6)))
	q = bK
S:
	if q == 0 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(l+q<<2&28)+uint32(_consts[21])))
	if int32(uint32(C)>>16) != q {
		goto j
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l+p)+12))
	ai = l + bL
	aj = C & 65535
	ak = aj << 3
	cH = int64(*(*uint8)(unsafe.Add(a, uint32(ai+aj+ak&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cH
	ek = *(*float64)(unsafe.Add(a, uint32(ai+ak+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = ek
T:
	K = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = K
	aX = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aX
	aY = 2
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = K
	cK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cK
	Fn9870(m, l0, b+688, b+672, b+656)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	d = l
	goto f
s:
	if aU == 0 {
		goto b
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cz
	bH = Fn10003(m, b+768)
	a = m.M
	if bH == 0 {
		goto b
	}
	goto d
N:
	if o == 1 {
		ae = l2
		goto U
	}
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cD
	Fn9067(m, b+1024, b+752)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	ae = b + 1024
U:
	i = *(*float64)(unsafe.Add(a, uint32(ae)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto V
	}
	ag = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
W:
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 1
	bq = base.F64_convert_i32_u(ag & 2)
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = bq
	U = bq
	goto O
V:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		af = 0
		goto X
	}
	bo = float64(4.294967296e+09)
	T = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), bo)), i)
	if base.F64_lt(T, float64(0)) != 0 {
		goto Y
	}
	bp = T
Z:
	af = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bp))
X:
	ag = af
	goto W
Y:
	bp = base.F64_add(T, bo)
	goto Z
P:
	al = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	el = *(*float64)(unsafe.Add(a, uint32(l1)))
	cM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cM == 7 {
		goto aa
	}
	r = al
ab:
	if r == 0 {
		s = al
		goto ac
	}
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(e+r)+6)))
	s = bO
ac:
	if s == 0 {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(e+s<<2&28)+uint32(_consts[22])))
	if int32(uint32(D)>>16) != s {
		goto k
	}
	bP = *(*int32)(unsafe.Add(a, uint32(e+r)+12))
	am = e + bP
	an = D & 65535
	ao = an << 3
	cN = int64(*(*uint8)(unsafe.Add(a, uint32(am+an+ao&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cN
	em = *(*float64)(unsafe.Add(a, uint32(am+ao+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = em
ad:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aZ
	cQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cR
	Fn9881(m, b+1120, b+624, b+608)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cT
	Fn9907(m, b+1024, b+592)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cV
	ap = 0
	en = *(*float64)(unsafe.Add(a, uint32(l1)))
	cW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cW == 7 {
		goto ae
	}
	t = ap
af:
	if t == 0 {
		u = ap
		goto ag
	}
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(e+t)+6)))
	u = bT
ag:
	if u == 0 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(e+u<<2&28)+uint32(_consts[23])))
	if int32(uint32(E)>>16) != u {
		goto l
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e+t)+12))
	aq = e + bU
	ar = E & 65535
	as = ar << 3
	cX = int64(*(*uint8)(unsafe.Add(a, uint32(aq+ar+as&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cX
	eo = *(*float64)(unsafe.Add(a, uint32(aq+as+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = eo
ah:
	N = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = N
	a1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = a1
	a2 = 4681749648128344064
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = O
	c0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c3
	Fn9876(m, b+1024, b+560, b+544, b+528, b+512)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c5
	d = e
	goto f
Q:
	p = base.I32_trunc_sat_f64_u(ej)
	goto R
j:
	cI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cJ
	Fn9162(m, b+1024, b+704, 269720, 3494760)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto T
aa:
	r = base.I32_trunc_sat_f64_u(el)
	goto ab
k:
	cO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cP
	Fn9162(m, b+1024, b+640, 244960, 3494832)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto ad
ae:
	t = base.I32_trunc_sat_f64_u(en)
	goto af
l:
	cY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cZ
	Fn9162(m, b+1024, b+576, 245008, 3494904)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto ah
t:
	v = base.I32_trunc_sat_f64_u(ep)
	goto u
e:
	da = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = db
	Fn9162(m, b+1024, b+496, 269720, 3494976)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto w
x:
	if o == 1 {
		ax = l2
		goto ai
	}
	de = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = df
	Fn9067(m, b+1024, b+480)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	ax = b + 1024
ai:
	j = *(*float64)(unsafe.Add(a, uint32(ax)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto aj
	}
	az = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 1
	bu = base.F64_convert_i32_u(az & 1)
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = bu
	W = bu
	goto y
aj:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		ay = 0
		goto al
	}
	bs = float64(4.294967296e+09)
	V = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), bs)), j)
	if base.F64_lt(V, float64(0)) != 0 {
		goto am
	}
	bt = V
an:
	ay = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bt))
al:
	az = ay
	goto ak
am:
	bt = base.F64_add(V, bs)
	goto an
z:
	bv = float64(1)
	goto A
B:
	g = base.I32_trunc_sat_f64_u(es)
	goto C
ao:
	Fn10017(m, 42, 96824)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Fn10017(m, 42, 96824)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ds
	Fn9162(m, b+1024, b+384, 264544, 3495048)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto F
h:
	dx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dy
	if g != 0 {
		goto aq
	}
	y = 0
ar:
	if y == 0 {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(d+3495120+y<<2&28)))
	if int32(uint32(H)>>16) != y {
		goto m
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aE = d + b9
	aF = H & 65535
	aG = aF << 3
	dz = int64(*(*uint8)(unsafe.Add(a, uint32(aE+aF+aG&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dz
	eu = *(*float64)(unsafe.Add(a, uint32(aE+aG+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = eu
as:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bc
	dC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dF
	Fn9870(m, b+1088, b+288, b+272, b+256)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+1096))
	if cc == 0 {
		goto ap
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dJ
	Fn9166(m, b+1152, b+240, 127160, b+224, 3495192, 1)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dN
	if g != 0 {
		goto at
	}
	z = 0
au:
	if z == 0 {
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(d+3495264+z<<2&28)))
	if int32(uint32(I)>>16) != z {
		goto n
	}
	cf = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aH = d + cf
	aI = I & 65535
	aJ = aI << 3
	dO = int64(*(*uint8)(unsafe.Add(a, uint32(aH+aI+aJ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dO
	ev = *(*float64)(unsafe.Add(a, uint32(aH+aJ+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = ev
av:
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dS
	if B != 4 {
		goto aw
	}
	be = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = be
	bf = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bf
	dT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dT
	Fn9070(m, b+1024, 6, b+176, b+160)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ew = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	Z = ew
ax:
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 2
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dY
	aa = float64(0)
	if base.F64_gt(Z, aa)|base.F64_lt(Z, aa) != 0 {
		goto ay
	}
	bA = aa
az:
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = bA
	dZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	d0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dZ
	Fn9870(m, b+1056, b+144, b+128, b+112)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+1160))
	if ck == 0 {
		goto ao
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d5
	Fn9166(m, b+1024, b+96, 131176, b+80, 3495336, 1)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = d7
	if g != 0 {
		goto aA
	}
	A = 0
aB:
	if A == 0 {
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(d+3495408+A<<2&28)))
	if int32(uint32(J)>>16) != A {
		goto o
	}
	cn = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aN = d + cn
	aO = J & 65535
	aP = aO << 3
	d8 = int64(*(*uint8)(unsafe.Add(a, uint32(aN+aO+aP&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = d8
	ex = *(*float64)(unsafe.Add(a, uint32(aN+aP+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = ex
p:
	P = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = P
	bg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bg
	bh = 4682191651802710016
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	eb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ec
	*(*int64)(unsafe.Add(a, uint32(b))) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bg
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ee
	Fn9876(m, b+1024, b+48, b+32, b+16, b)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eg
	goto D
G:
	if bb == 0 {
		goto i
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dw
	b7 = Fn10003(m, b+320)
	a = m.M
	if b7 == 0 {
		goto i
	}
	goto h
aq:
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	y = b8
	goto ar
m:
	dA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dB
	Fn9162(m, b+1024, b+304, 244376, 3495120)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto as
at:
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	z = ce
	goto au
n:
	dP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dQ
	Fn9162(m, b+1024, b+208, 269720, 3495264)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto av
aw:
	if o == 1 {
		aK = l2
		goto aC
	}
	dV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dW
	Fn9067(m, b+1024, b+192)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aK = b + 1024
aC:
	k = *(*float64)(unsafe.Add(a, uint32(aK)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto aD
	}
	aM = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
aE:
	Z = base.F64_convert_i32_u(aM & 1)
	goto ax
aD:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		aL = 0
		goto aF
	}
	by = float64(4.294967296e+09)
	Y = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), by)), k)
	if base.F64_lt(Y, float64(0)) != 0 {
		goto aG
	}
	bz = Y
aH:
	aL = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bz))
aF:
	aM = aL
	goto aE
aG:
	bz = base.F64_add(Y, by)
	goto aH
ay:
	bA = float64(1)
	goto az
aA:
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	A = cm
	goto aB
o:
	d9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ea
	Fn9162(m, b+1024, b+64, 245008, 3495408)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto p
	goto p
}
func Fn3230(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aE, b, aF, aG, aH, L, A, d, q, aI, aJ, aK, aL, N, aM, aN int32
	var aO, aP, aQ, B, O, f, P, C, aR, aS, aT, Q, aU, aV, aW, aX int32
	var aY, R, v, S, T, U, g, aZ, a0, a1, V, a2, a3, a4, a5, r int32
	var a6, W, h, X, D, a7, a8, a9, Y, ba, bb, bc, bd, be, Z, i int32
	var aa, E, bf, bg, bh, ab, bi, bj, bk, bl, bm, bn, bo, bp, bq, br int32
	var bs, bt, bu, w, x, ac, ad, bv, bw, bx, by, bz int32
	var c, bA, bB, bC, bD, bE, bF, ae, bG, bH, af, bI, bJ, bK, bL, bM int64
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, ag, j, bW, bX, bY, bZ, b0 int64
	var b1, F, b2, b3, b4, b5, b6, b7, G, b8, b9, ca, cb, cc, cd, ah int64
	var ai, ce, aj, cf, cg, ch, o, ci, cj, p, k, ck, cl, cm, cn, co int64
	var cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, ak, al, cC int64
	var am, cD, cE, cF, cG, cH, cI, cJ, cK, l, cL, cM, cN, cO, cP, cQ int64
	var cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, an, ao, c4 int64
	var ap, c5, c6, c7, c8, c9, aq, ar, y, as, da, db, n, dc, dd, de int64
	var df, dg, dh, di, dj, dk, dl, dm, dn, H, do, dp, dq, dr, ds, dt int64
	var at, au, du, av, dv, dw, dx, z, dy, dz, aw, dA, ax, dB, dC, ay int64
	var dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, az, aA, I, J, dN, dO int64
	var dP, dQ, dR, dS, dT, dU, aB, dV, dW, dX, dY, dZ, d0, d1, K int64
	var aC, s, d2, e, t, d3, d4, u, d5, d6, aD float64
	_ = a6
	aE = m.G0
	b = aE - 3216
	m.G0 = b
	if 33030144 <= uint32(b+1168) {
		goto q
	}
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aF-(b+1168)) < 131073 {
		goto q
	}
	Fn8678(m, b+1168)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
q:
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
	Fn3229(m, l0, l1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	L = 0
	A = Fn10106(m, L, 2)
	a = m.M
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bB
	Fn10109(m, A, L, b+832)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	q = A + d
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(A)
	bC = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bF
	Fn9878(m, b+1136, b+816, b+800)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+1144))
	if aJ == 0 {
		goto D
	}
	ae = 1
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ae
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bH
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ae
	Fn9166(m, b+1120, b+784, 582912, b+768, 4497648, 1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	if aL == 0 {
		goto r
	}
	N = d + l1
	aM = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
E:
	aN = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if aN == 0 {
		goto F
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bJ
	Fn10157(m, b+1088, b+752, 212544, 4497720)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bN
	Fn9881(m, b+944, b+736, b+720)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bP
G:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(l1)
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bV
	B = int32(*(*uint8)(unsafe.Add(a, uint32(N)+16)))
	aC = *(*float64)(unsafe.Add(a, uint32(N)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = base.I64_extend_i32_u(B)
	if B != 72 {
		goto H
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if ag != 1 {
		G = ag
		goto b
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	if base.F64_gt(s, float64(-1)) == 0 {
		goto s
	}
	if base.F64_lt(s, float64(4.294967296e+09)) == 0 {
		goto s
	}
	f = base.I32_trunc_sat_f64_u(s)
I:
	if 2147483646 < uint32(f) {
		goto t
	}
	if base.F64_ne(s, base.F64_convert_i32_u(f)) != 0 {
		goto t
	}
	P = base.I32_trunc_sat_f64_u(aC)
	C = d + P
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(aR) <= uint32(f) {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(aS) <= uint32(f) {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(C)+4))
	j = *(*int64)(unsafe.Add(a, uint32(d+aT+f<<3)))
	if j == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(j) {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = j
d:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ai
	ce = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ce
	if base.I32_wrap_i64(ai) != 0 {
		goto K
	}
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(P)
	aj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aj
	cf = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cf
	Fn9424(m, b+1056, b+592, f)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
K:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ch
	o = 1
e:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cj
	Fn9551(m, b+1072, b+576)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	d2 = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	R = base.I32_trunc_sat_f64_u(d2)
	v = d + R
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	if S == 0 {
		goto u
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	e = float64(0)
	p = o
L:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = e
	if T != 72 {
		goto M
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto v
	}
	g = base.I32_trunc_sat_f64_u(e)
N:
	if 2147483646 < uint32(g) {
		goto w
	}
	if base.F64_ne(e, base.F64_convert_i32_u(g)) != 0 {
		goto w
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(aZ) <= uint32(g) {
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(a0) <= uint32(g) {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	k = *(*int64)(unsafe.Add(a, uint32(d+a1+g<<3)))
	if k == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(k) {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = k
g:
	al = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = al
	cC = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cC
	if base.I32_wrap_i64(al) != 0 {
		goto P
	}
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(R)
	am = 72
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = am
	cD = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cD
	Fn9424(m, b+944, b+464, g)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cF
P:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cH
h:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cJ
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a6 = base.B2i32(r != 72)
	if r != 72 {
		goto Q
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if cK != 1 {
		goto i
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	if base.F64_gt(t, float64(-1)) == 0 {
		goto x
	}
	if base.F64_lt(t, float64(4.294967296e+09)) == 0 {
		goto x
	}
	h = base.I32_trunc_sat_f64_u(t)
R:
	if 2147483646 < uint32(h) {
		goto y
	}
	if base.F64_ne(t, base.F64_convert_i32_u(h)) != 0 {
		goto y
	}
	d3 = *(*float64)(unsafe.Add(a, uint32(l0)))
	X = base.I32_trunc_sat_f64_u(d3)
	D = d + X
	a7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(a7) <= uint32(h) {
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(a8) <= uint32(h) {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	l = *(*int64)(unsafe.Add(a, uint32(d+a9+h<<3)))
	if l == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(l) {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = l
k:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ao
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = c4
	if base.I32_wrap_i64(ao) != 0 {
		goto T
	}
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(X)
	ap = 72
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ap
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c5
	Fn9424(m, b+944, b+352, h)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = c7
T:
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c9
l:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aq
	Fn10157(m, b+944, b+336, 582912, 4497792)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = y
	as = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = as
	if y == 1 {
		goto U
	}
	if base.I32_wrap_i64(y) == 1 {
		goto z
	}
	K = p
A:
	aD = base.F64_add(e, float64(1))
	if base.F64_lt(aD, base.F64_convert_i32_u(S)) == 0 {
		goto u
	}
	e = aD
	p = K
	goto L
a:
	return
D:
	Fn10017(m, 42, 96824)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.G0 = b + 3216
	return
F:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bR
	Fn8734(m, b+944, b+704)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bT
	goto G
c:
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ah
	goto d
b:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cb
	Fn9878(m, b+944, b+656, b+640)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cd
	o = G
	goto e
H:
	F = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if B&127 != 67 {
		G = F
		goto b
	}
	if F != 1 {
		G = F
		goto b
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = b5
	Fn9060(m, b+944, b+688, b+672)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = b7
	o = 1
	goto e
s:
	if base.F64_gt(s, float64(0)) != 0 {
		goto V
	}
	O = 0
W:
	f = O
	goto I
V:
	O = -1
	goto W
t:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bZ
	Fn9878(m, b+944, b+624, b+608)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = b1
	o = 1
	goto e
J:
	if j&4398046511104 != 0 {
		Q = b + 944
		*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto d
u:
	by = *(*int32)(unsafe.Add(a, uint32(q)))
	if by != 0 {
		goto E
	}
	goto r
X:
	Fn10017(m, 42, 96824)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Fn10017(m, 42, 96824)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ak
	goto g
M:
	if T&-129 != 67 {
		goto Z
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ct
	Fn9060(m, b+944, b+528, b+512)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cv
	goto h
v:
	if base.F64_gt(e, float64(0)) != 0 {
		goto aa
	}
	U = 0
ab:
	g = U
	goto N
aa:
	U = -1
	goto ab
w:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cn
	Fn9878(m, b+944, b+496, b+480)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cp
	goto h
O:
	if k&4398046511104 != 0 {
		V = b + 944
		*(*int64)(unsafe.Add(a, uint32(V)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(V))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto g
Z:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cz
	Fn9878(m, b+944, b+560, b+544)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cB
	goto h
j:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = an
	goto k
i:
	cY = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c1
	Fn9878(m, b+944, b+416, b+400)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c3
	goto l
Q:
	if r&-129 != 67 {
		goto i
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if cR != 1 {
		goto i
	}
	cS = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cV
	Fn9060(m, b+944, b+448, b+432)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cX
	goto l
x:
	if base.F64_gt(t, float64(0)) != 0 {
		goto ac
	}
	W = 0
ad:
	h = W
	goto R
ac:
	W = -1
	goto ad
y:
	cL = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cO
	Fn9878(m, b+944, b+384, b+368)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cQ
	goto l
S:
	if l&4398046511104 != 0 {
		Y = b + 944
		*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto k
z:
	da = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = db
	if r != 72 {
		goto ae
	}
	if o != 1 {
		H = o
		goto m
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	if base.F64_gt(u, float64(-1)) == 0 {
		goto B
	}
	if base.F64_lt(u, float64(4.294967296e+09)) == 0 {
		goto B
	}
	i = base.I32_trunc_sat_f64_u(u)
af:
	if 2147483646 < uint32(i) {
		goto C
	}
	if base.F64_ne(u, base.F64_convert_i32_u(i)) != 0 {
		goto C
	}
	d5 = *(*float64)(unsafe.Add(a, uint32(l0)))
	aa = base.I32_trunc_sat_f64_u(d5)
	E = d + aa
	bf = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(bf) <= uint32(i) {
		goto n
	}
	bg = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(bg) <= uint32(i) {
		goto n
	}
	bh = *(*int32)(unsafe.Add(a, uint32(E)+4))
	n = *(*int64)(unsafe.Add(a, uint32(d+bh+i<<3)))
	if n == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(n) {
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = n
o:
	au = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = au
	du = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = du
	if base.I32_wrap_i64(au) != 0 {
		goto ah
	}
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(aa)
	av = 72
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = av
	dv = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dv
	Fn9424(m, b+1008, b+224, i)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
ah:
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dx
	z = 1
p:
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dz
	Fn10157(m, b+944, b+208, 582912, 4497864)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aw
	dA = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dA
	if aw != 1 {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 1
	d6 = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_add(d6, float64(1))
aj:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+1096))
	if bo == 0 {
		goto Y
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dG
	Fn9166(m, b+976, b+160, 582912, b+144, 4497936, 1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+1032))
	if bq == 0 {
		goto X
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dK
	Fn9166(m, b+944, b+128, 317016, b+112, 4498008, 1)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dM
	bs = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if bs == 0 {
		goto ak
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = az
	Fn10157(m, b+944, b+96, 435512, 4498080)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dQ
	Fn9870(m, b+944, b+80, b+64, b+48)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dS
al:
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = d1
	K = z
	goto A
U:
	d4 = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	if base.F64_ne(d4, float64(-1)) != 0 {
		K = p
		goto A
	}
	goto z
n:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = at
	goto o
m:
	do = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dr
	Fn9878(m, b+944, b+288, b+272)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dt
	z = H
	goto p
ae:
	if r&-129 != 67 {
		H = p
		goto m
	}
	if p != 1 {
		H = p
		goto m
	}
	di = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dl
	Fn9060(m, b+944, b+320, b+304)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dn
	z = 1
	goto p
B:
	if base.F64_gt(u, float64(0)) != 0 {
		goto am
	}
	Z = 0
an:
	i = Z
	goto af
am:
	Z = -1
	goto an
C:
	dc = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = df
	Fn9878(m, b+944, b+256, b+240)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dh
	z = 1
	goto p
ag:
	if n&4398046511104 != 0 {
		ab = b + 944
		*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ab))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto o
ai:
	ax = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ax
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dC
	ay = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ax
	Fn9558(m, b+992, b+192, b+176)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto aj
ak:
	w = Fn10049(m, aM, 72)
	a = m.M
	x = d + w
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 2
	ac = 16
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = w + ac
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = ad
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dU
	Fn10109(m, w, ad, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(w)
	aB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aB
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b))) = dX
	Fn8742(m, b+944, b+ac, b)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dZ
	goto al
}
func Fn3939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a9, b, ba, bb, bc, d, e, f, bd, be, A, g, bf, h, v, bg int32
	var B, C, D, bh, bi, bj, E, i, bk, j, w, bl, F, G, H, bm int32
	var bn, bo, bp, I, k, bq, l, x, br, J, K, L, bs, bt, bu, bv int32
	var N, n, bw, o, y, bx, O, P, Q, by, bz, bA, R, p, bB, q int32
	var z, bC, S, T, U, bD, V, bE, bF, W, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, X, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int32
	var b1 int32
	var c, Y, Z, b2, b3, aa, b4, b5, b6, b7, b8, b9, ab, ca, cb, cc int64
	var ac, cd, ce, cf, cg, ad, ae, af, ag, ah, ai, aj, ak, ch, ci, cj int64
	var ck, cl, cm, cn, co, cp, cq, al, cr, cs, ct, cu, cv, cw, cx, cy int64
	var cz, cA, cB, cC, cD, cE, am, cF, cG, cH, an, r, cI, cJ, cK, cL int64
	var cM, cN, s, cO, ao, ap, aq, ar, cP, cQ, cR, cS, t, cT, cU, cV int64
	var cW, cX, cY, cZ, c0, as, c1, c2, at, au, av, aw, c3, c4, c5, c6 int64
	var ax, ay, az, aA, c7, c8, c9, da, u, db, dc, dd, de, df, dg, aB int64
	var aC, aD, aE, aF, aG, dh, di, aH, dj, dk, aI, dl, dm, dn, do, aJ int64
	var dp, dq, aK, aL, aM, aN, aO, aP, dr, ds, aQ, aR, aS, aT, dt, du int64
	var dv, dw, dx, dy, aU, dz, dA, aV, dB, dC, dD, dE, dF, dG, dH, dI int64
	var dJ, dK, aW, aX, dL, dM, dN, aY, aZ, a0, dO, dP, dQ, dR, dS, dT float64
	var dU, dV, a1, a2, a3, a4, dW, dX, dY, a5, a6, dZ, a7, a8, d0, d1 float64
	a9 = m.G0
	b = a9 - 3472
	m.G0 = b
	if 33030144 <= uint32(b+1424) {
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ba-(b+1424)) < 131073 {
		goto g
	}
	Fn8678(m, b+1424)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
g:
	c = 0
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
	bc = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = Fn10114(m, bc, 2)
	a = m.M
	f = d + e
	dJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = dJ
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(Y)
	if uint32(base.I32_wrap_i64(Y)) < 3 {
		goto v
	}
	Fn10056(m, e)
	a = m.M
v:
	dK = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = dK
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(Z)
	if uint32(base.I32_wrap_i64(Z)) < 3 {
		goto w
	}
	Fn10056(m, e)
	a = m.M
w:
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = b3
	Fn10157(m, b+1408, b+912, 713760, 5478144)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	if 1 < uint64(aa+-1) {
		goto x
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	aX = float64(0)
	if base.F64_gt(aW, aX)|base.F64_lt(aW, aX) == 1 {
		goto h
	}
b:
	I = 0
	dQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	cn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cn == 7 {
		goto y
	}
	k = I
z:
	if k == 0 {
		l = I
		goto A
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(d+k)+6)))
	l = bq
A:
	if l == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(d+l<<2&28)+uint32(_consts[24])))
	if int32(uint32(x)>>16) != l {
		goto i
	}
	br = *(*int32)(unsafe.Add(a, uint32(d+k)+12))
	J = d + br
	K = x & 65535
	L = K << 3
	co = int64(*(*uint8)(unsafe.Add(a, uint32(J+K+L&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = co
	dR = *(*float64)(unsafe.Add(a, uint32(J+L+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = dR
B:
	al = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = al
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cr
	if base.I32_wrap_i64(al) != 72 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 1
	dS = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	bt = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(dS))))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(bt)
D:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	if cu&4294967167 != 67 {
		goto E
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cw
F:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = cA
	N = 0
	dT = *(*float64)(unsafe.Add(a, uint32(l1)))
	cB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cB == 7 {
		goto G
	}
	n = N
H:
	if n == 0 {
		o = N
		goto I
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(d+n)+6)))
	o = bw
I:
	if o == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(d+o<<2&28)+uint32(_consts[25])))
	if int32(uint32(y)>>16) != o {
		goto j
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d+n)+12))
	O = d + bx
	P = y & 65535
	Q = P << 3
	cC = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cC
	dU = *(*float64)(unsafe.Add(a, uint32(O+Q+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = dU
J:
	am = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = am
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cF
	if base.I32_wrap_i64(am) != 72 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 1
	dV = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	bz = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(dV))))
	a1 = base.F64_convert_i32_u(bz)
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = a1
	a3 = a1
L:
	if base.F64_ne(a3, float64(1)) != 0 {
		goto c
	}
M:
	a4 = float64(0)
N:
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = 4694272329654468608
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = 4694441173408808960
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = 4694441035969855488
	Fn10143(m, b+1328, 5, b+1072)
	a = m.M
	R = 0
	dW = *(*float64)(unsafe.Add(a, uint32(l1)))
	cK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cK == 7 {
		goto O
	}
	p = R
P:
	if p == 0 {
		q = R
		goto Q
	}
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(d+p)+6)))
	q = bB
Q:
	if q == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(d+q<<2&28)+uint32(_consts[26])))
	if int32(uint32(z)>>16) != q {
		goto k
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d+p)+12))
	S = d + bC
	T = z & 65535
	U = T << 3
	cL = int64(*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cL
	dX = *(*float64)(unsafe.Add(a, uint32(S+U+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = dX
R:
	s = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = s
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cO
	if s == 0 {
		goto l
	}
	dY = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	V = base.I32_trunc_sat_f64_u(dY)
	if s != 7 {
		goto S
	}
	if V == 0 {
		goto l
	}
S:
	bE = *(*int32)(unsafe.Add(a, _consts[5]))
	bF = Fn10113(m, bE+5292, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(bF)
	W = base.I32_wrap_i64(s)
	if W == 81 {
		goto T
	}
	if W != 72 {
		goto U
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d+V)+12))
	if bG == 0 {
		goto V
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ao
	Fn10157(m, b+1232, b+480, 97256, 5478720)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aq
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cS
	Fn9870(m, b+1264, b+464, b+448, b+432)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
W:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cY
m:
	X = *(*int32)(unsafe.Add(a, uint32(b)+1288))
	if X == 81 {
		goto X
	}
	if X != 72 {
		goto Y
	}
	dZ = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	bR = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(dZ))+12))
	if bR == 0 {
		goto Z
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aB
	Fn10157(m, b+1216, b+176, 97264, 5478864)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	aD = 4692566780961357824
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aD
	aE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aF
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = di
	Fn9870(m, b+1248, b+160, b+144, b+128)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
aa:
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dm
n:
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	if dD != 1 {
		goto o
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	if dE != 1 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	d0 = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	d1 = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(d0, d1)
d:
	m.G0 = b + 3472
	return
a:
	return
h:
	A = 0
	dL = *(*float64)(unsafe.Add(a, uint32(l1)))
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if b6 == 7 {
		goto ab
	}
	g = A
ac:
	if g == 0 {
		h = A
		goto ad
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = bf
ad:
	if h == 0 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[27])))
	if int32(uint32(v)>>16) != h {
		goto p
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	B = d + bg
	C = v & 65535
	D = C << 3
	b7 = int64(*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = b7
	dM = *(*float64)(unsafe.Add(a, uint32(B+D+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = dM
ae:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ab
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ca
	if base.I32_wrap_i64(ab) != 72 {
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = 1
	dN = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	bi = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(dN))))
	aY = base.F64_convert_i32_u(bi)
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = aY
	a0 = aY
ag:
	if base.F64_ne(a0, float64(1)) != 0 {
		goto b
	}
ah:
	E = 0
	dO = *(*float64)(unsafe.Add(a, uint32(l1)))
	cd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cd == 7 {
		goto ai
	}
	i = E
aj:
	if i == 0 {
		j = E
		goto ak
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(d+i)+6)))
	j = bk
ak:
	if j == 0 {
		goto q
	}
	w = *(*int32)(unsafe.Add(a, uint32(d+j<<2&28)+uint32(_consts[28])))
	if int32(uint32(w)>>16) != j {
		goto q
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d+i)+12))
	F = d + bl
	G = w & 65535
	H = G << 3
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ce
	dP = *(*float64)(unsafe.Add(a, uint32(F+H+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = dP
al:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ae
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = af
	ag = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ag
	Fn9878(m, b+1168, b+832, b+816)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ah
	Fn10157(m, b+1360, b+800, 720504, 5478360)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aj
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cm
	Fn9876(m, l0, b+784, b+768, b+752, b+736)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto d
x:
	if aa == 0 {
		goto b
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = b5
	be = Fn10003(m, b+896)
	a = m.M
	if be == 0 {
		goto b
	}
	goto h
ab:
	g = base.I32_trunc_sat_f64_u(dL)
	goto ac
p:
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = b9
	Fn9162(m, b+1168, b+880, 243488, 5478216)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto ae
am:
	if base.I32_wrap_i64(ac) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(aZ) != 1 {
		goto b
	}
	goto ah
af:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cc
	Fn9872(m, b+1376, b+864)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	if ac != 1 {
		goto am
	}
	a0 = aZ
	goto ag
ai:
	i = base.I32_trunc_sat_f64_u(dO)
	goto aj
q:
	cf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cg
	Fn9162(m, b+1168, b+848, 243488, 5478288)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto al
y:
	k = base.I32_trunc_sat_f64_u(dQ)
	goto z
i:
	cp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cq
	Fn9162(m, b+1168, b+720, 243488, 5478432)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto B
C:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ct
	Fn9872(m, b+1392, b+704)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto D
E:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cy
	Fn9072(m, b+1168, b+688)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto F
G:
	n = base.I32_trunc_sat_f64_u(dT)
	goto H
j:
	cD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cE
	Fn9162(m, b+1168, b+672, 243488, 5478504)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto J
c:
	a4 = float64(474904)
	goto N
an:
	if base.I32_wrap_i64(an) != 1 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(a2) == 1 {
		goto M
	}
	goto c
K:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cH
	Fn9872(m, b+1344, b+656)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	an = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	if an != 1 {
		goto an
	}
	a3 = a2
	goto L
O:
	p = base.I32_trunc_sat_f64_u(dW)
	goto P
k:
	cM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cN
	Fn9162(m, b+1168, b+640, 243488, 5478576)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto R
r:
	df = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dg
	goto m
e:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = u
	db = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = u
	Fn9106(m, b+1264, b+528, b+512, b+496)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto r
l:
	Fn10017(m, 42, 97192)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ax
	Fn10157(m, b+1200, b+368, 97256, 6290808)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = az
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = da
	Fn9870(m, b+1280, b+352, b+336, b+320)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto m
T:
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c0
	Fn8778(m, b+1040, b+624)
	a = m.M
	as = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if 1 < uint64(as+-1) {
		goto ao
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	a6 = float64(0)
	if base.F64_gt(a5, a6)|base.F64_lt(a5, a6) == 1 {
		goto s
	}
	goto e
V:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = t
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = t
	Fn8733(m, b+1264, b+416, b+400, b+384)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto W
s:
	at = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = at
	Fn10157(m, b+1232, b+592, 97256, 5478792)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = av
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c6
	Fn9870(m, b+1264, b+576, b+560, b+544)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto r
ao:
	if as == 0 {
		goto e
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c2
	bK = Fn10003(m, b+608)
	a = m.M
	if bK == 0 {
		goto e
	}
	goto s
t:
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dC
	goto n
f:
	aU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aU
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dA
	aV = 4692566780961357824
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aU
	Fn9179(m, b+1248, b+208, b+192)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto t
Y:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aQ
	Fn10157(m, b+1184, b+80, 97264, 6290880)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aS = 4692566780961357824
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aS
	aT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aT
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dw
	Fn9870(m, b+1168, b+64, b+48, b+32)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dy
	goto n
X:
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = do
	Fn8778(m, b+976, b+304)
	a = m.M
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if 1 < uint64(aJ+-1) {
		goto ap
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+976))
	a8 = float64(0)
	if base.F64_gt(a7, a8)|base.F64_lt(a7, a8) == 1 {
		goto u
	}
	goto f
Z:
	aH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aH
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dk
	aI = 4692566780961357824
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aH
	Fn9192(m, b+1248, b+112, b+96)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto aa
u:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aK
	Fn10157(m, b+1216, b+272, 97264, 5478936)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aM = 4692566780961357824
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aM
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aO
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ds
	Fn9870(m, b+1248, b+256, b+240, b+224)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto t
ap:
	if aJ == 0 {
		goto f
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dq
	bV = Fn10003(m, b+288)
	a = m.M
	if bV == 0 {
		goto f
	}
	goto u
o:
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b))) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dI
	Fn9558(m, l0, b+16, b)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4125(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, bn, b, Q, A, i, R, bo, bp, bq, S, c, n, br, o, B int32
	var bs, T, U, V, bt, bu, f, bv, bw, bx, by, bz, bA, bB, bC, bD int32
	var bE, bF, bG, bH, bI, W, p, bJ, q, C, bK, X, Y, Z, bL, bM int32
	var bN, j, bO, bP, aa, r, bQ, s, D, bR, ab, ac, ad, bS, bT, bU int32
	var ae, af, bV, bW, ag, E, F, k, ah, bX, bY, ai, bZ, aj, b0, ak int32
	var al, d, g, am, b1, b2, an, t, b3, u, G, b4, ao, ap, aq, b5 int32
	var b6, b7, b8, ar, b9, v, ca, w, H, cb, as, at, au, cc, cd, ce int32
	var cf, av, x, cg, ch, ci, cj, y, ck, cl, aw, I, cm, cn, co, ax int32
	var ay, J, az, aA, cp, K, cq, cr, cs, l, ct, cu int32
	var e, cv, cw, cx, cy, aB, aC, cz, aD, cA, cB, cC, cD, aE, aF, cE int64
	var cF, aG, aH, cG, cH, aI, cI, cJ, cK, cL, aJ, aK, cM, cN, aL, cO int64
	var cP, aM, aN, cQ, cR, aO, cS, cT, aP, cU, cV, cW, cX, cY, cZ, c0 int64
	var c1, L, c2, c3, c4, N, aQ, aR, aS, c5, c6, c7, c8, c9, da, db int64
	var dc, aT, aU, dd, de, aV, df, dg, dh, di, dj, dk, dl, dm, O, P int64
	var aW, aX, aY, aZ, dn, do, dp, dq, dr, ds, dt, du, a0, a1, dv, dw int64
	var dx, dy, a2, dz, dA, dB, a3, a4, dC, dD, dE, dF, h, a5, a6, a7 int64
	var dG, dH, dI, dJ, dK, dL, dM, dN, a8, a9, dO, dP, dQ, dR, dS, dT int64
	var dU, dV, dW int64
	var dX, dY, ba, bb, bc, bd, be, bf, bg, bh, bi, dZ, d0, d1, d2, d3 float64
	var d4, bj, bk, d5, d6, d7, d8, d9, ea, bl, bm float64
	_, _, _, _ = bU, bW, bX, ct
	z = 0
	bn = m.G0
	b = bn - 3408
	m.G0 = b
	Q = -1
	A = z
	i = z
	R = z
x:
	if Q == 1 {
		d = A
		g = i
		am = R
		goto k
	}
	if 33030144 <= uint32(b+1312) {
		goto l
	}
	bo = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bo-(b+1312)) < 131073 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = A
	bp = i & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(bp)
	Fn8678(m, b+1312)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
l:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = e
	S = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	dX = *(*float64)(unsafe.Add(a, uint32(l2)))
	cv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cv == 7 {
		goto y
	}
	n = S
z:
	if n == 0 {
		o = S
		goto A
	}
	br = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = br
A:
	if o == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[29])))
	if int32(uint32(B)>>16) != o {
		goto m
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	T = c + bs
	U = B & 65535
	V = U << 3
	cw = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cw
	dY = *(*float64)(unsafe.Add(a, uint32(T+V+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = dY
B:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = c
	f = i & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aC
	Fn10157(m, b+1280, b+760, 97528, 3524280)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = 4636244710145392640
	aD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = aD
	if cz != aD {
		goto C
	}
	if base.F64_ge(ba, float64(93)) == 0 {
		goto c
	}
	if base.F64_le(ba, float64(134)) == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(f)
	cK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cL
	Fn9907(m, b+1120, b+632)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
e:
	m.G0 = b + 3408
	return
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto e
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(l)
	ct = 0
	cu = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = cu + -1
	goto e
D:
	l = base.B2i32(cn == 0)
	goto b
E:
	l = base.B2i32(base.I32_trunc_sat_f64_u(bl) == base.I32_trunc_sat_f64_u(bm))
	goto b
a:
	co = int32(m.ExcTag)
	dW = int64(m.ExcVals[0])
	m.ExcPending = 0
	if co == 0 {
		goto F
	}
	m.ExcPending = 1
G:
	return
k:
	if am != 0 {
		goto H
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	if 1 < uint64(aV+-1) {
		goto I
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	bk = float64(0)
	if base.F64_gt(bj, bk)|base.F64_lt(bj, bk) == 1 {
		goto n
	}
o:
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(l1)
	av = d + l1
	a2 = int64(*(*uint8)(unsafe.Add(a, uint32(av)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = a2
	d9 = *(*float64)(unsafe.Add(a, uint32(av)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = d9
	x = g & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a2
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dz
	Fn10157(m, b+1200, b+232, 376, 3524640)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(x)
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dB
	Fn8763(m, b+928, b+216)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	a3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = a3
	a4 = 4688376129831043072
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(x)
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a4
	dC = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a3
	dE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dF
	Fn9218(m, b+1184, b+200, b+184, b+168)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = h
	a5 = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = h
	a6 = 4636244710145392640
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = h
	a7 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(x)
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dI
	Fn9933(m, b+848, b+152, b+136, b+120, b+104, b+88)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
J:
	y = g & 1
	if y == 0 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 1
	ea = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	ck = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(ea))))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(ck)
L:
	bl = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	bm = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	if a9 != 1 {
		goto M
	}
	l = base.B2i32(a8 == 1) & base.F64_eq(bl, bm)
	goto b
y:
	n = base.I32_trunc_sat_f64_u(dX)
	goto z
m:
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = c
	bt = i & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(bt)
	cx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cy
	Fn9162(m, b+1168, b+776, 245536, 3524208)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto B
g:
	aJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aJ
	aK = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(f)
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aJ
	Fn9906(m, b+1264, b+616, b+600)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	if 1 < uint64(aL+-1) {
		goto N
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	be = float64(0)
	if base.F64_gt(bd, be)|base.F64_lt(bd, be) != 1 {
		goto h
	}
i:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	if 1 < uint64(aP+-1) {
		goto O
	}
	bh = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	bi = float64(0)
	if base.F64_gt(bh, bi)|base.F64_lt(bh, bi) != 1 {
		goto j
	}
p:
	W = 0
	dZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	cY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cY == 7 {
		goto P
	}
	p = W
Q:
	if p == 0 {
		q = W
		goto R
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bJ
R:
	if q == 0 {
		goto q
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[30])))
	if int32(uint32(C)>>16) != q {
		goto q
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	X = c + bK
	Y = C & 65535
	Z = Y << 3
	cZ = int64(*(*uint8)(unsafe.Add(a, uint32(X+Y+Z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cZ
	d0 = *(*float64)(unsafe.Add(a, uint32(X+Z+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = d0
S:
	L = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = L
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = c2
	if L == 0 {
		goto T
	}
	if L != 7 {
		goto r
	}
	d1 = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	if base.I32_trunc_sat_f64_u(d1) != 0 {
		goto r
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(f)
	Fn10017(m, 42, 96968)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aG
	aH = 4635189178982727680
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(f)
	cG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aG
	Fn9906(m, b+1152, b+680, b+664)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	if 1 < uint64(aI+-1) {
		goto U
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	bc = float64(0)
	if base.F64_gt(bb, bc)|base.F64_lt(bb, bc) == 1 {
		goto d
	}
	goto g
C:
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(f)
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cD
	bw = Fn10149(m, b+744, b+728)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if 2 <= uint32(bw) {
		goto c
	}
	aE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = aE
	aF = 4638918722424143872
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(f)
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aE
	by = Fn10149(m, b+712, b+696)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by < 1 {
		goto d
	}
	goto c
U:
	if aI == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(f)
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cJ
	bB = Fn10003(m, b+648)
	a = m.M
	if bB == 0 {
		goto g
	}
	goto d
h:
	aM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aM
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(f)
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aM
	Fn9906(m, b+1088, b+568, b+552)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if 1 < uint64(aO+-1) {
		goto V
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	bg = float64(0)
	if base.F64_gt(bf, bg)|base.F64_lt(bf, bg) == 1 {
		goto i
	}
	goto f
N:
	if aL == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(f)
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cP
	bE = Fn10003(m, b+584)
	a = m.M
	if bE != 0 {
		goto i
	}
	goto h
V:
	if aO == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(f)
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cT
	bG = Fn10003(m, b+536)
	a = m.M
	if bG == 0 {
		goto f
	}
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(f)
	cW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cX
	Fn9907(m, b+1056, b+504)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto p
O:
	if aP == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(f)
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cV
	bH = Fn10003(m, b+520)
	a = m.M
	if bH != 0 {
		goto p
	}
	goto j
P:
	p = base.I32_trunc_sat_f64_u(dZ)
	goto Q
q:
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(f)
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c1
	Fn9162(m, b+1040, b+488, 245536, 3524352)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto S
r:
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(f)
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c4
	Fn10157(m, b+1024, b+472, 262976, 3524424)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = N
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = N
	aR = N & 4294967295
	aS = 72
	j = base.B2i32(aR == aS)
	if aR != aS {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 1
	d2 = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	bO = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(d2))))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(bO)
X:
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = c8
	aa = 0
	d3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c9 == 7 {
		goto Y
	}
	r = aa
Z:
	if r == 0 {
		s = aa
		goto aa
	}
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bQ
aa:
	if s == 0 {
		goto s
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[31])))
	if int32(uint32(D)>>16) != s {
		goto s
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	ab = c + bR
	ac = D & 65535
	ad = ac << 3
	da = int64(*(*uint8)(unsafe.Add(a, uint32(ab+ac+ad&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = da
	d4 = *(*float64)(unsafe.Add(a, uint32(ab+ad+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = d4
ab:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aU
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aU
	dd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = de
	Fn9881(m, b+1216, b+424, b+408)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = 0
	ae = *(*int32)(unsafe.Add(a, _consts[16]))
	af = ae + 1
	*(*int32)(unsafe.Add(a, _consts[16])) = af
	bV = *(*int32)(unsafe.Add(a, _consts[17]))
	if ae < bV {
		aj = af
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(j)
	bW = 0
	ag = *(*int32)(unsafe.Add(a, _consts[16]))
	E = *(*int32)(unsafe.Add(a, _consts[17]))
	if ag <= E {
		ah = E
		goto ac
	}
	F = E
ad:
	if F != 0 {
		goto ae
	}
	k = 8
af:
	if k < ag {
		F = k
		goto ad
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = k
	ah = k
ac:
	bX = 0
	bY = *(*int32)(unsafe.Add(a, _consts[18]))
	ai = Fn8674(m, bY, ah*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[18])) = ai
	if ai != 0 {
		goto ag
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(j)
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c6
	Fn9872(m, b+1296, b+456)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto X
Y:
	r = base.I32_trunc_sat_f64_u(d3)
	goto Z
s:
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(j)
	db = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dc
	Fn9162(m, b+1008, b+440, 268096, 3524496)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto ab
t:
	b0 = *(*int32)(unsafe.Add(a, _consts[18]))
	ak = b0 + aj*164 + -164
	al = b + 796
	if al == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	d = c
	g = j
	am = 0
	goto k
ag:
	bZ = *(*int32)(unsafe.Add(a, _consts[16]))
	aj = bZ
	goto t
ae:
	k = F << 1
	goto af
ah:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	ar = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = b9 + -1
	dp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dq
	d7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	dr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dr == 7 {
		goto ai
	}
	v = ar
aj:
	if v == 0 {
		w = ar
		goto ak
	}
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(d+v)+6)))
	w = ca
ak:
	if w == 0 {
		goto u
	}
	H = *(*int32)(unsafe.Add(a, uint32(d+w<<2&28)+uint32(_consts[32])))
	if int32(uint32(H)>>16) != w {
		goto u
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d+v)+12))
	as = d + cb
	at = H & 65535
	au = at << 3
	ds = int64(*(*uint8)(unsafe.Add(a, uint32(as+at+au&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ds
	d8 = *(*float64)(unsafe.Add(a, uint32(as+au+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = d8
al:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = d
	ce = g & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(ce)
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a1
	dv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dw = *(*int64)(unsafe.Add(a, uint32(l2)))
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dv
	Fn9870(m, b+800, b+376, b+360, b+344)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto e
n:
	dh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = di
	an = 0
	d5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	dj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dj == 7 {
		goto am
	}
	t = an
an:
	if t == 0 {
		u = an
		goto ao
	}
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(d+t)+6)))
	u = b3
ao:
	if u == 0 {
		goto v
	}
	G = *(*int32)(unsafe.Add(a, uint32(d+u<<2&28)+uint32(_consts[33])))
	if int32(uint32(G)>>16) != u {
		goto v
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d+t)+12))
	ao = d + b4
	ap = G & 65535
	aq = ap << 3
	dk = int64(*(*uint8)(unsafe.Add(a, uint32(ao+ap+aq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dk
	d6 = *(*float64)(unsafe.Add(a, uint32(ao+aq+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = d6
ap:
	O = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = O
	aW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aW
	aX = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aX
	aY = 2
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aY
	aZ = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = d
	b7 = g & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(b7)
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = P
	dn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	do = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dn
	Fn9876(m, b+944, b+296, b+280, b+264, b+248)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto J
I:
	if aV == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = d
	b1 = g & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(b1)
	df = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dg
	b2 = Fn10003(m, b+328)
	a = m.M
	if b2 == 0 {
		goto o
	}
	goto n
am:
	t = base.I32_trunc_sat_f64_u(d5)
	goto an
v:
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = d
	b5 = g & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(b5)
	dl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dm
	Fn9162(m, b+992, b+312, 269672, 3524568)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto ap
ai:
	v = base.I32_trunc_sat_f64_u(d7)
	goto aj
u:
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = d
	cc = g & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(cc)
	dt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = du
	Fn9162(m, b+816, b+392, 268312, 3524712)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto al
K:
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(y)
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dL
	Fn9872(m, b+832, b+72)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dN
	goto L
M:
	aw = base.I32_wrap_i64(a8)
	I = base.I32_wrap_i64(a9)
	if I&-129 != 67 {
		goto aq
	}
	if aw&-129 == 67 {
		*(*int32)(unsafe.Add(a, uint32(b)+3404)) = d
		*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(y)
		dO = *(*int64)(unsafe.Add(a, uint32(b)+1304))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = dO
		dP = *(*int64)(unsafe.Add(a, uint32(b)+1296))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = dP
		dQ = *(*int64)(unsafe.Add(a, uint32(b)+1232))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = dQ
		dR = *(*int64)(unsafe.Add(a, uint32(b)+1240))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = dR
		cm = Fn10130(m, b+24, b+8)
		a = m.M
		l = cm
		goto b
	}
aq:
	if I != aw {
		l = 0
		goto b
	}
	if I != 4 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+3403)) = uint8(y)
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dV
	cn = Fn10146(m, b+56, b+40)
	a = m.M
	goto D
F:
	ax = int32(dW)
	m.G0 = b
	ay = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	J = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = b + 796
	aA = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if aA == 0 {
		goto w
	}
	if az == 0 {
		goto w
	}
	cp = *(*int32)(unsafe.Add(a, uint32(J)))
	if cp == az {
		goto ar
	}
	K = 0
as:
	if K != 0 {
		cq = *(*int32)(unsafe.Add(a, uint32(b)+3404))
		cr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3403)))
		Q = K
		A = cq
		i = cr
		R = ay
		goto x
	}
	Fn66(m, J, ay)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	K = aA
	goto as
}
func Fn4323(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bk, b, bl, bm, O, c, e, bn, f, z, bo, P, Q, R, bp, S int32
	var g, bq, h, A, br, T, U, V, bs, bt, bu, W, bv, bw, bx, X int32
	var i, by, j, B, bz, Y, Z, aa, bA, bB, bC, bD, bE, ab, bF, bG int32
	var bH, ac, k, bI, l, C, bJ, ad, ae, af, bK, ag, n, bL, o, D int32
	var bM, ah, ai, aj, bN, bO, bP, ak, bQ, bR, bS, al, p, bT, q, E int32
	var bU, am, an, ao, bV, bW, bX, bY, ap, bZ, b0, b1, b2, b3, b4, b5 int32
	var r, s, aq, b6, ar, t, b7, u, F, b8, as, at, au, b9, ca, cb int32
	var cc, av, cd, ce, cf, aw, v, cg, w, G, ch, ax, ay, az, ci, aA int32
	var x, cj, y, H, ck, aB, aC, aD, cl, cm, cn, co, cp, cq int32
	var d, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, aE, aF, cB, cC, cD int64
	var cE, cF, aG, cG, cH, cI, cJ, cK, cL, aH, aI, aJ, aK, cM, cN, cO int64
	var cP, aL, aM, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, aN, c0, c1 int64
	var c2, c3, c4, c5, c6, c7, c8, c9, aO, aP, da, db, dc, dd, de, df int64
	var dg, I, dh, di, dj, dk, dl, aQ, aR, aS, aT, J, aU, dm, dn, aV int64
	var aW, aX, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, aY, dA int64
	var dB, aZ, dC, dD, dE, a0, dF, dG, dH, dI, dJ, a1, a2, a3, a4, K int64
	var a5, dK, dL, a6, a7, a8, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV int64
	var dW, dX, dY, dZ, d0, d1, a9, ba, d2, d3, d4, d5, bb, bc, d6, d7 int64
	var d8, d9, ea, eb int64
	var ec, ed, ee, ef, L, eg, eh, ei, ej, ek, bd, el, em, en, eo, N float64
	var ep, be, bf, bg, eq, er, es, et, bh, bi, bj, eu, ev, ew, ex, ey float64
	var ez, eA, eB float64
	bk = m.G0
	b = bk - 2928
	m.G0 = b
	if 33030144 <= uint32(b+880) {
		goto f
	}
	bl = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bl-(b+880)) < 131073 {
		goto f
	}
	Fn8678(m, b+880)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d
	O = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ec = *(*float64)(unsafe.Add(a, uint32(l1)))
	cr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cr == 7 {
		goto w
	}
	e = O
x:
	if e == 0 {
		f = O
		goto y
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = bn
y:
	if f == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[34])))
	if int32(uint32(z)>>16) != f {
		goto g
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	P = c + bo
	Q = z & 65535
	R = Q << 3
	cs = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cs
	ed = *(*float64)(unsafe.Add(a, uint32(P+R+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = ed
z:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cw
	S = 0
	ee = *(*float64)(unsafe.Add(a, uint32(l1)))
	cx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cx == 7 {
		goto A
	}
	g = S
B:
	if g == 0 {
		h = S
		goto C
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = bq
C:
	if h == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[35])))
	if int32(uint32(A)>>16) != h {
		goto h
	}
	br = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	T = c + br
	U = A & 65535
	V = U << 3
	cy = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cy
	ef = *(*float64)(unsafe.Add(a, uint32(T+V+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = ef
D:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aE
	Fn10157(m, b+816, b+624, 125312, 3250392)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+856))
	if bu != 195 {
		goto c
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if cB != 1 {
		goto c
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if base.F64_ge(L, float64(0)) == 0 {
		goto c
	}
	eg = *(*float64)(unsafe.Add(a, uint32(b)+848))
	W = c + base.I32_trunc_sat_f64_u(eg)
	bv = *(*int32)(unsafe.Add(a, uint32(W)))
	if base.F64_lt(L, base.F64_convert_i32_s(bv)) == 0 {
		goto c
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(W+base.I32_trunc_sat_f64_u(L))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(bw)
E:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	cG = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cH
	X = 0
	eh = *(*float64)(unsafe.Add(a, uint32(l1)))
	cI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cI == 7 {
		goto F
	}
	i = X
G:
	if i == 0 {
		j = X
		goto H
	}
	by = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = by
H:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[36])))
	if int32(uint32(B)>>16) != j {
		goto i
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	Y = c + bz
	Z = B & 65535
	aa = Z << 3
	cJ = int64(*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cJ
	ei = *(*float64)(unsafe.Add(a, uint32(Y+aa+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = ei
I:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aH
	Fn10157(m, b+736, b+560, 125312, 3250536)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aJ
	Fn9067(m, b+832, b+544)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cP
	bD = *(*int32)(unsafe.Add(a, uint32(b)+840))
	if bD != 4 {
		goto J
	}
	aL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aL
	aM = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aL
	Fn9085(m, b+768, b+528)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	ab = base.B2i32(cQ == 1)
K:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if cR != 1 {
		goto j
	}
	if ab == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 1
	ej = *(*float64)(unsafe.Add(a, uint32(b)+784))
	ek = *(*float64)(unsafe.Add(a, uint32(b)+768))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_add(ej, ek)
L:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+808))
	if bG == 0 {
		goto M
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cZ
	Fn9166(m, b+736, b+480, 125312, b+464, 3250608, 1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+864))
	aN = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if aN != 1 {
		goto N
	}
	if base.F64_eq(bd, float64(13)) != 0 {
		goto k
	}
b:
	b5 = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	r = Fn10049(m, b5, 72)
	a = m.M
	s = c + r
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = r + 16
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	dD = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dE
	Fn10109(m, r, aq, b+368)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(r)
	a0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a0
	dF = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dF
	Fn9495(m, l0, b+352)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
O:
	ar = 0
	eu = *(*float64)(unsafe.Add(a, uint32(l1)))
	dG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dG == 7 {
		goto P
	}
	t = ar
Q:
	if t == 0 {
		u = ar
		goto R
	}
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = b7
R:
	if u == 0 {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[37])))
	if int32(uint32(F)>>16) != u {
		goto l
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	as = c + b8
	at = F & 65535
	au = at << 3
	dH = int64(*(*uint8)(unsafe.Add(a, uint32(as+at+au&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dH
	ev = *(*float64)(unsafe.Add(a, uint32(as+au+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = ev
S:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a1
	Fn10157(m, b+736, b+176, 125896, 3251184)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a3
	Fn9067(m, b+736, b+160)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = K
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = a5
	dK = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = K
	if base.I32_wrap_i64(K) != 4 {
		goto T
	}
	a6 = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a6
	a7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a7
	Fn9085(m, b+736, b+144)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a8
	dM = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dM
	av = base.B2i32(a8 == 1)
U:
	dN = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if dN != 1 {
		goto m
	}
	if av == 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 1
	ew = *(*float64)(unsafe.Add(a, uint32(b)+784))
	ex = *(*float64)(unsafe.Add(a, uint32(b)+768))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_add(ew, ex)
V:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+808))
	if ce == 0 {
		goto W
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dX
	Fn9166(m, b+736, b+96, 125896, b+80, 3251256, 1)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	aw = 0
	ey = *(*float64)(unsafe.Add(a, uint32(l1)))
	dY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dY == 7 {
		goto X
	}
	v = aw
Y:
	if v == 0 {
		w = aw
		goto Z
	}
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = cg
Z:
	if w == 0 {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[38])))
	if int32(uint32(G)>>16) != w {
		goto n
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	ax = c + ch
	ay = G & 65535
	az = ay << 3
	dZ = int64(*(*uint8)(unsafe.Add(a, uint32(ax+ay+az&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dZ
	ez = *(*float64)(unsafe.Add(a, uint32(ax+az+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = ez
aa:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = a9
	aA = 0
	eA = *(*float64)(unsafe.Add(a, uint32(l1)))
	d2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if d2 == 7 {
		goto ab
	}
	x = aA
ac:
	if x == 0 {
		y = aA
		goto ad
	}
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = cj
ad:
	if y == 0 {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[39])))
	if int32(uint32(H)>>16) != y {
		goto o
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	aB = c + ck
	aC = H & 65535
	aD = aC << 3
	d3 = int64(*(*uint8)(unsafe.Add(a, uint32(aB+aC+aD&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d3
	eB = *(*float64)(unsafe.Add(a, uint32(aB+aD+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = eB
p:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bb
	Fn10157(m, b+736, b+32, 125312, 3251472)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = d7
	cn = *(*int32)(unsafe.Add(a, uint32(b)+840))
	if cn == 0 {
		goto ae
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b))) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eb
	Fn9166(m, b+784, b+16, 125880, b, 3251544, 1)
	a = m.M
	co = m.ExcPending
	if co == 0 {
		m.G0 = b + 2928
		return
	}
a:
	return
w:
	e = base.I32_trunc_sat_f64_u(ec)
	goto x
g:
	ct = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cu
	Fn9162(m, b+736, b+656, 45304, 3250248)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto z
A:
	g = base.I32_trunc_sat_f64_u(ee)
	goto B
h:
	cz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cA
	Fn9162(m, b+736, b+640, 245536, 3250320)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto D
c:
	cC = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cF
	Fn9869(m, b+800, b+608, b+592)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto E
F:
	i = base.I32_trunc_sat_f64_u(eh)
	goto G
i:
	cK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cL
	Fn9162(m, b+736, b+576, 245536, 3250464)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto I
J:
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = 4607182418800017408
	ab = 1
	goto K
j:
	cS = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cV
	Fn9558(m, b+752, b+512, b+496)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto L
q:
	aZ = 195
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aZ
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = bj
	dC = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aZ
	goto O
r:
	bj = float64(97272)
	goto q
af:
	Fn10017(m, 42, 96824)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn10017(m, 42, 96824)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ac = 0
	el = *(*float64)(unsafe.Add(a, uint32(l1)))
	c0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if c0 == 7 {
		goto ag
	}
	k = ac
ah:
	if k == 0 {
		l = ac
		goto ai
	}
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = bI
ai:
	if l == 0 {
		goto s
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[40])))
	if int32(uint32(C)>>16) != l {
		goto s
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	ad = c + bJ
	ae = C & 65535
	af = ae << 3
	c1 = int64(*(*uint8)(unsafe.Add(a, uint32(ad+ae+af&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c1
	em = *(*float64)(unsafe.Add(a, uint32(ad+af+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = em
aj:
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c5
	ag = 0
	en = *(*float64)(unsafe.Add(a, uint32(l1)))
	c6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if c6 == 7 {
		goto ak
	}
	n = ag
al:
	if n == 0 {
		o = ag
		goto am
	}
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bL
am:
	if o == 0 {
		goto t
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[41])))
	if int32(uint32(D)>>16) != o {
		goto t
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	ah = c + bM
	ai = D & 65535
	aj = ai << 3
	c7 = int64(*(*uint8)(unsafe.Add(a, uint32(ah+ai+aj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c7
	eo = *(*float64)(unsafe.Add(a, uint32(ah+aj+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = eo
an:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aO
	Fn10157(m, b+736, b+416, 125312, 3250824)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = db
	bP = *(*int32)(unsafe.Add(a, uint32(b)+856))
	if bP != 195 {
		goto d
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if dc != 1 {
		goto d
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if base.F64_ge(N, float64(0)) == 0 {
		goto d
	}
	ep = *(*float64)(unsafe.Add(a, uint32(b)+848))
	ak = c + base.I32_trunc_sat_f64_u(ep)
	bQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if base.F64_lt(N, base.F64_convert_i32_s(bQ)) == 0 {
		goto d
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(ak+base.I32_trunc_sat_f64_u(N))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	be = base.F64_convert_i32_u(bR)
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = be
	bg = be
ao:
	if base.F64_ne(bg, float64(10)) != 0 {
		goto b
	}
ap:
	al = 0
	eq = *(*float64)(unsafe.Add(a, uint32(l1)))
	di = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if di == 7 {
		goto aq
	}
	p = al
ar:
	if p == 0 {
		q = al
		goto as
	}
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bT
as:
	if q == 0 {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[42])))
	if int32(uint32(E)>>16) != q {
		goto u
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	am = c + bU
	an = E & 65535
	ao = an << 3
	dj = int64(*(*uint8)(unsafe.Add(a, uint32(am+an+ao&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dj
	er = *(*float64)(unsafe.Add(a, uint32(am+ao+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = er
at:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aQ
	Fn10157(m, b+736, b+320, 125312, 3250968)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aS
	Fn9067(m, b+736, b+304)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = J
	aU = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aU
	dm = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = J
	if base.I32_wrap_i64(J) != 4 {
		goto au
	}
	aV = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aV
	aW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aW
	Fn9085(m, b+736, b+288)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aX
	do = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = do
	ap = base.B2i32(aX == 1)
av:
	dp = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if dp != 1 {
		goto v
	}
	if ap == 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 1
	es = *(*float64)(unsafe.Add(a, uint32(b)+784))
	et = *(*float64)(unsafe.Add(a, uint32(b)+768))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_add(es, et)
aw:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+808))
	if b0 == 0 {
		goto af
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dz
	Fn9166(m, b+736, b+240, 125312, b+224, 3251040, 1)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(aY+-1) {
		goto ax
	}
	bh = *(*float64)(unsafe.Add(a, uint32(l2)))
	bi = float64(0)
	if base.F64_gt(bh, bi)|base.F64_lt(bh, bi) != 1 {
		goto e
	}
	goto r
N:
	if base.I32_wrap_i64(aN) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(bd) != 13 {
		goto b
	}
	goto k
ag:
	k = base.I32_trunc_sat_f64_u(el)
	goto ah
s:
	c2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c3
	Fn9162(m, b+736, b+448, 45304, 3250680)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto aj
ak:
	n = base.I32_trunc_sat_f64_u(en)
	goto al
t:
	c8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c9
	Fn9162(m, b+736, b+432, 245536, 3250752)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto an
ay:
	if base.I32_wrap_i64(I) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(bf) != 10 {
		goto b
	}
	goto ap
d:
	dd = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dg
	Fn9869(m, b+736, b+400, b+384)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = I
	dh = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dh
	bf = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if I != 1 {
		goto ay
	}
	bg = bf
	goto ao
aq:
	p = base.I32_trunc_sat_f64_u(eq)
	goto ar
u:
	dk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dl
	Fn9162(m, b+736, b+336, 245536, 3250896)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto at
au:
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = 4607182418800017408
	ap = 1
	goto av
v:
	dq = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dt
	Fn9558(m, b+736, b+272, b+256)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dv
	goto aw
e:
	bj = float64(288984)
	goto q
ax:
	if aY == 0 {
		goto e
	}
	dA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dB
	b2 = Fn10003(m, b+208)
	a = m.M
	if b2 != 0 {
		goto r
	}
	goto e
P:
	t = base.I32_trunc_sat_f64_u(eu)
	goto Q
l:
	dI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dJ
	Fn9162(m, b+736, b+192, 245536, 3251112)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto S
T:
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = 4607182418800017408
	av = 1
	goto U
m:
	dO = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dR
	Fn9558(m, b+736, b+128, b+112)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dT
	goto V
ae:
	Fn10017(m, 42, 96824)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn10017(m, 42, 96824)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	v = base.I32_trunc_sat_f64_u(ey)
	goto Y
n:
	d0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d1
	Fn9162(m, b+736, b+64, 245536, 3251328)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto aa
ab:
	x = base.I32_trunc_sat_f64_u(eA)
	goto ac
o:
	d4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d5
	Fn9162(m, b+736, b+48, 245536, 3251400)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto p
	goto p
}
func Fn5221(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aO, b, aP, aQ, i, aR, aS, aT, aU, l, t, n, aV, aW, aX, u int32
	var aY, aZ, a0, a1, a2, a3, g, d, a4, a5, a6, v, a7, a8, a9, ba int32
	var w, x, bb, bc, bd, be, bf, bg, y, bh, bi, bj, bk, z, bl, bm int32
	var bn, bo, A, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB int32
	var bC, bD, bE, bF, B, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var bR, bS, bT, bU, bV, bW, bX, h int32
	var c, bY, bZ, C, b0, b1, D, b2, b3, b4, b5, j, b6, f, E, b7 int64
	var b8, F, G, H, b9, ca, cb, cc, I, J, cd, K, ce, cf, cg, L int64
	var N, ch, ci, O, P, cj, ck, cl, cm, Q, cn, R, co, cp, S, T int64
	var cq, cr, U, V, cs, ct, W, cu, cv, X, Y, Z, aa, ab, cw, cx int64
	var ac, ad, ae, cy, cz, af, cA, cB, cC, cD, ag, cE, cF, ah, cG, cH int64
	var cI, cJ, cK, cL, o, p, ai, aj, cM, cN, ak, al, cO, cP, am, an int64
	var cQ, cR, cS, cT, ao, ap, aq, cU, cV, ar, cW, cX, q, cY, cZ, c0 int64
	var c1, c2, as, at, k, c3, c4, c5, c6, c7, au, c8, c9, da, db, r int64
	var dc, dd, de, df, dg, av, aw, ax, dh, di, dj, dk, ay, az, aA, aB int64
	var dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA int64
	var dB, dC, dD, dE int64
	var dF, aC, aD, dG, dH, dI, aE, dJ, aF, s, aG, aH, dK, aI, aJ, aK float64
	var aL, aM, aN, dL, dM, e float64
	aO = m.G0
	b = aO - 3408
	m.G0 = b
	if 33030144 <= uint32(b+1360) {
		goto l
	}
	aP = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aP-(b+1360)) < 131073 {
		goto l
	}
	Fn8678(m, b+1360)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
l:
	c = 0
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
	i = *(*int32)(unsafe.Add(a, _consts[0]))
u:
	bY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bZ
	Fn10157(m, b+1344, b+976, 207456, 3784488)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	if C == 0 {
		goto f
	}
	if C != 7 {
		goto v
	}
	dF = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	if base.I32_trunc_sat_f64_u(dF) == 0 {
		goto f
	}
v:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = b1
	Fn10157(m, b+1328, b+960, 244688, 3784560)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	if 1 < uint64(D+-1) {
		goto w
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) == 1 {
		goto m
	}
f:
	cl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cm
	Fn10157(m, b+1152, b+800, 97528, 3784776)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = Q
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cn
	g = base.I32_wrap_i64(Q)
	if g|128 != 195 {
		goto b
	}
	dI = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	d = i + base.I32_trunc_sat_f64_u(dI)
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	switch a4 + -15 {
	case 0:
		goto x
	default:
	case 3:
		goto y
	case 5:
		goto z
	case 6:
		goto A
	case 8:
		goto B
	}
b:
	e = float64(0)
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 3408
	return
a:
	return
e:
	e = float64(1)
	goto d
m:
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = b5
	Fn10157(m, b+1152, b+928, 127208, 3784632)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = j
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = b6
	if j == 0 {
		goto i
	}
	dG = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	l = base.I32_trunc_sat_f64_u(dG)
	if j != 7 {
		goto C
	}
	if l == 0 {
		goto i
	}
C:
	t = base.I32_wrap_i64(j)
	if t != 72 {
		goto D
	}
	n = i + l
	aV = *(*int32)(unsafe.Add(a, uint32(n)))
	if aV == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if aW == 0 {
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f = *(*int64)(unsafe.Add(a, uint32(i+aX)))
	if f == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(f) {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = f
k:
	J = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = J
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cd
	if base.I32_wrap_i64(J) != 0 {
		goto F
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(l)
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = K
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ce
	Fn9424(m, b+1296, b+848, 0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
F:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cg
n:
	L = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	if L == 0 {
		goto i
	}
	if L != 7 {
		goto o
	}
	dH = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	if base.I32_trunc_sat_f64_u(dH) != 0 {
		goto o
	}
i:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = N
G:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ck
	a2 = Fn10129(m, b+816, 134200, 12)
	a = m.M
	if a2 != 0 {
		goto e
	}
	goto f
w:
	if D == 0 {
		goto f
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = b3
	aT = Fn10003(m, b+944)
	a = m.M
	if aT == 0 {
		goto f
	}
	goto m
o:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ci
	Fn10157(m, b+1152, b+832, 97528, 3784704)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = O
	goto G
j:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = I
	goto k
D:
	if t&-129 != 67 {
		goto H
	}
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = E
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = b8
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = E
	Fn9060(m, b+1312, b+880, b+864)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto n
E:
	if f&4398046511104 != 0 {
		u = b + 1152
		*(*int64)(unsafe.Add(a, uint32(u)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(u))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto k
H:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = G
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = H
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = H
	Fn9878(m, b+1152, b+912, b+896)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cc
	goto n
g:
	dD = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = dE
	goto u
I:
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aq
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cV
	ar = 4681731506186485760
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aq
	bB = Fn10130(m, b+496, b+480)
	a = m.M
	if bB == 0 {
		goto b
	}
	cW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cX
	Fn10157(m, b+1152, b+464, 141216, 3785496)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = q
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cY
	if 1 < uint64(q+-1) {
		goto J
	}
	s = float64(0)
	aG = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	if base.F64_gt(aG, s)|base.F64_lt(aG, s) == 1 {
		goto p
	}
	e = s
	goto d
q:
	cK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cL
	Fn10157(m, b+1152, b+656, 127048, 3784992)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = o
	Fn10157(m, b+1152, b+640, 97528, 3785064)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ai
	aF = float64(1)
	bt = Fn10129(m, b+624, 101912, 16)
	a = m.M
	if bt != 0 {
		e = aF
		goto d
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cN
	Fn10157(m, b+1152, b+608, 97528, 3785136)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ak
	bv = Fn10129(m, b+592, 97912, 20)
	a = m.M
	if bv == 0 {
		goto K
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cP
	Fn10157(m, b+1152, b+576, 127160, 3785208)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = am
	Fn10157(m, b+1264, b+560, 97528, 3785280)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cR
	by = Fn10129(m, b+544, 104040, 13)
	a = m.M
	if by != 0 {
		e = aF
		goto d
	}
K:
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cT
	Fn10157(m, b+1152, b+528, 97528, 3785352)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ao
	bA = Fn10129(m, b+512, 98232, 14)
	a = m.M
	if bA == 0 {
		h = b + 1280
		goto g
	}
	goto b
A:
	if g != 195 {
		goto L
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	A = bn
M:
	if A != 67 {
		goto b
	}
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ag
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cF
	ah = 4681570977488830464
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ag
	bp = Fn10130(m, b+784, b+768)
	a = m.M
	if bp == 0 {
		goto b
	}
	cG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cH
	Fn10157(m, b+1152, b+752, 127056, 3786504)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cJ
	h = b + 1328
	goto g
z:
	if g != 195 {
		goto N
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	z = bj
O:
	if z != 65 {
		goto b
	}
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ae
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cz
	af = 4681464874616750080
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ae
	bl = Fn10130(m, b+736, b+720)
	a = m.M
	if bl == 0 {
		goto b
	}
	cA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cB
	Fn10157(m, b+1152, b+704, 131176, 3785424)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cD
	h = b + 1328
	goto g
B:
	if g != 195 {
		goto P
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	y = bf
Q:
	if y != 65 {
		goto b
	}
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ab
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cx
	ac = 4681460476570238976
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ab
	bh = Fn10130(m, b+688, b+672)
	a = m.M
	if bh == 0 {
		goto b
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ad == 0 {
		goto R
	}
	if ad != 7 {
		goto q
	}
	dJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(dJ) != 0 {
		goto q
	}
R:
	Fn10017(m, 42, 96968)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if g != 195 {
		goto S
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	w = a9
T:
	x = w & 65535
	if x == 89 {
		goto I
	}
	if x != 84 {
		goto b
	}
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = V
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ct
	W = 4681734804721369088
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = V
	bb = Fn10130(m, b+128, b+112)
	a = m.M
	if bb == 0 {
		goto b
	}
	cu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cv
	Fn10157(m, b+1152, b+96, 133880, 3784848)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Fn10157(m, b+1152, b+80, 97528, 3784920)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	be = Fn10129(m, b+64, 102344, 23)
	a = m.M
	if be != 0 {
		goto U
	}
	aE = float64(1)
V:
	e = aE
	goto d
y:
	if g != 195 {
		goto W
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	v = a5
X:
	switch v&65535 + -83 {
	case 0:
		goto Y
	case 1:
		goto Z
	default:
		goto b
	}
W:
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	v = a6
	goto X
Y:
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = T
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cr
	U = 4681756794953924608
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	a8 = Fn10130(m, b+48, b+32)
	a = m.M
	if a8 != 0 {
		goto e
	}
	goto b
Z:
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = R
	co = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cp
	S = 4681758444221366272
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = S
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	a7 = Fn10130(m, b+16, b)
	a = m.M
	if a7 != 0 {
		goto e
	}
	goto b
S:
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	w = ba
	goto T
U:
	aE = float64(0)
	goto V
P:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	y = bg
	goto Q
N:
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	z = bk
	goto O
L:
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	A = bo
	goto M
p:
	c1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c2
	Fn10157(m, b+1152, b+432, 141216, 3785568)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = as
	Fn10157(m, b+1152, b+416, 127208, 3785640)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = k
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = c3
	if k == 0 {
		goto h
	}
	dK = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	B = base.I32_trunc_sat_f64_u(dK)
	if k != 7 {
		goto aa
	}
	if B == 0 {
		goto h
	}
aa:
	if base.I32_wrap_i64(k) != 72 {
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 1
	bG = *(*int32)(unsafe.Add(a, uint32(i+B)))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(bG)
ac:
	au = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	if 1 < uint64(au+-1) {
		goto ad
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	aJ = float64(0)
	if base.F64_gt(aI, aJ)|base.F64_lt(aI, aJ) == 1 {
		goto e
	}
h:
	da = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = db
	Fn10157(m, b+1152, b+368, 128032, 3785712)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = r
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dc
	if 1 < uint64(r+-1) {
		goto ae
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	aL = float64(0)
	if base.F64_gt(aK, aL)|base.F64_lt(aK, aL) == 1 {
		goto r
	}
c:
	dz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dA
	Fn10157(m, b+1152, b+144, 141216, 3786432)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dC
	h = b + 1328
	goto g
J:
	aH = float64(0)
	if q == 0 {
		e = aH
		goto d
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c0
	bD = Fn10003(m, b+448)
	a = m.M
	if bD == 0 {
		e = aH
		goto d
	}
	goto p
ab:
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c5
	Fn9872(m, b+1152, b+400)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = c7
	goto ac
ad:
	if au == 0 {
		goto h
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c9
	bI = Fn10003(m, b+384)
	a = m.M
	if bI != 0 {
		goto e
	}
	goto h
r:
	df = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dg
	Fn10157(m, b+1152, b+336, 141216, 3785784)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = av
	Fn10157(m, b+1248, b+320, 128032, 3785856)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	if 1 < uint64(ax+-1) {
		goto af
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	aN = float64(0)
	if base.F64_gt(aM, aN)|base.F64_lt(aM, aN) == 1 {
		goto s
	}
	goto c
ae:
	if r == 0 {
		goto c
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = de
	bK = Fn10003(m, b+352)
	a = m.M
	if bK == 0 {
		goto c
	}
	goto r
s:
	dj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dk
	Fn10157(m, b+1152, b+288, 141216, 3785928)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ay
	Fn10157(m, b+1152, b+272, 128032, 3786000)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aA
	Fn10157(m, b+1232, b+256, 128016, 3786072)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dm
	Fn10157(m, b+1216, b+240, 222232, 3786144)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = do
	Fn10157(m, b+1200, b+224, 128032, 3786216)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dq
	Fn10157(m, b+1184, b+208, 128016, 3786288)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ds
	Fn10157(m, b+1168, b+192, 222232, 3786360)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if dt != 1 {
		goto t
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if du != 1 {
		goto t
	}
	dL = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	dM = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	if base.F64_gt(dL, dM) != 0 {
		goto e
	}
	goto c
af:
	if ax == 0 {
		goto c
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = di
	bN = Fn10003(m, b+304)
	a = m.M
	if bN == 0 {
		goto c
	}
	goto s
t:
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dy
	bV = Fn10149(m, b+176, b+160)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV == 1 {
		goto e
	}
	goto c
	goto c
}
func Fn5856(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aF, b, aG, aH, aI, aJ, aK, aL, aM, g, d, aN, aO, aP, aQ, q int32
	var r, f, aR, aS, B, aT, aU, C, e, aV, aW, D, aX, aY, aZ, a0 int32
	var a1, E, a2, a3, F, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be int32
	var bf, bg, h, bh, bi, bj, bk, bl, bm, bn, bo, bp int32
	var c, bq, br, bs, bt, bu, bv, bw, bx, by, bz, s, G, H, I, j int64
	var J, bA, bB, bC, bD, bE, bF, bG, bH, K, bI, bJ, bK, bL, L, bM int64
	var bN, bO, bP, bQ, N, O, P, t, Q, bR, bS, bT, bU, bV, bW, R int64
	var S, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, T int64
	var U, cb, cc, k, cd, ce, V, W, X, Y, u, cf, v, cg, ch, Z int64
	var ci, cj, aa, ab, ac, ad, l, ck, cl, cm, cn, co, ae, cp, cq, cr int64
	var af, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG int64
	var cH, cI, cJ, cK, cL, ag, ah, ai, aj, n, o, cM, cN, cO, cP, ak int64
	var cQ, cR, w, al, am, an, cS, p, cT, cU, cV, cW, cX, cY, ao, cZ int64
	var c0, c1, c2, ap, aq, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd int64
	var de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt int64
	var du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE int64
	var dF, i, dG, dH, dI, ar, dJ, as, at, dK, au, dL, dM, x, av, aw float64
	var ax, ay, dN, dO, dP, az, aA, y, z, aB, aC, A, dQ, dR, dS, aD float64
	var aE float64
	aF = m.G0
	b = aF - 3632
	m.G0 = b
	if 33030144 <= uint32(b+1568) {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aG-(b+1568)) < 131073 {
		goto g
	}
	Fn8678(m, b+1568)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
g:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = c
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = br
	Fn10157(m, b+1536, b+1088, 139696, 5905248)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bt
	aJ = Fn10129(m, b+1072, 48096, 6)
	a = m.M
	if aJ != 0 {
		goto s
	}
	bu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bv
	Fn10157(m, b+1520, b+1056, 139696, 5905320)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bx
	aL = Fn10129(m, b+1040, 135696, 8)
	a = m.M
	if aL == 0 {
		goto h
	}
s:
	by = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bz
	Fn10157(m, b+3616, b+1024, 607976, 5905392)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = s
	G = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = s
	if base.I32_wrap_i64(s) != 7 {
		goto t
	}
	dF = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	if base.I32_trunc_sat_f64_u(dF) == 0 {
		goto h
	}
t:
	H = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = H
	i = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = i
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	d = g + l1
	I = int64(*(*uint8)(unsafe.Add(a, uint32(d)+256)))
	dG = *(*float64)(unsafe.Add(a, uint32(d)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = dG
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = I
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = j
	dH = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[43])))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = dH
	J = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[44]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = I
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = j
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bB
	Fn9876(m, b+1456, b+1008, b+992, b+976, b+960)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bH
	Fn9900(m, b+1504, b+944, b+928)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = i
	K = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1120)))
	dI = *(*float64)(unsafe.Add(a, uint32(d)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = K
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bI
	Fn10157(m, b+1488, b+912, 487464, 5905464)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 2
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bL
	L = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = L
	ar = float64(1)
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	if base.I32_trunc_sat_f64_u(dJ) != 0 {
		goto u
	}
	as = float64(0)
v:
	if base.I32_wrap_i64(L) != 0 {
		goto w
	}
	at = as
x:
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = at
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	if bM&4294967167 != 67 {
		goto y
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = bO
z:
	N = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = O
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = 4695707467206623232
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = P
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = t
	q = 3
	Fn10143(m, b+1408, q, b+1232)
	a = m.M
	r = Fn10106(m, 0, 2)
	a = m.M
	Fn9120(m, b+1392, q)
	a = m.M
	dK = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	f = g + base.I32_trunc_sat_f64_u(dK)
	aR = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(aR)
	aS = 1799
	*(*uint16)(unsafe.Add(a, uint32(f)+17)) = uint16(aS)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4688354277037441024
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = t
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(q)
	B = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[45])))
	if B != 0 {
		goto A
	}
	aT = Fn10115(m, 868632)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_u(aT)
	Q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = Q
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bT
	Fn9394(m, b+3616, b+880, 2581152, b+864)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
B:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bV
	Fn10112(m, r, 0, b+848)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+r))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = 72
	au = base.F64_convert_i32_u(r)
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = au
	C = 4
	Fn9120(m, b+1360, C)
	a = m.M
	dL = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	e = g + base.I32_trunc_sat_f64_u(dL)
	dM = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = dM
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(bW)
	aV = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(aV)
	aW = 1864
	*(*uint16)(unsafe.Add(a, uint32(e)+18)) = uint16(aW)
	R = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = R
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = au
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = R
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(C)
	D = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[46])))
	if D != 0 {
		goto C
	}
	aX = Fn10115(m, 868672)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(aX)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = S
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bZ
	Fn9394(m, b+3616, b+832, 2581224, b+816)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
D:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = b7
	Fn9876(m, b+3616, b+800, b+784, b+768, b+752)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if b8&4294967167 != 67 {
		goto E
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ca
	Fn10157(m, b+3616, b+688, 130624, 5905536)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = T
	cb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cc
	Fn9900(m, b+3616, b+672, b+656)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	if k == 0 {
		goto i
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+3616))
	E = base.I32_trunc_sat_f64_u(x)
	if k != 7 {
		goto F
	}
	if E == 0 {
		goto i
	}
F:
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = x
	F = E
	v = k
	aw = x
G:
	if v != 7 {
		goto H
	}
	if F == 0 {
		goto j
	}
H:
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = aw
I:
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dE
b:
	m.G0 = b + 3632
	return
a:
	return
k:
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = dC
	goto I
c:
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = 0
	goto k
l:
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dA
	goto k
m:
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dy
	goto l
d:
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dw
	Fn9881(m, b+1328, b+320, b+304)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto m
h:
	cN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if cN&4294967167 != 67 {
		goto e
	}
	cO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cP
	Fn5854(m, b+3616, b+288)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	if 1 < uint64(ak+-1) {
		goto J
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+3616))
	aC = float64(0)
	if base.F64_gt(aB, aC)|base.F64_lt(aB, aC) == 1 {
		goto n
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
u:
	as = ar
	goto v
w:
	at = ar
	goto x
y:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bQ
	Fn9072(m, b+3616, b+896)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto z
A:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(B)
	goto B
C:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(D)
	goto D
E:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cL
	Fn10157(m, b+3616, b+736, 130624, 5905752)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ah
	ai = 4683505568197902336
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ai
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ag
	Fn9900(m, b+3616, b+720, b+704)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	if n == 0 {
		goto K
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+3616))
	if n != 7 {
		o = n
		z = y
		goto o
	}
	if base.I32_trunc_sat_f64_u(y) != 0 {
		o = n
		z = y
		goto o
	}
K:
	o = 7
	z = float64(0)
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = z
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = o
	goto b
j:
	cg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ch
	Fn5854(m, b+3616, b+592)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	if 1 < uint64(Z+-1) {
		goto L
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+3616))
	ay = float64(0)
	if base.F64_gt(ax, ay)|base.F64_lt(ax, ay) == 1 {
		goto p
	}
	goto c
i:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ce
	Fn10157(m, b+3616, b+640, 130624, 5905608)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = W
	X = 4683505568197902336
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = X
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = V
	Fn9900(m, b+3616, b+624, b+608)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = u
	cf = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = cf
	if u == 0 {
		goto j
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	F = base.I32_trunc_sat_f64_u(av)
	v = u
	aw = av
	goto G
p:
	aa = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = i
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[47]))))
	dN = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[49]))))
	dO = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = dO
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ab
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[51]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ad
	dP = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = dP
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ab
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = l
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ac
	co = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ad
	Fn9933(m, b+3616, b+560, b+544, b+528, b+512, b+496)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ae
	cp = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cp
	if base.I32_wrap_i64(ae) != 6 {
		goto M
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cr
	Fn8778(m, b+1152, b+416)
	a = m.M
	af = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	if 1 < uint64(af+-1) {
		goto N
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	aA = float64(0)
	if base.F64_gt(az, aA)|base.F64_lt(az, aA) == 1 {
		goto q
	}
	goto d
L:
	if Z == 0 {
		goto c
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cj
	a5 = Fn10003(m, b+576)
	a = m.M
	if a5 == 0 {
		goto c
	}
	goto p
M:
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cD
	Fn10157(m, b+1296, b+480, 96720, 6316008)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cJ
	Fn9870(m, b+1344, b+464, b+448, b+432)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto l
q:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cv
	Fn10157(m, b+1312, b+384, 96720, 5905680)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cB
	Fn9870(m, b+1328, b+368, b+352, b+336)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto m
N:
	if af == 0 {
		goto d
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ct
	a7 = Fn10003(m, b+400)
	a = m.M
	if a7 == 0 {
		goto d
	}
	goto q
n:
	w = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = w
	A = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = A
	bg = *(*int32)(unsafe.Add(a, _consts[0]))
	h = bg + l1
	al = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[47]))))
	dQ = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[48])))
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = dQ
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = al
	dR = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[50])))
	am = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[49]))))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = am
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = dR
	dS = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[52])))
	an = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[51]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = an
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = dS
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = al
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = p
	cT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = an
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cW
	Fn9933(m, b+1424, b+256, b+240, b+224, b+208, b+192)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+1432))
	if bi != 6 {
		goto O
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cY
	Fn8778(m, b+1104, b+112)
	a = m.M
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if 1 < uint64(ao+-1) {
		goto P
	}
	aD = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	aE = float64(0)
	if base.F64_gt(aD, aE)|base.F64_lt(aD, aE) == 1 {
		goto f
	}
r:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dm
	Fn9881(m, b+3616, b+16, b)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = do
Q:
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dq
R:
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ds
	goto b
J:
	if ak == 0 {
		goto e
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cR
	bf = Fn10003(m, b+272)
	a = m.M
	if bf == 0 {
		goto e
	}
	goto n
O:
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = da
	Fn10157(m, b+1296, b+176, 96720, 6316080)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dg
	Fn9870(m, b+3616, b+160, b+144, b+128)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = di
	goto R
f:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c2
	Fn10157(m, b+3616, b+80, 96720, 5905824)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ap
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c6
	Fn9870(m, b+3616, b+64, b+48, b+32)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = c8
	goto Q
P:
	if ao == 0 {
		goto r
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c0
	bj = Fn10003(m, b+96)
	a = m.M
	if bj == 0 {
		goto r
	}
	goto f
	goto f
}
func Fn7274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aJ, b, aK, aL, A, e, B, C, g, D, E, aM, aN, aO, f, aP int32
	var aQ, aR, aS, aT, aU, F, h, G, t, aV, aW, aX, H, aY, aZ, a0 int32
	var a1, a2, a3, u, I, o, J, a4, a5, a6, K, L, p, N, a7, a8 int32
	var a9, ba, bb, O, i, P, v, bc, bd, be, Q, bf, bg, bh, R, j int32
	var S, w, bi, bj, bk, T, bl, bm, bn, bo, q, r, U, V, bp, bq int32
	var br, bs, bt, W, bu, bv, X, Y, Z, aa, bw, bx, by, bz, bA, bB int32
	var d, ab, bC, bD, bE, ac, bF, bG, bH, bI, ad, bJ, bK, bL, bM, bN int64
	var k, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2 int64
	var b3, ae, af, b4, ag, b5, b6, b7, b8, b9, ah, ai, ca, cb, aj, ak int64
	var cc, cd, ce, cf, cg, ch, ci, cj, al, ck, cl, cm, cn, co, cp, cq int64
	var cr, cs, ct, am, an, cu, cv, l, cw, cx, cy, cz, cA, cB, cC, cD int64
	var cE, cF, cG, cH, cI, cJ, cK, cL, n, cM, cN, cO, cP, cQ, cR, cS int64
	var cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, ao, ap, c4, aq, c5 int64
	var c6, c7, c8, c9, ar, da, db, dc, as, at, dd, au, de, df, dg, dh int64
	var di, dj, dk, dl, dm, dn, do, av, dp, dq, dr, aw, ds, dt, ax, ay int64
	var du, dv, dw, dx, dy, dz, dA, az, dB, dC, dD, dE, dF, dG, dH, aA int64
	var s, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS int64
	var dT, aB, aC, aD, x, c, dU, dV, dW, y, aE, z, aF, dX, dY, dZ float64
	var aG, aH, d0, aI, d1 float64
	_, _ = aP, aQ
	aJ = m.G0
	b = aJ - 3440
	m.G0 = b
	if 33030144 <= uint32(b+1376) {
		goto q
	}
	aK = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aK-(b+1376)) < 131073 {
		goto q
	}
	Fn8678(m, b+1376)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
q:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = d
	A = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	B = Fn10106(m, A, 2)
	a = m.M
	C = e + B
	*(*int32)(unsafe.Add(a, uint32(C))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 37
	g = e + l1
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(D)
	E = e + D
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(E)+48)))
	dT = *(*float64)(unsafe.Add(a, uint32(E)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_u(B)
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ab
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bE
	Fn9886(m, b+1344, b+992, b+976)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	if 1 < uint64(ac+-1) {
		goto B
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	aC = float64(0)
	if base.F64_gt(aB, aC)|base.F64_lt(aB, aC) != 1 {
		goto f
	}
C:
	aD = float64(509584)
D:
	x = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 195
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = aD
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	f = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	aP = base.B2i32(f != 72)
	aQ = base.B2i32(f&-129 != 67)
	c = float64(0)
E:
	if f != 72 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 1
	dU = *(*float64)(unsafe.Add(a, uint32(l5)))
	aR = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(dU))))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(aR)
G:
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = c
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = ad
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	if bJ != ad {
		goto H
	}
	dV = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	if base.F64_lt(c, dV) != 0 {
		goto r
	}
s:
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	d1 = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = d1
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = s
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dM
	Fn9876(m, b+1312, b+432, b+416, b+400, b+384)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bB == 0 {
		goto I
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dQ
	Fn10004(m, l0, b+368, b+352)
	a = m.M
J:
	m.G0 = b + 3440
	return
a:
	return
f:
	aD = float64(306976)
	goto D
B:
	if ac == 0 {
		goto f
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bG
	aN = Fn10003(m, b+960)
	a = m.M
	if aN != 0 {
		goto C
	}
	goto f
F:
	bH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bI
	Fn9872(m, b+1328, b+944)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto G
r:
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = c
	if f != 72 {
		goto K
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto t
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto t
	}
	h = base.I32_trunc_sat_f64_u(c)
L:
	if 2147483646 < uint32(h) {
		goto u
	}
	if base.F64_ne(c, base.F64_convert_i32_u(h)) != 0 {
		goto u
	}
	dW = *(*float64)(unsafe.Add(a, uint32(l5)))
	G = base.I32_trunc_sat_f64_u(dW)
	t = e + G
	aV = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(aV) <= uint32(h) {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(aW) <= uint32(h) {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(t)+4))
	k = *(*int64)(unsafe.Add(a, uint32(e+aX+h<<3)))
	if k == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(k) {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = k
h:
	af = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = af
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = b4
	if base.I32_wrap_i64(af) != 0 {
		goto N
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(G)
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ag
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = b5
	Fn9424(m, b+1248, b+800, h)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
N:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = b7
i:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b9
	Fn10157(m, b+3424, b+784, 217512, 4392600)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ah
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cb
	Fn9881(m, b+1280, b+768, b+752)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = x
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(u)
	aj = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aj
	I = e + u
	y = *(*float64)(unsafe.Add(a, uint32(I)+88))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(I)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = base.I64_extend_i32_u(o)
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = y
	aE = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if ak != 1 {
		goto O
	}
	if o != 1 {
		goto c
	}
	if base.F64_ne(aE, y) != 0 {
		goto c
	}
j:
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = 4692498198923575296
b:
	c = base.F64_add(c, float64(1))
	goto E
H:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bN
	aT = Fn10149(m, b+928, b+912)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != -1 {
		goto s
	}
	goto r
g:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = ae
	goto h
K:
	if f&-129 != 67 {
		goto P
	}
	bS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bV
	Fn9060(m, b+3424, b+864, b+848)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bX
	goto i
t:
	if base.F64_gt(c, float64(0)) != 0 {
		goto Q
	}
	F = 0
R:
	h = F
	goto L
Q:
	F = -1
	goto R
u:
	bO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bR
	Fn9878(m, b+1264, b+832, b+816)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto i
M:
	if k&4398046511104 != 0 {
		H = b + 3424
		*(*int64)(unsafe.Add(a, uint32(H)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(H))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto h
P:
	bY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = b1
	Fn9878(m, b+3424, b+896, b+880)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = b3
	goto i
v:
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 37
	L = e + K
	z = *(*float64)(unsafe.Add(a, uint32(L)+72))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(L)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = base.I64_extend_i32_u(p)
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = z
	aF = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	al = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if al != 1 {
		goto S
	}
	if p != 1 {
		goto d
	}
	if base.F64_eq(aF, z) != 0 {
		goto e
	}
d:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ct
	a9 = Fn10129(m, b+336, 509584, 6)
	a = m.M
	if a9 != 0 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if ba == 0 {
		goto T
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = am
	Fn10157(m, b+1216, b+320, 111680, 4392672)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = c
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cv
	if f != 72 {
		goto U
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto w
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto w
	}
	i = base.I32_trunc_sat_f64_u(c)
V:
	if 2147483646 < uint32(i) {
		goto x
	}
	if base.F64_ne(c, base.F64_convert_i32_u(i)) != 0 {
		goto x
	}
	dX = *(*float64)(unsafe.Add(a, uint32(l5)))
	P = base.I32_trunc_sat_f64_u(dX)
	v = e + P
	bc = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(bc) <= uint32(i) {
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(bd) <= uint32(i) {
		goto k
	}
	be = *(*int32)(unsafe.Add(a, uint32(v)+4))
	l = *(*int64)(unsafe.Add(a, uint32(e+be+i<<3)))
	if l == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(l) {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = l
l:
	at = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = at
	dd = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dd
	if base.I32_wrap_i64(at) != 0 {
		goto X
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(P)
	au = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = au
	de = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = de
	Fn9424(m, b+1152, b+208, i)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
X:
	df = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dg
m:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dm
	Fn9870(m, b+3424, b+192, b+176, b+160)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto b
c:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	K = a6
	goto v
O:
	J = base.I32_wrap_i64(ak)
	if J&-129 != 67 {
		goto Y
	}
	if o&127 == 67 {
		goto Z
	}
Y:
	if J != o {
		K = u
		goto v
	}
	if o != 4 {
		goto aa
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cf
	a4 = Fn10146(m, b+736, b+720)
	a = m.M
	if a4 != 0 {
		goto c
	}
	goto j
aa:
	if base.I32_trunc_sat_f64_u(aE) != base.I32_trunc_sat_f64_u(y) {
		goto c
	}
	goto j
Z:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cj
	a5 = Fn10130(m, b+704, b+688)
	a = m.M
	if a5 != 0 {
		goto j
	}
	goto c
e:
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = do
	bs = Fn10129(m, b+608, 509584, 6)
	a = m.M
	if bs == 0 {
		goto ab
	}
	bt = *(*int32)(unsafe.Add(a, uint32(g)))
	W = e + bt
	dZ = *(*float64)(unsafe.Add(a, uint32(W)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = 4692498473801482240
	av = int64(*(*uint8)(unsafe.Add(a, uint32(W)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = av
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dr
	Fn9886(m, b+1120, b+592, b+576)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	if 1 < uint64(aw+-1) {
		goto ac
	}
	aG = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	aH = float64(0)
	if base.F64_gt(aG, aH)|base.F64_lt(aG, aH) == 1 {
		goto y
	}
	goto b
S:
	N = base.I32_wrap_i64(al)
	if N&-129 != 67 {
		goto ad
	}
	if p&127 == 67 {
		goto ae
	}
ad:
	if N != p {
		goto d
	}
	if p != 4 {
		goto af
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cn
	a7 = Fn10146(m, b+672, b+656)
	a = m.M
	if a7 == 0 {
		goto e
	}
	goto d
af:
	if base.I32_trunc_sat_f64_u(aF) == base.I32_trunc_sat_f64_u(z) {
		goto e
	}
	goto d
ae:
	co = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cr
	a8 = Fn10130(m, b+640, b+624)
	a = m.M
	if a8 == 0 {
		goto d
	}
	goto e
k:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = as
	goto l
T:
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = c
	if f != 72 {
		goto ag
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto z
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto z
	}
	j = base.I32_trunc_sat_f64_u(c)
ah:
	if 2147483646 < uint32(j) {
		goto A
	}
	if base.F64_ne(c, base.F64_convert_i32_u(j)) != 0 {
		goto A
	}
	dY = *(*float64)(unsafe.Add(a, uint32(l5)))
	S = base.I32_trunc_sat_f64_u(dY)
	w = e + S
	bi = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(bi) <= uint32(j) {
		goto n
	}
	bj = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(bj) <= uint32(j) {
		goto n
	}
	bk = *(*int32)(unsafe.Add(a, uint32(w)+4))
	n = *(*int64)(unsafe.Add(a, uint32(e+bk+j<<3)))
	if n == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(n) {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = n
o:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ap
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = c4
	if base.I32_wrap_i64(ap) != 0 {
		goto aj
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(S)
	aq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c5
	Fn9424(m, b+1200, b+48, j)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
aj:
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c7
p:
	q = Fn10049(m, aO, 72)
	a = m.M
	r = e + q
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	U = 16
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = q + U
	V = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = V
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c9
	Fn10109(m, q, V, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(q)
	ar = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	da = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b))) = dc
	Fn9301(m, b+3424, b+U, b)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto b
U:
	if f&-129 != 67 {
		goto ak
	}
	cA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cD
	Fn9060(m, b+3424, b+272, b+256)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cF
	goto m
w:
	if base.F64_gt(c, float64(0)) != 0 {
		goto al
	}
	O = 0
am:
	i = O
	goto V
al:
	O = -1
	goto am
x:
	cw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cz
	Fn9878(m, b+1168, b+240, b+224)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto m
W:
	if l&4398046511104 != 0 {
		Q = b + 3424
		*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto l
ak:
	cG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cJ
	Fn9878(m, b+3424, b+304, b+288)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cL
	goto m
n:
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = ao
	goto o
ag:
	if f&-129 != 67 {
		goto an
	}
	cS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cV
	Fn9060(m, b+3424, b+112, b+96)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cX
	goto p
z:
	if base.F64_gt(c, float64(0)) != 0 {
		goto ao
	}
	R = 0
ap:
	j = R
	goto ah
ao:
	R = -1
	goto ap
A:
	cM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cP
	Fn9878(m, b+3424, b+80, b+64)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cR
	goto p
ai:
	if n&4398046511104 != 0 {
		T = b + 3424
		*(*int64)(unsafe.Add(a, uint32(T)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(T))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto o
an:
	cY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c1
	Fn9878(m, b+3424, b+144, b+128)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c3
	goto p
ab:
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dF
	bz = Fn10129(m, b+448, 306976, 7)
	a = m.M
	if bz == 0 {
		goto b
	}
	dG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dH
	goto s
y:
	X = 0
	Y = Fn10106(m, X, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+Y))) = X
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = x
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(Z)
	ax = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ax
	aa = e + Z
	d0 = *(*float64)(unsafe.Add(a, uint32(aa)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 72
	aI = base.F64_convert_i32_u(Y)
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = aI
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(aa)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ay
	du = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dw
	Fn9900(m, b+1088, b+544, b+528)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dA
	Fn9212(m, b+3424, b+512, b+496)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = aI
	az = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = az
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dD
	Fn9893(m, b+3424, b+480, b+464)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto b
ac:
	if aw == 0 {
		goto b
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dt
	bv = Fn10003(m, b+560)
	a = m.M
	if bv == 0 {
		goto b
	}
	goto y
I:
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dS
	goto J
}
func Fn8520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bk, b, bl, bm, bn, bo, bp, bq, ab, f, g, br, h, D, bs, ac int32
	var ad, ae, bt, bu, af, i, bv, j, E, bw, ag, ah, ai, bx, by, bz int32
	var bA, bB, aj, bC, ak, bD, e, al, k, bE, l, F, bF, am, an, ao int32
	var bG, bH, bI, bJ, ap, n, bK, o, G, bL, aq, ar, as, bM, bN, c int32
	var at, p, bO, q, H, bP, au, av, aw, bQ, bR, bS, bT, ax, r, bU int32
	var s, I, bV, ay, az, aA, bW, bX, bY, bZ, b0, b1, b2, t, u, aB int32
	var b3, v, J, b4, aC, aD, aE, b5, b6, b7, w, K, b8, aF, aG, aH int32
	var b9, ca, cb, cc, cd, ce, aI, x, cf, y, L, cg, aJ, aK, aL, ch int32
	var ci, aM, z, cj, A, N, ck, aN, aO, aP, cl, cm, cn int32
	var d, aQ, co, cp, cq, cr, cs, ct, cu, cv, B, aR, cw, cx, cy, cz int64
	var cA, cB, cC, cD, O, P, aS, aT, cE, cF, cG, cH, cI, cJ, aU, aV int64
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, aW, cU, cV, cW, cX, cY int64
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, C, c8, c9, da, db, dc, dd int64
	var de, df, dg, aX, aY, dh, di, dj, dk, dl, dm, dn, do, Q, R, dp int64
	var dq, dr, ds, dt, du, S, dv, dw, dx, dy, dz, dA, dB, aZ, a0, dC int64
	var dD, dE, dF, a1, dG, dH, T, U, a2, a3, dI, dJ, dK, dL, dM, dN int64
	var a4, a5, a6, a7, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ int64
	var d0, d1, d2, d3, d4, d5, d6, V, W, a8, a9, d7, d8, d9, ea, ba int64
	var bb, eb, ec, ed, ee, ef, eg, eh, ei, X, Y, ej, ek, el, em, en int64
	var eo, bc int64
	var ep, Z, bd, be, eq, er, es, et, bf, bg, eu, ev, bh, aa, ew, ex float64
	var ey, ez, bi, bj, eA, eB, eC, eD, eE, eF, eG, eH, eI float64
	bk = m.G0
	b = bk - 3072
	m.G0 = b
	if 33030144 <= uint32(b+1024) {
		goto f
	}
	bl = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bl-(b+1024)) < 131073 {
		goto f
	}
	Fn8678(m, b+1024)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = d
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
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aQ == d {
		goto g
	}
	if aQ != 7 {
		goto u
	}
	ep = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(ep) == 0 {
		goto g
	}
u:
	co = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cp
	Fn10157(m, b+1008, b+848, 135424, 3866568)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cr
	Fn10157(m, b+976, b+832, 111736, 3866640)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cv
	Fn10157(m, b+960, b+816, 139696, 3866712)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+968))
	Z = *(*float64)(unsafe.Add(a, uint32(b)+960))
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if 1 < uint64(aR+-1) {
		goto v
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	be = float64(0)
	if base.F64_gt(bd, be)|base.F64_lt(bd, be) == 1 {
		goto h
	}
b:
	bz = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bz != 9 {
		goto w
	}
	cM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cN
	Fn8842(m, b+896, b+656)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cP
x:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if 1 < uint64(aW+-1) {
		goto y
	}
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	bf = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	bg = float64(0)
	if base.F64_gt(bf, bg)|base.F64_lt(bf, bg) != 1 {
		e = aj
		goto c
	}
	c = aj
i:
	dj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dk
	at = 0
	ey = *(*float64)(unsafe.Add(a, uint32(l2)))
	dl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dl == 7 {
		goto z
	}
	p = at
A:
	if p == 0 {
		q = at
		goto B
	}
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bO
B:
	if q == 0 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[53])))
	if int32(uint32(H)>>16) != q {
		goto j
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	au = c + bP
	av = H & 65535
	aw = av << 3
	dm = int64(*(*uint8)(unsafe.Add(a, uint32(au+av+aw&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dm
	ez = *(*float64)(unsafe.Add(a, uint32(au+aw+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = ez
C:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = Q
	dp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ds
	Fn9870(m, b+896, b+464, b+448, b+432)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = du
	Fn10157(m, b+896, b+416, 127048, 3867288)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = S
	dv = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dv
	if 1 < uint64(S+-1) {
		goto D
	}
	bi = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	bj = float64(0)
	if base.F64_gt(bi, bj)|base.F64_lt(bi, bj) != 1 {
		goto d
	}
E:
	dG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dH
	Fn10157(m, b+896, b+384, 127048, 3867432)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = T
	Fn10157(m, b+896, b+368, 97528, 3867504)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a2
	b2 = Fn10129(m, b+352, 99704, 19)
	a = m.M
	if b2 == 0 {
		goto F
	}
	eC = *(*float64)(unsafe.Add(a, uint32(l2)))
	dI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dI == 7 {
		goto G
	}
	t = 0
H:
	u = c + t
I:
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dK
	aB = 0
	if t == aB {
		v = aB
		goto J
	}
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(u)+6)))
	v = b3
J:
	if v == 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+3867576+v<<2&28)))
	if int32(uint32(J)>>16) != v {
		goto k
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aC = c + b4
	aD = J & 65535
	aE = aD << 3
	dL = int64(*(*uint8)(unsafe.Add(a, uint32(aC+aD+aE&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dL
	eD = *(*float64)(unsafe.Add(a, uint32(aC+aE+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = eD
K:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = a5
	a6 = 4631670741773844480
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = a6
	a7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a4
	dO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dO
	Fn9870(m, b+896, b+320, b+304, b+288)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dR
	if t != 0 {
		goto L
	}
	w = 0
M:
	if w == 0 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+3867648+w<<2&28)))
	if int32(uint32(K)>>16) != w {
		goto l
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aF = c + b8
	aG = K & 65535
	aH = aG << 3
	dS = int64(*(*uint8)(unsafe.Add(a, uint32(aF+aG+aH&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dS
	eE = *(*float64)(unsafe.Add(a, uint32(aF+aH+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = eE
N:
	dV = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dY
	Fn10157(m, b+944, b+256, 111736, 3867720)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d1
	Fn9870(m, b+896, b+240, b+224, b+208)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d6
	Fn10157(m, b+896, b+192, 127048, 3867792)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = V
	Fn10157(m, b+896, b+176, 97528, 3867504)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a8
	ce = Fn10129(m, b+160, 99704, 19)
	a = m.M
	if ce != 0 {
		goto I
	}
F:
	aI = 0
	eF = *(*float64)(unsafe.Add(a, uint32(l2)))
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d7 == 7 {
		goto O
	}
	x = aI
P:
	if x == 0 {
		y = aI
		goto Q
	}
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = cf
Q:
	if y == 0 {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[54])))
	if int32(uint32(L)>>16) != y {
		goto m
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	aJ = c + cg
	aK = L & 65535
	aL = aK << 3
	d8 = int64(*(*uint8)(unsafe.Add(a, uint32(aJ+aK+aL&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = d8
	eG = *(*float64)(unsafe.Add(a, uint32(aJ+aL+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = eG
R:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ba
	eb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ec
	Fn9881(m, b+896, b+128, b+112)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ee
	aM = 0
	eH = *(*float64)(unsafe.Add(a, uint32(l2)))
	ef = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ef == 7 {
		goto S
	}
	z = aM
T:
	if z == 0 {
		A = aM
		goto U
	}
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = cj
U:
	if A == 0 {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[55])))
	if int32(uint32(N)>>16) != A {
		goto n
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	aN = c + ck
	aO = N & 65535
	aP = aO << 3
	eg = int64(*(*uint8)(unsafe.Add(a, uint32(aN+aO+aP&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = eg
	eI = *(*float64)(unsafe.Add(a, uint32(aN+aP+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = eI
V:
	X = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	ej = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = em
	Fn9870(m, b+896, b+80, b+64, b+48)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cn == 0 {
		goto W
	}
	en = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eo
e:
	m.G0 = b + 3072
	return
a:
	return
g:
	Fn10017(m, 42, 96968)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cz
	ab = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	eq = *(*float64)(unsafe.Add(a, uint32(l2)))
	cA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cA == 7 {
		goto X
	}
	g = ab
Y:
	if g == 0 {
		h = ab
		goto Z
	}
	br = int32(*(*uint16)(unsafe.Add(a, uint32(f+g)+6)))
	h = br
Z:
	if h == 0 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(f+h<<2&28)+uint32(_consts[56])))
	if int32(uint32(D)>>16) != h {
		goto o
	}
	bs = *(*int32)(unsafe.Add(a, uint32(f+g)+12))
	ac = f + bs
	ad = D & 65535
	ae = ad << 3
	cB = int64(*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cB
	er = *(*float64)(unsafe.Add(a, uint32(ac+ae+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = er
aa:
	O = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = O
	aS = 4683893146046693376
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aS
	aT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = P
	cE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aS
	Fn9870(m, b+896, b+768, b+752, b+736)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	af = 0
	es = *(*float64)(unsafe.Add(a, uint32(l2)))
	cG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cG == 7 {
		goto ab
	}
	i = af
ac:
	if i == 0 {
		j = af
		goto ad
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(f+i)+6)))
	j = bv
ad:
	if j == 0 {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(f+j<<2&28)+uint32(_consts[57])))
	if int32(uint32(E)>>16) != j {
		goto p
	}
	bw = *(*int32)(unsafe.Add(a, uint32(f+i)+12))
	ag = f + bw
	ah = E & 65535
	ai = ah << 3
	cH = int64(*(*uint8)(unsafe.Add(a, uint32(ag+ah+ai&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cH
	et = *(*float64)(unsafe.Add(a, uint32(ag+ai+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = et
ae:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aU
	cK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cL
	Fn9881(m, b+896, b+704, b+688)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto b
v:
	if aR == 0 {
		goto b
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cx
	bq = Fn10003(m, b+800)
	a = m.M
	if bq == 0 {
		goto b
	}
	goto h
X:
	g = base.I32_trunc_sat_f64_u(eq)
	goto Y
o:
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cD
	Fn9162(m, b+896, b+784, 444072, 3866784)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto aa
ab:
	i = base.I32_trunc_sat_f64_u(es)
	goto ac
p:
	cI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cJ
	Fn9162(m, b+896, b+720, 444040, 3866856)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto ae
w:
	cQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cR
	Fn10157(m, b+896, b+672, 175624, 3866928)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cT
	goto x
c:
	cW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cX
	al = 0
	eu = *(*float64)(unsafe.Add(a, uint32(l2)))
	cY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cY == 7 {
		goto af
	}
	k = al
ag:
	if k == 0 {
		l = al
		goto ah
	}
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(e+k)+6)))
	l = bE
ah:
	if l == 0 {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(e+l<<2&28)+uint32(_consts[58])))
	if int32(uint32(F)>>16) != l {
		goto q
	}
	bF = *(*int32)(unsafe.Add(a, uint32(e+k)+12))
	am = e + bF
	an = F & 65535
	ao = an << 3
	cZ = int64(*(*uint8)(unsafe.Add(a, uint32(am+an+ao&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cZ
	ev = *(*float64)(unsafe.Add(a, uint32(am+ao+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = ev
ai:
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c3
	if B == 0 {
		goto aj
	}
	if B != 7 {
		C = B
		aa = Z
		goto r
	}
	if base.I32_trunc_sat_f64_u(Z) != 0 {
		C = B
		aa = Z
		goto r
	}
aj:
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c5
	Fn10157(m, b+928, b+608, 97528, 3867072)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c7
	bI = Fn10129(m, b+592, 102208, 10)
	a = m.M
	if bI != 0 {
		goto ak
	}
	bh = float64(139328)
al:
	C = 195
	aa = bh
r:
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = aa
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	db = *(*int64)(unsafe.Add(a, uint32(l2)))
	dc = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = da
	Fn9870(m, b+896, b+576, b+560, b+544)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	ap = 0
	ew = *(*float64)(unsafe.Add(a, uint32(l2)))
	dd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dd == 7 {
		goto am
	}
	n = ap
an:
	if n == 0 {
		o = ap
		goto ao
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(e+n)+6)))
	o = bK
ao:
	if o == 0 {
		goto s
	}
	G = *(*int32)(unsafe.Add(a, uint32(e+o<<2&28)+uint32(_consts[59])))
	if int32(uint32(G)>>16) != o {
		goto s
	}
	bL = *(*int32)(unsafe.Add(a, uint32(e+n)+12))
	aq = e + bL
	ar = G & 65535
	as = ar << 3
	de = int64(*(*uint8)(unsafe.Add(a, uint32(aq+ar+as&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = de
	ex = *(*float64)(unsafe.Add(a, uint32(aq+as+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = ex
ap:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aX
	dh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = di
	Fn9881(m, b+896, b+512, b+496)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	c = e
	goto i
y:
	if aW == 0 {
		bC = *(*int32)(unsafe.Add(a, _consts[0]))
		e = bC
		goto c
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cV
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	bD = Fn10003(m, b+640)
	a = m.M
	if bD != 0 {
		c = ak
		goto i
	}
	e = ak
	goto c
af:
	k = base.I32_trunc_sat_f64_u(eu)
	goto ag
q:
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c1
	Fn9162(m, b+896, b+624, 444072, 3867000)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto ai
ak:
	bh = float64(165592)
	goto al
am:
	n = base.I32_trunc_sat_f64_u(ew)
	goto an
s:
	df = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dg
	Fn9162(m, b+896, b+528, 444040, 3867144)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto ap
z:
	p = base.I32_trunc_sat_f64_u(ey)
	goto A
j:
	dn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = do
	Fn9162(m, b+896, b+480, 443768, 3867216)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto C
d:
	ax = 0
	eA = *(*float64)(unsafe.Add(a, uint32(l2)))
	dy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dy == 7 {
		goto aq
	}
	r = ax
ar:
	if r == 0 {
		s = ax
		goto as
	}
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bU
as:
	if s == 0 {
		goto t
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[60])))
	if int32(uint32(I)>>16) != s {
		goto t
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	ay = c + bV
	az = I & 65535
	aA = az << 3
	dz = int64(*(*uint8)(unsafe.Add(a, uint32(ay+az+aA&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dz
	eB = *(*float64)(unsafe.Add(a, uint32(ay+aA+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = eB
at:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	dC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dD
	Fn9881(m, b+896, b+16, b)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bY == 0 {
		goto au
	}
	dE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dF
	goto e
D:
	if S == 0 {
		goto d
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dx
	bT = Fn10003(m, b+400)
	a = m.M
	if bT != 0 {
		goto E
	}
	goto d
aq:
	r = base.I32_trunc_sat_f64_u(eA)
	goto ar
t:
	dA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dB
	Fn9162(m, b+896, b+32, 268064, 3867360)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto at
au:
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a1
	*(*int64)(unsafe.Add(a, uint32(l0))) = a1
	goto e
G:
	t = base.I32_trunc_sat_f64_u(eC)
	goto H
k:
	dM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dN
	Fn9162(m, b+896, b+336, 444056, 3867576)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto K
L:
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(u)+6)))
	w = b7
	goto M
l:
	dT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dU
	Fn9162(m, b+896, b+272, 443768, 3867648)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto N
O:
	x = base.I32_trunc_sat_f64_u(eF)
	goto P
m:
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ea
	Fn9162(m, b+896, b+144, 444040, 3867864)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto R
S:
	z = base.I32_trunc_sat_f64_u(eH)
	goto T
n:
	eh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ei
	Fn9162(m, b+896, b+96, 443768, 3867936)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto V
W:
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bc
	*(*int64)(unsafe.Add(a, uint32(l0))) = bc
	goto e
}
func Fn8955(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c int32
	var d float64
	var e, f int64
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != 36 {
		if b&-129 != 67 {
			Fn10017(m, 42, 49032)
			a = m.M
			c = m.ExcPending
			if c != 0 {
				return
			}
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			e = *(*int64)(unsafe.Add(a, uint32(l1)+8))
			*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
			f = *(*int64)(unsafe.Add(a, uint32(l1)))
			*(*int64)(unsafe.Add(a, uint32(l0))) = f
			return
		}
	} else {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
		d = *(*float64)(unsafe.Add(a, uint32(l1)))
		*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(d))
		return
	}
}
func Fn9121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, ao, ap, bQ, bR, aq, bS, bT, bU, bV, bW, bX, ar, as, bY, bZ int64
	var at, au, b0, av, aw, b1, b2, b3, b4, n, b5, b6, o, ax, ay, b7 int64
	var b8, b9, ca, cb, az, cc, cd, ce, aA, aB, aC, cf, cg, ch, ci, p int64
	var O, cj, aD, aE, ck, cl, cm, cn, co, cp, aF, cq, cr, aG, aH, aI int64
	var cs, ct, cu, cv, q, P, cw, aJ, aK, cx, cy, cz, cA, cB, cC, aL int64
	var cD, cE, aM, aN, aO, cF, cG, cH, cI, aP, aQ, aR, aS, Q, r, cJ int64
	var t, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, aT, aU, cU, cV, cW int64
	var cX, R, cY, aV, aW, aX, s, aY, aZ, a0, cZ, c0, c1, c2, c3, c4 int64
	var a1, c5, c6, c7, c8, c9, da int64
	var db, b, S, a2, T, U, dc, f, a3, a4, a5, c, A, a6, a7, a8 int32
	var dd, a9, ba, de, bb, bc, df, dg, dh, bd, di, dj, V, dk, dl, dm int32
	var W, dn, do, be, dp, dq, dr, ds, dt, du, X, g, bf, dv, dw, bg int32
	var dx, Y, dy, dz, dA, bh, dB, dC, v, d, l, dD, Z, dE, dF, dG int32
	var dH, bi, w, bj, dI, B, C, aa, bk, bl, bm, bn, ab, dJ, dK, dL int32
	var dM, dN, ac, dO, dP, dQ, dR, bo, x, bp, dS, D, E, ad, bq, br int32
	var bs, bt, ae, dT, dU, dV, dW, dX, dY, y, bu, dZ, F, G, af, bv int32
	var bw, bx, by, ag, d0, d1, ah, d2, d3, d4, bz, d5, d6, z, bA, d7 int32
	var H, I, ai, bB, bC, bD, bE, aj, d8, d9, ak, ea, eb, ec, bF, ed int32
	var ee, ef, eg, eh, ei, ej int32
	var al, am, bG, ek, el, bH, em, en, bI, bJ, eo, ep, J, h, bK, K float64
	var i, bL, L, j, bM, an, eq, u, N, k, bN, bO, bP, er float64
	_, _ = dD, dN
	e = 0
	db = m.G0
	b = db - 864
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = e
	ao = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if ao == e {
		goto aa
	}
	S = 0
	a2 = 4
	T = Fn10106(m, S, a2)
	a = m.M
	U = Fn10106(m, S, a2)
	a = m.M
	dc = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	f = Fn10049(m, dc, S)
	a = m.M
	if -1 < T {
		a5 = T
		goto ab
	}
	al = base.F64_convert_i32_u(T)
	if base.F64_lt(al, float64(0)) != 0 {
		goto ac
	}
	a3 = 2147483647
ad:
	if base.F64_ne(al, al) != 0 {
		goto ae
	}
	a4 = a3
af:
	a5 = a4
ab:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	A = c + f
	*(*int32)(unsafe.Add(a, uint32(A))) = a5
	if -1 < U {
		a8 = U
		goto ag
	}
	am = base.F64_convert_i32_u(U)
	if base.F64_lt(am, float64(0)) != 0 {
		goto ah
	}
	a6 = 2147483647
ai:
	if base.F64_ne(am, am) != 0 {
		goto aj
	}
	a7 = a6
ak:
	a8 = a7
ag:
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = a8
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 12
	bG = base.F64_convert_i32_u(f)
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bG
	if f == 0 {
		goto b
	}
	dd = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[62]))
	if a9 == dd {
		goto b
	}
	ba = int32(uint32(f) >> 4)
	if uint32(f) < uint32(a9) {
		goto al
	}
	de = *(*int32)(unsafe.Add(a, _consts[63]))
	bb = int32(uint32(f) >> 5)
	bc = de + bb&134217472 + bb&224
	bQ = *(*int64)(unsafe.Add(a, uint32(bc)))
	bR = *(*int64)(unsafe.Add(a, uint32(bc)+16))
	if bQ&(int64(1)<<(uint(base.I64_extend_i32_u(ba))%64))&(bR^-1) == 0 {
		goto am
	}
al:
	df = *(*int32)(unsafe.Add(a, _consts[64]))
	dg = 1
	*(*uint8)(unsafe.Add(a, uint32(df+int32(uint32(f)>>9)))) = uint8(dg)
am:
	dh = *(*int32)(unsafe.Add(a, _consts[65]))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(dh+ba))))
	if bd == 12 {
		goto b
	}
	if bd == 246 {
		goto b
	}
	di = 12
	dj = *(*int32)(unsafe.Add(a, _consts[66]))
	V = int32(uint32(f) >> 13)
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(dj+V))))
	switch dk + -1 {
	case 0:
		goto an
	case 1:
		goto ao
	default:
	}
b:
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aq == 0 {
		goto d
	}
	if aq != 7 {
		goto ap
	}
	ek = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(ek) == 0 {
		goto d
	}
ap:
	if ao != 6 {
		goto aq
	}
	el = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(el) == 87808 {
		goto ar
	}
aq:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bX
	Fn9117(m, b+848, b+544, b+528)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
ar:
	ar = 4659096959817089024
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ar
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = as
	bY = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = as
	Fn9290(m, b+848, b+512, b+496)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if base.I32_wrap_i64(at) != 6 {
		goto as
	}
	bH = *(*float64)(unsafe.Add(a, uint32(b)+848))
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = au
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b0
	av = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = av
	aw = au & 4294967295
	if aw == 72 {
		goto at
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b2
	Fn9115(m, b+816, b+480)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b4
	Fn10116(m, b+464)
	a = m.M
at:
	em = *(*float64)(unsafe.Add(a, uint32(l0)))
	X = c + base.I32_trunc_sat_f64_u(em)
	g = 0
y:
	if aw != 72 {
		goto au
	}
	bf = *(*int32)(unsafe.Add(a, uint32(X)))
	if bf <= g {
		goto l
	}
	if uint32(bf) <= uint32(g) {
		goto m
	}
	dv = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if uint32(dv) <= uint32(g) {
		goto m
	}
	dw = *(*int32)(unsafe.Add(a, uint32(X)+4))
	n = *(*int64)(unsafe.Add(a, uint32(c+dw+g<<3)))
	if n == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(n) {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = n
n:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cd
	v = g + 1
o:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ce
	aA = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aA
	d = base.I32_wrap_i64(aA)
	if d&-129 == 67 {
		goto p
	}
	if d < 6 {
		goto p
	}
	ep = *(*float64)(unsafe.Add(a, uint32(b)+800))
	l = base.I32_trunc_sat_f64_u(ep)
	if base.B2i32(d == 7)&base.B2i32(l == 0) != 0 {
		goto p
	}
	if base.I32_trunc_sat_f64_u(bH) != 88952 {
		goto aw
	}
	dD = base.B2i32(80 < d)
	if 80 < d {
		goto ax
	}
	if d == 67 {
		goto z
	}
	if d != 72 {
		goto A
	}
	Z = c + l
	dE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if dE == 0 {
		goto B
	}
	dF = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if dF != 0 {
		goto ay
	}
B:
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aV
q:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aW
az:
	ak = c + l
	ea = *(*int32)(unsafe.Add(a, uint32(ak)))
	if uint32(ea) < 2 {
		goto r
	}
	eb = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if uint32(eb) <= 1 {
		goto r
	}
	ec = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	s = *(*int64)(unsafe.Add(a, uint32(c+ec)+8))
	if s == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(s) {
		goto aA
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = s
s:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aZ
t:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+840))
	if ed != 12 {
		goto aB
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c4
	Fn8823(m, b+848, b+80, b+64, b+48)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	g = v
	goto y
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 12
	*(*float64)(unsafe.Add(a, uint32(l0))) = bG
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(a1+-1) {
		goto aC
	}
	bO = *(*float64)(unsafe.Add(a, uint32(l1)))
	bP = float64(0)
	if base.F64_gt(bO, bP)|base.F64_lt(bO, bP) == 1 {
		goto u
	}
e:
	m.G0 = b + 864
	return
aa:
	Fn10017(m, 42, 46368)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	a3 = -2147483648
	goto ad
ae:
	a4 = 0
	goto af
ah:
	a6 = -2147483648
	goto ai
aj:
	a7 = 0
	goto ak
C:
	dr = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*uint8)(unsafe.Add(a, uint32(dr+int32(uint32(f)>>4)))) = uint8(di)
	goto b
ao:
	if f&8191 != 0 {
		goto b
	}
	goto C
an:
	dl = 0
	dm = *(*int32)(unsafe.Add(a, _consts[67]))
	W = dm + V*12
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(W)+2)))
	if dn&8 == dl {
		be = V
		goto aD
	}
	do = *(*int32)(unsafe.Add(a, uint32(W)+8))
	be = do
aD:
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	dq = base.I32_rem_u_s(f-be<<13, dp)
	if dq == 0 {
		goto C
	}
	goto b
a:
	return
as:
	Fn10017(m, 42, 46408)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	Fn10017(m, 42, 46320)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = az
	goto n
l:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if b9 != 0 {
		goto aE
	}
	eo = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if base.I32_trunc_sat_f64_u(eo) == 0 {
		goto d
	}
aE:
	Fn10117(m)
	a = m.M
	ca = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cb
	Fn9116(m, b+848, b+416)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto d
au:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b6
	Fn9207(m, b+784, b+448)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	en = *(*float64)(unsafe.Add(a, uint32(b)+816))
	Y = c + base.I32_trunc_sat_f64_u(en)
	dy = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(dy) < 3 {
		goto v
	}
	dz = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if uint32(dz) <= 2 {
		goto v
	}
	dA = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	o = *(*int64)(unsafe.Add(a, uint32(c+dA)+16))
	if o == 0 {
		goto v
	}
	if 18444492273895866367 < uint64(o) {
		goto aF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = o
w:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(ay+-1) {
		goto aG
	}
	bI = *(*float64)(unsafe.Add(a, uint32(b)+688))
	bJ = float64(0)
	if base.F64_gt(bI, bJ)|base.F64_lt(bI, bJ) != 1 {
		v = g
		goto o
	}
	goto l
av:
	if n&4398046511104 != 0 {
		bg = b + 848
		*(*int64)(unsafe.Add(a, uint32(bg)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bg))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto n
v:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ax
	goto w
aF:
	if o&4398046511104 != 0 {
		bh = b + 688
		*(*int64)(unsafe.Add(a, uint32(bh)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bh))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto w
aG:
	if ay == 0 {
		v = g
		goto o
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b8
	dB = Fn10003(m, b+432)
	a = m.M
	if dB == 0 {
		v = g
		goto o
	}
	goto l
D:
	z = c + l
	bA = *(*int32)(unsafe.Add(a, uint32(z)))
	if bA != -1 {
		aj = bA
		goto E
	}
	N = float64(0)
	d7 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	H = *(*int32)(unsafe.Add(a, uint32(z)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c+(d7-H)+-4)))
	if I < 0 {
		k = N
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if -1 < ai {
		goto aH
	}
	if I < H {
		k = N
		goto f
	}
	bB = I - H
	if 0 <= bB {
		bC = bB
		goto F
	}
	k = N
f:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto G
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto G
	}
	aj = base.I32_trunc_sat_f64_s(k)
E:
	if 2 <= uint32(aj) {
		goto aI
	}
	R = 0
	bN = float64(0)
aJ:
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = R
	cY = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cY
	goto t
H:
	aT = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aT
	aU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aU
	cU = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aU
	Fn9290(m, b+848, b+112, b+96)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cX
	goto t
g:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cR
	Fn9876(m, b+848, b+272, b+256, b+240, b+224)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cT
	g = v
	goto y
I:
	an = float64(0)
	Q = 0
	ah = c + l
	d2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if uint32(d2) < 2 {
		t = Q
		u = an
		goto c
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if uint32(d3) < 2 {
		t = Q
		u = an
		goto c
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	r = *(*int64)(unsafe.Add(a, uint32(c+d4)+8))
	if r == 0 {
		t = Q
		u = an
		goto c
	}
	if 18444492273895866367 < uint64(r) {
		goto aK
	}
	t = 1
	u = base.F64_reinterpret_i64(r)
c:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = u
	goto g
h:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aR
	goto I
x:
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aQ
	goto h
J:
	y = c + l
	bu = *(*int32)(unsafe.Add(a, uint32(y)))
	if bu != -1 {
		ag = bu
		goto K
	}
	L = float64(0)
	dZ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	F = *(*int32)(unsafe.Add(a, uint32(y)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c+(dZ-F)+-4)))
	if G < 0 {
		j = L
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if -1 < af {
		goto aL
	}
	if G < F {
		j = L
		goto i
	}
	bv = G - F
	if 0 <= bv {
		bw = bv
		goto L
	}
	j = L
i:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto M
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto M
	}
	ag = base.I32_trunc_sat_f64_s(j)
K:
	if 2 <= uint32(ag) {
		goto aM
	}
	aP = 0
	bM = float64(0)
aN:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aP
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bM
	goto g
N:
	aN = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aN
	aO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aO
	cF = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aO
	Fn9290(m, b+848, b+304, b+288)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cI
	goto g
p:
	Fn10017(m, 42, 46448)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = at
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = bH
	dN = base.B2i32(80 < d)
	if 80 < d {
		goto aO
	}
	if d == 67 {
		goto O
	}
	if d != 72 {
		goto P
	}
	ac = c + l
	dO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if dO == 0 {
		goto x
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if dP != 0 {
		goto aP
	}
	goto x
Q:
	co = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cp
	if 80 < d {
		goto aQ
	}
	if d == 67 {
		goto R
	}
	if d == 72 {
		goto az
	}
	goto H
A:
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aD
	aE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aE
	ck = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aE
	Fn9290(m, b+848, b+176, b+160)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cn
	goto Q
aR:
	w = c + l
	bj = *(*int32)(unsafe.Add(a, uint32(w)))
	if bj != -1 {
		ab = bj
		goto S
	}
	J = float64(0)
	dI = *(*int32)(unsafe.Add(a, uint32(w)+4))
	B = *(*int32)(unsafe.Add(a, uint32(w)+8))
	C = *(*int32)(unsafe.Add(a, uint32(c+(dI-B)+-4)))
	if C < 0 {
		h = J
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if -1 < aa {
		goto aS
	}
	if C < B {
		h = J
		goto j
	}
	bk = C - B
	if 0 <= bk {
		bl = bk
		goto T
	}
	h = J
j:
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto U
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto U
	}
	ab = base.I32_trunc_sat_f64_s(h)
S:
	if ab != 0 {
		goto aT
	}
	O = 0
	bK = float64(0)
aU:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = O
	cj = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cj
	goto D
ay:
	dH = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	p = *(*int64)(unsafe.Add(a, uint32(c+dH)))
	if p == 0 {
		goto B
	}
	if 18444492273895866367 < uint64(p) {
		goto aV
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = p
	goto q
z:
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aB
	aC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aC
	cf = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aC
	Fn9060(m, b+848, b+208, b+192)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ci
	goto Q
ax:
	if d == 81 {
		goto aR
	}
	if d != 195 {
		goto A
	}
	goto z
aV:
	if p&4398046511104 != 0 {
		bi = b + 848
		*(*int64)(unsafe.Add(a, uint32(bi)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bi))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto q
T:
	h = base.F64_convert_i32_u(bl)
	goto j
aS:
	if C < aa+B {
		h = J
		goto j
	}
	bl = aa
	goto T
U:
	if base.F64_lt(h, float64(0)) != 0 {
		goto aW
	}
	bm = 2147483647
aX:
	if base.F64_ne(h, h) != 0 {
		goto aY
	}
	bn = bm
aZ:
	ab = bn
	goto S
aW:
	bm = -2147483648
	goto aX
aY:
	bn = 0
	goto aZ
aT:
	dJ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(c+dJ)+4)))
	O = 1
	bK = base.F64_convert_i32_u(dK)
	goto aU
R:
	aF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aF
	cq = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cr
	aG = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aF
	Fn9060(m, b+752, b+144, b+128)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto t
aQ:
	if d == 81 {
		goto D
	}
	if d != 195 {
		goto H
	}
	goto R
V:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cC
	if 80 < d {
		goto a0
	}
	if d == 67 {
		goto W
	}
	if d == 72 {
		goto I
	}
	goto N
P:
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aJ
	aK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aK
	cx = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aK
	Fn9290(m, b+848, b+368, b+352)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cA
	goto V
a1:
	x = c + l
	bp = *(*int32)(unsafe.Add(a, uint32(x)))
	if bp != -1 {
		ae = bp
		goto X
	}
	K = float64(0)
	dS = *(*int32)(unsafe.Add(a, uint32(x)+4))
	D = *(*int32)(unsafe.Add(a, uint32(x)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c+(dS-D)+-4)))
	if E < 0 {
		i = K
		goto k
	}
	ad = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if -1 < ad {
		goto a2
	}
	if E < D {
		i = K
		goto k
	}
	bq = E - D
	if 0 <= bq {
		br = bq
		goto Y
	}
	i = K
k:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto Z
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto Z
	}
	ae = base.I32_trunc_sat_f64_s(i)
X:
	if ae != 0 {
		goto a3
	}
	P = 0
	bL = float64(0)
a4:
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = P
	cw = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cw
	goto J
aP:
	dR = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	q = *(*int64)(unsafe.Add(a, uint32(c+dR)))
	if q == 0 {
		goto x
	}
	if 18444492273895866367 < uint64(q) {
		goto a5
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = q
	goto h
O:
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aH
	aI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aI
	cs = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aI
	Fn9060(m, b+848, b+400, b+384)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cv
	goto V
aO:
	if d == 81 {
		goto a1
	}
	if d != 195 {
		goto P
	}
	goto O
a5:
	if q&4398046511104 != 0 {
		bo = b + 848
		*(*int64)(unsafe.Add(a, uint32(bo)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bo))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto h
Y:
	i = base.F64_convert_i32_u(br)
	goto k
a2:
	if E < ad+D {
		i = K
		goto k
	}
	br = ad
	goto Y
Z:
	if base.F64_lt(i, float64(0)) != 0 {
		goto a6
	}
	bs = 2147483647
a7:
	if base.F64_ne(i, i) != 0 {
		goto a8
	}
	bt = bs
a9:
	ae = bt
	goto X
a6:
	bs = -2147483648
	goto a7
a8:
	bt = 0
	goto a9
a3:
	dT = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(c+dT)+4)))
	P = 1
	bL = base.F64_convert_i32_u(dU)
	goto a4
W:
	aL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aL
	cD = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cE
	aM = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aL
	Fn9060(m, b+720, b+336, b+320)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	goto g
a0:
	if d == 81 {
		goto J
	}
	if d != 195 {
		goto N
	}
	goto W
L:
	j = base.F64_convert_i32_u(bw)
	goto i
aL:
	if G < af+F {
		j = L
		goto i
	}
	bw = af
	goto L
M:
	if base.F64_lt(j, float64(0)) != 0 {
		goto ba
	}
	bx = 2147483647
bb:
	if base.F64_ne(j, j) != 0 {
		goto bc
	}
	by = bx
bd:
	ag = by
	goto K
ba:
	bx = -2147483648
	goto bb
bc:
	by = 0
	goto bd
aM:
	d0 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(c+d0)+5)))
	aP = 1
	bM = base.F64_convert_i32_u(d1)
	goto aN
aK:
	if r&4398046511104 != 0 {
		bz = b + 848
		*(*int64)(unsafe.Add(a, uint32(bz)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bz))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		cJ = *(*int64)(unsafe.Add(a, uint32(b)+856))
		eq = *(*float64)(unsafe.Add(a, uint32(b)+848))
		t = cJ
		u = eq
		goto c
	}
	t = int64(uint64(r)>>43) & 255
	u = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto c
F:
	k = base.F64_convert_i32_u(bC)
	goto f
aH:
	if I < ai+H {
		k = N
		goto f
	}
	bC = ai
	goto F
G:
	if base.F64_lt(k, float64(0)) != 0 {
		goto be
	}
	bD = 2147483647
bf:
	if base.F64_ne(k, k) != 0 {
		goto bg
	}
	bE = bD
bh:
	aj = bE
	goto E
be:
	bD = -2147483648
	goto bf
bg:
	bE = 0
	goto bh
aI:
	d8 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(c+d8)+5)))
	R = 1
	bN = base.F64_convert_i32_u(d9)
	goto aJ
r:
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aY
	goto s
aA:
	if s&4398046511104 != 0 {
		bF = b + 848
		*(*int64)(unsafe.Add(a, uint32(bF)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bF))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto s
u:
	er = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(er) == 87808 {
		goto e
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = da
	Fn9117(m, b+848, b+16, b)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	goto e
aC:
	if a1 == 0 {
		goto e
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c6
	ei = Fn10003(m, b+32)
	a = m.M
	if ei == 0 {
		goto e
	}
	goto u
	goto u
}
