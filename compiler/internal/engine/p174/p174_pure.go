package p174

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p173"
	"unsafe"
)

func Fn124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var bl, b, bm, bn, X, c, e, bo, f, C, bp, Y, Z, aa, bq, br int32
	var bs, bt, bu, bv, ab, g, bw, h, D, bx, ac, ad, ae, by, bz, bA int32
	var bB, af, i, bC, j, E, bD, ag, ah, ai, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, aj, k, bM, l, F, bN, ak, al, am, bO, an, bP, bQ, ao int32
	var n, bR, o, G, bS, ap, aq, ar, bT, bU, as, p, bV, q, H, bW int32
	var at, au, av, bX, bY, aw, r, bZ, s, I, b0, ax, ay, az, b1, b2 int32
	var b3, aA, t, b4, u, J, b5, aB, aC, aD, b6, b7, b8, b9, ca, aE int32
	var v, cb, w, K, cc, aF, aG, aH, cd, ce, cf, cg, ch, ci, cj, aI int32
	var x, ck, y, L, cl, aJ, aK, aL, cm, cn, aM, z, co, A, N, cp int32
	var aN, aO, aP, cq, B, cr int32
	var d, cs, ct, cu, cv, cw, cx, O, P, cy, cz, cA, cB, cC, cD, cE int64
	var cF, cG, cH, cI, cJ, cK, cL, aQ, cM, cN, cO, cP, cQ, cR, cS, cT int64
	var aR, aS, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, Q, R int64
	var aT, aU, c6, c7, aV, aW, c8, c9, aX, da, db, dc, dd, aY, aZ, de int64
	var df, dg, dh, di, dj, a0, a1, a2, dk, dl, dm, dn, do, dp, dq, dr int64
	var ds, dt, du, dv, dw, S, T, dx, dy, dz, dA, dB, dC, a3, a4, dD int64
	var dE, dF, dG, dH, dI, a5, a6, dJ, dK, dL, dM, dN, dO, dP, dQ, dR int64
	var dS, dT, dU, dV, dW, a7, a8, dX, dY, dZ, d0, d1, d2, d3, d4, d5 int64
	var d6, d7, d8, d9, ea, eb, ec, U, V, a9, ba, ed, ee, ef, eg, eh int64
	var ei, ej, ek, W, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew int64
	var ex, bb, bc, ey, ez, eA, eB, bd, be, eC, eD, eE, eF, eG, eH, eI int64
	var eJ int64
	var eK, eL, bf, bg, eM, eN, eO, eP, bh, bi, eQ, eR, eS, eT, eU, eV float64
	var eW, eX, eY, eZ, e0, e1, e2, bj, bk, e3, e4, e5, e6 float64
	bl = m.G0
	b = bl - 3280
	m.G0 = b
	if 33030144 <= uint32(b+1232) {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bm-(b+1232)) < 131073 {
		goto b
	}
	Fn8678(m, b+1232)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = d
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
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ct
	X = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	eK = *(*float64)(unsafe.Add(a, uint32(l2)))
	cu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cu == 7 {
		goto v
	}
	e = X
w:
	if e == 0 {
		f = X
		goto x
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = bo
x:
	if f == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[2])))
	if int32(uint32(C)>>16) != f {
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	Y = c + bp
	Z = C & 65535
	aa = Z << 3
	cv = int64(*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cv
	eL = *(*float64)(unsafe.Add(a, uint32(Y+aa+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = eL
y:
	O = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = P
	cy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cB
	Fn9870(m, b+1216, b+928, b+912, b+896)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+1224))
	if bs == 0 {
		goto z
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cF
	Fn9166(m, b+1200, b+880, 111656, b+864, 3299640, 1)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cJ
	Fn9166(m, b+1056, b+848, 130528, b+832, 3299712, 1)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cL
	aQ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(aQ+-1) {
		goto A
	}
	bf = *(*float64)(unsafe.Add(a, uint32(l6)))
	bg = float64(0)
	if base.F64_gt(bf, bg)|base.F64_lt(bf, bg) == 1 {
		goto d
	}
e:
	aV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aV
	aW = 4639129828656676864
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aW
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aV
	Fn9906(m, b+1024, b+656, b+640)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	if 1 < uint64(aX+-1) {
		goto B
	}
	bh = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	bi = float64(0)
	if base.F64_gt(bh, bi)|base.F64_lt(bh, bi) == 1 {
		goto f
	}
g:
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = d8
	aE = 0
	e1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d9 == 7 {
		goto C
	}
	v = aE
D:
	if v == 0 {
		w = aE
		goto E
	}
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = cb
E:
	if w == 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[3])))
	if int32(uint32(K)>>16) != w {
		goto h
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	aF = c + cc
	aG = K & 65535
	aH = aG << 3
	ea = int64(*(*uint8)(unsafe.Add(a, uint32(aF+aG+aH&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ea
	e2 = *(*float64)(unsafe.Add(a, uint32(aF+aH+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = e2
F:
	U = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = U
	a9 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = a9
	ba = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = U
	ed = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ee = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ed
	Fn9870(m, b+1136, b+224, b+208, b+192)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)+1208))
	if cf == 0 {
		goto G
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ei
	Fn9166(m, b+1120, b+176, 111688, b+160, 3300864, 1)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
i:
	ej = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ek
	Fn10157(m, b+1056, b+144, 245624, 3300936)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = W
	el = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = el
	if 1 < uint64(W+-1) {
		goto H
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	bk = float64(0)
	if base.F64_gt(bj, bk)|base.F64_lt(bj, bk) == 1 {
		goto j
	}
k:
	aM = 0
	e5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ey = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ey == 7 {
		goto I
	}
	z = aM
J:
	if z == 0 {
		A = aM
		goto K
	}
	co = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = co
K:
	if A == 0 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[4])))
	if int32(uint32(N)>>16) != A {
		goto l
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	aN = c + cp
	aO = N & 65535
	aP = aO << 3
	ez = int64(*(*uint8)(unsafe.Add(a, uint32(aN+aO+aP&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ez
	e6 = *(*float64)(unsafe.Add(a, uint32(aN+aP+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = e6
m:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = 4681738103256252416
	B = b + 960
L:
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 195
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eF = *(*int64)(unsafe.Add(a, uint32(l2)))
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eE
	eI = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(b))) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eJ
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	cr = m.ExcPending
	if cr == 0 {
		m.G0 = b + 3280
		return
	}
a:
	return
v:
	e = base.I32_trunc_sat_f64_u(eK)
	goto w
c:
	cw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cx
	Fn9162(m, b+1056, b+944, 269176, 3299568)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto y
G:
	Fn10017(m, 42, 96824)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn10017(m, 42, 96824)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn10017(m, 42, 96824)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cP
	ab = 0
	eM = *(*float64)(unsafe.Add(a, uint32(l2)))
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cQ == 7 {
		goto N
	}
	g = ab
O:
	if g == 0 {
		h = ab
		goto P
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = bw
P:
	if h == 0 {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[5])))
	if int32(uint32(D)>>16) != h {
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	ac = c + bx
	ad = D & 65535
	ae = ad << 3
	cR = int64(*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cR
	eN = *(*float64)(unsafe.Add(a, uint32(ac+ae+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = eN
Q:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aR
	cU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cV
	Fn9881(m, b+1168, b+784, b+768)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+1208))
	if bA == 0 {
		goto M
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cZ
	Fn9166(m, b+1152, b+752, 111688, b+736, 3299856, 1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = c1
	af = 0
	eO = *(*float64)(unsafe.Add(a, uint32(l2)))
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c2 == 7 {
		goto R
	}
	i = af
S:
	if i == 0 {
		j = af
		goto T
	}
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = bC
T:
	if j == 0 {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[6])))
	if int32(uint32(E)>>16) != j {
		goto o
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	ag = c + bD
	ah = E & 65535
	ai = ah << 3
	c3 = int64(*(*uint8)(unsafe.Add(a, uint32(ag+ah+ai&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c3
	eP = *(*float64)(unsafe.Add(a, uint32(ag+ai+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = eP
U:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = Q
	aT = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aT
	aU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = R
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aT
	Fn9870(m, b+1056, b+704, b+688, b+672)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto i
A:
	if aQ == 0 {
		goto e
	}
	cM = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cN
	bv = Fn10003(m, b+816)
	a = m.M
	if bv == 0 {
		goto e
	}
	goto d
N:
	g = base.I32_trunc_sat_f64_u(eM)
	goto O
n:
	cS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cT
	Fn9162(m, b+1056, b+800, 277096, 3299784)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto Q
R:
	i = base.I32_trunc_sat_f64_u(eO)
	goto S
o:
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c5
	Fn9162(m, b+1056, b+720, 268080, 3299928)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto U
f:
	dc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dd
	Fn10157(m, b+1056, b+608, 97528, 3300000)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aY
	bL = Fn10129(m, b+592, 102424, 5)
	a = m.M
	if bL == 0 {
		goto V
	}
	de = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = df
	aj = 0
	eQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	dg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dg == 7 {
		goto W
	}
	k = aj
X:
	if k == 0 {
		l = aj
		goto Y
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = bM
Y:
	if l == 0 {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[7])))
	if int32(uint32(F)>>16) != l {
		goto p
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	ak = c + bN
	al = F & 65535
	am = al << 3
	dh = int64(*(*uint8)(unsafe.Add(a, uint32(ak+al+am&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dh
	eR = *(*float64)(unsafe.Add(a, uint32(ak+am+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = eR
Z:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = a1
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(l1)
	an = c + l1
	a2 = int64(*(*uint8)(unsafe.Add(a, uint32(an)+144)))
	eS = *(*float64)(unsafe.Add(a, uint32(an)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = a2
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dk
	Fn10157(m, b+1104, b+560, 237248, 3300144)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	do = *(*int64)(unsafe.Add(a, uint32(l2)))
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dn
	dr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ds
	Fn9876(m, b+1056, b+544, b+528, b+512, b+496)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
V:
	ao = 0
	eT = *(*float64)(unsafe.Add(a, uint32(l2)))
	dt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dt == 7 {
		goto aa
	}
	n = ao
ab:
	if n == 0 {
		o = ao
		goto ac
	}
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bR
ac:
	if o == 0 {
		goto q
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[8])))
	if int32(uint32(G)>>16) != o {
		goto q
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	ap = c + bS
	aq = G & 65535
	ar = aq << 3
	du = int64(*(*uint8)(unsafe.Add(a, uint32(ap+aq+ar&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = du
	eU = *(*float64)(unsafe.Add(a, uint32(ap+ar+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = eU
ad:
	S = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = S
	Fn10157(m, b+1168, b+464, 245384, 3300288)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dy
	as = 0
	eV = *(*float64)(unsafe.Add(a, uint32(l2)))
	dz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dz == 7 {
		goto ae
	}
	p = as
af:
	if p == 0 {
		q = as
		goto ag
	}
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bV
ag:
	if q == 0 {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[9])))
	if int32(uint32(H)>>16) != q {
		goto r
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	at = c + bW
	au = H & 65535
	av = au << 3
	dA = int64(*(*uint8)(unsafe.Add(a, uint32(at+au+av&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dA
	eW = *(*float64)(unsafe.Add(a, uint32(at+av+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = eW
ah:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a3
	Fn10157(m, b+1120, b+432, 3152, 3300432)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dE
	aw = 0
	eX = *(*float64)(unsafe.Add(a, uint32(l2)))
	dF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dF == 7 {
		goto ai
	}
	r = aw
aj:
	if r == 0 {
		s = aw
		goto ak
	}
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bZ
ak:
	if s == 0 {
		goto s
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[10])))
	if int32(uint32(I)>>16) != s {
		goto s
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	ax = c + b0
	ay = I & 65535
	az = ay << 3
	dG = int64(*(*uint8)(unsafe.Add(a, uint32(ax+ay+az&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dG
	eY = *(*float64)(unsafe.Add(a, uint32(ax+az+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = eY
al:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a5
	Fn10157(m, b+1072, b+400, 262944, 3300576)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dQ
	Fn9876(m, b+1056, b+384, b+368, b+352, b+336)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dS
	aA = 0
	eZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	dT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dT == 7 {
		goto am
	}
	t = aA
an:
	if t == 0 {
		u = aA
		goto ao
	}
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = b4
ao:
	if u == 0 {
		goto t
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[11])))
	if int32(uint32(J)>>16) != u {
		goto t
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	aB = c + b5
	aC = J & 65535
	aD = aC << 3
	dU = int64(*(*uint8)(unsafe.Add(a, uint32(aB+aC+aD&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dU
	e0 = *(*float64)(unsafe.Add(a, uint32(aB+aD+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = e0
ap:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a7
	dX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dY
	Fn9881(m, b+1056, b+304, b+288)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = d0
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+1208))
	if b8 == 0 {
		goto aq
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d4
	Fn9166(m, b+1152, b+272, 111688, b+256, 3300720, 1)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto i
B:
	if aX == 0 {
		goto g
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = db
	bJ = Fn10003(m, b+624)
	a = m.M
	if bJ == 0 {
		goto g
	}
	goto f
W:
	k = base.I32_trunc_sat_f64_u(eQ)
	goto X
p:
	di = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dj
	Fn9162(m, b+1056, b+576, 245448, 3300072)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto Z
aa:
	n = base.I32_trunc_sat_f64_u(eT)
	goto ab
q:
	dv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dw
	Fn9162(m, b+1056, b+480, 245368, 3300216)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto ad
ae:
	p = base.I32_trunc_sat_f64_u(eV)
	goto af
r:
	dB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dC
	Fn9162(m, b+1056, b+448, 245536, 3300360)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto ah
ai:
	r = base.I32_trunc_sat_f64_u(eX)
	goto aj
s:
	dH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dI
	Fn9162(m, b+1056, b+416, 245536, 3300504)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto al
am:
	t = base.I32_trunc_sat_f64_u(eZ)
	goto an
t:
	dV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dW
	Fn9162(m, b+1056, b+320, 244736, 3300648)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto ap
aq:
	Fn10017(m, 42, 96824)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	v = base.I32_trunc_sat_f64_u(e1)
	goto D
h:
	eb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ec
	Fn9162(m, b+1056, b+240, 269720, 3300792)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto F
j:
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = er
	Fn9166(m, b+1184, b+112, 128088, b+96, 3301008, 1)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	es = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = et
	aI = 0
	e3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	eu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eu == 7 {
		goto ar
	}
	x = aI
as:
	if x == 0 {
		y = aI
		goto at
	}
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = ck
at:
	if y == 0 {
		goto u
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[12])))
	if int32(uint32(L)>>16) != y {
		goto u
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	aJ = c + cl
	aK = L & 65535
	aL = aK << 3
	ev = int64(*(*uint8)(unsafe.Add(a, uint32(aJ+aK+aL&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ev
	e4 = *(*float64)(unsafe.Add(a, uint32(aJ+aL+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = e4
au:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = 4681778235430666240
	B = b + 976
	goto L
H:
	if W == 0 {
		goto k
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = en
	ci = Fn10003(m, b+128)
	a = m.M
	if ci == 0 {
		goto k
	}
	goto j
ar:
	x = base.I32_trunc_sat_f64_u(e3)
	goto as
u:
	ew = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ex
	Fn9162(m, b+1056, b+80, 245008, 3301080)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto au
I:
	z = base.I32_trunc_sat_f64_u(e5)
	goto J
l:
	eA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eB
	Fn9162(m, b+1056, b+64, 245008, 3301152)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn1611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var a4, b, a5, a6, a7, a8, x, e, f, a9, g, s, ba, y, z, A int32
	var bb, bc, bd, be, B, h, i, bf, j, t, bg, C, D, E, bh, bi int32
	var bj, bk, F, k, l, bl, n, u, bm, G, H, I, bn, bo, J, d int32
	var o, bp, p, v, bq, K, L, N, br, bs, bt, bu, bv, O, q, bw int32
	var r, w, bx, P, Q, R, by, bz, bA, bB, bC, S, bD, bE, bF, bG int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var c, T, U, b5, b6, V, b7, b8, b9, ca, cb, cc, W, X, cd, ce int64
	var cf, cg, Y, Z, ch, ci, aa, cj, ck, cl, cm, cn, co, ab, ac, cp int64
	var cq, cr, cs, ad, ae, ct, cu, af, cv, cw, cx, cy, cz, cA, ag, ah int64
	var cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, ai, aj, ak, al, cL, cM int64
	var am, cN, cO, an, ao, cP, cQ, ap, cR, cS, cT, cU, cV, cW, aq, ar int64
	var cX, cY, cZ, c0, as, c1, c2, c3, c4, at, c5, c6, c7, c8, c9, da int64
	var db, dc, dd, de, df, dg, dh, di, dj, au, av, dk, dl, dm, dn, do int64
	var dp, aw, ax, dq, dr, ds, dt, ay, du, dv, dw, dx, az, dy, dz, dA int64
	var dB, dC, dD, dE, aA, aB, aC, dF, dG, dH, aD, dI, dJ, dK, dL, dM int64
	var dN, dO, dP, dQ, dR, dS, dT, aE, aF, dU, dV, dW, dX, aG, dY, dZ int64
	var d0, d1, d2, d3, d4, d5, d6, d7, aH, aI, d8, d9, aJ, ea, eb, ec int64
	var ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es int64
	var et int64
	var aK, aL, eu, ev, aM, aN, ew, ex, aO, aP, ey, ez, eA, eB, aQ, aR float64
	var aS, aT, eC, eD, aU, aV, eE, aW, aX, eF, eG, aY, aZ, a0, a1, a2 float64
	var a3 float64
	a4 = m.G0
	b = a4 - 3872
	m.G0 = b
	if 33030144 <= uint32(b+1824) {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(a5-(b+1824)) < 131073 {
		goto e
	}
	Fn8678(m, b+1824)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = c
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = T
	U = 4635329916471083008
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = U
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = U
	Fn9906(m, b+1664, b+1344, b+1328)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	if 1 < uint64(V+-1) {
		goto C
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	aL = float64(0)
	if base.F64_gt(aK, aL)|base.F64_lt(aK, aL) == 1 {
		goto f
	}
g:
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = Y
	Z = 4634485491540951040
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = Z
	ch = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = Y
	Fn9906(m, b+1616, b+1232, b+1216)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	if 1 < uint64(aa+-1) {
		goto D
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	aN = float64(0)
	if base.F64_gt(aM, aN)|base.F64_lt(aM, aN) == 1 {
		goto h
	}
i:
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ad
	ae = 4634907704006017024
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ae
	ct = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ad
	Fn9906(m, b+1584, b+1120, b+1104)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	if 1 < uint64(af+-1) {
		goto E
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	aP = float64(0)
	if base.F64_gt(aO, aP)|base.F64_lt(aO, aP) == 1 {
		goto j
	}
k:
	cF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = cG
	J = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	eA = *(*float64)(unsafe.Add(a, uint32(l2)))
	cH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cH == 7 {
		goto F
	}
	o = J
G:
	if o == 0 {
		p = J
		goto H
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(d+o)+6)))
	p = bp
H:
	if p == 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+p<<2&28)+uint32(_consts[13])))
	if int32(uint32(v)>>16) != p {
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d+o)+12))
	K = d + bq
	L = v & 65535
	N = L << 3
	cI = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = cI
	eB = *(*float64)(unsafe.Add(a, uint32(K+N+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = eB
I:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = aj
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ak
	al = 4638707616191610880
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ai
	cL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cL
	Fn9870(m, b+1552, b+992, b+976, b+960)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	if 1 < uint64(am+-1) {
		goto J
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	aR = float64(0)
	if base.F64_gt(aQ, aR)|base.F64_lt(aQ, aR) == 1 {
		goto m
	}
n:
	do = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dp
	Fn10155(m, b+1776, b+608, 267832, 3124680, 1)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aw
	ax = 4638813169307877376
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ax
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ds
	Fn9870(m, b+1488, b+592, b+576, b+560)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	if 1 < uint64(ay+-1) {
		goto K
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	aX = float64(0)
	if base.F64_gt(aW, aX)|base.F64_lt(aW, aX) == 1 {
		goto o
	}
p:
	dD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dE
	Fn10155(m, b+1632, b+464, 267832, 3124824, 1)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	eG = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = eG
	aA = 4638848353679966208
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = aA
	aB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aC
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dG
	Fn9870(m, b+1456, b+448, b+432, b+416)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	if 1 < uint64(aD+-1) {
		goto L
	}
	aY = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	aZ = float64(0)
	if base.F64_gt(aY, aZ)|base.F64_lt(aY, aZ) == 1 {
		goto q
	}
r:
	dS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dT
	Fn10155(m, b+1728, b+320, 267832, 3124968, 1)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	aE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aE
	aF = 4638777984935788544
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aF
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dW
	Fn9870(m, b+1424, b+304, b+288, b+272)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	if 1 < uint64(aG+-1) {
		goto M
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	a1 = float64(0)
	if base.F64_gt(a0, a1)|base.F64_lt(a0, a1) == 1 {
		goto s
	}
t:
	aH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aH
	aI = 4635470653959438336
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = aI
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aH
	Fn9906(m, b+1392, b+176, b+160)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	if 1 < uint64(aJ+-1) {
		goto N
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	a3 = float64(0)
	if base.F64_gt(a2, a3)|base.F64_lt(a2, a3) == 1 {
		goto c
	}
u:
	em = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = en
	Fn10155(m, b+1808, b+48, 227976, 3125184, 1)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = er
	Fn9881(m, b+1360, b+32, b+16)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b))) = et
	Fn10015(m, b)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	m.G0 = b + 3872
	return
f:
	x = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	eu = *(*float64)(unsafe.Add(a, uint32(l2)))
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b9 == 7 {
		goto O
	}
	f = x
P:
	if f == 0 {
		g = x
		goto Q
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(e+f)+6)))
	g = a9
Q:
	if g == 0 {
		goto v
	}
	s = *(*int32)(unsafe.Add(a, uint32(e+g<<2&28)+uint32(_consts[14])))
	if int32(uint32(s)>>16) != g {
		goto v
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e+f)+12))
	y = e + ba
	z = s & 65535
	A = z << 3
	ca = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ca
	ev = *(*float64)(unsafe.Add(a, uint32(y+A+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = ev
R:
	W = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = W
	cd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cg
	Fn9870(m, l0, b+1280, b+1264, b+1248)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
C:
	if V == 0 {
		goto g
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = b8
	a8 = Fn10003(m, b+1312)
	a = m.M
	if a8 == 0 {
		goto g
	}
	goto f
O:
	f = base.I32_trunc_sat_f64_u(eu)
	goto P
v:
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cc
	Fn9162(m, b+1632, b+1296, 277160, 3123960)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto R
h:
	B = 0
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	ew = *(*float64)(unsafe.Add(a, uint32(l2)))
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cl == 7 {
		goto S
	}
	i = B
T:
	if i == 0 {
		j = B
		goto U
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(h+i)+6)))
	j = bf
U:
	if j == 0 {
		goto w
	}
	t = *(*int32)(unsafe.Add(a, uint32(h+j<<2&28)+uint32(_consts[15])))
	if int32(uint32(t)>>16) != j {
		goto w
	}
	bg = *(*int32)(unsafe.Add(a, uint32(h+i)+12))
	C = h + bg
	D = t & 65535
	E = D << 3
	cm = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = cm
	ex = *(*float64)(unsafe.Add(a, uint32(C+E+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = ex
V:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ab
	cp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cs
	Fn9870(m, l0, b+1168, b+1152, b+1136)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto b
D:
	if aa == 0 {
		goto i
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ck
	be = Fn10003(m, b+1200)
	a = m.M
	if be == 0 {
		goto i
	}
	goto h
S:
	i = base.I32_trunc_sat_f64_u(ew)
	goto T
w:
	cn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = co
	Fn9162(m, b+1632, b+1184, 277224, 3124032)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto V
j:
	F = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	ey = *(*float64)(unsafe.Add(a, uint32(l2)))
	cx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cx == 7 {
		goto W
	}
	l = F
X:
	if l == 0 {
		n = F
		goto Y
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(k+l)+6)))
	n = bl
Y:
	if n == 0 {
		goto x
	}
	u = *(*int32)(unsafe.Add(a, uint32(k+n<<2&28)+uint32(_consts[16])))
	if int32(uint32(u)>>16) != n {
		goto x
	}
	bm = *(*int32)(unsafe.Add(a, uint32(k+l)+12))
	G = k + bm
	H = u & 65535
	I = H << 3
	cy = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = cy
	ez = *(*float64)(unsafe.Add(a, uint32(G+I+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = ez
Z:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ag
	cB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cE
	Fn9870(m, l0, b+1056, b+1040, b+1024)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto b
E:
	if af == 0 {
		goto k
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cw
	bk = Fn10003(m, b+1088)
	a = m.M
	if bk == 0 {
		goto k
	}
	goto j
W:
	l = base.I32_trunc_sat_f64_u(ey)
	goto X
x:
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cA
	Fn9162(m, b+1632, b+1072, 277352, 3124104)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto Z
F:
	o = base.I32_trunc_sat_f64_u(eA)
	goto G
l:
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cK
	Fn9162(m, b+1632, b+1008, 267904, 3124176)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto I
m:
	an = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = an
	ao = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ao
	cP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = an
	Fn9906(m, b+1520, b+928, b+912)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	if 1 < uint64(ap+-1) {
		goto aa
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	aT = float64(0)
	if base.F64_gt(aS, aT)|base.F64_lt(aS, aT) == 1 {
		goto y
	}
z:
	as = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(as+-1) {
		goto ab
	}
	aU = *(*float64)(unsafe.Add(a, uint32(l4)))
	aV = float64(0)
	if base.F64_gt(aU, aV)|base.F64_lt(aU, aV) == 1 {
		goto A
	}
d:
	di = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dj
	Fn10155(m, b+1632, b+672, 277424, 3124608, 1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = au
	dk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dn
	Fn9870(m, l0, b+656, b+640, b+624)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto b
J:
	if am == 0 {
		goto n
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cO
	bt = Fn10003(m, b+944)
	a = m.M
	if bt == 0 {
		goto n
	}
	goto m
y:
	O = 0
	eC = *(*float64)(unsafe.Add(a, uint32(l2)))
	cT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cT == 7 {
		goto ac
	}
	q = O
ad:
	if q == 0 {
		r = O
		goto ae
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(d+q)+6)))
	r = bw
ae:
	if r == 0 {
		goto B
	}
	w = *(*int32)(unsafe.Add(a, uint32(d+r<<2&28)+uint32(_consts[17])))
	if int32(uint32(w)>>16) != r {
		goto B
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d+q)+12))
	P = d + bx
	Q = w & 65535
	R = Q << 3
	cU = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = cU
	eD = *(*float64)(unsafe.Add(a, uint32(P+R+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = eD
af:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aq
	cX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c0
	Fn9870(m, l0, b+864, b+848, b+832)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto b
aa:
	if ap == 0 {
		goto z
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cS
	bv = Fn10003(m, b+896)
	a = m.M
	if bv == 0 {
		goto z
	}
	goto y
ac:
	q = base.I32_trunc_sat_f64_u(eC)
	goto ad
B:
	cV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cW
	Fn9162(m, b+1632, b+880, 277384, 3124248)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto af
A:
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c4
	Fn10155(m, b+1776, b+800, 245448, 3124320, 1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d+l1)))
	S = d + bC
	eE = *(*float64)(unsafe.Add(a, uint32(S)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = eE
	at = int64(*(*uint8)(unsafe.Add(a, uint32(S)+944)))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = at
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c5
	Fn10157(m, b+1744, b+784, 275648, 3124392)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c7
	Fn10155(m, b+1712, b+768, 245536, 3124464, 1)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c9
	Fn10157(m, b+1696, b+752, 245552, 3124536)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dd = *(*int64)(unsafe.Add(a, uint32(l2)))
	de = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dc
	Fn9876(m, b+1632, b+736, b+720, b+704, b+688)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto d
ab:
	if as == 0 {
		goto d
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c2
	bA = Fn10003(m, b+816)
	a = m.M
	if bA == 0 {
		goto d
	}
	goto A
o:
	dw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dx
	Fn10155(m, b+1632, b+528, 277456, 3124752, 1)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	eF = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = eF
	az = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = az
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dC
	Fn9870(m, l0, b+512, b+496, b+480)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto b
K:
	if ay == 0 {
		goto p
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dv
	bL = Fn10003(m, b+544)
	a = m.M
	if bL == 0 {
		goto p
	}
	goto o
q:
	dK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dL
	Fn10155(m, b+1728, b+384, 277488, 3124896, 1)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dR
	Fn9870(m, l0, b+368, b+352, b+336)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto b
L:
	if aD == 0 {
		goto r
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dJ
	bQ = Fn10003(m, b+400)
	a = m.M
	if bQ == 0 {
		goto r
	}
	goto q
s:
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d1
	Fn10155(m, b+1680, b+240, 277520, 3125040, 1)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d7
	Fn9870(m, l0, b+224, b+208, b+192)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto b
M:
	if aG == 0 {
		goto t
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dZ
	bV = Fn10003(m, b+256)
	a = m.M
	if bV == 0 {
		goto t
	}
	goto s
c:
	ec = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ed
	Fn10155(m, b+1680, b+128, 277552, 3125112, 1)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = el
	Fn9876(m, l0, b+112, b+96, b+80, b+64)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto b
N:
	if aJ == 0 {
		goto u
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eb
	bZ = Fn10003(m, b+144)
	a = m.M
	if bZ == 0 {
		goto u
	}
	goto c
	goto c
}
func Fn2231(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bh, b, bi, bj, J, c, g, bk, h, w, bl, K, L, N, bm, x int32
	var bn, bo, O, i, bp, j, y, bq, P, Q, R, br, bs, z, bt, bu int32
	var S, k, bv, l, A, bw, T, U, V, bx, by, bz, W, e, bA, n int32
	var B, bB, X, Y, Z, aa, bC, ab, o, bD, p, C, bE, ac, ad, ae int32
	var bF, bG, bH, bI, bJ, af, q, bK, r, D, bL, ag, ah, ai, bM, aj int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, E, bZ, b0, F int32
	var b1, b2, b3, b4, ak, f, b5, s, G, b6, al, am, an, ao, b7, ap int32
	var t, b8, u, H, b9, aq, ar, as, ca, cb int32
	var d, cc, cd, ce, cf, cg, ch, at, ci, au, cj, ck, av, cl, cm, aw int64
	var cn, co, ax, cp, cq, cr, cs, ay, ct, cu, cv, cw, cx, cy, az, cz int64
	var cA, aA, cB, cC, aB, cD, cE, aC, cF, cG, cH, cI, aD, cJ, cK, cL int64
	var cM, cN, cO, cP, v, cQ, cR, cS, cT, cU, cV, cW, cX, cY, aE, cZ int64
	var c0, c1, aF, c2, c3, aG, c4, aH, aI, c5, c6, c7, c8, c9, da, aJ int64
	var db, aK, aL, aM, aN, aO, aP, dc, dd, aQ, de, df, aR, dg, dh, di int64
	var dj, aS, dk, dl, aT, aU, aV, aW, aX, aY, dm, dn, aZ, a0, a1, a2 int64
	var do, dp, dq, dr, a3, ds, dt, a4, du, dv, a5, a6, dw, dx, dy, dz int64
	var dA, dB, a7, a8, dC, dD, a9, dE, dF, dG, dH, dI, dJ, dK, dL, dM int64
	var dN, dO, dP, dQ, ba, dR, dS, bb, dT, dU, dV, bc, dW, dX, dY, dZ int64
	var d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef int64
	var eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, I, et, eu float64
	var ev, ew, bd, be, ex, ey, ez, bf, bg, eA, eB, eC, eD, eE, eF, eG float64
	bh = m.G0
	b = bh - 3488
	m.G0 = b
	if 33030144 <= uint32(b+1408) {
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bi-(b+1408)) < 131073 {
		goto h
	}
	Fn8678(m, b+1408)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
h:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = d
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
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = d
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cd
	J = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	eg = *(*float64)(unsafe.Add(a, uint32(l2)))
	ce = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ce == 7 {
		goto z
	}
	g = J
A:
	if g == 0 {
		h = J
		goto B
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = bk
B:
	if h == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[18])))
	if int32(uint32(w)>>16) != h {
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	K = c + bl
	L = w & 65535
	N = L << 3
	cf = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = cf
	eh = *(*float64)(unsafe.Add(a, uint32(K+N+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = eh
C:
	at = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = at
	ci = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ci
	x = base.I32_wrap_i64(at)
	if x < 6 {
		goto b
	}
	ei = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	if base.B2i32(x == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ei) == 0) != 0 {
		goto b
	}
	if x|128 == 195 {
		goto b
	}
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = au
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ck
	av = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = au
	Fn9293(m, b+1360, b+880, b+864)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
D:
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aw
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = co
	ax = 4682408805349195776
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aw
	Fn9233(m, b+1344, b+848, b+832)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	O = 0
	ej = *(*float64)(unsafe.Add(a, uint32(l2)))
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cp == 7 {
		goto E
	}
	i = O
F:
	if i == 0 {
		j = O
		goto G
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = bp
G:
	if j == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[19])))
	if int32(uint32(y)>>16) != j {
		goto j
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	P = c + bq
	Q = y & 65535
	R = Q << 3
	cq = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = cq
	ek = *(*float64)(unsafe.Add(a, uint32(P+R+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = ek
H:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ay
	ct = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	if cu != 1 {
		goto k
	}
	if ay != 1 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 1
	el = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	em = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = base.F64_add(el, em)
c:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cC
I:
	aB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aB
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cE
	aC = 4682408805349195776
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aB
	Fn9233(m, b+1280, b+736, b+720)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	S = 0
	eo = *(*float64)(unsafe.Add(a, uint32(l2)))
	cF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cF == 7 {
		goto J
	}
	k = S
K:
	if k == 0 {
		l = S
		goto L
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = bv
L:
	if l == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[20])))
	if int32(uint32(A)>>16) != l {
		goto l
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	T = c + bw
	U = A & 65535
	V = U << 3
	cG = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = cG
	ep = *(*float64)(unsafe.Add(a, uint32(T+V+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = ep
M:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aD
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if cK != 1 {
		goto m
	}
	if aD != 1 {
		goto m
	}
	eq = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	er = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	v = 1
	I = base.F64_add(eq, er)
N:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+1400))
	if bz == 0 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = I
	W = 0
	et = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	if cQ == 7 {
		goto P
	}
	e = W
Q:
	if e == 0 {
		n = W
		goto R
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	n = bA
R:
	if n == 0 {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[21])))
	if int32(uint32(B)>>16) != n {
		goto n
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	X = c + bB
	Y = B & 65535
	Z = 3
	aa = Y << (uint(Z) % 32)
	*(*float64)(unsafe.Add(a, uint32(X+aa+B&65528)+8)) = I
	*(*uint8)(unsafe.Add(a, uint32(X+Y+aa&524224))) = uint8(v)
	if uint32(base.I32_wrap_i64(v)) < uint32(Z) {
		goto o
	}
	Fn10056(m, e)
	a = m.M
o:
	ab = 0
	eu = *(*float64)(unsafe.Add(a, uint32(l2)))
	cV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cV == 7 {
		goto S
	}
	o = ab
T:
	if o == 0 {
		p = ab
		goto U
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = bD
U:
	if p == 0 {
		goto p
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[22])))
	if int32(uint32(C)>>16) != p {
		goto p
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	ac = c + bE
	ad = C & 65535
	ae = ad << 3
	cW = int64(*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = cW
	ev = *(*float64)(unsafe.Add(a, uint32(ac+ae+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = ev
V:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aE
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cZ
	if base.I32_wrap_i64(aE) != 72 {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = 1
	ew = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	bG = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ew))))
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = base.F64_convert_i32_u(bG)
X:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	if 1 < uint64(aF+-1) {
		goto Y
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	be = float64(0)
	if base.F64_gt(bd, be)|base.F64_lt(bd, be) == 1 {
		goto q
	}
d:
	ap = 0
	eF = *(*float64)(unsafe.Add(a, uint32(l2)))
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d4 == 7 {
		goto Z
	}
	t = ap
aa:
	if t == 0 {
		u = ap
		goto ab
	}
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = b8
ab:
	if u == 0 {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[23])))
	if int32(uint32(H)>>16) != u {
		goto r
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	aq = c + b9
	ar = H & 65535
	as = ar << 3
	d5 = int64(*(*uint8)(unsafe.Add(a, uint32(aq+ar+as&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = d5
	eG = *(*float64)(unsafe.Add(a, uint32(aq+as+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = eG
ac:
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = d9
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cb == 0 {
		goto ad
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ed
	Fn10004(m, l0, b+16, b)
	a = m.M
ae:
	m.G0 = b + 3488
	return
a:
	return
z:
	g = base.I32_trunc_sat_f64_u(eg)
	goto A
i:
	cg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ch
	Fn9162(m, b+3472, b+896, 466424, 4207272)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto C
b:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cm
	goto D
E:
	i = base.I32_trunc_sat_f64_u(ej)
	goto F
j:
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cs
	Fn9162(m, b+3472, b+816, 466440, 4207344)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto H
k:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cy
	Fn9558(m, b+1312, b+800, b+784)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+1320))
	if z < 6 {
		goto c
	}
	en = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	if base.B2i32(z == 7)&base.B2i32(base.I32_trunc_sat_f64_u(en) == 0) != 0 {
		goto c
	}
	if z|128 == 195 {
		goto c
	}
	az = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = az
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cA
	aA = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = az
	Fn9293(m, b+1296, b+768, b+752)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto I
J:
	k = base.I32_trunc_sat_f64_u(eo)
	goto K
l:
	cH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cI
	Fn9162(m, b+3472, b+704, 466456, 4207416)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto M
m:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cO
	Fn9558(m, b+3472, b+688, b+672)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	es = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	v = cP
	I = es
	goto N
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+1224))
	if E < 6 {
		goto f
	}
	eA = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	if base.B2i32(E == 7)&base.B2i32(base.I32_trunc_sat_f64_u(eA) == 0) != 0 {
		goto f
	}
	if E|128 == 195 {
		goto f
	}
	a5 = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = a5
	a6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = a6
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a6
	Fn9293(m, b+3472, b+240, b+224)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dz
af:
	a7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a7
	a8 = 4663697316467703808
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a7
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dD
	Fn9233(m, b+1184, b+208, b+192)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	F = base.I32_wrap_i64(a9)
	if F == 58 {
		goto s
	}
	if F == 195 {
		goto s
	}
	if F != 67 {
		goto ag
	}
s:
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dH
	Fn9281(m, b+3472, b+176, b+160)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dJ
t:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+1176))
	if b3 != 58 {
		goto ah
	}
	ba = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ba
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dS
	bb = 4689117063229210624
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ba
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dU
	Fn9241(m, b+1152, b+80, b+64, -109034991, b+48, 1)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
ai:
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = d3
	goto d
u:
	du = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dv
	goto e
g:
	a3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = a3
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dt
	a4 = 4682408805349195776
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a3
	Fn9179(m, b+1200, b+432, b+416)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto u
aj:
	Fn10017(m, 42, 96824)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn10017(m, 42, 96824)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	e = base.I32_trunc_sat_f64_u(et)
	goto Q
n:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cU
	Fn9166(m, b+3472, b+656, 312776, b+640, 4207488, 1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto o
S:
	o = base.I32_trunc_sat_f64_u(eu)
	goto T
p:
	cX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cY
	Fn9162(m, b+3472, b+624, 466568, 4207560)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto V
W:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c1
	Fn9872(m, b+1376, b+608)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto X
q:
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aG
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = c4
	if base.I32_wrap_i64(aG) == 0 {
		goto aj
	}
	aH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aH
	aI = 4689117063229210624
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aI
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aH
	Fn8916(m, b+1248, b+576, b+560, -109034991, 4207632)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	af = 0
	ex = *(*float64)(unsafe.Add(a, uint32(l2)))
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c7 == 7 {
		goto ak
	}
	q = af
al:
	if q == 0 {
		r = af
		goto am
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = bK
am:
	if r == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[24])))
	if int32(uint32(D)>>16) != r {
		goto v
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	ag = c + bL
	ah = D & 65535
	ai = ah << 3
	c8 = int64(*(*uint8)(unsafe.Add(a, uint32(ag+ah+ai&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = c8
	ey = *(*float64)(unsafe.Add(a, uint32(ag+ai+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = ey
an:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aJ
	db = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = db
	aj = base.I32_wrap_i64(aJ)
	if aj == 81 {
		goto ao
	}
	if aj != 72 {
		goto ap
	}
	ez = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	bN = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ez))+12))
	if bN == 0 {
		goto aq
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aK
	Fn10157(m, b+1168, b+400, 97264, 6238248)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aM = 4682408805349195776
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aM
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aO
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dd
	Fn9870(m, b+1200, b+384, b+368, b+352)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
ar:
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dh
	goto e
Y:
	if aF == 0 {
		goto d
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c3
	bI = Fn10003(m, b+592)
	a = m.M
	if bI == 0 {
		goto d
	}
	goto q
ak:
	q = base.I32_trunc_sat_f64_u(ex)
	goto al
v:
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = da
	Fn9162(m, b+3472, b+544, 466568, 6238176)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto an
ap:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aZ
	Fn10157(m, b+1136, b+304, 97264, 6328824)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	a1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = a1
	a2 = 4682408805349195776
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a1
	do = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dr
	Fn9870(m, b+1216, b+288, b+272, b+256)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto e
ao:
	di = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dj
	Fn8778(m, b+1008, b+528)
	a = m.M
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if 1 < uint64(aS+-1) {
		goto as
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	bg = float64(0)
	if base.F64_gt(bf, bg)|base.F64_lt(bf, bg) == 1 {
		goto w
	}
	goto g
aq:
	aQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aQ
	de = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = df
	aR = 4682408805349195776
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aQ
	Fn9192(m, b+1200, b+336, b+320)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto ar
w:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aT
	Fn10157(m, b+1168, b+496, 97264, 6238320)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	aV = 4682408805349195776
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aV
	aW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aX
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dn
	Fn9870(m, b+1200, b+480, b+464, b+448)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto u
as:
	if aS == 0 {
		goto g
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dl
	bR = Fn10003(m, b+512)
	a = m.M
	if bR == 0 {
		goto g
	}
	goto w
f:
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dB
	goto af
ag:
	if a9 != 1 {
		goto at
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	if dK == 1 {
		*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 1
		eB = *(*float64)(unsafe.Add(a, uint32(b)+1248))
		eC = *(*float64)(unsafe.Add(a, uint32(b)+1184))
		*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_add(eB, eC)
		goto t
	}
at:
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dO
	Fn9558(m, b+3472, b+144, b+128)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dQ
	goto t
ah:
	ak = 0
	eD = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	if dV == 7 {
		goto au
	}
	f = ak
av:
	if f == 0 {
		s = ak
		goto aw
	}
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	s = b5
aw:
	if s == 0 {
		goto x
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[25])))
	if int32(uint32(G)>>16) != s {
		goto x
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	b6 = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	al = c + b6
	am = G & 65535
	an = 3
	ao = am << (uint(an) % 32)
	eE = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	*(*float64)(unsafe.Add(a, uint32(al+ao+G&65528)+8)) = eE
	*(*uint8)(unsafe.Add(a, uint32(al+am+ao&524224))) = uint8(bc)
	if uint32(base.I32_wrap_i64(bc)) < uint32(an) {
		goto y
	}
	Fn10056(m, f)
	a = m.M
y:
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = d1
	goto ai
au:
	f = base.I32_trunc_sat_f64_u(eD)
	goto av
x:
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dZ
	Fn9166(m, b+3472, b+112, 312776, b+96, 4207704, 1)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto y
Z:
	t = base.I32_trunc_sat_f64_u(eF)
	goto aa
r:
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d7
	Fn9162(m, b+3472, b+32, 312776, 4207776)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto ac
ad:
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ef
	goto ae
}
func Fn2518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var by, b, bz, bA, bB, Z, bC, bD, aa, bE, e, ab, f, bF, g, C int32
	var bG, ac, ad, ae, bH, bI, af, h, bJ, i, D, bK, ag, ah, ai, bL int32
	var bM, c, aj, bN, bO, bP, bQ, bR, bS, ak, j, bT, k, E, bU, al int32
	var am, an, bV, bW, bX, bY, ao, l, bZ, n, F, b0, ap, aq, ar, b1 int32
	var b2, b3, as, o, b4, p, G, b5, at, au, av, b6, b7, aw, q, b8 int32
	var r, H, b9, ax, ay, az, ca, cb, aA, s, cc, t, I, cd, aB, aC int32
	var aD, ce, cf, cg, aE, u, ch, v, J, ci, aF, aG, aH, cj, ck, aI int32
	var w, cl, x, K, cm, aJ, aK, aL, cn, co, aM, y, cp, z, L, cq int32
	var aN, aO, aP, cr, cs, aQ, A, ct, B, N, cu, aR, aS, aT, cv, cw int32
	var cx, cy int32
	var d, cz, cA, aU, cB, cC, cD, cE, cF, cG, cH, cI, O, P, aV, aW int64
	var cJ, cK, cL, cM, cN, cO, aX, aY, cP, cQ, aZ, cR, cS, a0, cT, cU int64
	var a1, a2, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8 int64
	var c9, da, db, dc, a3, a4, dd, de, df, dg, dh, di, dj, dk, dl, dm int64
	var dn, do, dp, dq, Q, R, a5, a6, dr, ds, dt, du, S, dv, dw, dx int64
	var dy, dz, dA, dB, dC, dD, a7, a8, dE, dF, dG, dH, dI, dJ, dK, dL int64
	var dM, dN, dO, dP, dQ, dR, T, U, a9, ba, dS, dT, dU, dV, dW, dX int64
	var bb, bc, dY, dZ, d0, d1, d2, d3, d4, d5, bd, be, d6, d7, bf, bg int64
	var d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, V, W, bh, bi, ei, ej int64
	var ek, el, em, en, eo, ep, X, Y, bj, bk, eq, er, es, et, eu, ev int64
	var bl, bm, ew, ex, ey, ez, eA, eB, eC, eD, bn, bo, eE, eF, bp, bq int64
	var eG, eH, eI, eJ, eK, eL, br int64
	var bs, bt, eM, eN, eO, eP, eQ, bu, bv, eR, eS, bw, bx, eT, eU, eV float64
	var eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8 float64
	by = m.G0
	b = by - 3280
	m.G0 = b
	if 33030144 <= uint32(b+1232) {
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bz-(b+1232)) < 131073 {
		goto d
	}
	Fn8678(m, b+1232)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
d:
	d = 0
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
	cz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cA
	Fn10157(m, b+1216, b+992, 124360, 3942672)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if 1 < uint64(aU+-1) {
		goto t
	}
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	bs = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	bt = float64(0)
	if base.F64_gt(bs, bt)|base.F64_lt(bs, bt) == 1 {
		e = Z
		goto e
	}
	c = Z
b:
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_u(l1)
	aj = c + l1
	aZ = int64(*(*uint8)(unsafe.Add(a, uint32(aj)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aZ
	eQ = *(*float64)(unsafe.Add(a, uint32(aj)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = eQ
	if aZ != 6 {
		goto u
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cS
	Fn8778(m, b+1072, b+768)
	a = m.M
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if 1 < uint64(a0+-1) {
		goto v
	}
	bu = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	bv = float64(0)
	if base.F64_gt(bu, bv)|base.F64_lt(bu, bv) == 1 {
		goto f
	}
g:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a3
	dd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dg
	Fn9870(m, b+1104, b+656, b+640, b+624)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = di
w:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dk
x:
	dl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dm
	ak = 0
	eR = *(*float64)(unsafe.Add(a, uint32(l3)))
	dn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dn == 7 {
		goto y
	}
	j = ak
z:
	if j == 0 {
		k = ak
		goto A
	}
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = bT
A:
	if k == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[26])))
	if int32(uint32(E)>>16) != k {
		goto h
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	al = c + bU
	am = E & 65535
	an = am << 3
	do = int64(*(*uint8)(unsafe.Add(a, uint32(al+am+an&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = do
	eS = *(*float64)(unsafe.Add(a, uint32(al+an+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = eS
B:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = Q
	a5 = 4636103972657037312
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = a5
	a6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = R
	dr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a5
	Fn9870(m, b+1104, b+592, b+576, b+560)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = du
	Fn10157(m, b+1104, b+544, 111736, 3943176)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = S
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dv
	if 1 < uint64(S+-1) {
		goto C
	}
	bw = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	bx = float64(0)
	if base.F64_gt(bw, bx)|base.F64_lt(bw, bx) == 1 {
		goto i
	}
c:
	d0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = d1
	aA = 0
	eZ = *(*float64)(unsafe.Add(a, uint32(l3)))
	d2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if d2 == 7 {
		goto D
	}
	s = aA
E:
	if s == 0 {
		t = aA
		goto F
	}
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = cc
F:
	if t == 0 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[27])))
	if int32(uint32(I)>>16) != t {
		goto j
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	aB = c + cd
	aC = I & 65535
	aD = aC << 3
	d3 = int64(*(*uint8)(unsafe.Add(a, uint32(aB+aC+aD&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d3
	e0 = *(*float64)(unsafe.Add(a, uint32(aB+aD+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = e0
G:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bd
	d6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d7
	Fn10157(m, b+1104, b+304, 130592, 3943608)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bg
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	eb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ea
	Fn9870(m, b+1104, b+288, b+272, b+256)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ec = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ed
	aE = 0
	e1 = *(*float64)(unsafe.Add(a, uint32(l3)))
	ee = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ee == 7 {
		goto H
	}
	u = aE
I:
	if u == 0 {
		v = aE
		goto J
	}
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = ch
J:
	if v == 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[28])))
	if int32(uint32(J)>>16) != v {
		goto k
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	aF = c + ci
	aG = J & 65535
	aH = aG << 3
	ef = int64(*(*uint8)(unsafe.Add(a, uint32(aF+aG+aH&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ef
	e2 = *(*float64)(unsafe.Add(a, uint32(aF+aH+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = e2
K:
	V = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = V
	bh = 4636244710145392640
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bh
	bi = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = W
	ei = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bh
	Fn9870(m, b+1104, b+224, b+208, b+192)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	ek = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = el
	aI = 0
	e3 = *(*float64)(unsafe.Add(a, uint32(l3)))
	em = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if em == 7 {
		goto L
	}
	w = aI
M:
	if w == 0 {
		x = aI
		goto N
	}
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = cl
N:
	if x == 0 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[29])))
	if int32(uint32(K)>>16) != x {
		goto l
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	aJ = c + cm
	aK = K & 65535
	aL = aK << 3
	en = int64(*(*uint8)(unsafe.Add(a, uint32(aJ+aK+aL&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = en
	e4 = *(*float64)(unsafe.Add(a, uint32(aJ+aL+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = e4
O:
	X = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = X
	bj = 4633359591634108416
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bj
	bk = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Y
	eq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bj
	Fn9870(m, b+1104, b+160, b+144, b+128)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	aM = 0
	e5 = *(*float64)(unsafe.Add(a, uint32(l3)))
	es = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if es == 7 {
		goto P
	}
	y = aM
Q:
	if y == 0 {
		z = aM
		goto R
	}
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = cp
R:
	if z == 0 {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[30])))
	if int32(uint32(L)>>16) != z {
		goto m
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	aN = c + cq
	aO = L & 65535
	aP = aO << 3
	et = int64(*(*uint8)(unsafe.Add(a, uint32(aN+aO+aP&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = et
	e6 = *(*float64)(unsafe.Add(a, uint32(aN+aP+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = e6
S:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bl
	ew = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ex
	Fn9881(m, b+1104, b+96, b+80)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ez
	aQ = 0
	e7 = *(*float64)(unsafe.Add(a, uint32(l3)))
	eA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eA == 7 {
		goto T
	}
	A = aQ
U:
	if A == 0 {
		B = aQ
		goto V
	}
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = ct
V:
	if B == 0 {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[31])))
	if int32(uint32(N)>>16) != B {
		goto n
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	aR = c + cu
	aS = N & 65535
	aT = aS << 3
	eB = int64(*(*uint8)(unsafe.Add(a, uint32(aR+aS+aT&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = eB
	e8 = *(*float64)(unsafe.Add(a, uint32(aR+aT+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = e8
W:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bn
	eE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eF
	Fn10157(m, b+1104, b+48, 3152, 3943968)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bq
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	eJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eI
	Fn9870(m, b+1104, b+32, b+16, b)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cy == 0 {
		goto X
	}
	eK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eL
Y:
	m.G0 = b + 3280
	return
a:
	return
e:
	cD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cE
	ab = 0
	eM = *(*float64)(unsafe.Add(a, uint32(l3)))
	cF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cF == 7 {
		goto Z
	}
	f = ab
aa:
	if f == 0 {
		g = ab
		goto ab
	}
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(e+f)+6)))
	g = bF
ab:
	if g == 0 {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(e+g<<2&28)+uint32(_consts[32])))
	if int32(uint32(C)>>16) != g {
		goto o
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e+f)+12))
	ac = e + bG
	ad = C & 65535
	ae = ad << 3
	cG = int64(*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cG
	eN = *(*float64)(unsafe.Add(a, uint32(ac+ae+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = eN
ac:
	O = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = O
	aV = 4683282367337463808
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aV
	aW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = P
	cJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aV
	Fn9870(m, b+1104, b+944, b+928, b+912)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	af = 0
	eO = *(*float64)(unsafe.Add(a, uint32(l3)))
	cL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cL == 7 {
		goto ad
	}
	h = af
ae:
	if h == 0 {
		i = af
		goto af
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(e+h)+6)))
	i = bJ
af:
	if i == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(e+i<<2&28)+uint32(_consts[33])))
	if int32(uint32(D)>>16) != i {
		goto p
	}
	bK = *(*int32)(unsafe.Add(a, uint32(e+h)+12))
	ag = e + bK
	ah = D & 65535
	ai = ah << 3
	cM = int64(*(*uint8)(unsafe.Add(a, uint32(ag+ah+ai&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cM
	eP = *(*float64)(unsafe.Add(a, uint32(ag+ai+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = eP
ag:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aX
	cP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cQ
	Fn9881(m, b+1104, b+880, b+864)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	c = e
	goto b
t:
	if aU == 0 {
		bC = *(*int32)(unsafe.Add(a, _consts[0]))
		c = bC
		goto b
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cC
	bD = 0
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	bE = Fn10003(m, b+976)
	a = m.M
	if bE == bD {
		c = aa
		goto b
	}
	e = aa
	goto e
Z:
	f = base.I32_trunc_sat_f64_u(eM)
	goto aa
o:
	cH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cI
	Fn9162(m, b+1104, b+960, 444072, 3942744)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto ac
ad:
	h = base.I32_trunc_sat_f64_u(eO)
	goto ae
p:
	cN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cO
	Fn9162(m, b+1104, b+896, 444040, 3942816)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto ag
u:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c4
	Fn10157(m, b+1120, b+848, 96720, 6224280)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dc
	Fn9876(m, b+1184, b+832, b+816, b+800, b+784)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto x
f:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = a1
	Fn10157(m, b+1136, b+736, 96720, 3943032)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c2
	Fn9876(m, b+1168, b+720, b+704, b+688, b+672)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto w
v:
	if a0 == 0 {
		goto g
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cU
	bN = Fn10003(m, b+752)
	a = m.M
	if bN == 0 {
		goto g
	}
	goto f
y:
	j = base.I32_trunc_sat_f64_u(eR)
	goto z
h:
	dp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dq
	Fn9162(m, b+1104, b+608, 444056, 3943104)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto B
i:
	dy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dz
	ao = 0
	eT = *(*float64)(unsafe.Add(a, uint32(l3)))
	dA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dA == 7 {
		goto ah
	}
	l = ao
ai:
	if l == 0 {
		n = ao
		goto aj
	}
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = bZ
aj:
	if n == 0 {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[34])))
	if int32(uint32(F)>>16) != n {
		goto q
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	ap = c + b0
	aq = F & 65535
	ar = aq << 3
	dB = int64(*(*uint8)(unsafe.Add(a, uint32(ap+aq+ar&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dB
	eU = *(*float64)(unsafe.Add(a, uint32(ap+ar+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = eU
ak:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = a7
	dE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dF
	Fn10157(m, b+1152, b+496, 111736, 3943320)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dI
	Fn9870(m, b+1104, b+480, b+464, b+448)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dN
	as = 0
	eV = *(*float64)(unsafe.Add(a, uint32(l3)))
	dO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dO == 7 {
		goto al
	}
	o = as
am:
	if o == 0 {
		p = as
		goto an
	}
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = b4
an:
	if p == 0 {
		goto r
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[35])))
	if int32(uint32(G)>>16) != p {
		goto r
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	at = c + b5
	au = G & 65535
	av = au << 3
	dP = int64(*(*uint8)(unsafe.Add(a, uint32(at+au+av&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dP
	eW = *(*float64)(unsafe.Add(a, uint32(at+av+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = eW
ao:
	T = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = T
	a9 = 4633359591634108416
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = a9
	ba = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = U
	dS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a9
	Fn9870(m, b+1104, b+416, b+400, b+384)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aw = 0
	eX = *(*float64)(unsafe.Add(a, uint32(l3)))
	dU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dU == 7 {
		goto ap
	}
	q = aw
aq:
	if q == 0 {
		r = aw
		goto ar
	}
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = b8
ar:
	if r == 0 {
		goto s
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[36])))
	if int32(uint32(H)>>16) != r {
		goto s
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	ax = c + b9
	ay = H & 65535
	az = ay << 3
	dV = int64(*(*uint8)(unsafe.Add(a, uint32(ax+ay+az&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dV
	eY = *(*float64)(unsafe.Add(a, uint32(ax+az+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = eY
as:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bb
	dY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dZ
	Fn9881(m, b+1104, b+352, b+336)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto c
C:
	if S == 0 {
		goto c
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dx
	bY = Fn10003(m, b+528)
	a = m.M
	if bY == 0 {
		goto c
	}
	goto i
ah:
	l = base.I32_trunc_sat_f64_u(eT)
	goto ai
q:
	dC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dD
	Fn9162(m, b+1104, b+512, 443768, 3943248)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto ak
al:
	o = base.I32_trunc_sat_f64_u(eV)
	goto am
r:
	dQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dR
	Fn9162(m, b+1104, b+432, 444056, 3943392)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto ao
ap:
	q = base.I32_trunc_sat_f64_u(eX)
	goto aq
s:
	dW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dX
	Fn9162(m, b+1104, b+368, 444040, 3943464)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto as
D:
	s = base.I32_trunc_sat_f64_u(eZ)
	goto E
j:
	d4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d5
	Fn9162(m, b+1104, b+320, 443768, 3943536)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto G
H:
	u = base.I32_trunc_sat_f64_u(e1)
	goto I
k:
	eg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eh
	Fn9162(m, b+1104, b+240, 444056, 3943680)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto K
L:
	w = base.I32_trunc_sat_f64_u(e3)
	goto M
l:
	eo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ep
	Fn9162(m, b+1104, b+176, 444056, 3943752)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto O
P:
	y = base.I32_trunc_sat_f64_u(e5)
	goto Q
m:
	eu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ev
	Fn9162(m, b+1104, b+112, 444040, 3943824)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto S
T:
	A = base.I32_trunc_sat_f64_u(e7)
	goto U
n:
	eC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eD
	Fn9162(m, b+1104, b+64, 443768, 3943896)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto W
X:
	br = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = br
	*(*int64)(unsafe.Add(a, uint32(l0))) = br
	goto Y
}
func Fn2588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a0, b, a1, a2, a3, D, a4, a5, a6, a7, a8, E, a9, ba, bb, bc int32
	var n, o, F, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, d, G, v int32
	var e, H, bn, bo, I, bp, w, bq, br, bs, J, K, bt, bu, L, p int32
	var bv, q, x, bw, N, O, P, bx, by, bz, bA, bB, bC, bD, bE, bF int32
	var bG, bH, bI, Q, bJ, y, z, R, A, f, S, bK, bL, T, bM, bN int32
	var bO, bP, U, V, bQ, bR, bS, k, r, bT, bU, bV, bW, bX, l, s int32
	var bY, bZ, b0, t, b1, b2, W, b3, b4, b5, b6, b7 int32
	var c, b8, b9, ca, cb, u, cc, cd, ce, cf, cg, ch, ci, X, Y, Z int64
	var aa, cj, ck, cl, cm, ab, ac, cn, co, cp, cq, cr, cs, ad, ct, cu int64
	var cv, cw, cx, cy, cz, ae, af, cA, cB, cC, cD, cE, cF, cG, cH, cI int64
	var cJ, cK, cL, cM, cN, cO, cP, ag, ah, ai, aj, cQ, cR, ak, al, g int64
	var cS, cT, h, am, an, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4 int64
	var B, C, c5, c6, c7, c8, c9, da, db, dc, ao, dd, de, df, ap, aq int64
	var dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ar, as, ds, dt int64
	var du, dv, dw, dx, at, au, av, aw, ax, dy, ay, az, dz, dA, aA, aB int64
	var i, dB, dC, dD, dE, j, aC, aD, dF, dG, dH, dI, dJ, aE, aF, aG int64
	var dK, aH, dL, dM, dN, aI, aJ, dO, dP, dQ, dR, dS, dT, aK, aL, aM int64
	var aN, dU, dV, aO, aP, dW, aQ, dX, dY, dZ, aR, aS, d0, d1, d2, d3 int64
	var d4, d5, aT, aU, d6, d7, d8, d9, aV, ea, eb, ec, ed, ee, ef, eg int64
	var eh, ei int64
	var ej, ek, el, aW, aX, em, en, eo, ep, eq, er, aY, aZ, es float64
	a0 = m.G0
	b = a0 - 3408
	m.G0 = b
	if 33030144 <= uint32(b+1360) {
		goto n
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(a1-(b+1360)) < 131073 {
		goto n
	}
	Fn8678(m, b+1360)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
n:
	c = 0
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
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cb
	Fn10157(m, b+1328, b+1008, 677776, 6046296)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = u
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cc
	if u == 0 {
		goto o
	}
	ej = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	D = base.I32_trunc_sat_f64_u(ej)
	if u != 7 {
		goto q
	}
	if D == 0 {
		goto o
	}
q:
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ce
	Fn10157(m, b+1296, b+992, 268120, 6046368)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cg
	Fn10157(m, b+1280, b+976, 143416, 6046440)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ci
	Fn9921(m, b+1264, b+960)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	X = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = X
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = Y
	Z = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = Z
	aa = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = Z
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ck
	Fn8869(m, b+1248, b+944, b+928, b+912)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if base.I32_wrap_i64(u) != 72 {
		goto r
	}
	a8 = 0
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	a9 = *(*int32)(unsafe.Add(a, uint32(E+D)+12))
	if a9 == a8 {
		goto s
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cm
	Fn10157(m, b+1200, b+832, 111680, 6046512)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ab
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cq
	Fn9870(m, b+1216, b+816, b+800, b+784)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
t:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cz
u:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+1352))
	if bg == 0 {
		goto v
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cJ
	Fn9166(m, b+1120, b+720, 677776, b+704, 6046584, 1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cN
	Fn10157(m, b+1344, b+688, 268120, 6046656)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cP
	Fn10157(m, b+1120, b+672, 143416, 6046728)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ag
	Fn9920(m, b+1312, b+656)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ai
	aj = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1320)))
	if aj == 72 {
		goto w
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cR
	Fn9115(m, b+1120, b+640)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ak
	Fn10116(m, b+624)
	a = m.M
w:
	bm = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	ek = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	G = base.I32_trunc_sat_f64_u(ek)
	v = d + G
	e = bm
x:
	if aj != 72 {
		goto y
	}
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if H <= e {
		goto b
	}
	if uint32(H) <= uint32(e) {
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(bn) <= uint32(e) {
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(v)+4))
	g = *(*int64)(unsafe.Add(a, uint32(d+bo+e<<3)))
	if g == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(g) {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = g
d:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aP
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dW
	if base.I32_wrap_i64(aP) != 0 {
		goto A
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(G)
	aQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aQ
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dX
	Fn9424(m, b+1120, b+128, e)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dZ
A:
	l = b + 1248
	s = e + 1
e:
	aR = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aR
	d0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d1
	Fn10157(m, b+1120, b+112, 694432, 6046800)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d5
	Fn10157(m, b+1120, b+96, 183536, 6046872)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aT
	Fn10157(m, b+1120, b+80, 111736, 6046944)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = d7
	Fn9120(m, b+1120, 2)
	a = m.M
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = d9
	es = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	t = d + base.I32_trunc_sat_f64_u(es)
	b1 = 195
	*(*uint8)(unsafe.Add(a, uint32(t)+16)) = uint8(b1)
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = 4695867102551080960
	b2 = 1
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(b2)
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[37])))
	if W != 0 {
		goto B
	}
	b3 = Fn10115(m, 887088)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(b3)
	aV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ec
	Fn9394(m, b+1120, b+64, 2601168, b+48)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
C:
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b))) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ei
	Fn9901(m, b+1120, b+32, b+16, b)
	a = m.M
	b5 = m.ExcPending
	if b5 == 0 {
		e = s
		goto x
	}
a:
	return
o:
	Fn10017(m, 42, 97192)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ae
	Fn10157(m, b+1168, b+896, 111680, 6321912)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cF
	Fn9870(m, b+1232, b+880, b+864, b+848)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto u
s:
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	n = Fn10049(m, bc, 72)
	a = m.M
	o = E + n
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = n + 16
	F = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = F
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cs
	Fn10109(m, n, F, b+768)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(n)
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ad
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cv
	Fn9301(m, b+1120, b+752, b+736)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cx
	goto t
v:
	Fn10017(m, 42, 96824)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = aO
	goto d
b:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	if cW != 0 {
		goto D
	}
	em = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	if base.I32_trunc_sat_f64_u(em) == 0 {
		goto E
	}
D:
	Fn10117(m)
	a = m.M
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cY
	Fn9116(m, b+1120, b+576)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
E:
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = c0
	L = 0
	en = *(*float64)(unsafe.Add(a, uint32(l1)))
	c1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if c1 == 7 {
		goto F
	}
	p = L
G:
	if p == 0 {
		q = L
		goto H
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(d+p)+6)))
	q = bv
H:
	if q == 0 {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(d+q<<2&28)+uint32(_consts[39])))
	if int32(uint32(x)>>16) != q {
		goto p
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d+p)+12))
	N = d + bw
	O = x & 65535
	P = O << 3
	c2 = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = c2
	eo = *(*float64)(unsafe.Add(a, uint32(N+P+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = eo
I:
	B = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = C
	c5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = da
	Fn9876(m, b+1120, b+544, b+528, b+512, b+496)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dc
	Fn10157(m, b+1120, b+480, 677776, 6047088)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ao
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dd
	if base.I32_wrap_i64(ao) != 72 {
		goto J
	}
	ep = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	bA = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(ep))+12))
	if bA == 0 {
		goto K
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = df
	Fn10157(m, b+1120, b+416, 212544, 6047160)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ap
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dh
	Fn9881(m, b+1120, b+400, b+384)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dj
L:
	do = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dp
M:
	dw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dx
	Fn10157(m, b+1120, b+352, 268120, 6047232)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = at
	Fn10157(m, b+1120, b+336, 143416, 6047304)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = av
	Fn9920(m, b+1120, b+320)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ax
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dy
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ay
	Q = 0
	az = ax & 4294967295
	if az == 72 {
		y = Q
		goto N
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dA
	Fn9115(m, b+1120, b+304)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aA
	Fn10116(m, b+288)
	a = m.M
	eq = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	y = base.I32_trunc_sat_f64_u(eq)
N:
	z = d + y
	er = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	R = base.I32_trunc_sat_f64_u(er)
	A = d + R
	f = Q
O:
	if az != 72 {
		goto P
	}
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if S <= f {
		goto f
	}
	if uint32(S) <= uint32(f) {
		goto g
	}
	bK = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(bK) <= uint32(f) {
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, uint32(A)+4))
	i = *(*int64)(unsafe.Add(a, uint32(d+bL+f<<3)))
	if i == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(i) {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = i
h:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aG
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dK
	if base.I32_wrap_i64(aG) != 0 {
		goto R
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(R)
	aH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aH
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dL
	Fn9424(m, b+1120, b+224, f)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dN
R:
	k = b + 1248
	r = f + 1
i:
	aI = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aI
	dO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dP
	Fn10157(m, b+1120, b+208, 694432, 6047376)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dT
	Fn10157(m, b+1120, b+192, 183536, 6047448)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aK
	Fn10157(m, b+1120, b+176, 111736, 6047520)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aN
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aM
	Fn9905(m, b+1120, b+160, b+144)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	f = r
	goto O
y:
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cT
	Fn9207(m, b+1184, b+608)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	el = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	w = d + base.I32_trunc_sat_f64_u(el)
	bq = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(bq) < 3 {
		goto j
	}
	br = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(br) <= 2 {
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(w)+4))
	h = *(*int64)(unsafe.Add(a, uint32(d+bs)+16))
	if h == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(h) {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = h
k:
	an = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if 1 < uint64(an+-1) {
		goto T
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	aX = float64(0)
	if base.F64_gt(aW, aX)|base.F64_lt(aW, aX) != 1 {
		l = b + 1184
		s = e
		goto e
	}
	goto b
z:
	if g&4398046511104 != 0 {
		I = b + 1120
		*(*int64)(unsafe.Add(a, uint32(I)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto d
j:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = am
	goto k
S:
	if h&4398046511104 != 0 {
		J = b + 1072
		*(*int64)(unsafe.Add(a, uint32(J)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(J))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto k
T:
	K = b + 1184
	if an == 0 {
		l = K
		s = e
		goto e
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cV
	bt = Fn10003(m, b+592)
	a = m.M
	if bt == 0 {
		l = K
		s = e
		goto e
	}
	goto b
F:
	p = base.I32_trunc_sat_f64_u(en)
	goto G
p:
	c3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c4
	Fn9162(m, b+1120, b+560, 872176, 6047016)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto I
J:
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dr
	Fn10157(m, b+1120, b+464, 212544, 6321984)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ar
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dt
	Fn9881(m, b+1120, b+448, b+432)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dv
	goto M
K:
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dl
	Fn8734(m, b+1120, b+368)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dn
	goto L
g:
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = aF
	goto h
f:
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	if dH != 0 {
		goto U
	}
	if y == 0 {
		goto V
	}
U:
	Fn10117(m)
	a = m.M
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dJ
	Fn9116(m, b+1120, b+240)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
V:
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aE
	*(*int64)(unsafe.Add(a, uint32(l0))) = aE
	m.G0 = b + 3408
	return
P:
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dC
	Fn9207(m, b+1120, b+272)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dE
	bN = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(bN) < 3 {
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(bO) <= 2 {
		goto l
	}
	bP = *(*int32)(unsafe.Add(a, uint32(z)+4))
	j = *(*int64)(unsafe.Add(a, uint32(d+bP)+16))
	if j == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(j) {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = j
m:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	if 1 < uint64(aD+-1) {
		goto X
	}
	aY = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	aZ = float64(0)
	if base.F64_gt(aY, aZ)|base.F64_lt(aY, aZ) != 1 {
		k = b + 1184
		r = f
		goto i
	}
	goto f
Q:
	if i&4398046511104 != 0 {
		T = b + 1120
		*(*int64)(unsafe.Add(a, uint32(T)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(T))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto h
l:
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aC
	goto m
W:
	if j&4398046511104 != 0 {
		U = b + 1024
		*(*int64)(unsafe.Add(a, uint32(U)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(U))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto m
X:
	V = b + 1184
	if aD == 0 {
		k = V
		r = f
		goto i
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dG
	bQ = Fn10003(m, b+256)
	a = m.M
	if bQ == 0 {
		k = V
		r = f
		goto i
	}
	goto f
B:
	*(*uint16)(unsafe.Add(a, uint32(t)+6)) = uint16(W)
	goto C
}
func Fn3545(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bJ, b, bK, bL, af, c, d, bM, e, H, bN, ag, ah, ai, bO, bP int32
	var aj, f, bQ, g, I, bR, ak, al, am, bS, bT, an, h, bU, i, J int32
	var bV, ao, ap, aq, bW, bX, ar, j, bY, k, K, bZ, as, at, au, b0 int32
	var b1, av, l, b2, n, L, b3, aw, ax, ay, b4, b5, b6, az, o, b7 int32
	var p, N, b8, aA, aB, aC, b9, ca, cb, cc, cd, aD, q, ce, r, O int32
	var cf, aE, aF, aG, cg, ch, aH, s, ci, t, P, cj, aI, aJ, aK, ck int32
	var cl, aL, u, cm, v, Q, cn, aM, aN, aO, co, cp, cq, cr, cs, aP int32
	var w, ct, x, R, cu, aQ, aR, aS, cv, cw, aT, y, cx, z, S, cy int32
	var aU, aV, aW, cz, cA, aX, A, cB, B, T, cC, aY, aZ, a0, cD, cE int32
	var a1, C, cF, D, U, cG, a2, a3, a4, cH, cI, cJ, a5, E, cK, F int32
	var V, cL, a6, a7, a8, cM, cN, cO int32
	var G, cP, cQ, cR, cS, cT, cU, W, X, a9, ba, cV, cW, cX, cY, cZ int64
	var c0, bb, bc, c1, c2, c3, c4, c5, c6, c7, c8, Y, Z, bd, be, c9 int64
	var da, db, dc, dd, de, bf, bg, df, dg, dh, di, dj, dk, dl, dm, dn int64
	var do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, bh int64
	var bi, dD, dE, bj, bk, dF, dG, dH, dI, dJ, dK, bl, dL, dM, dN, dO int64
	var dP, dQ, dR, dS, aa, ab, bm, bn, dT, dU, dV, dW, dX, dY, bo, bp int64
	var dZ, d0, d1, d2, d3, d4, d5, d6, bq, br, d7, d8, d9, ea, eb, ec int64
	var ed, ee, ef, eg, ac, eh, ei, ej, ek, el, em, en, bs, bt, eo, ep int64
	var eq, er, es, et, eu, ev, ad, ae, bu, bv, ew, ex, ey, ez, eA, eB int64
	var bw, bx, eC, eD, eE, eF, eG, eH, by, bz, eI, eJ, bA, bB, eK, eL int64
	var eM, eN, eO, eP, eQ, eR, bC, bD, eS, eT, eU, eV, bE int64
	var eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, bF, bG, e8, e9 float64
	var fa, fb, fc, fd, bH, bI, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn float64
	bJ = m.G0
	b = bJ - 3136
	m.G0 = b
	if 33030144 <= uint32(b+1088) {
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bK-(b+1088)) < 131073 {
		goto d
	}
	Fn8678(m, b+1088)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
d:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = G
	cP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cQ
	af = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	eW = *(*float64)(unsafe.Add(a, uint32(l2)))
	cR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cR == 7 {
		goto u
	}
	d = af
v:
	if d == 0 {
		e = af
		goto w
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = bM
w:
	if e == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[40])))
	if int32(uint32(H)>>16) != e {
		goto e
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	ag = c + bN
	ah = H & 65535
	ai = ah << 3
	cS = int64(*(*uint8)(unsafe.Add(a, uint32(ag+ah+ai&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cS
	eX = *(*float64)(unsafe.Add(a, uint32(ag+ai+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = eX
x:
	W = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = W
	a9 = 4687804933540413440
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = a9
	ba = 195
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = X
	cV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = a9
	Fn9870(m, b+992, b+896, b+880, b+864)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aj = 0
	eY = *(*float64)(unsafe.Add(a, uint32(l2)))
	cX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cX == 7 {
		goto y
	}
	f = aj
z:
	if f == 0 {
		g = aj
		goto A
	}
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = bQ
A:
	if g == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[41])))
	if int32(uint32(I)>>16) != g {
		goto f
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	ak = c + bR
	al = I & 65535
	am = al << 3
	cY = int64(*(*uint8)(unsafe.Add(a, uint32(ak+al+am&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cY
	eZ = *(*float64)(unsafe.Add(a, uint32(ak+am+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = eZ
B:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bb
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c2
	Fn9881(m, b+992, b+832, b+816)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c4
	an = 0
	e0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c5 == 7 {
		goto C
	}
	h = an
D:
	if h == 0 {
		i = an
		goto E
	}
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = bU
E:
	if i == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[42])))
	if int32(uint32(J)>>16) != i {
		goto g
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	ao = c + bV
	ap = J & 65535
	aq = ap << 3
	c6 = int64(*(*uint8)(unsafe.Add(a, uint32(ao+ap+aq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c6
	e1 = *(*float64)(unsafe.Add(a, uint32(ao+aq+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = e1
F:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = Y
	bd = 4681438486337683456
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bd
	be = 195
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = Z
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bd
	Fn9870(m, b+992, b+784, b+768, b+752)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	ar = 0
	e2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	db = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if db == 7 {
		goto G
	}
	j = ar
H:
	if j == 0 {
		k = ar
		goto I
	}
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = bY
I:
	if k == 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[43])))
	if int32(uint32(K)>>16) != k {
		goto h
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	as = c + bZ
	at = K & 65535
	au = at << 3
	dc = int64(*(*uint8)(unsafe.Add(a, uint32(as+at+au&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dc
	e3 = *(*float64)(unsafe.Add(a, uint32(as+au+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = e3
J:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bf
	df = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dg
	Fn9881(m, b+992, b+720, b+704)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = di
	av = 0
	e4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	dj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dj == 7 {
		goto K
	}
	l = av
L:
	if l == 0 {
		n = av
		goto M
	}
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = b2
M:
	if n == 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[44])))
	if int32(uint32(L)>>16) != n {
		goto i
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	aw = c + b3
	ax = L & 65535
	ay = ax << 3
	dk = int64(*(*uint8)(unsafe.Add(a, uint32(aw+ax+ay&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dk
	e5 = *(*float64)(unsafe.Add(a, uint32(aw+ay+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = e5
N:
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dq
	Fn10157(m, b+1024, b+672, 111736, 3926976)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	du = *(*int64)(unsafe.Add(a, uint32(l2)))
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dt
	Fn9870(m, b+992, b+656, b+640, b+624)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dy
	az = 0
	e6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	dz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dz == 7 {
		goto O
	}
	o = az
P:
	if o == 0 {
		p = az
		goto Q
	}
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = b7
Q:
	if p == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[45])))
	if int32(uint32(N)>>16) != p {
		goto j
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	aA = c + b8
	aB = N & 65535
	aC = aB << 3
	dA = int64(*(*uint8)(unsafe.Add(a, uint32(aA+aB+aC&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dA
	e7 = *(*float64)(unsafe.Add(a, uint32(aA+aC+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = e7
R:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bh
	dD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dE
	Fn10157(m, b+992, b+592, 127936, 3927120)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bk
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dH
	Fn9870(m, b+992, b+576, b+560, b+544)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dK
	Fn10157(m, b+1072, b+528, 157488, 3927192)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if 1 < uint64(bl+-1) {
		goto S
	}
	bF = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	bG = float64(0)
	if base.F64_gt(bF, bG)|base.F64_lt(bF, bG) == 1 {
		goto k
	}
b:
	ef = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eg
	Fn10157(m, b+992, b+304, 157584, 3927552)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ac
	eh = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = eh
	if 1 < uint64(ac+-1) {
		goto T
	}
	bH = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	bI = float64(0)
	if base.F64_gt(bH, bI)|base.F64_lt(bH, bI) == 1 {
		goto l
	}
c:
	a5 = 0
	fm = *(*float64)(unsafe.Add(a, uint32(l2)))
	eO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eO == 7 {
		goto U
	}
	E = a5
V:
	if E == 0 {
		F = a5
		goto W
	}
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(c+E)+6)))
	F = cK
W:
	if F == 0 {
		goto m
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+F<<2&28)+uint32(_consts[46])))
	if int32(uint32(V)>>16) != F {
		goto m
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c+E)+12))
	a6 = c + cL
	a7 = V & 65535
	a8 = a7 << 3
	eP = int64(*(*uint8)(unsafe.Add(a, uint32(a6+a7+a8&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = eP
	fn = *(*float64)(unsafe.Add(a, uint32(a6+a8+V&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = fn
X:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bC
	eS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eT
	Fn9881(m, b+992, b+16, b)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cO == 0 {
		goto Y
	}
	eU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eV
Z:
	m.G0 = b + 3136
	return
a:
	return
u:
	d = base.I32_trunc_sat_f64_u(eW)
	goto v
e:
	cT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cU
	Fn9162(m, b+992, b+912, 444072, 3926616)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto x
y:
	f = base.I32_trunc_sat_f64_u(eY)
	goto z
f:
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c0
	Fn9162(m, b+992, b+848, 444040, 3926688)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto B
C:
	h = base.I32_trunc_sat_f64_u(e0)
	goto D
g:
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c8
	Fn9162(m, b+992, b+800, 444072, 3926760)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto F
G:
	j = base.I32_trunc_sat_f64_u(e2)
	goto H
h:
	dd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = de
	Fn9162(m, b+992, b+736, 444040, 3926832)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto J
K:
	l = base.I32_trunc_sat_f64_u(e4)
	goto L
i:
	dl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dm
	Fn9162(m, b+992, b+688, 443768, 3926904)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto N
O:
	o = base.I32_trunc_sat_f64_u(e6)
	goto P
j:
	dB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dC
	Fn9162(m, b+992, b+608, 443768, 3927048)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto R
k:
	dN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dO
	aD = 0
	e8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	dP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dP == 7 {
		goto aa
	}
	q = aD
ab:
	if q == 0 {
		r = aD
		goto ac
	}
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = ce
ac:
	if r == 0 {
		goto n
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[47])))
	if int32(uint32(O)>>16) != r {
		goto n
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	aE = c + cf
	aF = O & 65535
	aG = aF << 3
	dQ = int64(*(*uint8)(unsafe.Add(a, uint32(aE+aF+aG&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dQ
	e9 = *(*float64)(unsafe.Add(a, uint32(aE+aG+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = e9
ad:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aa
	bm = 4633359591634108416
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bm
	bn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ab
	dT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bm
	Fn9870(m, b+992, b+480, b+464, b+448)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	aH = 0
	fa = *(*float64)(unsafe.Add(a, uint32(l2)))
	dV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dV == 7 {
		goto ae
	}
	s = aH
af:
	if s == 0 {
		t = aH
		goto ag
	}
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = ci
ag:
	if t == 0 {
		goto o
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[48])))
	if int32(uint32(P)>>16) != t {
		goto o
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	aI = c + cj
	aJ = P & 65535
	aK = aJ << 3
	dW = int64(*(*uint8)(unsafe.Add(a, uint32(aI+aJ+aK&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dW
	fb = *(*float64)(unsafe.Add(a, uint32(aI+aK+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = fb
ah:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bo
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d0
	Fn9881(m, b+992, b+416, b+400)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = d2
	aL = 0
	fc = *(*float64)(unsafe.Add(a, uint32(l2)))
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d3 == 7 {
		goto ai
	}
	u = aL
aj:
	if u == 0 {
		v = aL
		goto ak
	}
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = cm
ak:
	if v == 0 {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[49])))
	if int32(uint32(Q)>>16) != v {
		goto p
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	aM = c + cn
	aN = Q & 65535
	aO = aN << 3
	d4 = int64(*(*uint8)(unsafe.Add(a, uint32(aM+aN+aO&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = d4
	fd = *(*float64)(unsafe.Add(a, uint32(aM+aO+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = fd
al:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bq
	d7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d8
	Fn10157(m, b+1008, b+368, 157488, 3927480)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ec = *(*int64)(unsafe.Add(a, uint32(l2)))
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eb
	Fn9870(m, b+992, b+352, b+336, b+320)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto b
S:
	if bl == 0 {
		goto b
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dM
	cd = Fn10003(m, b+512)
	a = m.M
	if cd == 0 {
		goto b
	}
	goto k
aa:
	q = base.I32_trunc_sat_f64_u(e8)
	goto ab
n:
	dR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dS
	Fn9162(m, b+992, b+496, 444056, 3927264)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto ad
ae:
	s = base.I32_trunc_sat_f64_u(fa)
	goto af
o:
	dX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dY
	Fn9162(m, b+992, b+432, 444040, 3927336)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto ah
ai:
	u = base.I32_trunc_sat_f64_u(fc)
	goto aj
p:
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d6
	Fn9162(m, b+992, b+384, 443768, 3927408)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto al
l:
	aP = 0
	fe = *(*float64)(unsafe.Add(a, uint32(l2)))
	ek = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ek == 7 {
		goto am
	}
	w = aP
an:
	if w == 0 {
		x = aP
		goto ao
	}
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = ct
ao:
	if x == 0 {
		goto q
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[50])))
	if int32(uint32(R)>>16) != x {
		goto q
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	aQ = c + cu
	aR = R & 65535
	aS = aR << 3
	el = int64(*(*uint8)(unsafe.Add(a, uint32(aQ+aR+aS&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = el
	ff = *(*float64)(unsafe.Add(a, uint32(aQ+aS+R&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = ff
ap:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bs
	eo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ep
	Fn9881(m, b+992, b+256, b+240)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = er
	aT = 0
	fg = *(*float64)(unsafe.Add(a, uint32(l2)))
	es = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if es == 7 {
		goto aq
	}
	y = aT
ar:
	if y == 0 {
		z = aT
		goto as
	}
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = cx
as:
	if z == 0 {
		goto r
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[51])))
	if int32(uint32(S)>>16) != z {
		goto r
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	aU = c + cy
	aV = S & 65535
	aW = aV << 3
	et = int64(*(*uint8)(unsafe.Add(a, uint32(aU+aV+aW&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = et
	fh = *(*float64)(unsafe.Add(a, uint32(aU+aW+S&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = fh
at:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ad
	bu = 4633781804099174400
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bu
	bv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ae
	ew = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bu
	Fn9870(m, b+992, b+208, b+192, b+176)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	aX = 0
	fi = *(*float64)(unsafe.Add(a, uint32(l2)))
	ey = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ey == 7 {
		goto au
	}
	A = aX
av:
	if A == 0 {
		B = aX
		goto aw
	}
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = cB
aw:
	if B == 0 {
		goto s
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[52])))
	if int32(uint32(T)>>16) != B {
		goto s
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	aY = c + cC
	aZ = T & 65535
	a0 = aZ << 3
	ez = int64(*(*uint8)(unsafe.Add(a, uint32(aY+aZ+a0&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ez
	fj = *(*float64)(unsafe.Add(a, uint32(aY+a0+T&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = fj
ax:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bw
	eC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eD
	Fn9881(m, b+992, b+144, b+128)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	a1 = 0
	fk = *(*float64)(unsafe.Add(a, uint32(l2)))
	eE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eE == 7 {
		goto ay
	}
	C = a1
az:
	if C == 0 {
		D = a1
		goto aA
	}
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(c+C)+6)))
	D = cF
aA:
	if D == 0 {
		goto t
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+D<<2&28)+uint32(_consts[53])))
	if int32(uint32(U)>>16) != D {
		goto t
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c+C)+12))
	a2 = c + cG
	a3 = U & 65535
	a4 = a3 << 3
	eF = int64(*(*uint8)(unsafe.Add(a, uint32(a2+a3+a4&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = eF
	fl = *(*float64)(unsafe.Add(a, uint32(a2+a4+U&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = fl
aB:
	by = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = by
	eI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eJ
	Fn10157(m, b+992, b+96, 157584, 3927912)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bB
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eM
	Fn9870(m, b+992, b+80, b+64, b+48)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto c
T:
	if ac == 0 {
		goto c
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ej
	cs = Fn10003(m, b+288)
	a = m.M
	if cs == 0 {
		goto c
	}
	goto l
am:
	w = base.I32_trunc_sat_f64_u(fe)
	goto an
q:
	em = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = en
	Fn9162(m, b+992, b+272, 444040, 3927624)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto ap
aq:
	y = base.I32_trunc_sat_f64_u(fg)
	goto ar
r:
	eu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ev
	Fn9162(m, b+992, b+224, 444056, 3927696)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto at
au:
	A = base.I32_trunc_sat_f64_u(fi)
	goto av
s:
	eA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eB
	Fn9162(m, b+992, b+160, 444040, 3927768)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto ax
ay:
	C = base.I32_trunc_sat_f64_u(fk)
	goto az
t:
	eG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eH
	Fn9162(m, b+992, b+112, 443768, 3927840)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto aB
U:
	E = base.I32_trunc_sat_f64_u(fm)
	goto V
m:
	eQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eR
	Fn9162(m, b+992, b+32, 268064, 3927984)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto X
Y:
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bE
	*(*int64)(unsafe.Add(a, uint32(l0))) = bE
	goto Z
}
func Fn5273(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bC, b, bD, bE, aj, c, e, bF, f, D, bG, ak, al, am, bH, bI int32
	var an, g, bJ, h, E, bK, ao, ap, aq, bL, bM, ar, i, bN, j, F int32
	var bO, as, at, au, bP, bQ, av, k, bR, l, G, bS, aw, ax, ay, bT int32
	var bU, bV, bW, bX, az, n, bY, o, H, bZ, aA, aB, aC, b0, b1, b2 int32
	var b3, b4, b5, b6, b7, aD, p, b8, q, I, b9, aE, aF, aG, ca, cb int32
	var aH, r, cc, s, J, cd, aI, aJ, aK, ce, cf, aL, t, cg, u, K int32
	var ch, aM, aN, aO, ci, cj, ck, cl, L, N, v, cm, w, O, cn, aP int32
	var aQ, aR, co, cp, P, cq, cr, x, cs, y, Q, ct, aS, aT, aU, cu int32
	var cv, aV, z, cw, A, R, cx, aW, aX, aY, cy, cz, aZ, B, cA, C int32
	var S, cB, a0, a1, a2, cC, cD, cE, cF int32
	var d, cG, cH, cI, cJ, a3, a4, cK, cL, cM, cN, cO, cP, cQ, cR, T int64
	var U, a5, a6, cS, cT, cU, cV, cW, cX, a7, a8, cY, cZ, c0, c1, c2 int64
	var c3, c4, c5, V, W, a9, ba, c6, c7, bb, c8, c9, bc, da, db, bd int64
	var dc, dd, de, df, dg, dh, di, dj, be, bf, bg, bh, dk, dl, dm, dn int64
	var do, dp, bi, bj, dq, dr, ds, dt, bk, bl, du, dv, dw, dx, dy, dz int64
	var dA, dB, dC, dD, X, Y, bm, bn, bo, bp, dE, dF, dG, dH, dI, dJ int64
	var Z, aa, bq, br, dK, dL, dM, dN, dO, dP, dQ, dR, bs, bt, dS, dT int64
	var dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, ab, ac int64
	var d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, ad, ae int64
	var bu, bv, em, en, eo, ep, eq, er, af, ag, bw, bx, es, et, eu, ev int64
	var ew, ex, ah, ai, by, bz, ey, ez, eA, eB int64
	var eC, eD, eE, eF, eG, eH, eI, eJ, bA, bB, eK, eL, eM, eN, eO, eP float64
	var eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ float64
	bC = m.G0
	b = bC - 3408
	m.G0 = b
	if 33030144 <= uint32(b+1360) {
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bD-(b+1360)) < 131073 {
		goto b
	}
	Fn8678(m, b+1360)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
b:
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
	aj = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	eC = *(*float64)(unsafe.Add(a, uint32(l1)))
	cG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cG == 7 {
		goto r
	}
	e = aj
s:
	if e == 0 {
		f = aj
		goto t
	}
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = bF
t:
	if f == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[54])))
	if int32(uint32(D)>>16) != f {
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	ak = c + bG
	al = D & 65535
	am = al << 3
	cH = int64(*(*uint8)(unsafe.Add(a, uint32(ak+al+am&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cH
	eD = *(*float64)(unsafe.Add(a, uint32(ak+am+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = eD
u:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = a3
	cK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cL
	Fn9881(m, b+1344, b+944, b+928)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cN
	an = 0
	eE = *(*float64)(unsafe.Add(a, uint32(l1)))
	cO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cO == 7 {
		goto v
	}
	g = an
w:
	if g == 0 {
		h = an
		goto x
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = bJ
x:
	if h == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[55])))
	if int32(uint32(E)>>16) != h {
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	ao = c + bK
	ap = E & 65535
	aq = ap << 3
	cP = int64(*(*uint8)(unsafe.Add(a, uint32(ao+ap+aq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cP
	eF = *(*float64)(unsafe.Add(a, uint32(ao+aq+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = eF
y:
	T = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = T
	a5 = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = a5
	a6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = U
	cS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = a5
	Fn9870(m, b+1200, b+896, b+880, b+864)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	ar = 0
	eG = *(*float64)(unsafe.Add(a, uint32(l1)))
	cU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cU == 7 {
		goto z
	}
	i = ar
A:
	if i == 0 {
		j = ar
		goto B
	}
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = bN
B:
	if j == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[56])))
	if int32(uint32(F)>>16) != j {
		goto e
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	as = c + bO
	at = F & 65535
	au = at << 3
	cV = int64(*(*uint8)(unsafe.Add(a, uint32(as+at+au&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cV
	eH = *(*float64)(unsafe.Add(a, uint32(as+au+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = eH
C:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = a7
	cY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cZ
	Fn9881(m, b+1280, b+832, b+816)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = c1
	av = 0
	eI = *(*float64)(unsafe.Add(a, uint32(l1)))
	c2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if c2 == 7 {
		goto D
	}
	k = av
E:
	if k == 0 {
		l = av
		goto F
	}
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = bR
F:
	if l == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[57])))
	if int32(uint32(G)>>16) != l {
		goto f
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	aw = c + bS
	ax = G & 65535
	ay = ax << 3
	c3 = int64(*(*uint8)(unsafe.Add(a, uint32(aw+ax+ay&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = c3
	eJ = *(*float64)(unsafe.Add(a, uint32(aw+ay+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = eJ
G:
	V = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = V
	a9 = 4635048441494372352
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = a9
	ba = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = V
	c6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	c7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c6
	Fn9870(m, b+1168, b+784, b+768, b+752)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if 1 < uint64(bb+-1) {
		goto H
	}
	bA = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	bB = float64(0)
	if base.F64_gt(bA, bB)|base.F64_lt(bA, bB) == 1 {
		goto g
	}
h:
	dy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dz
	aD = 0
	eM = *(*float64)(unsafe.Add(a, uint32(l1)))
	dA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dA == 7 {
		goto I
	}
	p = aD
J:
	if p == 0 {
		q = aD
		goto K
	}
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = b8
K:
	if q == 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[58])))
	if int32(uint32(I)>>16) != q {
		goto i
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	aE = c + b9
	aF = I & 65535
	aG = aF << 3
	dB = int64(*(*uint8)(unsafe.Add(a, uint32(aE+aF+aG&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dB
	eN = *(*float64)(unsafe.Add(a, uint32(aE+aG+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = eN
L:
	X = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = X
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bm
	bn = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bn
	bo = 4635048441494372352
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bo
	bp = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = Y
	dE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bo
	Fn9876(m, b+1200, b+512, b+496, b+480, b+464)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
M:
	aH = 0
	eO = *(*float64)(unsafe.Add(a, uint32(l1)))
	dG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dG == 7 {
		goto N
	}
	r = aH
O:
	if r == 0 {
		s = aH
		goto P
	}
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = cc
P:
	if s == 0 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[59])))
	if int32(uint32(J)>>16) != s {
		goto j
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	aI = c + cd
	aJ = J & 65535
	aK = aJ << 3
	dH = int64(*(*uint8)(unsafe.Add(a, uint32(aI+aJ+aK&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dH
	eP = *(*float64)(unsafe.Add(a, uint32(aI+aK+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = eP
Q:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = Z
	bq = 4624070917402656768
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bq
	br = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aa
	dK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bq
	Fn9870(m, b+1200, b+432, b+416, b+400)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dN
	aL = 0
	eQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	dO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dO == 7 {
		goto R
	}
	t = aL
S:
	if t == 0 {
		u = aL
		goto T
	}
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = cg
T:
	if u == 0 {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[60])))
	if int32(uint32(K)>>16) != u {
		goto k
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	aM = c + ch
	aN = K & 65535
	aO = aN << 3
	dP = int64(*(*uint8)(unsafe.Add(a, uint32(aM+aN+aO&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dP
	eR = *(*float64)(unsafe.Add(a, uint32(aM+aO+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = eR
U:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bs
	dS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dT
	Fn9881(m, b+1296, b+368, b+352)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+1336))
	if ck == 0 {
		goto V
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dX
	Fn9166(m, b+1200, b+336, 3152, b+320, 3493536, 1)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = d1
	L = 0
	N = Fn10106(m, L, 2)
	a = m.M
	d2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = d3
	eS = *(*float64)(unsafe.Add(a, uint32(l1)))
	d4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if d4 == 7 {
		goto W
	}
	v = L
X:
	if v == 0 {
		w = L
		goto Y
	}
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = cm
Y:
	if w == 0 {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[61])))
	if int32(uint32(O)>>16) != w {
		goto l
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	aP = c + cn
	aQ = O & 65535
	aR = aQ << 3
	d5 = int64(*(*uint8)(unsafe.Add(a, uint32(aP+aQ+aR&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = d5
	eT = *(*float64)(unsafe.Add(a, uint32(aP+aR+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = eT
Z:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ab
	d8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eb
	Fn9870(m, b+1024, b+288, b+272, b+256)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ed
	P = 0
	Fn10112(m, N, P, b+240)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+N))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(N)
	cq = *(*int32)(unsafe.Add(a, uint32(b)+1336))
	if cq == P {
		goto aa
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eh
	Fn9166(m, b+1232, b+224, 130624, b+208, 3493680, 1)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	eU = *(*float64)(unsafe.Add(a, uint32(l1)))
	ei = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ei == 7 {
		goto ab
	}
	x = 0
ac:
	if x == 0 {
		y = P
		goto ad
	}
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = cs
ad:
	if y == 0 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[62])))
	if int32(uint32(Q)>>16) != y {
		goto m
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	aS = c + ct
	aT = Q & 65535
	aU = aT << 3
	ej = int64(*(*uint8)(unsafe.Add(a, uint32(aS+aT+aU&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ej
	eV = *(*float64)(unsafe.Add(a, uint32(aS+aU+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = eV
ae:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ad
	bu = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bu
	bv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ae
	em = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bu
	Fn9870(m, b+1200, b+176, b+160, b+144)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	aV = 0
	eW = *(*float64)(unsafe.Add(a, uint32(l1)))
	eo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if eo == 7 {
		goto af
	}
	z = aV
ag:
	if z == 0 {
		A = aV
		goto ah
	}
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = cw
ah:
	if A == 0 {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[63])))
	if int32(uint32(R)>>16) != A {
		goto n
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	aW = c + cx
	aX = R & 65535
	aY = aX << 3
	ep = int64(*(*uint8)(unsafe.Add(a, uint32(aW+aX+aY&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ep
	eX = *(*float64)(unsafe.Add(a, uint32(aW+aY+R&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = eX
ai:
	af = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = af
	bw = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bw
	bx = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ag
	es = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bw
	Fn9870(m, b+1200, b+112, b+96, b+80)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	aZ = 0
	eY = *(*float64)(unsafe.Add(a, uint32(l1)))
	eu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if eu == 7 {
		goto aj
	}
	B = aZ
ak:
	if B == 0 {
		C = aZ
		goto al
	}
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = cA
al:
	if C == 0 {
		goto o
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[64])))
	if int32(uint32(S)>>16) != C {
		goto o
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	a0 = c + cB
	a1 = S & 65535
	a2 = a1 << 3
	ev = int64(*(*uint8)(unsafe.Add(a, uint32(a0+a1+a2&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ev
	eZ = *(*float64)(unsafe.Add(a, uint32(a0+a2+S&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = eZ
p:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ai
	by = 4681739752523694080
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = by
	bz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	ey = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eB
	*(*int64)(unsafe.Add(a, uint32(b))) = by
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bz
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	cD = m.ExcPending
	if cD == 0 {
		m.G0 = b + 3408
		return
	}
a:
	return
r:
	e = base.I32_trunc_sat_f64_u(eC)
	goto s
c:
	cI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cJ
	Fn9162(m, b+1200, b+960, 244960, 3492672)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto u
v:
	g = base.I32_trunc_sat_f64_u(eE)
	goto w
d:
	cQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cR
	Fn9162(m, b+1200, b+912, 268080, 3492744)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto y
z:
	i = base.I32_trunc_sat_f64_u(eG)
	goto A
e:
	cW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cX
	Fn9162(m, b+1200, b+848, 244960, 3492816)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto C
D:
	k = base.I32_trunc_sat_f64_u(eI)
	goto E
f:
	c4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c5
	Fn9162(m, b+1200, b+800, 267832, 3492888)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto G
g:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+1288))
	if bW == 0 {
		goto am
	}
	bc = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bc
	da = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = db
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bc
	Fn9166(m, b+1264, b+720, 139872, b+704, 3492960, 1)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = df
	az = 0
	eK = *(*float64)(unsafe.Add(a, uint32(l1)))
	dg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dg == 7 {
		goto an
	}
	n = az
ao:
	if n == 0 {
		o = az
		goto ap
	}
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bY
ap:
	if o == 0 {
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[65])))
	if int32(uint32(H)>>16) != o {
		goto q
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	aA = c + bZ
	aB = H & 65535
	aC = aB << 3
	dh = int64(*(*uint8)(unsafe.Add(a, uint32(aA+aB+aC&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dh
	eL = *(*float64)(unsafe.Add(a, uint32(aA+aC+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = eL
aq:
	be = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bf
	bg = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bg
	bh = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = be
	dk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	dl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dk
	Fn9870(m, b+1216, b+672, b+656, b+640)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+1272))
	if b2 == 0 {
		goto ar
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dp
	Fn9166(m, b+1200, b+624, 130592, b+608, 3493104, 1)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bi
	bj = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bj
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dr
	Fn9166(m, b+1200, b+592, 130528, b+576, 3493176, 1)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dt
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bk
	bl = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bl
	du = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dv
	Fn9166(m, b+1200, b+560, 140296, b+544, 3493248, 1)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dx
	goto M
H:
	if bb == 0 {
		goto h
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c9
	bV = Fn10003(m, b+736)
	a = m.M
	if bV == 0 {
		goto h
	}
	goto g
ar:
	Fn10017(m, 42, 96824)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	Fn10017(m, 42, 96824)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	n = base.I32_trunc_sat_f64_u(eK)
	goto ao
q:
	di = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dj
	Fn9162(m, b+1200, b+688, 269720, 3493032)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto aq
I:
	p = base.I32_trunc_sat_f64_u(eM)
	goto J
i:
	dC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dD
	Fn9162(m, b+1200, b+528, 227976, 3493320)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto L
N:
	r = base.I32_trunc_sat_f64_u(eO)
	goto O
j:
	dI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dJ
	Fn9162(m, b+1200, b+448, 268080, 3493392)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto Q
R:
	t = base.I32_trunc_sat_f64_u(eQ)
	goto S
k:
	dQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dR
	Fn9162(m, b+1200, b+384, 305648, 3493464)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto U
aa:
	Fn10017(m, 42, 96824)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn10017(m, 42, 96824)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	v = base.I32_trunc_sat_f64_u(eS)
	goto X
l:
	d6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d7
	Fn9162(m, b+1200, b+304, 245296, 3493608)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto Z
ab:
	x = base.I32_trunc_sat_f64_u(eU)
	goto ac
m:
	ek = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = el
	Fn9162(m, b+1200, b+192, 264544, 3493752)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto ae
af:
	z = base.I32_trunc_sat_f64_u(eW)
	goto ag
n:
	eq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = er
	Fn9162(m, b+1200, b+128, 268080, 3493824)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto ai
aj:
	B = base.I32_trunc_sat_f64_u(eY)
	goto ak
o:
	ew = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ex
	Fn9162(m, b+1200, b+64, 245008, 3493896)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto p
	goto p
}
func Fn5852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aL, b, aM, aN, aO, l, d, e, aP, aQ, aR, x, y, aS, aT, aU int32
	var z, f, aV, A, aW, aX, aY, aZ, B, a0, a1, a2, a3, a4, a5, C int32
	var D, a6, a7, a8, E, g, F, a9, ba, bb, bc, G, bd, be, bf, H int32
	var bg, bh, bi, bj, bk, I, r, J, h, bl, K, bm, bn, bo, n, o int32
	var L, bp, N, i, bq, O, br, bs, bt, bu, bv, bw, bx, by, bz, bA int32
	var P, bB, bC, Q, j, bD, R, bE, bF, S, s, T, k, bG, U, bH int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV int32
	var c, bW, bX, V, bY, bZ, W, b0, b1, b2, b3, b4, b5, b6, X, b7 int64
	var b8, b9, Y, ca, cb, Z, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl int64
	var aa, cm, cn, ab, ac, co, cp, ad, ae, af, cq, cr, cs, ct, cu, cv int64
	var cw, cx, cy, ag, cz, cA, cB, ah, cC, cD, ai, aj, cE, cF, ak, cG int64
	var cH, cI, cJ, cK, cL, cM, cN, cO, cP, t, cQ, cR, cS, al, cT, cU int64
	var cV, cW, cX, cY, cZ, p, c0, c1, c2, am, c3, c4, c5, c6, c7, c8 int64
	var c9, an, ao, ap, aq, u, da, db, dc, dd, de, df, dg, dh, di, dj int64
	var dk, dl, ar, as, dm, dn, q, do, dp, dq, dr, ds, dt, du, at, dv int64
	var dw, dx, dy, au, dz, dA, dB, dC, dD, av, dE, dF, aw, dG, dH, dI int64
	var dJ, dK, dL, dM, dN, dO, dP, ax, ay, az, aA, aB, aC, dQ, dR, aD int64
	var dS, dT, v, dU, aE, dV, dW, aF, aG, dX, dY, dZ, d0, aH, aI, d1 int64
	var d2, d3, d4, d5, d6 int64
	var d7, d8, d9, ea, w, eb, ec, ed, aJ, ee, ef, eg, eh, ei, ej, aK float64
	var ek, el, em, en float64
	aL = m.G0
	b = aL - 3680
	m.G0 = b
	if 33030144 <= uint32(b+1632) {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aM-(b+1632)) < 131073 {
		goto d
	}
	Fn8678(m, b+1632)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
d:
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
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = c
	bW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bX
	Fn10157(m, b+1616, b+1120, 139696, 4743384)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+1624))
	if l|128 != 195 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	d7 = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	e = d + base.I32_trunc_sat_f64_u(d7)
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	switch aP + -9 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	default:
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
c:
	m.G0 = b + 3680
	return
a:
	return
n:
	av = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = av
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dF
	aw = 4693360284759228416
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = av
	bJ = Fn10130(m, b+384, b+368)
	a = m.M
	if bJ == 0 {
		goto b
	}
	dG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dH
	Fn10157(m, b+1600, b+352, 594632, 4744824)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dJ
	Fn10157(m, b+1584, b+336, 594416, 4744896)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dL
	Fn10157(m, b+1568, b+320, 183536, 4744968)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dP
	Fn10157(m, b+1280, b+304, 3152, 4745040)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ax
	Fn10157(m, b+1280, b+288, 183536, 4745112)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = az
	Fn10157(m, b+1280, b+272, 111736, 4745184)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = aC
	dQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aB
	Fn9900(m, b+1392, b+256, b+240)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	if aD == 0 {
		goto b
	}
	if aD != 7 {
		goto o
	}
	em = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	if base.I32_trunc_sat_f64_u(em) == 0 {
		goto b
	}
o:
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dT
	Fn10157(m, b+1280, b+224, 368, 4745256)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = v
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dU
	if v == 0 {
		goto p
	}
	if v != 7 {
		goto e
	}
	en = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	if base.I32_trunc_sat_f64_u(en) != 0 {
		goto e
	}
p:
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aE
q:
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dY
	bT = Fn10129(m, b+192, 469880, 5)
	a = m.M
	if bT != 0 {
		goto b
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d0
	Fn10157(m, b+1280, b+176, 111736, 4745400)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = aI
	d1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aH
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d4
	Fn9901(m, b+1280, b+160, b+144, b+128)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d6
	goto c
f:
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c9
	Fn10157(m, b+1280, b+960, 594416, 4744248)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = an
	Fn10157(m, b+1280, b+944, 183536, 4744320)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ap
	Fn10157(m, b+1280, b+928, 368, 4744392)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = u
	da = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = da
	if u == 0 {
		goto b
	}
	if u != 7 {
		goto r
	}
	ei = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	if base.I32_trunc_sat_f64_u(ei) == 0 {
		goto b
	}
r:
	db = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dc
	Fn10157(m, b+1552, b+912, 594416, 4744464)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = de
	Fn10157(m, b+1536, b+896, 183536, 4744536)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dg
	Fn10157(m, b+1520, b+880, 368, 4744608)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = di
	Fn10157(m, b+1504, b+864, 139696, 4744680)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dk
	bA = Fn10129(m, b+848, 469880, 5)
	a = m.M
	if bA == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u(l1)
	P = d + l1
	dl = int64(*(*uint8)(unsafe.Add(a, uint32(P)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = dl
	ej = *(*float64)(unsafe.Add(a, uint32(P)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = ej
	Fn9120(m, b+1280, 2)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ar
	dm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dn
	Fn10157(m, b+1472, b+832, 594416, 4744752)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = q
	do = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dt
	Fn9876(m, b+1456, b+816, b+800, b+784, b+768)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	Q = 2
	Fn9120(m, b+1440, Q)
	a = m.M
	aK = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	j = d + base.I32_trunc_sat_f64_u(aK)
	bD = 195
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(bD)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4693644371076055040
	ek = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = ek
	du = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(du)
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(Q)
	R = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[66])))
	if R != 0 {
		goto s
	}
	bE = Fn10115(m, 633744)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(bE)
	at = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = at
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dx
	Fn9394(m, b+1280, b+752, 2385672, b+736)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
t:
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	S = 0
	s = 2
	T = Fn10106(m, S, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+T))) = S
	Fn9120(m, b+1424, s)
	a = m.M
	el = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	k = d + base.I32_trunc_sat_f64_u(el)
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(dy)
	bG = 72
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(bG)
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = base.F64_convert_i32_u(T)
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = aK
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(s)
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67])))
	if U != 0 {
		goto u
	}
	bH = Fn10115(m, 633776)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(bH)
	au = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = au
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dB
	Fn9394(m, b+1280, b+720, 2385744, b+704)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
v:
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dD
	goto c
g:
	bo = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	n = Fn10049(m, bo, 72)
	a = m.M
	o = d + n
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = n + 16
	L = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = L
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cZ
	Fn10109(m, n, L, b+464)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(n)
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = p
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c1
	Fn9301(m, b+1280, b+448, b+432)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	N = 2
	Fn9120(m, b+1456, N)
	a = m.M
	eg = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	i = d + base.I32_trunc_sat_f64_u(eg)
	eh = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = eh
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(c2)
	bq = 72
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(bq)
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = w
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(N)
	O = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[68])))
	if O != 0 {
		goto w
	}
	br = Fn10115(m, 633712)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(br)
	am = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = am
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c5
	Fn9394(m, b+1280, b+416, 2385600, b+400)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
x:
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c7
	goto c
y:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(F)
	goto g
h:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = cR
	I = 0
	r = 2
	J = Fn10106(m, I, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+J))) = I
	Fn9120(m, b+1504, r)
	a = m.M
	ee = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	h = d + base.I32_trunc_sat_f64_u(ee)
	ef = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = ef
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(cS)
	bl = 72
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(bl)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = base.F64_convert_i32_u(J)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(r)
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[69])))
	if K != 0 {
		goto z
	}
	bm = Fn10115(m, 633648)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(bm)
	al = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b))) = cV
	Fn9394(m, b+1280, b+16, 2385456, b)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
A:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cX
	goto c
B:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(A)
	goto h
i:
	cG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cH
	Fn10157(m, b+1600, b+1040, 594416, 4744032)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cJ
	Fn10157(m, b+1584, b+1024, 183536, 4744104)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cL
	Fn10157(m, b+1568, b+1008, 111736, 4744176)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cP
	Fn9900(m, b+1280, b+992, b+976)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if t == 0 {
		goto f
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	if t != 7 {
		goto C
	}
	if base.I32_trunc_sat_f64_u(aJ) == 0 {
		goto f
	}
C:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*float64)(unsafe.Add(a, uint32(l0))) = aJ
	goto c
l:
	if l != 195 {
		goto D
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	H = be
E:
	if H != 76 {
		goto b
	}
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aj
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cF
	ak = 4693365713597890560
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aj
	bg = Fn10130(m, b+1104, b+1088)
	a = m.M
	if bg == 0 {
		goto b
	}
	goto i
j:
	if l != 195 {
		goto F
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	G = bb
G:
	if G != 76 {
		goto b
	}
	ah = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ah
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cD
	ai = 4693353069214171136
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ah
	bd = Fn10130(m, b+1072, b+1056)
	a = m.M
	if bd != 0 {
		goto i
	}
	goto b
m:
	if l != 195 {
		goto H
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	B = aY
I:
	if B != 80 {
		goto b
	}
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = Y
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cb
	Z = 4693390796206899200
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = Y
	a0 = Fn10130(m, b+688, b+672)
	a = m.M
	if a0 == 0 {
		goto b
	}
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cd
	Fn10157(m, b+1600, b+656, 111656, 4743600)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cf
	Fn10157(m, b+1584, b+640, 183536, 4743672)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ch
	Fn10157(m, b+1568, b+624, 111736, 4743744)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cl
	Fn9900(m, b+1488, b+608, b+592)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	if aa == 0 {
		goto b
	}
	if aa != 7 {
		goto J
	}
	ea = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	if base.I32_trunc_sat_f64_u(ea) == 0 {
		goto b
	}
J:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cn
	Fn10157(m, b+1280, b+576, 481304, 4743816)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ab
	C = 0
	D = Fn10106(m, C, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+D))) = C
	co = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cp
	Fn10157(m, b+1280, b+560, 430584, 4743888)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	w = base.F64_convert_i32_u(D)
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = w
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ae
	af = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ad
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cq
	Fn9212(m, b+1280, b+544, b+528)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cs
	Fn10157(m, b+1552, b+512, 111688, 4743960)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = cw
	E = 2
	Fn9120(m, b+1504, E)
	a = m.M
	eb = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	g = d + base.I32_trunc_sat_f64_u(eb)
	ec = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = ec
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(cx)
	ed = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = ed
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(cy)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(E)
	F = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[70])))
	if F != 0 {
		goto y
	}
	a9 = Fn10115(m, 633680)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(a9)
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ag
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cB
	Fn9394(m, b+1280, b+496, 2385528, b+480)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto g
k:
	if l != 195 {
		goto K
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	x = aQ
L:
	y = x & 65535
	if y == 83 {
		goto n
	}
	if y != 76 {
		goto b
	}
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = V
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bZ
	W = 4693365232561553408
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	aS = Fn10130(m, b+112, b+96)
	a = m.M
	if aS == 0 {
		goto b
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b1
	Fn10157(m, b+1600, b+80, 430200, 4743456)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b3
	Fn10157(m, b+1584, b+64, 368, 4743528)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = b5
	z = 2
	Fn9120(m, b+1552, z)
	a = m.M
	d8 = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	f = d + base.I32_trunc_sat_f64_u(d8)
	aV = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(aV)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4693349289642950656
	d9 = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = d9
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(b6)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(z)
	A = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71])))
	if A != 0 {
		goto B
	}
	aW = Fn10115(m, 633616)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(aW)
	X = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b9
	Fn9394(m, b+1280, b+48, 2385384, b+32)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto h
K:
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	x = aR
	goto L
H:
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	B = aZ
	goto I
F:
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	G = bc
	goto G
D:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	H = bf
	goto E
z:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(K)
	goto A
w:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(O)
	goto x
s:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(R)
	goto t
u:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(U)
	goto v
e:
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dW
	Fn10157(m, b+1280, b+208, 139696, 4745328)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aF
	goto q
}
func Fn6786(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, t, i, u, v, j, k, d, e, w, f, g, x int32
	var l, n, o, y, z, A int32
	var c, B, C, D, E, F, G, H, I, J, K, L, N, O, P, Q int64
	var R, S, T, U, V, W, X, Y, Z int64
	var h, p, aa, ab float64
	q = m.G0
	b = q - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(r-(b+208)) < 131073 {
		goto b
	}
	Fn8678(m, b+208)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	Fn10157(m, b+192, b+128, 97528, 3087024)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = E
	i = Fn10129(m, b+112, 101888, 16)
	a = m.M
	if i != 0 {
		j = i
		goto e
	}
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	Fn10157(m, l0, b+96, 97528, 3087096)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = I
	v = Fn10129(m, b+80, 102472, 24)
	a = m.M
	j = v
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	h = base.F64_convert_i32_s(j)
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
	p = float64(0)
	if base.F64_gt(h, p)|base.F64_lt(h, p) != 1 {
		goto f
	}
	k = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = *(*float64)(unsafe.Add(a, uint32(l1)))
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if J == 7 {
		goto g
	}
	e = k
h:
	if e == 0 {
		f = k
		goto i
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = w
i:
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[72])))
	if int32(uint32(g)>>16) != f {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	l = d + x
	n = g & 65535
	o = n << 3
	K = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = K
	ab = *(*float64)(unsafe.Add(a, uint32(l+o+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = ab
d:
	O = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	Fn10157(m, b+160, b+48, 111688, 3087240)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	W = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	Fn9870(m, b+144, b+32, b+16, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
f:
	m.G0 = b + 2256
	return
a:
	return
g:
	e = base.I32_trunc_sat_f64_u(aa)
	goto h
c:
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	Fn9162(m, b+144, b+64, 106784, 3087168)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn8000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var a3, b, a4, a5, q, a6, g, Q, R, r, a7, S, s, a8, T, a9 int32
	var ba, bb, U, D, t, bc, V, bd, be, d, u, bf, bg, W, E, X int32
	var h, bh, Y, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, Z, aa, ab int32
	var k, v, bs, e, ac, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD int32
	var bE, ad, F, w, ae, af, bF, G, bG, ag, bH, bI, ah, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, l, x, bU, f, ai, bV, bW, bX int32
	var bY, bZ, b0, b1, H, i, aj, b2, b3, b4, b5, I, j, ak, b6, b7 int32
	var n, b8 int32
	var c, al, b9, ca, y, cb, cc, z, cd, ce, cf, cg, ch, ci, am, cj int64
	var ck, cl, A, cm, cn, co, cp, cq, cr, an, cs, ct, cu, cv, cw, cx int64
	var J, cy, cz, K, L, cA, cB, cC, cD, cE, ao, cF, cG, cH, cI, cJ int64
	var cK, cL, cM, cN, cO, cP, ap, cQ, cR, cS, cT, cU, aq, ar, cV, cW int64
	var cX, cY, cZ, as, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db int64
	var dc, dd, de, df, dg, dh, at, di, dj, dk, dl, dm, au, dn, do, av int64
	var dp, dq, dr, o, aw, ax, ay, az, ds, dt, du, dv, dw, B, dx, dy int64
	var dz, dA, dB, dC, dD, dE, aA, dF, dG, aB, aC, aD, dH, dI, dJ, dK int64
	var dL, aE, aF, dM, dN, dO, dP, dQ, dR, dS, dT, C, dU, dV, dW, dX int64
	var dY, dZ, d0, d1, d2, d3, d4, d5, aG, d6, d7, d8, d9, ea, eb, ec int64
	var ed, ee, ef, aH, aI, aJ, aK, eg, N, aL, aM, eh, ei, ej, aN, ek int64
	var el, em, en, eo, ep, eq, er, aO, es, et, eu, ev, ew int64
	var aP, aQ, aR, aS, ex, ey, ez, eA, eB, aT, eC, eD, aU, eE, eF, eG float64
	var aV, aW, eH, aX, aY, O, eI, P, eJ, eK, aZ, a0, eL, eM, a1, a2 float64
	var p, eN, eO, eP, eQ float64
	a3 = m.G0
	b = a3 - 3664
	m.G0 = b
	if 33030144 <= uint32(b+1616) {
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(a4-(b+1616)) < 131073 {
		goto e
	}
	Fn8678(m, b+1616)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = c
	q = Fn10114(m, l1, 1)
	a = m.M
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(al+-1) {
		goto v
	}
	aP = *(*float64)(unsafe.Add(a, uint32(l4)))
	aQ = float64(0)
	if base.F64_gt(aP, aQ)|base.F64_lt(aP, aQ) == 1 {
		goto f
	}
g:
	U = 2
	Fn9120(m, b+1568, U)
	a = m.M
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	eA = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	t = D + base.I32_trunc_sat_f64_u(eA)
	*(*uint8)(unsafe.Add(a, uint32(t)+16)) = uint8(U)
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = 0
	bc = 1
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(bc)
	V = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[73])))
	if V != 0 {
		goto w
	}
	bd = Fn10115(m, 742992)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(bd)
	an = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = an
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cu
	Fn9394(m, b+1328, b+928, 2490576, b+912)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
x:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = cw
	d = D
y:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	u = d + q
	J = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*uint8)(unsafe.Add(a, uint32(u)+16)) = uint8(J)
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = cx
	eB = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	*(*float64)(unsafe.Add(a, uint32(u)+8)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = J
	if uint32(base.I32_wrap_i64(J)) < 3 {
		goto z
	}
	Fn10056(m, q)
	a = m.M
z:
	cy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cz
	Fn10157(m, b+1328, b+896, 721928, 5520336)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = K
	Fn10157(m, l0, b+880, 455464, 5520408)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = cD
	W = 0
	E = 2
	X = Fn10106(m, W, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+X))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = 72
	aT = base.F64_convert_i32_u(X)
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = aT
	Fn9120(m, b+1504, E)
	a = m.M
	eC = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	h = d + base.I32_trunc_sat_f64_u(eC)
	eD = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = eD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(cE)
	bh = 72
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(bh)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = aT
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(E)
	Y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[74])))
	if Y != 0 {
		goto A
	}
	bi = Fn10115(m, 743016)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(bi)
	ao = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ao
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cH
	Fn9394(m, b+1328, b+864, 2490648, b+848)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
B:
	cI = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cP
	Fn9876(m, b+1440, b+832, b+816, b+800, b+784)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+1448))
	if bl != 33 {
		goto C
	}
	bm = *(*int32)(unsafe.Add(a, _consts[75]))
	if bm != 0 {
		aU = float64(87832)
		goto D
	}
	bn = Fn9365(m)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aU = base.F64_convert_i32_u(bn)
D:
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = aU
	ap = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ap
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ap
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cS
	Fn9164(m, b+1328, b+752, b+736)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
E:
	eE = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	if base.F64_eq(eE, float64(0)) != 0 {
		goto F
	}
	aq = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aq
	Z = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_u(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(d+Z)))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_u(aa)
	ab = d + aa
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[76]))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ar
	eF = *(*float64)(unsafe.Add(a, uint32(ab)+uint32(_consts[77])))
	*(*float64)(unsafe.Add(a, uint32(l0))) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ar
	cV = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cV
	k = b + 1248
	v = b + 128
	bs = m.G0
	e = bs - 48
	m.G0 = e
	ac = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if ac == 6 {
		goto G
	}
	if ac != 33 {
		goto H
	}
	cW = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cX
	Fn8721(m, e+32, e+16)
	a = m.M
	cY = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = cZ
	Fn8779(m, k, e)
	a = m.M
h:
	m.G0 = e + 48
	as = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	if 1 < uint64(as+-1) {
		goto I
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	aW = float64(0)
	if base.F64_gt(aV, aW)|base.F64_lt(aV, aW) == 1 {
		goto i
	}
j:
	Fn10017(m, 42, 243456)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
	y = 37
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = *(*int32)(unsafe.Add(a, uint32(g+q)))
	R = *(*int32)(unsafe.Add(a, uint32(g+Q)))
	aR = base.F64_convert_i32_u(R)
	*(*float64)(unsafe.Add(a, uint32(l0))) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = y
	aS = base.F64_convert_i32_u(Q)
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = aS
	r = g + R
	cb = int64(*(*uint8)(unsafe.Add(a, uint32(r)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = y
	ex = *(*float64)(unsafe.Add(a, uint32(r)+1592))
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = ex
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = aS
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = aR
	cc = int64(*(*uint8)(unsafe.Add(a, uint32(r)+1616)))
	ey = *(*float64)(unsafe.Add(a, uint32(r)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = cc
	Fn9120(m, b+1488, 2)
	a = m.M
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = z
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ci
	Fn9876(m, b+1472, b+1088, b+1072, b+1056, b+1040)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	S = 2
	Fn9120(m, b+1456, S)
	a = m.M
	ez = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	s = g + base.I32_trunc_sat_f64_u(ez)
	*(*uint8)(unsafe.Add(a, uint32(s)+16)) = uint8(S)
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = 0
	a8 = 1
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(a8)
	T = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[78])))
	if T != 0 {
		goto J
	}
	a9 = Fn10115(m, 742968)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(a9)
	am = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = am
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cl
	Fn9394(m, b+1328, b+1024, 2490504, b+1008)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
K:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = A
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = A
	co = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cr
	Fn9876(m, b+1584, b+992, b+976, b+960, b+944)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	d = g
	goto y
v:
	if al == 0 {
		goto g
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ca
	a6 = Fn10003(m, b+1104)
	a = m.M
	if a6 == 0 {
		goto g
	}
	goto f
J:
	*(*uint16)(unsafe.Add(a, uint32(s)+6)) = uint16(T)
	goto K
w:
	*(*uint16)(unsafe.Add(a, uint32(t)+6)) = uint16(V)
	goto x
A:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(Y)
	goto B
C:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cU
	bq = *(*int32)(unsafe.Add(a, _consts[79]))
	Fn9034(m, b+1328, b+768, 32, bq)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto E
F:
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dh
	Fn10157(m, b+1328, b+720, 710344, 5520552)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = at
	di = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = di
	if base.I32_wrap_i64(at) != 72 {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 1
	eH = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	bC = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(eH))))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_u(bC)
M:
	au = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	if 1 < uint64(au+-1) {
		goto N
	}
	aX = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	aY = float64(0)
	if base.F64_gt(aX, aY)|base.F64_lt(aX, aY) == 1 {
		goto k
	}
l:
	en = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eo
	Fn10157(m, b+1552, b+176, 3152, 5520912)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = eq
	I = 2
	Fn9120(m, b+1520, I)
	a = m.M
	eP = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	j = d + base.I32_trunc_sat_f64_u(eP)
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(I)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4607182418800017408
	eQ = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = eQ
	er = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(er)
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(I)
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[80])))
	if ak != 0 {
		goto O
	}
	b6 = Fn10115(m, 743080)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(b6)
	aO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aO
	es = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eu
	Fn9394(m, b+1328, b+160, 2490792, b+144)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	n = b + 1520
b:
	ev = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ew
	m.G0 = b + 3664
	return
G:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	bt = *(*int32)(unsafe.Add(a, _consts[0]))
	eG = *(*float64)(unsafe.Add(a, uint32(v)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+base.I32_trunc_sat_f64_u(eG))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+uint32(_consts[81]))))
	*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_convert_i32_u(int32(uint32(bv)>>4) & 1)
	goto h
H:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	goto h
i:
	Fn9120(m, b+1552, 2)
	a = m.M
	c2 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c3
	Fn10157(m, b+1536, b+96, 376, 5520480)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c7
	Fn9306(m, b+1328, b+80, b+64)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = -2251799813685248
	c8 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dd
	Fn9895(m, b+1232, b+48, b+32, b+16, 0, b+1224)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b))) = df
	Fn10015(m, b)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	if as == 0 {
		goto j
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c1
	bw = Fn10003(m, b+112)
	a = m.M
	if bw == 0 {
		goto j
	}
	goto i
L:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dk
	Fn9872(m, b+1328, b+704)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = dm
	goto M
k:
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 37
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u(ad)
	F = d + ad
	w = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	if w == 0 {
		goto P
	}
	O = *(*float64)(unsafe.Add(a, uint32(F)+8))
	if w != 7 {
		G = w
		P = O
		goto m
	}
	if base.I32_trunc_sat_f64_u(O) != 0 {
		G = w
		P = O
		goto m
	}
P:
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = 37
	ae = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = base.F64_convert_i32_u(ae)
	af = d + ae
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[82]))))
	eI = *(*float64)(unsafe.Add(a, uint32(af)+uint32(_consts[83])))
	G = bF
	P = eI
m:
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = P
	av = base.I64_extend_i32_u(G) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = av
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = av
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dr
	Fn10157(m, b+1328, b+672, 710344, 5520624)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = o
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = aw
	if o == 0 {
		goto n
	}
	eJ = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	ag = base.I32_trunc_sat_f64_u(eJ)
	if o != 7 {
		goto Q
	}
	if ag == 0 {
		goto n
	}
Q:
	bH = *(*int32)(unsafe.Add(a, _consts[84]))
	bI = Fn10113(m, bH+5991, q)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(bI)
	ah = base.I32_wrap_i64(o)
	if ah == 81 {
		goto R
	}
	if ah != 72 {
		goto S
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d+ag)+12))
	if bJ == 0 {
		goto T
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ax
	Fn10157(m, b+1328, b+512, 97256, 5520696)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	eK = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = eK
	az = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = az
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dw
	Fn9870(m, b+1424, b+496, b+480, b+464)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
U:
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dC
o:
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d1
	l = b + 1160
	x = b + 336
	bU = m.G0
	f = bU - 48
	m.G0 = f
	ai = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if ai == 6 {
		goto V
	}
	if ai != 33 {
		goto W
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = d3
	Fn8721(m, f+32, f+16)
	a = m.M
	d4 = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f))) = d5
	Fn8779(m, l, f)
	a = m.M
p:
	m.G0 = f + 48
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	if 1 < uint64(aG+-1) {
		goto X
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+1160))
	a2 = float64(0)
	if base.F64_gt(a1, a2)|base.F64_lt(a1, a2) == 1 {
		goto q
	}
r:
	Fn10017(m, 42, 243456)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	if au == 0 {
		goto l
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = do
	bE = Fn10003(m, b+688)
	a = m.M
	if bE == 0 {
		goto l
	}
	goto k
s:
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dZ
	goto o
c:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = C
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = C
	Fn9106(m, b+1424, b+560, b+544, b+528)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto s
n:
	Fn10017(m, 42, 97192)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aE
	Fn10157(m, b+1376, b+400, 97256, 6293904)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dR
	Fn9870(m, b+1328, b+384, b+368, b+352)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dT
	goto o
R:
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dE
	Fn8778(m, b+1192, b+656)
	a = m.M
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	if 1 < uint64(aA+-1) {
		goto Y
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+1192))
	a0 = float64(0)
	if base.F64_gt(aZ, a0)|base.F64_lt(aZ, a0) == 1 {
		goto t
	}
	goto c
T:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = B
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = B
	Fn8733(m, b+1424, b+448, b+432, b+416)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto U
t:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aB
	Fn10157(m, b+1328, b+624, 97256, 5520768)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	eL = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = eL
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aD
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dL
	Fn9870(m, b+1424, b+608, b+592, b+576)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto s
Y:
	if aA == 0 {
		goto c
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dG
	bN = Fn10003(m, b+640)
	a = m.M
	if bN == 0 {
		goto c
	}
	goto t
V:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	bV = *(*int32)(unsafe.Add(a, _consts[0]))
	eM = *(*float64)(unsafe.Add(a, uint32(x)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV+base.I32_trunc_sat_f64_u(eM))))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+uint32(_consts[81]))))
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_convert_i32_u(int32(uint32(bX)>>4) & 1)
	goto p
W:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	goto p
q:
	Fn9120(m, b+1328, 4)
	a = m.M
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eb
	Fn10157(m, b+1408, b+304, 376, 5520840)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ef
	Fn9306(m, b+1328, b+288, b+272)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	aI = aH + -1
	if 3 < uint64(aI) {
		goto d
	}
	switch base.I32_wrap_i64(aI) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto Z
	}
	aJ = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(aJ) {
		goto aa
	}
	aK = aJ
ab:
	N = aK
u:
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = N
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aM
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aM
	Fn9895(m, b+1328, b+256, b+240, b+224, 1, b+1152)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	eN = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	H = 2
	Fn9120(m, b+1392, H)
	a = m.M
	eO = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	i = d + base.I32_trunc_sat_f64_u(eO)
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(ej)
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = eN
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 0
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(H)
	aj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[85])))
	if aj != 0 {
		goto ac
	}
	b2 = Fn10115(m, 743048)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(b2)
	aN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aN
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = em
	Fn9394(m, b+1328, b+208, 2490720, b+192)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	n = b + 1392
	goto b
X:
	if aG == 0 {
		goto r
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d7
	bY = Fn10003(m, b+320)
	a = m.M
	if bY == 0 {
		goto r
	}
	goto q
d:
	N = aH<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto u
Z:
	if base.F64_ge(p, float64(0)) == 0 {
		goto ad
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto d
	}
ad:
	eg = Fn9997(m, p)
	a = m.M
	N = eg
	goto u
aa:
	aK = 9221120237041090560
	goto ab
ac:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(aj)
	n = b + 1392
	goto b
O:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(ak)
	n = b + 1520
	goto b
}
func Fn8353(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, o, bd, be, bf, bg, A, J, K, bh, bi, bj, bk, bl, bm, B int64
	var L, N, bn, bo, O, P, Q, f, R, S, bp, T, bq, br, bs, bt int64
	var bu, U, g, V, W, bv, bw, X, Y, Z, aa, bx, by, bz, bA, bB int64
	var bC, bD, bE, ab, ac, bF, bG, bH, bI, bJ, bK, bL, bM, bN, ad, ae int64
	var af, ag, ah, ai, aj, j, ak, bO, bP, bQ, bR, bS, bT, bU, bV, bW int64
	var bX, bY, bZ, al, am, an, k, ao, ap, aq, b0, b1, b2, b3, b4, b5 int64
	var ar, as, b6, b7, b8, b9, ca, cb, h, cc, cd, ce, cf, i, cg, ch int64
	var ci, cj, at, au, ck, cl, cm, cn, co, av, aw, cp, ax, cq, C, D int64
	var ay, az, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE int64
	var cF, aA, aB, aC, l, aD, aE, aF, cG, cH, cI, cJ, cK, cL, cM, cN int64
	var cO, cP, cQ, cR, aG int64
	var cS, b, E, cT, cU, aH, aI, aJ, cV, v, cW, cX, cY, cZ, c0, c1 int32
	var c2, c3, aK, p, d, aL, c4, aM, F, aN, c5, c6, aO, c7, c8, aP int32
	var G, c9, da, db, aQ, aR, dc, q, r, dd, de, df, aS, dg, dh, di int32
	var dj, aT, dk, dl, dm, dn, aU, do, dp, aV, dq, dr, ds, dt, du, dv int32
	var dw, s, aW, w, H, aX, I, e, dx, aY, aZ, dy, dz, a0, dA, dB int32
	var dC, dD, a1, a2, dE, dF, a3, dG, dH, a4, dI, dJ, dK, n, dL, a5 int32
	var dM, dN, dO, dP, dQ, dR, dS, dT, dU, t, x, y, z, u, dV, a6 int32
	var dW, a7, a8, dX, dY int32
	var dZ, d0, a9, ba, d1, d2, d3, bb, bc float64
	_ = cX
	c = 0
	cS = m.G0
	b = cS - 1344
	m.G0 = b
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
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = c
	E = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if E != 0 {
		goto s
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if 1 <= cT {
		goto t
	}
	A = -2251799813685248
u:
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = int64(uint64(A)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(base.I32_wrap_i64(A))
n:
	J = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = J
	Fn10157(m, b+1248, b+832, 139696, 4866000)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bi
	cZ = Fn10129(m, b+816, 97744, 12)
	a = m.M
	if cZ != 0 {
		goto v
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bk
	c0 = Fn10129(m, b+448, 104040, 13)
	a = m.M
	if c0 == 0 {
		goto w
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bm
	Fn10157(m, b+1328, b+432, 130624, 4866432)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = B
	L = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = L
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = L
	if base.I32_wrap_i64(B) == 72 {
		goto x
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bo
	Fn9115(m, b+1328, b+416)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = O
	Fn10116(m, b+400)
	a = m.M
x:
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	dZ = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	aK = c3
	p = base.I32_trunc_sat_f64_u(dZ)
	d = 0
y:
	aL = aK
z:
	switch aL + -3 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+1224))
	if c4 != 72 {
		goto C
	}
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	F = aM + p
	aN = *(*int32)(unsafe.Add(a, uint32(F)))
	if aN <= d {
		goto f
	}
	if uint32(aN) <= uint32(d) {
		goto D
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(d) < uint32(c5) {
		goto E
	}
D:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = Q
c:
	S = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = S
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bp
	if base.I32_wrap_i64(S) != 0 {
		goto F
	}
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(p)
	T = 72
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = T
	bq = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bq
	Fn9424(m, b+1328, b+304, d)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bs
F:
	q = b + 1152
	r = d + 1
g:
	X = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = X
	Fn10157(m, b+1328, b+288, 139696, 4866504)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Z
	de = Fn10129(m, b+272, 106168, 14)
	a = m.M
	if de == 0 {
		goto G
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = by
	Fn10157(m, b+1328, b+256, 594416, 4866576)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bA
	t = b + 1136
	x = p
	y = r
	z = 3
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = z
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(l1)+168)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(l1)+176)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(l1)+184)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(l1)+192)) = cN
	*(*int32)(unsafe.Add(a, uint32(l1)+204)) = x
	*(*int32)(unsafe.Add(a, uint32(l1)+200)) = y
	cO = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = cP
	u = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if u == 0 {
		goto b
	}
	dV = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[86]))
	if a6 == dV {
		goto b
	}
	if uint32(u) < uint32(a6) {
		goto H
	}
	dW = *(*int32)(unsafe.Add(a, _consts[87]))
	a7 = int32(uint32(u) >> 5)
	a8 = dW + a7&134217472 + a7&224
	cQ = *(*int64)(unsafe.Add(a, uint32(a8)))
	cR = *(*int64)(unsafe.Add(a, uint32(a8)+16))
	if cQ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(u)>>4)))%64))&(cR^-1) == 0 {
		goto b
	}
H:
	dX = *(*int32)(unsafe.Add(a, _consts[88]))
	dY = 1
	*(*uint8)(unsafe.Add(a, uint32(dX+int32(uint32(u)>>9)))) = uint8(dY)
b:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
	m.G0 = b + 1344
	return
o:
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	H = w + s
	d3 = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	aX = base.I32_trunc_sat_f64_u(d3)
	I = w + aX
	cb = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1224)))
	e = aW
I:
	dx = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	aY = dx
J:
	switch aY + -1 {
	case 0:
		goto K
	case 1:
		goto L
	default:
	}
	if cb != 72 {
		goto M
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if aZ <= e {
		goto i
	}
	if uint32(aZ) <= uint32(e) {
		goto j
	}
	dy = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if uint32(dy) <= uint32(e) {
		goto j
	}
	dz = *(*int32)(unsafe.Add(a, uint32(H)+4))
	h = *(*int64)(unsafe.Add(a, uint32(w+dz+e<<3)))
	if h == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(h) {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = h
k:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aw
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cp
	if base.I32_wrap_i64(aw) != 0 {
		goto O
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(s)
	ax = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ax
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cq
	Fn9424(m, b+1152, b+672, e)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
O:
	n = e + 1
l:
	C = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = C
	Fn10157(m, b+1328, b+656, 139696, 4866144)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ay
	a5 = b + 1168
	dM = Fn10129(m, b+640, 102208, 10)
	a = m.M
	if dM == 0 {
		goto P
	}
	t = a5
	x = s
	y = n
	z = 1
	goto h
v:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = b5
	Fn10157(m, b+1232, b+800, 611128, 4866072)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = as
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = b6
	if base.I32_wrap_i64(as) == 72 {
		goto Q
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = b8
	Fn9115(m, b+1200, b+784)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ca
	Fn10116(m, b+768)
	a = m.M
Q:
	d2 = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	s = base.I32_trunc_sat_f64_u(d2)
	aW = 0
	goto o
w:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bU
	Fn10157(m, b+1216, b+96, 139696, 4866792)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if bV&4294967167 != 67 {
		goto R
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bX
S:
	al = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = am
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = 4693599222379839488
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = 4681425292198150144
	Fn10143(m, b+1184, 3, b+848)
	a = m.M
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = k
	ao = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
	ap = 6
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ap
	aq = 7
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	Fn9118(m, b+1328, b+64, b+48, b+32, b+16)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b))) = b3
	Fn10015(m, b)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l1)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bg
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+204))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	switch E + -1 {
	case 0, 1:
		s = aI
		aW = aJ
		goto o
	case 2, 3:
		aK = E
		p = aI
		d = aJ
		goto y
	default:
	}
	cV = m.G0
	v = cV - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 33554495
	*(*int32)(unsafe.Add(a, uint32(v))) = 33554836
	cW = *(*int32)(unsafe.Add(a, _consts[89]))
	cX = Fn9991(m, cW, 33554854, v)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	o = *(*int64)(unsafe.Add(a, uint32(l1+cU)+168))
	if !(18444492273895866367 < uint64(o)) {
		*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+1328)) = o
		goto n
	}
	if o&4398046511104 == 0 {
		A = o
		goto u
	}
	aH = b + 1328
	*(*int64)(unsafe.Add(a, uint32(aH)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aH))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
	goto n
a:
	return
f:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	if bQ != 0 {
		goto T
	}
	d1 = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	if base.I32_trunc_sat_f64_u(d1) == 0 {
		goto b
	}
T:
	Fn10117(m)
	a = m.M
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bS
	Fn9116(m, b+1328, b+320)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto b
p:
	aV = 0
	*(*int32)(unsafe.Add(a, _consts[90])) = aV
	aL = aV
	goto z
U:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bI
	Fn10157(m, b+1104, b+208, 139696, 4866720)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if bJ&4294967167 != 67 {
		goto V
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bL
W:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ae
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = 4693643821320241152
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = 4681425292198150144
	aU = b + 1328
	Fn10143(m, aU, 3, b+896)
	a = m.M
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ah
	ai = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ai
	aj = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aj
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = j
	ak = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	Fn9118(m, aU, b+176, b+160, b+144, b+128)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bP
	Fn10015(m, b+112)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = aT
	dk = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if dk == aT {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	bF = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bG
	Fn10015(m, b+368)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bE
	Fn10157(m, b+1328, b+240, 139696, 4866648)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ab
	dj = Fn10129(m, b+224, 596568, 6)
	a = m.M
	if dj == 0 {
		goto U
	}
	t = b + 1168
	x = p
	y = r
	z = 4
	goto h
A:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = aS
	dg = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if dg == aS {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	bB = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bC
	Fn10015(m, b+384)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bu
	Fn9207(m, b+1072, b+352)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	d0 = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	G = aP + base.I32_trunc_sat_f64_u(d0)
	c9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(c9) < 3 {
		goto X
	}
	da = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if 2 < uint32(da) {
		goto Y
	}
X:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = U
d:
	W = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if 1 < uint64(W+-1) {
		goto Z
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+944))
	ba = float64(0)
	if base.F64_gt(a9, ba)|base.F64_lt(a9, ba) == 1 {
		goto f
	}
	q = b + 1072
	r = d
	goto g
E:
	c6 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	f = *(*int64)(unsafe.Add(a, uint32(aM+c6+d<<3)))
	if f == 0 {
		R = 0
		*(*int64)(unsafe.Add(a, uint32(b)+1336)) = R
		*(*int64)(unsafe.Add(a, uint32(b)+1328)) = R
		goto c
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+1328)) = f
		goto c
	}
	if f&4398046511104 != 0 {
		aO = b + 1328
		*(*int64)(unsafe.Add(a, uint32(aO)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aO))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto c
Y:
	db = *(*int32)(unsafe.Add(a, uint32(G)+4))
	g = *(*int64)(unsafe.Add(a, uint32(aP+db)+16))
	if g == 0 {
		V = 0
		*(*int64)(unsafe.Add(a, uint32(b)+952)) = V
		*(*int64)(unsafe.Add(a, uint32(b)+944)) = V
		goto d
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(b)+952)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+944)) = g
		goto d
	}
	if g&4398046511104 != 0 {
		aQ = b + 944
		*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aQ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto d
Z:
	aR = b + 1072
	if W == 0 {
		q = aR
		r = d
		goto g
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bw
	dc = Fn10003(m, b+336)
	a = m.M
	if dc != 0 {
		goto f
	}
	q = aR
	r = d
	goto g
V:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bN
	Fn9072(m, b+1328, b+192)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto W
R:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bZ
	Fn9072(m, b+1328, b+80)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto S
aa:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cA
	Fn10157(m, b+1088, b+560, 139696, 4866360)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if cB&4294967167 != 67 {
		goto ab
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cD
q:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aB
	aC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = 4693643821320241152
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = 4681425292198150144
	Fn10143(m, b+1056, 3, b+976)
	a = m.M
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = l
	aD = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aD
	aE = 6
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aE
	aF = 7
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = l
	Fn9118(m, b+1328, b+528, b+512, b+496, b+480)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cJ
	Fn10015(m, b+464)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	av = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = av
	goto k
i:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	if cm != 0 {
		goto ac
	}
	if aX == 0 {
		goto b
	}
ac:
	Fn10117(m)
	a = m.M
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = co
	Fn9116(m, b+1328, b+688)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	goto b
e:
	au = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	if 1 < uint64(au+-1) {
		goto ad
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	bc = float64(0)
	if base.F64_gt(bb, bc)|base.F64_lt(bb, bc) != 1 {
		n = e
		goto l
	}
	goto i
m:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = at
	goto e
r:
	a4 = 0
	*(*int32)(unsafe.Add(a, _consts[90])) = a4
	aY = a4
	goto J
L:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = a3
	dG = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if dG == a3 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	ci = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cj
	Fn10015(m, b+736)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = a2
	dE = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if dE == a2 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	cg = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ch
	Fn10015(m, b+752)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cd
	Fn9207(m, b+1328, b+720)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cf
	dB = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(dB) < 3 {
		goto m
	}
	dC = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if uint32(dC) <= 2 {
		goto m
	}
	dD = *(*int32)(unsafe.Add(a, uint32(I)+4))
	i = *(*int64)(unsafe.Add(a, uint32(w+dD)+16))
	if i == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(i) {
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = i
	goto e
N:
	if h&4398046511104 != 0 {
		a0 = b + 1328
		*(*int64)(unsafe.Add(a, uint32(a0)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a0))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto k
ae:
	if i&4398046511104 != 0 {
		a1 = b + 1024
		*(*int64)(unsafe.Add(a, uint32(a1)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a1))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto e
ad:
	if au == 0 {
		n = e
		goto l
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cl
	dI = Fn10003(m, b+704)
	a = m.M
	if dI == 0 {
		n = e
		goto l
	}
	goto i
P:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cs
	Fn10157(m, b+1136, b+624, 139696, 4866216)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cu
	dO = Fn10129(m, b+608, 596568, 6)
	a = m.M
	if dO != 0 {
		t = a5
		x = s
		y = n
		z = 2
		goto h
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cw
	Fn10157(m, b+1120, b+592, 139696, 4866288)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cy
	dQ = Fn10129(m, b+576, 597280, 4)
	a = m.M
	if dQ != 0 {
		e = n
		goto I
	}
	goto aa
ab:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cF
	Fn9072(m, b+1328, b+544)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto q
	goto q
}
func Fn8497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var bn, a, bo, bp, bq, br, bs, bt, d, Q, R, y, f, S, bu, bv int32
	var T, bw, z, bx, by, bz, U, bA, bB, bC, bD, bE, bF, q, bG, bH int32
	var bI, bJ, bK, bL, r, o, bM, V, A, n, bN, bO, bP, W, X, bQ int32
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, Y, b0, Z, b1, aa, s, b2 int32
	var b3, b4, b5, ab, b6, B, C, ac, D, e, ad, b7, b8, ae, b9, ca int32
	var cb, cc, cd, af, ce, p, cf, cg, ch, ci, cj int32
	var c, ag, ah, ai, ck, cl, aj, ak, al, cm, cn, co, cp, g, cq, cr int64
	var cs, ct, h, am, an, cu, cv, cw, cx, cy, cz, cA, cB, ao, cC, cD int64
	var cE, cF, cG, ap, t, aq, cH, cI, cJ, cK, cL, cM, ar, as, at, au int64
	var av, aw, cN, cO, cP, cQ, ax, ay, E, cR, az, cS, cT, aA, F, G int64
	var aB, cU, cV, aC, aD, H, aE, u, i, I, aF, cW, cX, aG, cY, cZ int64
	var c0, c1, c2, c3, c4, c5, aH, aI, c6, c7, c8, c9, da, db, aJ, aK int64
	var dc, dd, de, df, aL, aM, dg, dh, di, dj, aN, aO, dk, aP, dl, aQ int64
	var aR, j, aS, aT, dm, aU, dn, do, dp, J, dq, dr, aV, ds, dt, aW int64
	var aX, aY, du, v, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, aZ int64
	var dG, a0, a1, dH, dI, a2, a3, k, dJ, K, a4, dK, dL, L, dM, dN int64
	var N, l, a5, a6, dO, dP, w, dQ, dR, a7, dS, dT, a8, a9, ba, bb int64
	var bc, bd, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4 int64
	var be, d5, bf, bg, d6, d7, d8, d9, bh, ea, eb, ec, ed, ee, ef, eg float64
	var bi, eh, O, P, bj, bk, x, bl, bm float64
	bn = m.G0
	a = bn - 3568
	m.G0 = a
	if 33030144 <= uint32(a+1504) {
		goto s
	}
	bo = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(bo-(a+1504)) < 131073 {
		goto s
	}
	Fn8678(m, a+1504)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
s:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = c
	ag = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = ag
	ah = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = ah
	ai = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = c
	Fn8869(m, a+1488, a+960, a+944, a+928)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = cl
	Fn10157(m, a+3552, a+912, 623672, 6065232)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	aj = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = ak
	be = *(*float64)(unsafe.Add(b, uint32(a)+3552))
	*(*float64)(unsafe.Add(b, uint32(a)+1472)) = be
	al = ak & 4294967295
	if al == 72 {
		goto D
	}
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = cn
	Fn9115(m, a+1456, a+896)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = cp
	Fn10116(m, a+880)
	b = m.M
D:
	bt = 0
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	Q = d + l1
	R = base.I32_trunc_sat_f64_u(be)
	y = d + R
	f = bt
c:
	if al != 72 {
		goto E
	}
	S = *(*int32)(unsafe.Add(b, uint32(y)))
	if S <= f {
		goto d
	}
	if uint32(S) <= uint32(f) {
		goto e
	}
	bu = *(*int32)(unsafe.Add(b, uint32(y)+8))
	if uint32(bu) <= uint32(f) {
		goto e
	}
	bv = *(*int32)(unsafe.Add(b, uint32(y)+4))
	g = *(*int64)(unsafe.Add(b, uint32(d+bv+f<<3)))
	if g == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(g) {
		goto F
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = g
f:
	E = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = E
	cR = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = cR
	if base.I32_wrap_i64(E) != 0 {
		aA = E
		goto G
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1200)) = base.F64_convert_i32_u(R)
	az = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = az
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = cS
	Fn9424(m, a+1440, a+608, f)
	b = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	aA = cT
G:
	F = aA
	r = f + 1
H:
	bh = *(*float64)(unsafe.Add(b, uint32(a)+1440))
	*(*float64)(unsafe.Add(b, uint32(a)+1424)) = bh
	G = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = F
	o = base.I32_wrap_i64(F)
	if uint32(o+-80) < 12 {
		I = G
		goto t
	}
	aB = 0
	if o == 72 {
		u = aB
		goto u
	}
	if o == 195 {
		u = aB
		goto u
	}
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = cV
	Fn9115(m, a+3552, a+592)
	b = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = aC
	Fn10116(m, a+576)
	b = m.M
	ea = *(*float64)(unsafe.Add(b, uint32(a)+1440))
	V = base.I32_trunc_sat_f64_u(ea)
	H = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	aE = H & 4294967295
	if aE != 0 {
		goto v
	}
	if V != 0 {
		goto v
	}
	u = H
u:
	if o != 72 {
		I = u
		goto t
	}
	A = base.I32_trunc_sat_f64_u(bh)
	n = d + A
	bN = *(*int32)(unsafe.Add(b, uint32(n)))
	if bN == 0 {
		goto g
	}
	bO = *(*int32)(unsafe.Add(b, uint32(n)+8))
	if bO == 0 {
		goto g
	}
	bP = *(*int32)(unsafe.Add(b, uint32(n)+4))
	i = *(*int64)(unsafe.Add(b, uint32(d+bP)))
	if i == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(i) {
		goto I
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = i
h:
	aO = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = aO
	dk = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = dk
	if base.I32_wrap_i64(aO) != 0 {
		goto J
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1168)) = base.F64_convert_i32_u(A)
	aP = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aP
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = dl
	Fn9424(m, a+1376, a+560, 0)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
J:
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = aQ
	bX = *(*int32)(unsafe.Add(b, uint32(n)))
	if uint32(bX) < 2 {
		goto i
	}
	bY = *(*int32)(unsafe.Add(b, uint32(n)+8))
	if uint32(bY) <= 1 {
		goto i
	}
	bZ = *(*int32)(unsafe.Add(b, uint32(n)+4))
	j = *(*int64)(unsafe.Add(b, uint32(d+bZ)+8))
	if j == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(j) {
		goto K
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = j
j:
	aT = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = aT
	dm = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = dm
	if base.I32_wrap_i64(aT) != 0 {
		goto L
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1120)) = base.F64_convert_i32_u(A)
	aU = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = aU
	dn = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = dn
	Fn9424(m, a+1360, a+544, 1)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
L:
	do = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = dp
	J = u
w:
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = dr
	Z = 0
	aV = J
M:
	if aV != 0 {
		goto N
	}
	if Z == 0 {
		goto O
	}
N:
	Fn10117(m)
	b = m.M
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = dt
	Fn9116(m, a+3552, a+368)
	b = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
O:
	*(*float64)(unsafe.Add(b, uint32(a)+1376)) = base.F64_convert_i32_u(l1)
	aa = *(*int32)(unsafe.Add(b, uint32(Q)))
	*(*float64)(unsafe.Add(b, uint32(a)+1360)) = base.F64_convert_i32_u(aa)
	aW = 37
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = aW
	s = d + aa
	eb = *(*float64)(unsafe.Add(b, uint32(s)+248))
	*(*float64)(unsafe.Add(b, uint32(a)+1328)) = eb
	aX = int64(*(*uint8)(unsafe.Add(b, uint32(s)+uint32(_consts[91]))))
	ec = *(*float64)(unsafe.Add(b, uint32(s)+uint32(_consts[92])))
	aY = int64(*(*uint8)(unsafe.Add(b, uint32(s)+256)))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = aY
	du = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = du
	v = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = v
	*(*float64)(unsafe.Add(b, uint32(a)+1312)) = ec
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = v
	dv = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = dw
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aX
	dx = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = dx
	Fn9876(m, a+1296, a+352, a+336, a+320, a+304)
	b = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = dz
	Fn10157(m, a+1280, a+288, 183536, 6065304)
	b = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = dB
	Fn10157(m, a+1264, a+272, 111736, 6065376)
	b = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = dF
	Fn9900(m, a+1344, a+256, a+240)
	b = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = aZ
	dG = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = dG
	if base.I32_wrap_i64(aZ) != 0 {
		goto P
	}
	ed = *(*float64)(unsafe.Add(b, uint32(a)+1376))
	if base.I32_trunc_sat_f64_u(ed) == 0 {
		f = r
		goto c
	}
P:
	a0 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = a0
	ab = 0
	a1 = int64(*(*uint32)(unsafe.Add(b, uint32(a)+1384)))
	if a1 == 72 {
		B = ab
		goto Q
	}
	dH = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = dI
	Fn9115(m, a+3552, a+224)
	b = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = a2
	Fn10116(m, a+208)
	b = m.M
	ee = *(*float64)(unsafe.Add(b, uint32(a)+1360))
	B = base.I32_trunc_sat_f64_u(ee)
Q:
	C = d + B
	ef = *(*float64)(unsafe.Add(b, uint32(a)+1376))
	ac = base.I32_trunc_sat_f64_u(ef)
	D = d + ac
	e = ab
x:
	if a1 != 72 {
		goto R
	}
	ad = *(*int32)(unsafe.Add(b, uint32(D)))
	if ad <= e {
		goto k
	}
	if uint32(ad) <= uint32(e) {
		goto b
	}
	b7 = *(*int32)(unsafe.Add(b, uint32(D)+8))
	if uint32(b7) <= uint32(e) {
		goto b
	}
	b8 = *(*int32)(unsafe.Add(b, uint32(D)+4))
	k = *(*int64)(unsafe.Add(b, uint32(d+b8+e<<3)))
	if k == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(k) {
		goto S
	}
	L = 1
	O = base.F64_reinterpret_i64(k)
y:
	p = e + 1
	w = L
	x = O
l:
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = w
	*(*float64)(unsafe.Add(b, uint32(a)+1328)) = x
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = dR
	Fn8778(m, a+1024, a+128)
	b = m.M
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	if 1 < uint64(a7+-1) {
		goto T
	}
	bl = *(*float64)(unsafe.Add(b, uint32(a)+1024))
	bm = float64(0)
	if base.F64_gt(bl, bm)|base.F64_lt(bl, bm) == 1 {
		goto m
	}
z:
	dY = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a))) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = d1
	Fn8871(m, a+3552, a+16, a)
	b = m.M
	ci = m.ExcPending
	if ci == 0 {
		e = p
		goto x
	}
a:
	return
e:
	ay = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = ay
	goto f
d:
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	if cx != 0 {
		goto U
	}
	d6 = *(*float64)(unsafe.Add(b, uint32(a)+1456))
	if base.I32_trunc_sat_f64_u(d6) == 0 {
		goto V
	}
U:
	Fn10117(m)
	b = m.M
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = cz
	Fn9116(m, a+3552, a+832)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
V:
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = cB
	Fn8796(m, a+992, a+816)
	b = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = 0
	ao = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = ao
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	if cC != ao {
		goto W
	}
	d7 = *(*float64)(unsafe.Add(b, uint32(a)+992))
	if base.F64_gt(d7, float64(0)) != 0 {
		goto A
	}
B:
	ax = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ax
	*(*int64)(unsafe.Add(b, uint32(l0))) = ax
	m.G0 = a + 3568
	return
E:
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = cr
	Fn9207(m, a+3552, a+864)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = ct
	d5 = *(*float64)(unsafe.Add(b, uint32(a)+1456))
	z = d + base.I32_trunc_sat_f64_u(d5)
	bx = *(*int32)(unsafe.Add(b, uint32(z)))
	if uint32(bx) < 3 {
		goto n
	}
	by = *(*int32)(unsafe.Add(b, uint32(z)+8))
	if uint32(by) <= 2 {
		goto n
	}
	bz = *(*int32)(unsafe.Add(b, uint32(z)+4))
	h = *(*int64)(unsafe.Add(b, uint32(d+bz)+16))
	if h == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(h) {
		goto X
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = h
o:
	an = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	if 1 < uint64(an+-1) {
		goto Y
	}
	bf = *(*float64)(unsafe.Add(b, uint32(a)+1184))
	bg = float64(0)
	if base.F64_gt(bf, bg)|base.F64_lt(bf, bg) != 1 {
		goto p
	}
	goto d
F:
	if g&4398046511104 != 0 {
		T = a + 3552
		*(*int64)(unsafe.Add(b, uint32(T)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(T))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3552)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto f
n:
	am = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = am
	goto o
X:
	if h&4398046511104 != 0 {
		U = a + 1184
		*(*int64)(unsafe.Add(b, uint32(U)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(U))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1184)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto o
p:
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	F = cw
	r = f
	goto H
Y:
	if an == 0 {
		goto p
	}
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = cv
	bA = Fn10003(m, a+848)
	b = m.M
	if bA != 0 {
		goto d
	}
	goto p
A:
	bF = *(*int32)(unsafe.Add(b, uint32(Q)))
	q = d + bF
	ap = int64(*(*uint8)(unsafe.Add(b, uint32(q)+256)))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = ap
	d8 = *(*float64)(unsafe.Add(b, uint32(q)+248))
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = d8
	t = 0
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = t
	aq = int64(*(*uint8)(unsafe.Add(b, uint32(q)+uint32(_consts[91]))))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = aq
	d9 = *(*float64)(unsafe.Add(b, uint32(q)+uint32(_consts[92])))
	*(*float64)(unsafe.Add(b, uint32(a)+1440)) = d9
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = cH
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = t
	cI = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	cJ = *(*int64)(unsafe.Add(b, uint32(l2)))
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = cK
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = cJ
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = cI
	Fn9876(m, a+1408, a+768, a+752, a+736, a+720)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = cM
	Fn10157(m, a+3552, a+704, 594416, 6065448)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = ar
	Fn10157(m, a+3552, a+688, 183536, 6065520)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = at
	Fn10157(m, a+3552, a+672, 111736, 6065592)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = aw
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = cO
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = av
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = cQ
	Fn9901(m, a+3552, a+656, a+640, a+624)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto B
W:
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = cG
	bD = Fn10149(m, a+800, a+784)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD != 1 {
		goto B
	}
	goto A
g:
	aN = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = aN
	goto h
C:
	da = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = db
	if X != 67 {
		goto Z
	}
	aJ = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = aJ
	aK = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = aK
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = dd
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aK
	Fn9060(m, a+3552, a+400, a+384)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = df
	J = I
	goto w
aa:
	aH = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = aH
	aI = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = aI
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = c7
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aI
	Fn9060(m, a+3552, a+464, a+448)
	b = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = c9
	goto C
v:
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = cZ
	Fn9207(m, a+3552, a+528)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = c3
	Fn9207(m, a+3552, a+512)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = c5
	Z = base.B2i32(aE == 0) | base.B2i32(V != 0)
	aV = H
	goto M
t:
	X = o & -129
	if X == 67 {
		goto aa
	}
	aF = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = aF
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = cX
	aG = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aF
	Fn9878(m, a+1392, a+496, a+480)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto C
I:
	if i&4398046511104 != 0 {
		W = a + 3552
		*(*int64)(unsafe.Add(b, uint32(W)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(W))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3552)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto h
Z:
	aL = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = aL
	aM = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = aM
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = dh
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aM
	Fn9878(m, a+3552, a+432, a+416)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = dj
	J = I
	goto w
i:
	aS = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = aS
	goto j
K:
	if j&4398046511104 != 0 {
		Y = a + 3552
		*(*int64)(unsafe.Add(b, uint32(Y)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(Y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3552)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto j
k:
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	if d2 != 0 {
		goto ab
	}
	if B == 0 {
		f = r
		goto c
	}
ab:
	Fn10117(m)
	b = m.M
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = d4
	Fn9116(m, a+3552, a+160)
	b = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	f = r
	goto c
R:
	dM = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = dN
	Fn9207(m, a+3552, a+192)
	b = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	P = *(*float64)(unsafe.Add(b, uint32(a)+3552))
	cb = *(*int32)(unsafe.Add(b, uint32(C)))
	if uint32(cb) < 3 {
		goto q
	}
	cc = *(*int32)(unsafe.Add(b, uint32(C)+8))
	if uint32(cc) <= 2 {
		goto q
	}
	cd = *(*int32)(unsafe.Add(b, uint32(C)+4))
	l = *(*int64)(unsafe.Add(b, uint32(d+cd)+16))
	if l == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(l) {
		goto ac
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = l
r:
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	if 1 < uint64(a6+-1) {
		goto ad
	}
	bj = *(*float64)(unsafe.Add(b, uint32(a)+1040))
	bk = float64(0)
	if base.F64_gt(bj, bk)|base.F64_lt(bj, bk) != 1 {
		p = e
		w = N
		x = P
		goto l
	}
	goto k
b:
	*(*float64)(unsafe.Add(b, uint32(a)+1056)) = base.F64_convert_i32_u(ac)
	a4 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = a4
	dK = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = dK
	Fn9424(m, a+3552, a+144, e)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	dL = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	eh = *(*float64)(unsafe.Add(b, uint32(a)+3552))
	L = dL
	O = eh
	goto y
S:
	if k&4398046511104 == 0 {
		goto ae
	}
	ae = a + 3552
	*(*int64)(unsafe.Add(b, uint32(ae)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(ae))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	eg = *(*float64)(unsafe.Add(b, uint32(a)+3552))
	K = dJ
	bi = eg
af:
	if base.I32_wrap_i64(K) != 0 {
		L = K
		O = bi
		goto y
	}
	goto b
ae:
	K = int64(uint64(k)>>43) & 255
	bi = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto af
q:
	a5 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = a5
	goto r
ac:
	if l&4398046511104 != 0 {
		af = a + 1040
		*(*int64)(unsafe.Add(b, uint32(af)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(af))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1040)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto r
ad:
	if a6 == 0 {
		p = e
		w = N
		x = P
		goto l
	}
	dO = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = dP
	ce = Fn10003(m, a+176)
	b = m.M
	if ce != 0 {
		goto k
	}
	p = e
	w = N
	x = P
	goto l
m:
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = a9
	ba = 4676515423024316416
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = ba
	bb = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bb
	Fn9303(m, a+3552, a+96, a+80, -130334799)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bc
	dU = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = dX
	Fn9870(m, a+3552, a+64, a+48, a+32)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	e = p
	goto x
T:
	if a7 == 0 {
		goto z
	}
	dS = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = dT
	cf = Fn10003(m, a+112)
	b = m.M
	if cf == 0 {
		goto z
	}
	goto m
	goto m
}
func Fn9758(m *base.Module) {
	b := m.M
	var a2, a, a3, a4, a5, a6, c, a7, a8, a9, l, ba, bb, bc, n, h int32
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY int32
	var o, bZ, b0, p, j, b1, b2, b3, b4, b5, b6, b7, q, r, i, b8 int32
	var b9, ca, cb int32
	var s, t, d, cc, cd, u, v, e, ce, cf, w, x, f, cg, ch, y int64
	var ci, cj, ck, z, A, B, C, D, cl, cm, cn, E, F, G, co, cp int64
	var cq, H, I, J, cr, cs, ct, K, L, N, cu, cv, cw, O, P, Q int64
	var cx, cy, cz, R, S, T, cA, cB, cC, U, V, W, cD, cE, cF, X int64
	var Y, Z, cG, cH, cI, aa, ab, ac, cJ, cK, cL, ad, ae, af, cM, cN int64
	var cO, ag, ah, ai, cP, cQ, cR, aj, ak, al, cS, cT, cU, am, an, ao int64
	var cV, cW, cX, ap, aq, ar, cY, cZ, c0, as, at, au, c1, c2, c3, av int64
	var aw, ax, c4, c5, c6, ay, az, aA, c7, c8, c9, aB, aC, aD, da, db int64
	var dc, aE, aF, aG, dd, de, df, aH, aI, aJ, dg, dh, di, dj, dk, dl int64
	var dm, aK, aL, aM, aN, aO, aP, aQ, dn, do, dp, dq, dr, aR, ds, dt int64
	var du, dv, dw, dx, dy, aS, aT, dz, dA, dB, dC, dD, dE, dF, dG, aU int64
	var aV, dH, dI, dJ, k, aW, aX, dK, dL, dM, dN, dO, dP, g, aY, aZ int64
	var dQ, dR int64
	var a0, dS, a1, dT, dU float64
	_, _, _ = bY, b6, b7
	a2 = m.G0
	a = a2 - 2512
	m.G0 = a
	s = 4697620514359738368
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = s
	t = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = t
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = d
	Fn9732(m, a+2496, a+1472, a+1456, a+1440)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, _consts[93])) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, _consts[94])) = cd
	u = 4697621098475290624
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = u
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = v
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = e
	Fn9732(m, a+2496, a+1424, a+1408, a+1392)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, _consts[95])) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, _consts[96])) = cf
	w = 4697621991828488192
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = w
	x = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = x
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = f
	Fn9732(m, a+2496, a+1376, a+1360, a+1344)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, _consts[97])) = cg
	a6 = 0
	ch = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, _consts[98])) = ch
	c = *(*int32)(unsafe.Add(b, _consts[99]))
	a7 = Fn10113(m, c+75, a6)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2496)) = base.F64_convert_i32_u(a7)
	y = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = y
	ci = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = ci
	Fn9733(m, a+2480, a+1328)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, _consts[100])) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, _consts[101])) = ck
	z = 4698057604591517696
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = z
	A = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = A
	B = 4645322278144311296
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = B
	C = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = C
	Fn9303(m, a+2480, a+1312, a+1296, 132808088)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	l = 0
	ba = Fn10113(m, c+77, l)
	b = m.M
	bb = Fn10113(m, c+78, l)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = 6
	a0 = base.F64_convert_i32_u(bb)
	*(*float64)(unsafe.Add(b, uint32(a)+2464)) = a0
	bc = Fn10113(m, c+79, l)
	b = m.M
	Fn9120(m, a+2448, 22)
	b = m.M
	n = *(*int32)(unsafe.Add(b, _consts[0]))
	dS = *(*float64)(unsafe.Add(b, uint32(a)+2448))
	h = n + base.I32_trunc_sat_f64_u(dS)
	*(*float64)(unsafe.Add(b, uint32(h)+32)) = a0
	bd = 6
	*(*uint8)(unsafe.Add(b, uint32(h)+16)) = uint8(bd)
	*(*float64)(unsafe.Add(b, uint32(h)+24)) = base.F64_convert_i32_u(ba)
	*(*float64)(unsafe.Add(b, uint32(h)+40)) = base.F64_convert_i32_u(bc)
	be = 1542
	*(*uint16)(unsafe.Add(b, uint32(h)+17)) = uint16(be)
	bf = 3
	*(*uint16)(unsafe.Add(b, uint32(h))) = uint16(bf)
	bg = Fn10115(m, 1142312)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2272)) = base.F64_convert_i32_u(bg)
	D = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = D
	cl = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = cn
	Fn9394(m, a+2256, a+1280, 6347328, a+1264)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = Fn10113(m, c+80, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2224)) = base.F64_convert_i32_u(bi)
	E = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = E
	F = 4697657176200577024
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = F
	G = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = G
	co = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = cq
	Fn9217(m, a+2256, a+1248, a+1232, a+1216)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = Fn10113(m, c+81, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2192)) = base.F64_convert_i32_u(bk)
	H = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = H
	I = 4697653671507263488
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = I
	J = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = J
	cr = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = ct
	Fn9217(m, a+2256, a+1200, a+1184, a+1168)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = Fn10113(m, c+82, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2160)) = base.F64_convert_i32_u(bm)
	K = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = K
	L = 4697655080256536576
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = L
	N = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = N
	cu = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = cw
	Fn9217(m, a+2256, a+1152, a+1136, a+1120)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = Fn10113(m, c+83, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2128)) = base.F64_convert_i32_u(bo)
	O = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = O
	P = 4697653740226740224
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = P
	Q = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = Q
	cx = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = cz
	Fn9217(m, a+2256, a+1104, a+1088, a+1072)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = Fn10113(m, c+84, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2096)) = base.F64_convert_i32_u(bq)
	R = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = R
	S = 4697653808946216960
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = S
	T = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = T
	cA = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = cC
	Fn9217(m, a+2256, a+1056, a+1040, a+1024)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = Fn10113(m, c+85, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2064)) = base.F64_convert_i32_u(bs)
	U = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = U
	V = 4697654667939676160
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = V
	W = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = W
	cD = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = cF
	Fn9217(m, a+2256, a+1008, a+992, a+976)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = Fn10113(m, c+86, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2032)) = base.F64_convert_i32_u(bu)
	X = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = X
	Y = 4697655389494181888
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = Y
	Z = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = Z
	cG = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = cI
	Fn9217(m, a+2256, a+960, a+944, a+928)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = Fn10113(m, c+87, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2000)) = base.F64_convert_i32_u(bw)
	aa = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = aa
	ab = 4697655458213658624
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = ab
	ac = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = ac
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = cL
	Fn9217(m, a+2256, a+912, a+896, a+880)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = Fn10113(m, c+88, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1968)) = base.F64_convert_i32_u(by)
	ad = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = ad
	ae = 4697652812513804288
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = ae
	af = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = af
	cM = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = cO
	Fn9217(m, a+2256, a+864, a+848, a+832)
	b = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = Fn10113(m, c+89, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1936)) = base.F64_convert_i32_u(bA)
	ag = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = ag
	ah = 4697519874686058496
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = ah
	ai = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = ai
	cP = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = cR
	Fn9217(m, a+2256, a+816, a+800, a+784)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = Fn10113(m, c+90, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1904)) = base.F64_convert_i32_u(bC)
	aj = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = aj
	ak = 4697519531088674816
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = ak
	al = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = al
	cS = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = cU
	Fn9217(m, a+2256, a+768, a+752, a+736)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = Fn10113(m, c+91, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1872)) = base.F64_convert_i32_u(bE)
	am = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = am
	an = 4697520458801610752
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = an
	ao = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = ao
	cV = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = cX
	Fn9217(m, a+2256, a+720, a+704, a+688)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = Fn10113(m, c+92, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1840)) = base.F64_convert_i32_u(bG)
	ap = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = ap
	aq = 4697657244920053760
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = aq
	ar = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = ar
	cY = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = c0
	Fn9432(m, a+2256, a+672, a+656, a+640)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = Fn10113(m, c+93, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1808)) = base.F64_convert_i32_u(bI)
	as = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = as
	at = 4697657313639530496
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = at
	au = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = au
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = c3
	Fn9432(m, a+2256, a+624, a+608, a+592)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = Fn10113(m, c+94, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1776)) = base.F64_convert_i32_u(bK)
	av = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = av
	aw = 4697657416718745600
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = aw
	ax = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = ax
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = c6
	Fn9432(m, a+2256, a+576, a+560, a+544)
	b = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = Fn10113(m, c+95, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1744)) = base.F64_convert_i32_u(bM)
	ay = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = ay
	az = 4697657519797960704
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = az
	aA = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aA
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = c9
	Fn9432(m, a+2256, a+528, a+512, a+496)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = Fn10113(m, c+96, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1712)) = base.F64_convert_i32_u(bO)
	aB = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = aB
	aC = 4697657657236914176
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = aC
	aD = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aD
	da = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = dc
	Fn9432(m, a+2256, a+480, a+464, a+448)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = Fn10113(m, c+97, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1680)) = base.F64_convert_i32_u(bQ)
	aE = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = aE
	aF = 4697657725956390912
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = aF
	aG = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aG
	dd = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = df
	Fn9432(m, a+2256, a+432, a+416, a+400)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = Fn10113(m, c+98, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1648)) = base.F64_convert_i32_u(bS)
	aH = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = aH
	aI = 4697658035194036224
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = aI
	aJ = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aJ
	dg = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = di
	Fn9432(m, a+2256, a+384, a+368, a+352)
	b = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = dm
	Fn9736(m, a+2256, a+336, a+320)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aK = 4698057604591517696
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = aK
	aL = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = aL
	aM = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = aM
	aN = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = aN
	aO = 4697659443943309312
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = aO
	aP = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aP
	Fn9738(m, a+2256, a+304, a+288, a+272)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = Fn10113(m, c+100, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2496)) = base.F64_convert_i32_u(bW)
	aQ = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aQ
	dn = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = dn
	Fn9733(m, a+2256, a+256)
	b = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = 8
	do = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, _consts[102])) = do
	o = 0
	dp = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, _consts[103])) = dp
	dq = *(*int64)(unsafe.Add(b, _consts[104]))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = dq
	dr = *(*int64)(unsafe.Add(b, _consts[105]))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = dr
	bZ = Fn10113(m, c+103, o)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = 6
	a1 = base.F64_convert_i32_u(bZ)
	*(*float64)(unsafe.Add(b, uint32(a)+2480)) = a1
	b0 = Fn10113(m, c+104, o)
	b = m.M
	p = 2
	Fn9120(m, a+2464, p)
	b = m.M
	dT = *(*float64)(unsafe.Add(b, uint32(a)+2464))
	j = n + base.I32_trunc_sat_f64_u(dT)
	*(*float64)(unsafe.Add(b, uint32(j)+32)) = base.F64_convert_i32_u(b0)
	*(*float64)(unsafe.Add(b, uint32(j)+24)) = a1
	b1 = 1542
	*(*uint16)(unsafe.Add(b, uint32(j)+16)) = uint16(b1)
	*(*uint16)(unsafe.Add(b, uint32(j))) = uint16(p)
	b2 = Fn10115(m, 1155872)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1600)) = base.F64_convert_i32_u(b2)
	aR = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aR
	ds = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = du
	Fn9394(m, a+2256, a+240, 6347328, a+224)
	b = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = dy
	Fn9736(m, a+2256, a+208, a+192)
	b = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	aS = 4697715381597372416
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = aS
	aT = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aT
	dz = *(*int64)(unsafe.Add(b, _consts[104]))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = dz
	dA = *(*int64)(unsafe.Add(b, _consts[105]))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = dA
	Fn9737(m, a+2256, a+176, a+160)
	b = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = 0
	dB = *(*int64)(unsafe.Add(b, _consts[106]))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = dB
	b7 = 8
	dC = *(*int64)(unsafe.Add(b, _consts[107]))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = dC
	dD = *(*int64)(unsafe.Add(b, _consts[104]))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = dD
	dE = *(*int64)(unsafe.Add(b, _consts[105]))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = dE
	q = a + 2256
	r = 4
	Fn9120(m, q, r)
	b = m.M
	dF = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = dG
	dU = *(*float64)(unsafe.Add(b, uint32(a)+2464))
	i = n + base.I32_trunc_sat_f64_u(dU)
	aU = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(i)+32)) = aU
	*(*int64)(unsafe.Add(b, uint32(i)+24)) = 4698057604591517696
	*(*int64)(unsafe.Add(b, uint32(i)+40)) = 0
	*(*int64)(unsafe.Add(b, uint32(i)+48)) = aU
	*(*int32)(unsafe.Add(b, uint32(i)+16)) = 33686022
	*(*uint16)(unsafe.Add(b, uint32(i))) = uint16(r)
	b8 = Fn10115(m, 1155928)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1568)) = base.F64_convert_i32_u(b8)
	aV = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aV
	dH = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = dJ
	Fn9394(m, q, a+144, 6347328, a+128)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = k
	aW = 4697715415957110784
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = aW
	aX = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aX
	dK = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = dP
	Fn9933(m, a+2256, a+112, a+96, a+80, a+64, a+48)
	b = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = g
	aY = 4697715690835017728
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = aY
	aZ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a))) = aY
	Fn9405(m, a+2256, a+32, a+16, a)
	b = m.M
	cb = m.ExcPending
	if cb == 0 {
		dQ = *(*int64)(unsafe.Add(b, uint32(a)+2264))
		*(*int64)(unsafe.Add(b, _consts[108])) = dQ
		dR = *(*int64)(unsafe.Add(b, uint32(a)+2256))
		*(*int64)(unsafe.Add(b, _consts[109])) = dR
		m.G0 = a + 2512
		return
	}
a:
	return
}
