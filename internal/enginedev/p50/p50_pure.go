package p50

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/enginedev/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/enginedev/p49"
	"math"
	"unsafe"
)

func Fn505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, bW, b, at, d, c, e, f, l, y, bX, bY, bZ, k, b0, b1 int32
	var S, au, b2, b3, av, aw, b4, b5, ax, T, U, G, ay, b6, b7, az int32
	var b8, aA, b9, aB, aC, V, ca, W, X, cb, aD, cc, cd, aE, Y, Z int32
	var H, aF, ce, cf, aG, cg, aH, ch, aI, aJ, z, aK, o, ci, cj, N int32
	var aL, ck, aM, aa, p, aN, cl, ab, I, aO, cm, cn, aP, aQ, co, cp int32
	var aR, ac, ad, J, aS, cq, cr, aT, cs, aU, ct, aV, aW, q, r, O int32
	var aX, ae, cu, cv, cw, cx, cy, cz, cA, aY, cB, cC, cD, aZ, a0, a1 int32
	var cE, cF, cG, cH, cI, cJ, a2, a3, a4, a5, cK, s, t, af, cL, cM int32
	var cN, a6, A, cO, cP, cQ, cR, cS, cT, cU, a7, a8, cV, cW, a9, ag int32
	var ah, K, ba, cX, cY, bb, cZ, bc, c0, bd, be, bf, u, c1, c2, P int32
	var bg, c3, bh, ai, B, bi, c4, aj, Q, bj, c5, c6, bk, bl, c7, c8 int32
	var bm, ak, al, L, bn, c9, da, bo, db, bp, dc, bq, br, C, D, bs int32
	var am, dd, de, df, dg, dh, di, dj, bt, dk, dl, dm, dn, do, dp, dq int32
	var dr, ds, dt, du, dv, bu, bv, an, bw, bx, dw, ao, dx, dy, dz, dA int32
	var dB, dC int32
	var n, dD, dE, by, dF, dG, bz, dH, dI, dJ, dK, dL, dM, dN, dO, dP int64
	var dQ, dR, g, dS, dT, dU, dV, dW, dX, dY, dZ, h, d0, d1, d2, d3 int64
	var d4, d5, d6, d7, d8, d9, ea, eb, bA, bB, ec, ed, ee, ef, R, eg int64
	var bC, bD, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu int64
	var ev, bE, i, ew, ex, ey, ez, eA, eB, eC, eD, bF, j, eE, eF, eG int64
	var eH, eI, eJ, eK, eL, eM, eN, bG, bH, eO, eP, eQ, bI int64
	var bJ, eR, bK, bL, bM, E, bN, ap, bO, eS, v, bP, aq, bQ, eT, eU float64
	var bR, F, bS, ar, bT, eV, w, bU, as, bV, eW float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = b3, b5, b6, cb, cd, ce, cn, cp, cq, cw, cz, cF, cK, cU, cW, cX
	_, _, _, _, _, _, _ = c6, c8, c9, df, di, dn, dp
	x = 0
	bW = m.G0
	b = bW - 3840
	m.G0 = b
	at = -1
	d = x
	c = x
	e = x
	f = x
	l = x
	y = x
v:
	switch at + -1 {
	case 0:
		V = y
		goto f
	case 1:
		z = l
		aK = y
		goto g
	case 2:
		q = e
		r = f
		O = l
		aX = y
		goto h
	case 3:
		bf = y
		goto i
	case 4:
		C = d
		D = c
		bs = y
		goto j
	default:
	}
	if 33030144 <= uint32(b+1632) {
		goto k
	}
	bX = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bX-(b+1632)) < 131073 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = f
	bY = l & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+3839)) = uint8(bY)
	Fn1427(m, b+1632)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
k:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = f
	k = l & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+3839)) = uint8(k)
	dD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dE
	Fn3806(m, b+1520, b+888, 88000, 1172744)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = by
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+3839)) = uint8(k)
	dF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dG
	Fn3806(m, b+1504, b+872, 149120, 1172816)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bz
	eR = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = eR
	S = base.I32_wrap_i64(by)
	if S != 7 {
		goto w
	}
	if base.I32_trunc_sat_f64_u(bJ) == 0 {
		goto c
	}
w:
	au = base.I32_wrap_i64(bz)
	if au != 33 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+3839)) = uint8(k)
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dI
	Fn1896(m, b+1488, b+856)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+3839)) = uint8(k)
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dK
	b2 = Fn3786(m, b+840, 26696, 8)
	a = m.M
	bL = base.F64_convert_i32_s(b2)
y:
	if base.F64_eq(bL, float64(0)) != 0 {
		goto z
	}
	b3 = 0
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	aw = av + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = aw
	b4 = *(*int32)(unsafe.Add(a, _consts[2]))
	if av < b4 {
		aA = aw
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+3839)) = uint8(k)
	b5 = 0
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	T = *(*int32)(unsafe.Add(a, _consts[2]))
	if ax <= T {
		ay = T
		goto A
	}
	U = T
B:
	if U != 0 {
		goto C
	}
	G = 8
D:
	if G < ax {
		U = G
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = G
	ay = G
A:
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[3]))
	az = Fn1423(m, b7, ay*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[3])) = az
	if az != 0 {
		goto E
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bI = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bI
	*(*int64)(unsafe.Add(a, uint32(l0))) = bI
	m.G0 = b + 3840
	return
c:
	goto F
a:
	dv = int32(m.ExcTag)
	eQ = int64(m.ExcVals[0])
	m.ExcPending = 0
	if dv == 0 {
		goto G
	}
	m.ExcPending = 1
H:
	return
d:
	bG = 7
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bG
	bH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+3839)) = uint8(k)
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bG
	Fn1559(m, b+1552, b+456, 91560, b+440, 1173176, 1)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto c
I:
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+3839)) = uint8(k)
	Fn3694(m, 42, 85048)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto b
J:
	dp = 0
	dq = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = dq + -1
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = f
	dr = l & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+3839)) = uint8(dr)
	eI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	eL = *(*int64)(unsafe.Add(a, uint32(l3)))
	eM = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = eK
	eN = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = eN
	Fn1376(m, b+928, l1, b+792, b+776, b+760)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto c
m:
	dn = 0
	do = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = do + -1
	goto c
K:
	bF = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bF
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+3839)) = uint8(u)
	eE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = j
	Fn488(m, b+944, l1, b+568, b+552, b+536, b+520, b+504, b+488, b+472)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto m
j:
	if bs != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = f
	am = l & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+3839)) = uint8(am)
	Fn496(m, b+1152, l1)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	bE = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bE
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+3839)) = uint8(am)
	ew = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = i
	Fn488(m, b+1056, l1, b+680, b+664, b+648, b+632, b+616, b+600, b+584)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	df = 0
	dg = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = dg + -1
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+3839)) = uint8(am)
	Fn495(m, b+1040, l1)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto m
i:
	if bf != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = f
	u = l & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+3839)) = uint8(u)
	ep = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = eq
	Fn3806(m, b+3800, b+744, 123240, 1172888)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, _consts[6]))
	P = c2 + l1
	bR = *(*float64)(unsafe.Add(a, uint32(P)+3368))
	*(*float64)(unsafe.Add(a, uint32(b)+3784)) = bR
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(P)+3376)))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = base.I64_extend_i32_u(bg) & 255
	er = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	if er != 1 {
		goto M
	}
	bh = b + 3800
N:
	F = *(*float64)(unsafe.Add(a, uint32(bh)))
	if base.F64_lt(base.F64_abs(F), float64(9.223372036854776e+18)) == 0 {
		goto O
	}
	B = d
	bi = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(F))
P:
	if bg&255 == 1 {
		w = bR
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+3839)) = uint8(u)
	eu = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ev
	Fn1523(m, b+3752, b+712)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	eV = *(*float64)(unsafe.Add(a, uint32(b)+3752))
	w = eV
Q:
	if base.F64_lt(base.F64_abs(w), float64(9.223372036854776e+18)) == 0 {
		goto R
	}
	Q = c
	bj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(w))
S:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(P)+3424)))
	if c5 != 1 {
		goto T
	}
	eW = *(*float64)(unsafe.Add(a, uint32(P)+3416))
	if base.F64_eq(eW, base.F64_convert_i32_s(bj&bi)) != 0 {
		goto K
	}
T:
	c6 = 0
	bk = *(*int32)(unsafe.Add(a, _consts[1]))
	bl = bk + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = bl
	c7 = *(*int32)(unsafe.Add(a, _consts[2]))
	if bk < c7 {
		bp = bl
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+3839)) = uint8(u)
	c8 = 0
	bm = *(*int32)(unsafe.Add(a, _consts[1]))
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	if bm <= ak {
		bn = ak
		goto U
	}
	al = ak
V:
	if al != 0 {
		goto W
	}
	L = 8
X:
	if L < bm {
		al = L
		goto V
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = L
	bn = L
U:
	c9 = 0
	da = *(*int32)(unsafe.Add(a, _consts[3]))
	bo = Fn1423(m, da, bn*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[3])) = bo
	if bo != 0 {
		goto Y
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	switch S {
	case 0:
		goto I
	case 1, 2, 3, 4, 5:
		goto d
	case 6:
		goto Z
	default:
	}
	if S != 33 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+3839)) = uint8(k)
	el = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = em
	Fn1896(m, b+1168, b+824)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+3839)) = uint8(k)
	en = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = eo
	cT = Fn3786(m, b+808, 26696, 8)
	a = m.M
	if cT == 0 {
		goto d
	}
Z:
	cU = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[1]))
	a8 = a7 + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = a8
	cV = *(*int32)(unsafe.Add(a, _consts[2]))
	if a7 < cV {
		bc = a8
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+3839)) = uint8(k)
	cW = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = *(*int32)(unsafe.Add(a, _consts[2]))
	if a9 <= ag {
		ba = ag
		goto aa
	}
	ah = ag
ab:
	if ah != 0 {
		goto ac
	}
	K = 8
ad:
	if K < a9 {
		ah = K
		goto ab
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = K
	ba = K
aa:
	cX = 0
	cY = *(*int32)(unsafe.Add(a, _consts[3]))
	bb = Fn1423(m, cY, ba*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[3])) = bb
	if bb != 0 {
		goto ae
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cL != 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = t
	cM = af & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+3839)) = uint8(cM)
	Fn3694(m, 42, 85048)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto b
ag:
	cK = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = W + -1
	ea = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ea
	eb = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = eb
	s = e
	t = f
	af = X
	goto p
q:
	*(*int32)(unsafe.Add(a, _consts[1])) = a5 + -1
	s = a2
	t = a3
	af = a4
	goto p
ah:
	cF = 0
	cG = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = cG + -1
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = f
	cH = z & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+3839)) = uint8(cH)
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	d7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	d8 = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d6
	d9 = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d9
	Fn1376(m, b+1248, l1, b+424, b+408, b+392)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[1]))
	a2 = e
	a3 = f
	a4 = z
	a5 = cJ
	goto q
r:
	cE = *(*int32)(unsafe.Add(a, _consts[1]))
	a2 = aZ
	a3 = a0
	a4 = a1
	a5 = cE + -1
	goto q
ai:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+3839)) = uint8(o)
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	Fn488(m, b+1264, l1, b+200, b+184, b+168, b+152, b+136, b+120, b+104)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	aZ = I
	a0 = p
	a1 = z
	goto r
h:
	if aX != 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = r
	ae = O & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+3839)) = uint8(ae)
	Fn496(m, b+1472, l1)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+3839)) = uint8(ae)
	dS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	Fn488(m, b+1376, l1, b+312, b+296, b+280, b+264, b+248, b+232, b+216)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = 0
	cx = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = cx + -1
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+3839)) = uint8(ae)
	Fn495(m, b+1360, l1)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	aZ = q
	a0 = r
	a1 = O
	goto r
g:
	if aK != 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = f
	o = z & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+3839)) = uint8(o)
	dL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dM
	Fn3806(m, b+3736, b+376, 123240, 1172888)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, _consts[6]))
	N = cj + l1
	bM = *(*float64)(unsafe.Add(a, uint32(N)+3368))
	*(*float64)(unsafe.Add(a, uint32(b)+3720)) = bM
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(N)+3376)))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = base.I64_extend_i32_u(aL) & 255
	dN = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	if dN != 1 {
		goto ak
	}
	aM = b + 3736
al:
	E = *(*float64)(unsafe.Add(a, uint32(aM)))
	if base.F64_lt(base.F64_abs(E), float64(9.223372036854776e+18)) == 0 {
		goto am
	}
	p = f
	aN = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(E))
an:
	if aL&255 == 1 {
		v = bM
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+3839)) = uint8(o)
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dR
	Fn1523(m, b+3688, b+344)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	eS = *(*float64)(unsafe.Add(a, uint32(b)+3688))
	v = eS
ao:
	if base.F64_lt(base.F64_abs(v), float64(9.223372036854776e+18)) == 0 {
		goto ap
	}
	I = e
	aO = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
aq:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(N)+3424)))
	if cm != 1 {
		goto ar
	}
	eT = *(*float64)(unsafe.Add(a, uint32(N)+3416))
	if base.F64_eq(eT, base.F64_convert_i32_s(aO&aN)) != 0 {
		goto ai
	}
ar:
	cn = 0
	aP = *(*int32)(unsafe.Add(a, _consts[1]))
	aQ = aP + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = aQ
	co = *(*int32)(unsafe.Add(a, _consts[2]))
	if aP < co {
		aU = aQ
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+3839)) = uint8(o)
	cp = 0
	aR = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = *(*int32)(unsafe.Add(a, _consts[2]))
	if aR <= ac {
		aS = ac
		goto as
	}
	ad = ac
at:
	if ad != 0 {
		goto au
	}
	J = 8
av:
	if J < aR {
		ad = J
		goto at
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = J
	aS = J
as:
	cq = 0
	cr = *(*int32)(unsafe.Add(a, _consts[3]))
	aT = Fn1423(m, cr, aS*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[3])) = aT
	if aT != 0 {
		goto aw
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ca = 0
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	X = base.B2i32(V == ca)
	if V != 0 {
		goto ag
	}
	cb = 0
	aD = W + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = aD
	cc = *(*int32)(unsafe.Add(a, _consts[2]))
	if W < cc {
		aH = aD
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+3839)) = uint8(X)
	cd = 0
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = *(*int32)(unsafe.Add(a, _consts[2]))
	if aE <= Y {
		aF = Y
		goto ax
	}
	Z = Y
ay:
	if Z != 0 {
		goto az
	}
	H = 8
aA:
	if H < aE {
		Z = H
		goto ay
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = H
	aF = H
ax:
	ce = 0
	cf = *(*int32)(unsafe.Add(a, _consts[3]))
	aG = Fn1423(m, cf, aF*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[3])) = aG
	if aG != 0 {
		goto aB
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if au == 6 {
		goto aC
	}
	bK = float64(0)
aD:
	bL = bK
	goto y
aC:
	bK = float64(1)
	goto aD
l:
	b9 = *(*int32)(unsafe.Add(a, _consts[3]))
	aB = b9 + aA*164 + -164
	aC = b + 908
	if aC == 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	V = 0
	goto f
E:
	b8 = *(*int32)(unsafe.Add(a, _consts[1]))
	aA = b8
	goto l
C:
	G = U << 1
	goto D
aE:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ch = *(*int32)(unsafe.Add(a, _consts[3]))
	aI = ch + aH*164 + -164
	aJ = b + 908
	if aJ == 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	z = X
	aK = 0
	goto g
aB:
	cg = *(*int32)(unsafe.Add(a, _consts[1]))
	aH = cg
	goto t
az:
	H = Z << 1
	goto aA
aF:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+3839)) = uint8(o)
	dO = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dP
	Fn1523(m, b+3704, b+360)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	aM = b + 3704
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+3839)) = uint8(o)
	if 9218868437227405311 < base.I64_reinterpret_f64(E)&9223372036854775807 {
		aa = 0
		goto aG
	}
	bN = float64(4.294967296e+09)
	ap = base.F64_copysign(base.F64_sub(E, base.F64_mul(base.F64_trunc(base.F64_mul(E, float64(2.3283064365386963e-10))), bN)), E)
	if base.F64_lt(ap, float64(0)) != 0 {
		goto aH
	}
	bO = ap
aI:
	aa = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bO))
aG:
	p = aa
	aN = aa
	goto an
aH:
	bO = base.F64_add(ap, bN)
	goto aI
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+3839)) = uint8(o)
	if 9218868437227405311 < base.I64_reinterpret_f64(v)&9223372036854775807 {
		ab = 0
		goto aJ
	}
	bP = float64(4.294967296e+09)
	aq = base.F64_copysign(base.F64_sub(v, base.F64_mul(base.F64_trunc(base.F64_mul(v, float64(2.3283064365386963e-10))), bP)), v)
	if base.F64_lt(aq, float64(0)) != 0 {
		goto aK
	}
	bQ = aq
aL:
	ab = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bQ))
aJ:
	I = ab
	aO = ab
	goto aq
aK:
	bQ = base.F64_add(aq, bP)
	goto aL
s:
	ct = *(*int32)(unsafe.Add(a, _consts[3]))
	aV = ct + aU*164 + -164
	aW = b + 908
	if aW == 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW
	q = I
	r = p
	O = z
	aX = 0
	goto h
aw:
	cs = *(*int32)(unsafe.Add(a, _consts[1]))
	aU = cs
	goto s
au:
	J = ad << 1
	goto av
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	cz = 0
	cA = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = cA + -1
	dW = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = dW
	dX = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = r
	aY = O & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+3839)) = uint8(aY)
	Fn495(m, b+1360, l1)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+3839)) = uint8(aY)
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dZ
	Fn3692(m, b+328)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto b
af:
	bA = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bA
	bB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = t
	a6 = 1
	A = af & a6
	*(*uint8)(unsafe.Add(a, uint32(b)+3839)) = uint8(A)
	ec = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bA
	Fn1559(m, b+1232, b+88, 149120, b+72, 1172960, a6)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+3839)) = uint8(A)
	ee = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ef
	Fn3806(m, b+1552, b+56, 147936, 1173032)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = R
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(l2))) = eg
	if R == 0 {
		goto e
	}
	if R != 7 {
		goto aN
	}
	eU = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(eU) == 0 {
		goto e
	}
aN:
	if base.I32_wrap_i64(R) != 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+3839)) = uint8(A)
	Fn3694(m, 42, 85048)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto b
e:
	if A != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+3839)) = uint8(A)
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ek
	Fn3692(m, b+8)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto b
aO:
	bC = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bC
	bD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+3839)) = uint8(A)
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bC
	Fn1559(m, b+1200, b+40, 149120, b+24, 1173104, 1)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto e
o:
	c0 = *(*int32)(unsafe.Add(a, _consts[3]))
	bd = c0 + bc*164 + -164
	be = b + 908
	if be == 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(bd))) = be
	bf = 0
	goto i
ae:
	cZ = *(*int32)(unsafe.Add(a, _consts[1]))
	bc = cZ
	goto o
ac:
	K = ah << 1
	goto ad
aP:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+3839)) = uint8(u)
	es = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = et
	Fn1523(m, b+3768, b+728)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	bh = b + 3768
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+3839)) = uint8(u)
	if 9218868437227405311 < base.I64_reinterpret_f64(F)&9223372036854775807 {
		ai = 0
		goto aQ
	}
	bS = float64(4.294967296e+09)
	ar = base.F64_copysign(base.F64_sub(F, base.F64_mul(base.F64_trunc(base.F64_mul(F, float64(2.3283064365386963e-10))), bS)), F)
	if base.F64_lt(ar, float64(0)) != 0 {
		goto aR
	}
	bT = ar
aS:
	ai = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bT))
aQ:
	B = ai
	bi = ai
	goto P
aR:
	bT = base.F64_add(ar, bS)
	goto aS
R:
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+3839)) = uint8(u)
	if 9218868437227405311 < base.I64_reinterpret_f64(w)&9223372036854775807 {
		aj = 0
		goto aT
	}
	bU = float64(4.294967296e+09)
	as = base.F64_copysign(base.F64_sub(w, base.F64_mul(base.F64_trunc(base.F64_mul(w, float64(2.3283064365386963e-10))), bU)), w)
	if base.F64_lt(as, float64(0)) != 0 {
		goto aU
	}
	bV = as
aV:
	aj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bV))
aT:
	Q = aj
	bj = aj
	goto S
aU:
	bV = base.F64_add(as, bU)
	goto aV
n:
	dc = *(*int32)(unsafe.Add(a, _consts[3]))
	bq = dc + bp*164 + -164
	br = b + 908
	if br == 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(bq))) = br
	C = B
	D = Q
	bs = 0
	goto j
Y:
	db = *(*int32)(unsafe.Add(a, _consts[1]))
	bp = db
	goto n
W:
	L = al << 1
	goto X
aW:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	di = 0
	dj = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = dj + -1
	eA = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = eA
	eB = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = f
	bt = l & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+3839)) = uint8(bt)
	Fn495(m, b+1040, l1)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3820)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3824)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3832)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+3839)) = uint8(bt)
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eD
	Fn3692(m, b+696)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto b
G:
	bu = int32(eQ)
	m.G0 = b
	bv = *(*int32)(unsafe.Add(a, uint32(bu+4)))
	an = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = b + 908
	bx = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if bx == 0 {
		goto u
	}
	if bw == 0 {
		goto u
	}
	dw = *(*int32)(unsafe.Add(a, uint32(an)))
	if dw == bw {
		goto aX
	}
	ao = 0
aY:
	if ao != 0 {
		dx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3839)))
		dy = *(*int32)(unsafe.Add(a, uint32(b)+3832))
		dz = *(*int32)(unsafe.Add(a, uint32(b)+3828))
		dA = *(*int32)(unsafe.Add(a, uint32(b)+3824))
		dB = *(*int32)(unsafe.Add(a, uint32(b)+3820))
		at = ao
		d = dA
		c = dB
		e = dz
		f = dy
		l = dx
		y = bv
		goto v
	}
	Fn21(m, an, bv)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	ao = bx
	goto aY
}
func Fn559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var aY, a, aZ, a0, L, d, l, a1, n, t, a2, N, O, P, a3, a4 int32
	var a5, a6, u, v, w, a7, Q, o, a8, p, x, a9, R, S, T, ba int32
	var e, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, U, q int32
	var bo, bp, bq, br, bs, V, h, bt, bu, bv, W, bw, bx, by, bz, bA int32
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, X, r, bL, bM, bN, bO int32
	var bP, Y, i, bQ, bR, bS, Z, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, y, z, A, b6, b7, b8, B, C, D int32
	var c, b9, ca, cb, cc, aa, ab, ac, ad, cd, ce, cf, cg, ch, ci, cj int64
	var ck, cl, cm, cn, co, E, ae, cp, cq, cr, cs, af, ct, cu, cv, cw int64
	var cx, cy, cz, ag, cA, cB, cC, cD, ah, cE, ai, aj, ak, al, am, an int64
	var cF, cG, ao, ap, cH, cI, F, G, aq, ar, cJ, cK, cL, as, cM, cN int64
	var cO, cP, cQ, H, cR, cS, cT, cU, cV, j, cW, cX, cY, cZ, c0, c1 int64
	var c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, at, au, de, av int64
	var df, dg, dh, di, dj, aw, ax, ay, az, dk, dl, dm, dn, do, dp, dq int64
	var dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, aA, aB, aC, dC, dD int64
	var dE, dF, dG, aD, aE, aF, dH, dI, dJ, dK, dL, dM, dN, aG, dO, dP int64
	var dQ, dR, dS, I, dT, dU, dV, dW, dX, k, dY, dZ, d0, d1, d2, d3 int64
	var d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, aH, aI, eg, aJ int64
	var eh, ei, ej, ek, el, aK, aL, em, en, eo, ep, eq, er, es, et, eu int64
	var ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, aM int64
	var aN, aO, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, aP int64
	var aQ, aR, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa int64
	var fb int64
	var fc, fd, fe, ff, fg, fh, s, fi, aS, aT, fj, fk, aU, aV, f, fl float64
	var J, fm, fn, fo, aW, aX, g, fp, K, fq, fr, fs, ft, fu float64
	_, _ = bo, bL
	aY = m.G0
	a = aY - 3712
	m.G0 = a
	if 33030144 <= uint32(a+1648) {
		goto m
	}
	aZ = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(aZ-(a+1648)) < 131073 {
		goto m
	}
	Fn1427(m, a+1648)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
m:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = c
	L = 0
	d = *(*int32)(unsafe.Add(b, _consts[6]))
	fc = *(*float64)(unsafe.Add(b, uint32(l3)))
	b9 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if b9 == 7 {
		goto D
	}
	l = L
E:
	if l == 0 {
		n = L
		goto F
	}
	a1 = int32(*(*uint16)(unsafe.Add(b, uint32(d+l)+6)))
	n = a1
F:
	if n == 0 {
		goto n
	}
	t = *(*int32)(unsafe.Add(b, uint32(d+n<<2&28)+uint32(_consts[7])))
	if int32(uint32(t)>>16) != n {
		goto n
	}
	a2 = *(*int32)(unsafe.Add(b, uint32(d+l)+12))
	N = d + a2
	O = t & 65535
	P = O << 3
	ca = int64(*(*uint8)(unsafe.Add(b, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = ca
	fd = *(*float64)(unsafe.Add(b, uint32(N+P+t&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+3696)) = fd
G:
	aa = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = aa
	Fn530(m, a+1632, a+1296)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(b, uint32(a)+1640))
	if a5 != 7 {
		goto o
	}
	fe = *(*float64)(unsafe.Add(b, uint32(a)+1632))
	if base.I32_trunc_sat_f64_u(fe) != 0 {
		goto o
	}
	a6 = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if a6 == 0 {
		goto H
	}
	ac = 2
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = ac
	ad = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ac
	cd = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ce
	u = a + 16
	v = *(*int32)(unsafe.Add(b, uint32(u)+8))
	if v < 6 {
		goto p
	}
	if v&2147483519 == 67 {
		goto p
	}
	ff = *(*float64)(unsafe.Add(b, uint32(u)))
	if base.B2i32(v != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ff) != 0) != 0 {
		w = u
		goto I
	}
p:
	w = a
I:
	cf = *(*int64)(unsafe.Add(b, uint32(w)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(w)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = cg
b:
	m.G0 = a + 3712
	return
a:
	return
D:
	l = base.I32_trunc_sat_f64_u(fc)
	goto E
n:
	cb = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = cc
	Fn1554(m, a+3696, a+1312, 172672, 1431008)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto G
o:
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = ci
	Fn533(m, a+3696, a+1280)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = ck
	Q = 0
	fg = *(*float64)(unsafe.Add(b, uint32(l3)))
	cl = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if cl == 7 {
		goto J
	}
	o = Q
K:
	if o == 0 {
		p = Q
		goto L
	}
	a8 = int32(*(*uint16)(unsafe.Add(b, uint32(d+o)+6)))
	p = a8
L:
	if p == 0 {
		goto q
	}
	x = *(*int32)(unsafe.Add(b, uint32(d+p<<2&28)+uint32(_consts[8])))
	if int32(uint32(x)>>16) != p {
		goto q
	}
	a9 = *(*int32)(unsafe.Add(b, uint32(d+o)+12))
	R = d + a9
	S = x & 65535
	T = S << 3
	cm = int64(*(*uint8)(unsafe.Add(b, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = cm
	fh = *(*float64)(unsafe.Add(b, uint32(R+T+x&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+3696)) = fh
M:
	E = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = E
	ae = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = E
	s = *(*float64)(unsafe.Add(b, uint32(a)+1600))
	e = base.I32_wrap_i64(E)
	if e == 72 {
		goto N
	}
	if e != 7 {
		goto O
	}
	if base.I32_trunc_sat_f64_u(s) == 0 {
		goto f
	}
O:
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = cq
	Fn2465(m, a+3696, a+1248)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = cs
P:
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = 0
	af = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = af
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	if ct != af {
		goto Q
	}
	fi = *(*float64)(unsafe.Add(b, uint32(a)+1616))
	if base.F64_gt(fi, float64(0)) == 0 {
		goto f
	}
c:
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = cD
	Fn3806(m, a+3696, a+1072, 96928, 1431224)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = ah
	cE = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = cE
	if ah != 1 {
		goto r
	}
	fj = *(*float64)(unsafe.Add(b, uint32(a)+1616))
	if base.F64_ne(fj, float64(9)) != 0 {
		goto r
	}
	ai = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = ai
	Fn3806(m, a+1552, a+1056, 197048, 1431296)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = al
	am = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = am
	an = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = ak
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = cG
	Fn2464(m, a+3696, a+1040, a+1024, a+1008)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
R:
	fk = *(*float64)(unsafe.Add(b, uint32(a)+3696))
	cL = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = cL
	*(*float64)(unsafe.Add(b, uint32(a)+1584)) = fk
	as = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	if 1 < uint64(as+-1) {
		goto S
	}
	aU = *(*float64)(unsafe.Add(b, uint32(a)+1600))
	aV = float64(0)
	if base.F64_gt(aU, aV)|base.F64_lt(aU, aV) == 1 {
		goto s
	}
d:
	aA = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = aA
	Fn3806(m, a+3696, a+576, 162680, 1431728)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	fn = *(*float64)(unsafe.Add(b, uint32(a)+3696))
	*(*float64)(unsafe.Add(b, uint32(a)+1568)) = fn
	aC = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aC
	dC = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = dG
	Fn2464(m, a+3696, a+560, a+544, a+528)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aE
	Fn3806(m, a+3696, a+512, 86808, 1431800)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	fo = *(*float64)(unsafe.Add(b, uint32(a)+3696))
	*(*float64)(unsafe.Add(b, uint32(a)+1568)) = fo
	aF = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aF
	dH = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = dL
	Fn2464(m, a+3696, a+496, a+480, a+464)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(l4)+8)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(l4))) = dN
	aG = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	if 1 < uint64(aG+-1) {
		goto T
	}
	aW = *(*float64)(unsafe.Add(b, uint32(a)+1600))
	aX = float64(0)
	if base.F64_gt(aW, aX)|base.F64_lt(aW, aX) == 1 {
		goto t
	}
e:
	aM = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aM
	Fn3806(m, a+3696, a+112, 149192, 1432160)
	b = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	fr = *(*float64)(unsafe.Add(b, uint32(a)+3696))
	*(*float64)(unsafe.Add(b, uint32(a)+1568)) = fr
	aO = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aO
	eK = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = eM
	eN = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = eO
	Fn2464(m, a+3696, a+96, a+80, a+64)
	b = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if b5 == 0 {
		goto U
	}
	eP = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = eS
	y = a + 48
	z = *(*int32)(unsafe.Add(b, uint32(y)+8))
	if z < 6 {
		goto u
	}
	if z&2147483519 == 67 {
		goto u
	}
	fs = *(*float64)(unsafe.Add(b, uint32(y)))
	if base.B2i32(z != 7)|base.B2i32(base.I32_trunc_sat_f64_u(fs) != 0) != 0 {
		A = y
		goto V
	}
u:
	A = a + 32
V:
	eT = *(*int64)(unsafe.Add(b, uint32(A)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(A)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = eU
	goto b
H:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(b, uint32(l0))) = 4607182418800017408
	goto b
J:
	o = base.I32_trunc_sat_f64_u(fg)
	goto K
q:
	cn = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = co
	Fn1554(m, a+3696, a+1264, 149208, 1431080)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto M
v:
	aP = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = aP
	Fn3806(m, a+3696, a+1168, 86808, 1432232)
	b = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	ft = *(*float64)(unsafe.Add(b, uint32(a)+3696))
	*(*float64)(unsafe.Add(b, uint32(a)+1568)) = ft
	aR = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = aR
	eX = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = eZ
	e0 = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = e1
	Fn2464(m, a+3696, a+1152, a+1136, a+1120)
	b = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = e3
	b8 = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if b8 == 0 {
		goto W
	}
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = e6
	e7 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = e7
	B = a + 1104
	C = *(*int32)(unsafe.Add(b, uint32(B)+8))
	if C < 6 {
		goto w
	}
	if C&2147483519 == 67 {
		goto w
	}
	fu = *(*float64)(unsafe.Add(b, uint32(B)))
	if base.B2i32(C != 7)|base.B2i32(base.I32_trunc_sat_f64_u(fu) != 0) != 0 {
		D = B
		goto X
	}
w:
	D = a + 1088
X:
	e8 = *(*int64)(unsafe.Add(b, uint32(D)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(D)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = e9
	goto b
f:
	cy = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = cz
	Fn3806(m, a+1616, a+1200, 86696, 1431152)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	if 1 < uint64(ag+-1) {
		goto Y
	}
	aS = *(*float64)(unsafe.Add(b, uint32(a)+1616))
	aT = float64(0)
	if base.F64_gt(aS, aT)|base.F64_lt(aS, aT) != 1 {
		goto c
	}
	goto v
N:
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = 1
	bc = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(s))))
	*(*float64)(unsafe.Add(b, uint32(a)+1616)) = base.F64_convert_i32_u(bc)
	goto P
Q:
	cu = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = cx
	bd = Fn3800(m, a+1232, a+1216)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == -1 {
		goto c
	}
	goto f
Y:
	if ag == 0 {
		goto c
	}
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = cB
	bg = Fn3680(m, a+1184)
	b = m.M
	if bg != 0 {
		goto v
	}
	goto c
r:
	ao = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = ao
	ap = 4683887098732740608
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = ao
	Fn1978(m, a+1568, a+992, -1925467671)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = cI
	Fn3806(m, a+3696, a+976, 197072, 1431368)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = F
	aq = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = aq
	ar = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = F
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = cK
	Fn2464(m, a+3696, a+960, a+944, a+928)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto R
s:
	U = base.I32_trunc_sat_f64_u(s)
	q = d + U
	bo = base.B2i32(e != 72)
	f = float64(0)
Z:
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1616)) = f
	if e != 72 {
		goto aa
	}
	bp = *(*int32)(unsafe.Add(b, uint32(q)))
	H = 1
	J = base.F64_convert_i32_u(bp)
ab:
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = H
	*(*float64)(unsafe.Add(b, uint32(a)+3696)) = J
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	if cR != 1 {
		goto x
	}
	if H != 1 {
		goto x
	}
	fm = *(*float64)(unsafe.Add(b, uint32(a)+1616))
	if base.F64_lt(fm, J) == 0 {
		goto d
	}
ac:
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1568)) = f
	if e != 72 {
		goto ad
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto y
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto y
	}
	h = base.I32_trunc_sat_f64_u(f)
ae:
	if 2147483646 < uint32(h) {
		goto z
	}
	if base.F64_ne(f, base.F64_convert_i32_u(h)) != 0 {
		goto z
	}
	bt = *(*int32)(unsafe.Add(b, uint32(q)))
	if uint32(bt) <= uint32(h) {
		goto g
	}
	bu = *(*int32)(unsafe.Add(b, uint32(q)+8))
	if uint32(bu) <= uint32(h) {
		goto g
	}
	bv = *(*int32)(unsafe.Add(b, uint32(q)+4))
	j = *(*int64)(unsafe.Add(b, uint32(d+bv+h<<3)))
	if j == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(j) {
		goto af
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = j
h:
	au = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = au
	de = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = de
	if base.I32_wrap_i64(au) != 0 {
		goto ag
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1344)) = base.F64_convert_i32_u(U)
	av = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = av
	df = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = df
	Fn2157(m, a+1536, a+752, h)
	b = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
ag:
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = dh
i:
	di = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = dj
	aw = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = ax
	Fn3806(m, a+3696, a+736, 135304, 1431440)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = ay
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = dl
	Fn3806(m, a+1504, a+720, 86568, 1431512)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = dn
	Fn3806(m, a+1488, a+704, 149232, 1431584)
	b = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = dp
	Fn3806(m, a+1472, a+688, 149312, 1431656)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = dr
	Fn542(m, a+1456, a+672)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = dB
	Fn3633(m, a+3696, a+656, a+640, a+624, a+608, a+592)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	f = base.F64_add(f, float64(1))
	goto Z
S:
	if as == 0 {
		goto d
	}
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = cN
	bn = Fn3680(m, a+912)
	b = m.M
	if bn == 0 {
		goto d
	}
	goto s
aa:
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = cP
	Fn2465(m, a+3696, a+896)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	fl = *(*float64)(unsafe.Add(b, uint32(a)+3696))
	H = cQ
	J = fl
	goto ab
x:
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = cV
	br = Fn3800(m, a+880, a+864)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br != -1 {
		goto d
	}
	goto ac
g:
	at = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = at
	goto h
ad:
	if e&-129 != 67 {
		goto ah
	}
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = c5
	Fn1679(m, a+3696, a+816, a+800)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = c7
	goto i
y:
	if base.F64_gt(f, float64(0)) != 0 {
		goto ai
	}
	V = 0
aj:
	h = V
	goto ae
ai:
	V = -1
	goto aj
z:
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = cZ
	Fn2471(m, a+3696, a+784, a+768)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = c1
	goto i
af:
	if j&4398046511104 != 0 {
		W = a + 3696
		*(*int64)(unsafe.Add(b, uint32(W)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(W))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3696)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto h
ah:
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = db
	Fn2471(m, a+3696, a+848, a+832)
	b = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = dd
	goto i
t:
	X = base.I32_trunc_sat_f64_u(s)
	r = d + X
	bL = base.B2i32(e != 72)
	g = float64(0)
ak:
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1616)) = g
	if e != 72 {
		goto al
	}
	bM = *(*int32)(unsafe.Add(b, uint32(r)))
	I = 1
	K = base.F64_convert_i32_u(bM)
am:
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = I
	*(*float64)(unsafe.Add(b, uint32(a)+3696)) = K
	dT = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	if dT != 1 {
		goto A
	}
	if I != 1 {
		goto A
	}
	fq = *(*float64)(unsafe.Add(b, uint32(a)+1616))
	if base.F64_lt(fq, K) == 0 {
		goto e
	}
an:
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1568)) = g
	if e != 72 {
		goto ao
	}
	if base.F64_gt(g, float64(-1)) == 0 {
		goto B
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto B
	}
	i = base.I32_trunc_sat_f64_u(g)
ap:
	if 2147483646 < uint32(i) {
		goto C
	}
	if base.F64_ne(g, base.F64_convert_i32_u(i)) != 0 {
		goto C
	}
	bQ = *(*int32)(unsafe.Add(b, uint32(r)))
	if uint32(bQ) <= uint32(i) {
		goto j
	}
	bR = *(*int32)(unsafe.Add(b, uint32(r)+8))
	if uint32(bR) <= uint32(i) {
		goto j
	}
	bS = *(*int32)(unsafe.Add(b, uint32(r)+4))
	k = *(*int64)(unsafe.Add(b, uint32(d+bS+i<<3)))
	if k == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(k) {
		goto aq
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = k
k:
	aI = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = aI
	eg = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = eg
	if base.I32_wrap_i64(aI) != 0 {
		goto ar
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1328)) = base.F64_convert_i32_u(X)
	aJ = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aJ
	eh = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = eh
	Fn2157(m, a+3696, a+288, i)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = ej
ar:
	ek = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = el
l:
	aK = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aK
	Fn3806(m, a+3696, a+272, 135336, 1431872)
	b = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	em = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = em
	en = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ep
	Fn3806(m, a+3696, a+256, 86568, 1431944)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = es
	et = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = et
	Fn3806(m, a+3696, a+240, 149232, 1432016)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = ex
	Fn3806(m, a+1440, a+224, 149312, 1432088)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ez
	Fn542(m, a+1424, a+208)
	b = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	eA = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = eJ
	Fn3633(m, a+3696, a+192, a+176, a+160, a+144, a+128)
	b = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	g = base.F64_add(g, float64(1))
	goto ak
T:
	if aG == 0 {
		goto e
	}
	dO = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = dP
	bK = Fn3680(m, a+448)
	b = m.M
	if bK == 0 {
		goto e
	}
	goto t
al:
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = dR
	Fn2465(m, a+3696, a+432)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	fp = *(*float64)(unsafe.Add(b, uint32(a)+3696))
	I = dS
	K = fp
	goto am
A:
	dU = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = dX
	bO = Fn3800(m, a+416, a+400)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO != -1 {
		goto e
	}
	goto an
j:
	aH = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = aH
	goto k
ao:
	if e&-129 != 67 {
		goto as
	}
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = d7
	Fn1679(m, a+3696, a+352, a+336)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = d9
	goto l
B:
	if base.F64_gt(g, float64(0)) != 0 {
		goto at
	}
	Y = 0
au:
	i = Y
	goto ap
at:
	Y = -1
	goto au
C:
	dY = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = d1
	Fn2471(m, a+3696, a+320, a+304)
	b = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = d3
	goto l
aq:
	if k&4398046511104 != 0 {
		Z = a + 3696
		*(*int64)(unsafe.Add(b, uint32(Z)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(Z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3696)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto k
as:
	ea = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = ed
	Fn2471(m, a+3696, a+384, a+368)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = ef
	goto l
U:
	eV = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = eW
	goto b
W:
	fa = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(l0))) = fb
	goto b
}
func Fn782(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var J, a9, b, K, f, L, ba, bb, bc, N, O, bd, be, P, s, t int32
	var p, Q, bf, bg, R, bh, S, bi, T, U, V, u, e, bj, bk, bl int32
	var bm, bn, bo, bp, v, W, k, w, o, l, X, x, bq, br, bs, Y int32
	var bt, bu, bv, bw, d, bx, h, by, bz, bA, bB, bC, bD, bE, bF, bG int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int32
	var y, bX, bY, bZ, z, b0, b1, A, b2, b3, b4, b5, b6, g, b7, b8 int32
	var i, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn int32
	var co, cp, cq, cr, cs, ct, cu, B, cv, cw, C, cx, cy, cz, cA, cB int32
	var Z, aa, D, ab, ac, cC, E, cD, cE int32
	var c, ad, cF, cG, cH, cI, ae, af, cJ, cK, cL, cM, cN, cO, cP, cQ int64
	var cR, cS, cT, cU, cV, cW, q, ag, cX, cY, ah, cZ, c0, ai, c1, c2 int64
	var c3, n, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh int64
	var di, dj, dk, dl, aj, ak, dm, al, dn, do, dp, am, an, ao, dq, F int64
	var dr, ds, ap, aq, dt, du, ar, as, dv, dw, G, dx, dy, dz, at, au int64
	var dA, dB, H, dC, dD, av, aw, dE, dF, dG, dH, dI, dJ, dK, dL, dM int64
	var dN, ax, dO, dP, dQ, dR, ay, az, dS, dT, dU, dV, aA, aB, dW, dX int64
	var dY, dZ, aC, d0, d1, aD, aE, d2, d3, d4, d5, aF, aG, d6, d7, aH int64
	var aI, d8, d9, ea, eb, aJ, aK, ec, ed, aL, ee, ef, eg, eh, ei, ej int64
	var ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, r int64
	var aM, ez, eA, aN, eB, eC, eD, eE, aO, eF, aP, aQ, eG, eH, eI, eJ int64
	var eK, eL, aR, aS, eM, eN, aT, eO, aU, aV, eP, eQ, eR, eS, eT, eU int64
	var aW, aX, eV, eW, eX, eY, eZ, e0, aY, e1, e2, e3, e4, e5, e6, e7 int64
	var e8, e9, aZ, a0, fa, fb, a1, j, fc, I, fd, a2, fe, ff, a3, a4 float64
	var fg, fh, fi, fj, fk, a5, a6, a7, a8, fl, fm, fn, fo float64
	_, _, _, _, _, _, _ = bc, be, bf, bT, cp, cr, ct
	J = 0
	a9 = m.G0
	b = a9 - 3968
	m.G0 = b
	K = -1
	f = J
	L = J
H:
	if K == 1 {
		V = L
		goto n
	}
	if 33030144 <= uint32(b+1904) {
		goto o
	}
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ba-(b+1904)) < 131073 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = f
	Fn1427(m, b+1904)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
o:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = c
	bc = 0
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	O = N + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = c
	bd = *(*int32)(unsafe.Add(a, _consts[2]))
	if N < bd {
		S = O
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = f
	be = 0
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	if P <= s {
		Q = s
		goto I
	}
	t = s
J:
	if t != 0 {
		goto K
	}
	p = 8
L:
	if p < P {
		t = p
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = p
	Q = p
I:
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[3]))
	R = Fn1423(m, bg, Q*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[3])) = R
	if R != 0 {
		goto M
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.G0 = b + 3968
	return
c:
	goto N
a:
	cB = int32(m.ExcTag)
	e7 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if cB == 0 {
		goto O
	}
	m.ExcPending = 1
P:
	return
n:
	if V != 0 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 195
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = ad
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	e = f
q:
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = e
	cF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cI
	Fn781(m, b+1856, l1, b+792, b+776)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	af = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	if af&4294967167 != 67 {
		goto R
	}
	if ae&4294967167 != 67 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = e
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cM
	Fn3780(m, b+1840, b+728, b+712)
	a = m.M
r:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = e
	cV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cW
	Fn3806(m, b+1600, b+696, 88368, 1162952)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = q
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = q
	if 1 < uint64(q+-1) {
		goto S
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	a0 = float64(0)
	if base.F64_gt(aZ, a0)|base.F64_lt(aZ, a0) == 1 {
		goto s
	}
	g = e
b:
	ev = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = ew
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = g
	ex = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ey
	Fn3806(m, b+1168, b+24, 5712, 1163312)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = r
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = aM
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l2))) = aM
	if 1 < uint64(r+-1) {
		goto T
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	a7 = float64(0)
	if base.F64_gt(a6, a7)|base.F64_lt(a6, a7) == 1 {
		e = g
		goto q
	}
t:
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	if aN&-129 != 67 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = g
	i = base.I32_trunc_sat_f64_u(a8)
	b9 = *(*int32)(unsafe.Add(a, _consts[9]))
	if b9 != i {
		goto U
	}
	ca = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = ca
U:
	cb = *(*int32)(unsafe.Add(a, _consts[11]))
	if cb != i {
		goto V
	}
	cc = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = cc
V:
	cd = *(*int32)(unsafe.Add(a, _consts[13]))
	if cd != i {
		goto W
	}
	ce = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = ce
W:
	cf = *(*int32)(unsafe.Add(a, _consts[15]))
	if cf != i {
		goto X
	}
	cg = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = cg
X:
	ch = *(*int32)(unsafe.Add(a, _consts[17]))
	if ch != i {
		goto Y
	}
	ci = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = ci
Y:
	cj = *(*int32)(unsafe.Add(a, _consts[19]))
	if cj != i {
		goto Z
	}
	ck = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = ck
Z:
	cl = *(*int32)(unsafe.Add(a, _consts[21]))
	if cl != i {
		goto aa
	}
	cm = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = cm
aa:
	cn = *(*int32)(unsafe.Add(a, _consts[23]))
	if cn != i {
		goto u
	}
	co = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = co
u:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aN
	*(*float64)(unsafe.Add(a, uint32(l0))) = a8
	cp = 0
	cq = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = cq + -1
	goto c
p:
	bi = *(*int32)(unsafe.Add(a, _consts[3]))
	T = bi + S*164 + -164
	U = b + 1004
	if U == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	V = 0
	goto n
M:
	bh = *(*int32)(unsafe.Add(a, _consts[1]))
	S = bh
	goto p
K:
	p = t << 1
	goto L
ab:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	cr = 0
	cs = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = cs + -1
	eB = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = eB
	ct = 8
	eC = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = f
	eD = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = eD
	eE = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = eE
	Fn3806(m, b+1152, b+984, 392, 1163384)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = aO
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = eF
	B = base.I32_wrap_i64(aO)
	if B < 6 {
		goto e
	}
	fl = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	if base.B2i32(B == 7)&base.B2i32(base.I32_trunc_sat_f64_u(fl) == 0) != 0 {
		goto e
	}
	if B|128 == 195 {
		goto e
	}
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aP
	aQ = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = f
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aP
	Fn1765(m, b+1136, b+968, b+952)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = eJ
ac:
	aR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aR
	aS = 4684241966110605312
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aS
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = eN
	Fn1710(m, b+1104, b+936, b+920)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = aT
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = eO
	C = base.I32_wrap_i64(aT)
	if C < 6 {
		goto f
	}
	fm = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	if base.B2i32(C == 7)&base.B2i32(base.I32_trunc_sat_f64_u(fm) == 0) != 0 {
		goto f
	}
	if C|128 == 195 {
		goto f
	}
	aU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aU
	aV = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = f
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aU
	Fn1765(m, b+1072, b+904, b+888)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = eS
ad:
	aW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aW
	aX = 4684238942453628928
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = f
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aW
	Fn1710(m, b+1040, b+872, b+856)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = eY
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = f
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e0
	Fn3806(m, b+1008, b+840, 145392, 1163456)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aY
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	if e2 != 1 {
		goto v
	}
	if aY != 1 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	fn = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	fo = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(fn, fo)
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = e
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cQ
	Fn1593(m, b+1616, b+760, b+744)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = cS
	goto r
R:
	if af != 1 {
		goto d
	}
	if ae != 1 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = 1
	e8 = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	e9 = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = base.F64_add(e8, e9)
	goto r
s:
	ah = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1832)))
	if ah != 72 {
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 1
	fa = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	bn = *(*int32)(unsafe.Add(a, uint32(u+base.I32_trunc_sat_f64_u(fa))))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_convert_i32_u(bn)
	v = b + 1856
w:
	fb = *(*float64)(unsafe.Add(a, uint32(v)))
	a1 = base.F64_add(fb, float64(-1))
	if base.F64_ge(a1, float64(0)) == 0 {
		g = e
		goto b
	}
	W = base.I32_wrap_i64(ah)
	k = e
	j = a1
af:
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = j
	if W != 72 {
		goto ag
	}
	if base.F64_gt(j, float64(-1)) == 0 {
		goto x
	}
	if base.F64_lt(j, float64(4.294967296e+09)) == 0 {
		goto x
	}
	o = k
	l = base.I32_trunc_sat_f64_u(j)
ah:
	if 2147483646 < uint32(l) {
		goto y
	}
	if base.F64_ne(j, base.F64_convert_i32_u(l)) != 0 {
		goto y
	}
	fc = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	X = base.I32_trunc_sat_f64_u(fc)
	x = u + X
	bq = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(bq) <= uint32(l) {
		goto g
	}
	br = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if uint32(br) <= uint32(l) {
		goto g
	}
	bs = *(*int32)(unsafe.Add(a, uint32(x)+4))
	n = *(*int64)(unsafe.Add(a, uint32(u+bs+l<<3)))
	if n == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(n) {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = n
h:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ak
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = dm
	if base.I32_wrap_i64(ak) != 0 {
		goto aj
	}
	al = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(X)
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = al
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dn
	Fn2157(m, b+1792, b+536, l)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
aj:
	do = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = dp
	d = o
i:
	am = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = an
	Fn3806(m, b+1472, b+520, 368, 1163024)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ao
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = dq
	if ao&4294967167 != 67 {
		goto z
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	F = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	if F&-129 != 67 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = d
	h = base.I32_trunc_sat_f64_u(I)
	by = *(*int32)(unsafe.Add(a, _consts[9]))
	if by != h {
		goto ak
	}
	bz = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = bz
ak:
	bA = *(*int32)(unsafe.Add(a, _consts[11]))
	if bA != h {
		goto al
	}
	bB = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = bB
al:
	bC = *(*int32)(unsafe.Add(a, _consts[13]))
	if bC != h {
		goto am
	}
	bD = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = bD
am:
	bE = *(*int32)(unsafe.Add(a, _consts[15]))
	if bE != h {
		goto an
	}
	bF = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = bF
an:
	bG = *(*int32)(unsafe.Add(a, _consts[17]))
	if bG != h {
		goto ao
	}
	bH = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = bH
ao:
	bI = *(*int32)(unsafe.Add(a, _consts[19]))
	if bI != h {
		goto ap
	}
	bJ = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = bJ
ap:
	bK = *(*int32)(unsafe.Add(a, _consts[21]))
	if bK != h {
		goto aq
	}
	bL = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = bL
aq:
	bM = *(*int32)(unsafe.Add(a, _consts[23]))
	if bM != h {
		goto A
	}
	bN = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = bN
A:
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = d
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ds
	Fn3806(m, b+1456, b+504, 368, 1163096)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = d
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = du
	Fn3806(m, b+1440, b+488, 146896, 1163168)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = d
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dw
	Fn3806(m, b+1424, b+472, 146904, 1163240)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = G
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = dx
	if G == 0 {
		goto j
	}
	if G != 7 {
		goto ar
	}
	fd = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	if base.I32_trunc_sat_f64_u(fd) == 0 {
		goto j
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = d
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dz
	Fn778(m, b+1728, b+456)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = at
	au = 4684238942453628928
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = d
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = at
	Fn2476(m, b+1712, b+440, b+424)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	H = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	bT = base.B2i32(H != 1)
	if H != 1 {
		goto B
	}
	if base.F64_ne(a2, float64(-1)) != 0 {
		goto B
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = dD
as:
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = d
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	fe = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ax
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dQ
	Fn2472(m, b+1344, b+344, b+328)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	if dR != 1 {
		goto at
	}
	ff = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	if base.F64_eq(ff, float64(-1)) != 0 {
		goto j
	}
at:
	y = base.I32_wrap_i64(ax)
	if y < 6 {
		goto k
	}
	if base.B2i32(y == 7)&base.B2i32(base.I32_trunc_sat_f64_u(fe) == 0) != 0 {
		goto k
	}
	if y|128 == 195 {
		goto k
	}
	ay = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ay
	az = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = d
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ay
	Fn1765(m, b+1328, b+312, b+296)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = dV
k:
	aA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aA
	aB = 4684238942453628928
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aB
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dX
	Fn1710(m, b+1696, b+280, b+264)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
au:
	if F != 1 {
		goto C
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	if eq != 1 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 1
	fk = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = base.F64_add(I, fk)
z:
	a5 = base.F64_add(j, float64(-1))
	if base.F64_ge(a5, float64(0)) != 0 {
		k = d
		j = a5
		goto af
	}
	g = d
	goto b
S:
	if q == 0 {
		g = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = e
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cY
	bm = Fn3680(m, b+680)
	a = m.M
	if bm == 0 {
		g = e
		goto b
	}
	goto s
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = e
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c0
	Fn2465(m, b+1584, b+664)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ai
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = c1
	if ai == 1 {
		v = b + 1856
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = e
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c3
	Fn1523(m, b+1568, b+648)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	v = b + 1568
	goto w
g:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = aj
	goto h
ag:
	if W&-129 != 67 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = k
	da = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dd
	Fn1679(m, b+1504, b+600, b+584)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = df
	d = k
	goto i
x:
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = k
	if base.F64_gt(j, float64(0)) != 0 {
		goto aw
	}
	w = 0
ax:
	o = w
	l = w
	goto ah
aw:
	w = -1
	goto ax
y:
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = o
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c7
	Fn2471(m, b+1520, b+568, b+552)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = c9
	d = o
	goto i
ai:
	if n&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+3964)) = o
		Y = b + 1552
		*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto h
av:
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = k
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dj
	Fn2471(m, b+1488, b+632, b+616)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = dl
	d = k
	goto i
j:
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = dZ
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	if 1 < uint64(aC+-1) {
		goto ay
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	a4 = float64(0)
	if base.F64_gt(a3, a4)|base.F64_lt(a3, a4) == 1 {
		goto D
	}
E:
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = 0
F:
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = d
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ej
	Fn1974(m, b+1200, b+104, b+88)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = el
az:
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = d
	em = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = en
	Fn779(m, b+1184, l1, b+72)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ep
	goto au
B:
	if H != 1 {
		goto aA
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = base.F64_add(a2, float64(1))
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = d
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dL
	Fn2470(m, b+1360, b+376, b+360)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = dN
	goto as
aA:
	av = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = av
	aw = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = d
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = av
	Fn1974(m, b+1392, b+408, b+392)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = dH
	goto aB
D:
	z = *(*int32)(unsafe.Add(a, uint32(b)+1752))
	if z < 6 {
		goto l
	}
	fg = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	if base.B2i32(z == 7)&base.B2i32(base.I32_trunc_sat_f64_u(fg) == 0) != 0 {
		goto l
	}
	if z|128 == 195 {
		goto l
	}
	aD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aD
	aE = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = d
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aD
	Fn1765(m, b+1680, b+232, b+216)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
aC:
	aF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aF
	aG = 4684288420476878848
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aG
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d7
	Fn1710(m, b+1664, b+200, b+184)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+1672))
	if A < 6 {
		goto m
	}
	fh = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	if base.B2i32(A == 7)&base.B2i32(base.I32_trunc_sat_f64_u(fh) == 0) != 0 {
		goto m
	}
	if A|128 == 195 {
		goto m
	}
	aH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aH
	aI = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = d
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aH
	Fn1765(m, b+1648, b+168, b+152)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
aD:
	aJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aJ
	aK = 4672651739164311552
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = d
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aJ
	Fn1710(m, b+1232, b+136, b+120)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = aL
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	if ef != 1 {
		goto F
	}
	if aL != 1 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 1
	fi = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	fj = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_add(fi, fj)
	goto az
ay:
	if aC == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = d
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d1
	bZ = Fn3680(m, b+248)
	a = m.M
	if bZ == 0 {
		goto E
	}
	goto D
l:
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = d5
	goto aC
m:
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = eb
	goto aD
C:
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = d
	er = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eu
	Fn1974(m, b+1888, b+56, b+40)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto z
T:
	if r == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = g
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eA
	b8 = Fn3680(m, b+8)
	a = m.M
	if b8 != 0 {
		e = g
		goto q
	}
	goto t
e:
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = eL
	goto ac
f:
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = eU
	goto ad
v:
	*(*int32)(unsafe.Add(a, uint32(b)+3964)) = f
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = e6
	Fn1974(m, l0, b+824, b+808)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto c
O:
	Z = int32(e7)
	m.G0 = b
	aa = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	D = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = b + 1004
	ac = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if ac == 0 {
		goto G
	}
	if ab == 0 {
		goto G
	}
	cC = *(*int32)(unsafe.Add(a, uint32(D)))
	if cC == ab {
		goto aE
	}
	E = 0
aF:
	if E != 0 {
		cD = *(*int32)(unsafe.Add(a, uint32(b)+3964))
		K = E
		f = cD
		L = aa
		goto H
	}
	Fn21(m, D, aa)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	E = ac
	goto aF
}
func Fn999(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var b6, b, b7, b8, at, c, p, b9, D, S, ca, au, av, aw, ax, cb int32
	var ay, q, cc, E, T, cd, az, aA, aB, aC, ce, aD, r, cf, F, U int32
	var cg, aE, aF, aG, aH, ch, aI, s, ci, G, V, cj, aJ, aK, aL, aM int32
	var ck, aN, t, cl, H, W, cm, aO, aP, aQ, aR, cn, aS, u, co, I int32
	var X, cp, aT, aU, aV, cq, cr, f, Y, aW, v, aX, J, cs, ct, cu int32
	var cv, cw, cx, K, cy, aY, cz, cA, cB, cC, cD, cE, aZ, a0, Z, L int32
	var aa, cF, a1, ab, ac, g, h, cG, cH, cI, a2, cJ, cK, cL, cM, cN int32
	var cO, cP, cQ, cR, N, cS, cT, cU, cV, cW, o, cX, e, a3, a4, cY int32
	var ad, cZ, a5, a6, a7, i, a8, ae, c0, c1, c2, a9, c3, c4, c5, c6 int32
	var c7, c8, ba, bb, j, bc, af, c9, da, db, bd, dc, dd, de, df, dg int32
	var be, dh, bf, O, di, dj, dk, bg, dl, dm, dn, do, dp, dq, dr, bh int32
	var bi, ds, bj, ag, bk, w, dt, P, ah, du, bl, bm, bn, bo, dv, bp int32
	var bq, ai, br, x, dw, Q, aj, dx, bs, bt, bu, bv, dy int32
	var d, ak, dz, bw, dA, dB, dC, dD, dE, bx, dF, dG, dH, dI, dJ, by int64
	var dK, dL, dM, dN, dO, bz, dP, dQ, dR, dS, dT, bA, dU, dV, dW, dX int64
	var bB, dY, dZ, d0, d1, d2, d3, d4, d5, d6, k, bC, bD, d7, d8, d9 int64
	var ea, eb, ec, bE, ed, ee, ef, eg, bF, eh, bG, ei, ej, ek, el, em int64
	var al, en, eo, ep, am, eq, er, y, bH, es, et, eu, ev, l, ew, ex int64
	var ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, bI int64
	var bJ, eN, bK, eO, eP, eQ, eR, eS, an, eT, eU, eV, bL, eW, eX, bM int64
	var bN, R, eY, eZ, e0, e1, e2, n, e3, ao, bO, e4, e5, ap, e6, e7 int64
	var e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn int64
	var fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD int64
	var fE, fF, fG, bP, fH, fI, fJ, fK, fL, fM, fN, fO, fP, bQ, fQ, fR int64
	var fS, fT, aq, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6 int64
	var f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, bR, gi, bS, bT, gj float64
	var gk, bU, bV, z, gl, gm, bW, gn, A, gp, bX, bY, B, gq, gr, bZ float64
	var gs, ar, C, gt, gu, b0, gv, b1, gw, gx, b2, as, b3, b4, b5, gy float64
	_, _ = cu, cB
	b6 = m.G0
	b = b6 - 3264
	m.G0 = b
	if 33030144 <= uint32(b+1168) {
		goto q
	}
	b7 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(b7-(b+1168)) < 131073 {
		goto q
	}
	Fn1427(m, b+1168)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
q:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = d
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if base.I32_wrap_i64(ak) == 0 {
		goto T
	}
	at = 0
	c = *(*int32)(unsafe.Add(a, _consts[6]))
	f7 = *(*float64)(unsafe.Add(a, uint32(l3)))
	dz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dz == 7 {
		goto U
	}
	p = at
V:
	if p == 0 {
		D = at
		goto W
	}
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	D = b9
W:
	if D == 0 {
		goto r
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+D<<2&28)+uint32(_consts[25])))
	if int32(uint32(S)>>16) != D {
		goto r
	}
	bw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	au = c + ca
	av = S & 65535
	aw = 3
	ax = av << (uint(aw) % 32)
	f8 = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(au+ax+S&65528)+8)) = f8
	*(*uint8)(unsafe.Add(a, uint32(au+av+ax&524224))) = uint8(bw)
	if uint32(base.I32_wrap_i64(bw)) < uint32(aw) {
		goto s
	}
	Fn3723(m, p)
	a = m.M
s:
	ay = 0
	f9 = *(*float64)(unsafe.Add(a, uint32(l3)))
	dE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dE == 7 {
		goto X
	}
	q = ay
Y:
	if q == 0 {
		E = ay
		goto Z
	}
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	E = cc
Z:
	if E == 0 {
		goto t
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+E<<2&28)+uint32(_consts[26])))
	if int32(uint32(T)>>16) != E {
		goto t
	}
	bx = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	az = c + cd
	aA = T & 65535
	aB = 3
	aC = aA << (uint(aB) % 32)
	ga = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(az+aC+T&65528)+8)) = ga
	*(*uint8)(unsafe.Add(a, uint32(az+aA+aC&524224))) = uint8(bx)
	if uint32(base.I32_wrap_i64(bx)) < uint32(aB) {
		goto u
	}
	Fn3723(m, q)
	a = m.M
u:
	aD = 0
	gb = *(*float64)(unsafe.Add(a, uint32(l3)))
	dJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dJ == 7 {
		goto aa
	}
	r = aD
ab:
	if r == 0 {
		F = aD
		goto ac
	}
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	F = cf
ac:
	if F == 0 {
		goto v
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+F<<2&28)+uint32(_consts[27])))
	if int32(uint32(U)>>16) != F {
		goto v
	}
	by = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	aE = c + cg
	aF = U & 65535
	aG = 3
	aH = aF << (uint(aG) % 32)
	gc = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(aE+aH+U&65528)+8)) = gc
	*(*uint8)(unsafe.Add(a, uint32(aE+aF+aH&524224))) = uint8(by)
	if uint32(base.I32_wrap_i64(by)) < uint32(aG) {
		goto w
	}
	Fn3723(m, r)
	a = m.M
w:
	aI = 0
	gd = *(*float64)(unsafe.Add(a, uint32(l3)))
	dO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dO == 7 {
		goto ad
	}
	s = aI
ae:
	if s == 0 {
		G = aI
		goto af
	}
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	G = ci
af:
	if G == 0 {
		goto x
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+G<<2&28)+uint32(_consts[28])))
	if int32(uint32(V)>>16) != G {
		goto x
	}
	bz = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	aJ = c + cj
	aK = V & 65535
	aL = 3
	aM = aK << (uint(aL) % 32)
	ge = *(*float64)(unsafe.Add(a, uint32(l7)))
	*(*float64)(unsafe.Add(a, uint32(aJ+aM+V&65528)+8)) = ge
	*(*uint8)(unsafe.Add(a, uint32(aJ+aK+aM&524224))) = uint8(bz)
	if uint32(base.I32_wrap_i64(bz)) < uint32(aL) {
		goto y
	}
	Fn3723(m, s)
	a = m.M
y:
	aN = 0
	gf = *(*float64)(unsafe.Add(a, uint32(l3)))
	dT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dT == 7 {
		goto ag
	}
	t = aN
ah:
	if t == 0 {
		H = aN
		goto ai
	}
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	H = cl
ai:
	if H == 0 {
		goto z
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+H<<2&28)+uint32(_consts[29])))
	if int32(uint32(W)>>16) != H {
		goto z
	}
	bA = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	aO = c + cm
	aP = W & 65535
	aQ = 3
	aR = aP << (uint(aQ) % 32)
	gg = *(*float64)(unsafe.Add(a, uint32(l8)))
	*(*float64)(unsafe.Add(a, uint32(aO+aR+W&65528)+8)) = gg
	*(*uint8)(unsafe.Add(a, uint32(aO+aP+aR&524224))) = uint8(bA)
	if uint32(base.I32_wrap_i64(bA)) < uint32(aQ) {
		goto A
	}
	Fn3723(m, t)
	a = m.M
A:
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = 0
	bB = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = bB
	aS = 0
	gh = *(*float64)(unsafe.Add(a, uint32(l3)))
	dY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dY == bB {
		goto aj
	}
	u = aS
ak:
	if u == 0 {
		I = aS
		goto al
	}
	co = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	I = co
al:
	if I == 0 {
		goto B
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+I<<2&28)+uint32(_consts[30])))
	if int32(uint32(X)>>16) != I {
		goto B
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	aT = c + cp
	aU = X & 65535
	aV = aU << 3
	*(*int64)(unsafe.Add(a, uint32(aT+aV+X&65528)+8)) = 0
	cq = 7
	*(*uint8)(unsafe.Add(a, uint32(aT+aU+aV&524224))) = uint8(cq)
	Fn3723(m, u)
	a = m.M
am:
	f = c + l1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	bR = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = base.I64_extend_i32_u(Y)
	aW = 0
	if Y != 7 {
		K = aW
		goto i
	}
	v = base.I32_trunc_sat_f64_u(bR)
	aX = c + v
	J = int32(*(*uint16)(unsafe.Add(a, uint32(aX)+6)))
	if J == 0 {
		K = v
		goto i
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d4
	cs = Fn1796(m, b+736)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if cs != 0 {
		K = v
		goto i
	}
	cu = 0
	cv = *(*int32)(unsafe.Add(a, _consts[6]))
	cw = *(*int32)(unsafe.Add(a, _consts[31]))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(cv+cw+J*24)+22)))
	if cx == 0 {
		goto an
	}
	K = v
i:
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d6
	Fn1594(m, b+3248, b+720)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	gi = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	aY = base.I32_trunc_sat_f64_u(gi)
	cz = *(*int32)(unsafe.Add(a, uint32(c+aY)))
	aZ = aY
	a0 = aW
	Z = cz
	L = 65536
	aa = K
ao:
	cF = *(*int32)(unsafe.Add(a, _consts[32]))
	if Z == 0 {
		goto ap
	}
	a1 = c + aa
	ab = c + aZ
	ac = c
	g = 0
	h = a0 + c + 9
aq:
	if L != 65536 {
		goto ar
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(cG) <= uint32(g) {
		goto j
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if uint32(cH) <= uint32(g) {
		goto j
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	k = *(*int64)(unsafe.Add(a, uint32(ac+cI)))
	if k == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(k) {
		goto as
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = k
k:
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = d8
at:
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(a1)+6)))
	if L == cL {
		goto d
	}
	if Y != 7 {
		goto au
	}
	cM = *(*int32)(unsafe.Add(a, _consts[32]))
	if cM == cF {
		goto d
	}
au:
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ec
	Fn1877(m, b+992, b+704, b+688)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if 1 < uint64(bE+-1) {
		goto av
	}
	bS = *(*float64)(unsafe.Add(a, uint32(b)+992))
	bT = float64(0)
	if base.F64_gt(bS, bT)|base.F64_lt(bS, bT) == 1 {
		goto d
	}
b:
	bg = g + 1
	if Z != bg {
		ac = ac + 8
		g = bg
		h = h + 12
		goto aq
	}
ap:
	b1 = *(*float64)(unsafe.Add(a, uint32(l3)))
	fO = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fP
	Fn3806(m, b+1152, b+112, 135392, 1142288)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	if bQ == 0 {
		goto aw
	}
	if bQ != 7 {
		goto C
	}
	gw = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	if base.I32_trunc_sat_f64_u(gw) != 0 {
		goto C
	}
aw:
	fQ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fR
	Fn3806(m, b+1136, b+64, 135592, 1142432)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, uint32(b)+1144))
	gx = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	as = base.F64_convert_i32_u(base.B2i32(dn == 2) & base.B2i32(base.I32_trunc_sat_f64_u(gx) == 0))
ax:
	b3 = float64(0)
	if base.F64_gt(as, b3)|base.F64_lt(as, b3) != 1 {
		goto l
	}
ay:
	bh = 2280
	bi = 2288
az:
	ds = *(*int32)(unsafe.Add(a, uint32(f)))
	bj = c + ds
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(bj+bi))))
	b4 = *(*float64)(unsafe.Add(a, uint32(bj+bh)))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = base.I64_extend_i32_u(ag) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = b1
	bk = 0
	if ak == 7 {
		goto aA
	}
	w = bk
aB:
	if w == 0 {
		P = bk
		goto aC
	}
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	P = dt
aC:
	if P == 0 {
		goto D
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+P<<2&28)+uint32(_consts[33])))
	if int32(uint32(ah)>>16) != P {
		goto D
	}
	du = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	bl = c + du
	bm = ah & 65535
	bn = 3
	bo = bm << (uint(bn) % 32)
	*(*float64)(unsafe.Add(a, uint32(bl+bo+ah&65528)+8)) = b4
	*(*uint8)(unsafe.Add(a, uint32(bl+bm+bo&524224))) = uint8(ag)
	if uint32(ag&255) < uint32(bn) {
		goto E
	}
	Fn3723(m, w)
	a = m.M
E:
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(bp)
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 37
	bq = c + bp
	b5 = *(*float64)(unsafe.Add(a, uint32(bq)+2296))
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = b5
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+2304)))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = base.I64_extend_i32_u(ai) & 255
	br = 0
	gy = *(*float64)(unsafe.Add(a, uint32(l3)))
	f0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if f0 == 7 {
		goto aD
	}
	x = br
aE:
	if x == 0 {
		Q = br
		goto aF
	}
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	Q = dw
aF:
	if Q == 0 {
		goto F
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+Q<<2&28)+uint32(_consts[34])))
	if int32(uint32(aj)>>16) != Q {
		goto F
	}
	dx = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	bs = c + dx
	bt = aj & 65535
	bu = 3
	bv = bt << (uint(bu) % 32)
	*(*float64)(unsafe.Add(a, uint32(bs+bv+aj&65528)+8)) = b5
	*(*uint8)(unsafe.Add(a, uint32(bs+bt+bv&524224))) = uint8(ai)
	if uint32(ai&255) < uint32(bu) {
		goto m
	}
	Fn3723(m, x)
	a = m.M
m:
	f5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = f6
	m.G0 = b + 3264
	return
a:
	return
T:
	Fn3694(m, 42, 85048)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	p = base.I32_trunc_sat_f64_u(f7)
	goto V
r:
	dA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dD
	Fn1559(m, b+3248, b+928, 135496, b+912, 1141856, 1)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto s
X:
	q = base.I32_trunc_sat_f64_u(f9)
	goto Y
t:
	dF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dI
	Fn1559(m, b+3248, b+896, 135512, b+880, 1141928, 1)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto u
aa:
	r = base.I32_trunc_sat_f64_u(gb)
	goto ab
v:
	dK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dN
	Fn1559(m, b+3248, b+864, 86568, b+848, 1142000, 1)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto w
ad:
	s = base.I32_trunc_sat_f64_u(gd)
	goto ae
x:
	dP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dS
	Fn1559(m, b+3248, b+832, 135528, b+816, 1142072, 1)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto y
ag:
	t = base.I32_trunc_sat_f64_u(gf)
	goto ah
z:
	dU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dX
	Fn1559(m, b+3248, b+800, 121952, b+784, 1142144, 1)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto A
aj:
	u = base.I32_trunc_sat_f64_u(gh)
	goto ak
B:
	dZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d2
	Fn1559(m, b+3248, b+768, 135544, b+752, 1142216, 1)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto am
an:
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(aX))))
	cB = 0
	cC = *(*int32)(unsafe.Add(a, _consts[6]))
	cD = *(*int32)(unsafe.Add(a, _consts[31]))
	cE = *(*int32)(unsafe.Add(a, uint32(cC+cD+J*24)+8))
	aZ = 0
	a0 = cE + 8
	Z = cA
	L = J
	aa = v
	goto ao
aG:
	Fn3694(m, 42, 85048)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = bD
	goto k
ar:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(h+-1))))
	if cJ&4 == 0 {
		goto b
	}
	bC = int64(*(*uint8)(unsafe.Add(a, uint32(h))))
	if bC == 5 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bC
	cK = *(*int32)(unsafe.Add(a, uint32(h+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(cK)
	goto at
as:
	if k&4398046511104 != 0 {
		a2 = b + 3248
		*(*int64)(unsafe.Add(a, uint32(a2)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a2))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto k
d:
	gj = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = gj
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = eg
	bF = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bF
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eh
	Fn3806(m, b+3248, b+656, 84000, 1671488)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	gk = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = gk
	bG = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bG
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = em
	Fn2464(m, b+1104, b+640, b+624, b+608)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = al
	en = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = en
	if 1 < uint64(al+-1) {
		goto aH
	}
	bU = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	bV = float64(0)
	if base.F64_gt(bU, bV)|base.F64_lt(bU, bV) == 1 {
		goto G
	}
	goto b
av:
	if bE == 0 {
		goto b
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ee
	cO = Fn3680(m, b+672)
	a = m.M
	if cO == 0 {
		goto b
	}
	goto d
G:
	z = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = z
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	am = base.I64_extend_i32_u(N)
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = am
	if N != 7 {
		goto aI
	}
	if aa != base.I32_trunc_sat_f64_u(z) {
		goto c
	}
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(a1)+6)))
	if L != cS {
		goto c
	}
	cT = *(*int32)(unsafe.Add(a, uint32(h+-5)))
	gl = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	if cT != base.I32_trunc_sat_f64_u(gl) {
		goto c
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b)+1128))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if cU != cV {
		goto c
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(h+-1))))
	if cW&1 != 0 {
		goto c
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = er
	o = b + 1056
	cX = m.G0
	e = cX - 48
	m.G0 = e
	a3 = *(*int32)(unsafe.Add(a, _consts[6]))
	gm = *(*float64)(unsafe.Add(a, uint32(b+464)))
	a4 = a3 + base.I32_trunc_sat_f64_u(gm)
	cY = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	ad = a3 + cY
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(a4)+6)))
	if cZ != 0 {
		goto aJ
	}
	a5 = ad + g*20
	bW = *(*float64)(unsafe.Add(a, uint32(a5)+8))
	y = int64(*(*uint8)(unsafe.Add(a, uint32(a5)+17)))
	if y != 58 {
		goto aK
	}
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = y
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = bW
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = y
	bH = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bH
	*(*int64)(unsafe.Add(a, uint32(e))) = bH
	Fn3784(m, e+32, e)
	a = m.M
	es = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = es
	et = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(o))) = et
H:
	m.G0 = e + 48
aL:
	an = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = an
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(l4))) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = eV
	bL = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	gp = *(*float64)(unsafe.Add(a, uint32(l3)))
	if 1 < uint64(an+-1) {
		goto aM
	}
	bX = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	bY = float64(0)
	if base.F64_gt(bX, bY)|base.F64_lt(bX, bY) == 1 {
		goto I
	}
J:
	ba = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	if ba != 72 {
		goto aN
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	if e2 != 1 {
		goto n
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	if base.F64_gt(B, float64(-1)) == 0 {
		goto K
	}
	if base.F64_lt(B, float64(4.294967296e+09)) == 0 {
		goto K
	}
	j = base.I32_trunc_sat_f64_u(B)
aO:
	if 2147483646 < uint32(j) {
		goto L
	}
	if base.F64_ne(B, base.F64_convert_i32_u(j)) != 0 {
		goto L
	}
	gq = *(*float64)(unsafe.Add(a, uint32(l7)))
	bc = base.I32_trunc_sat_f64_u(gq)
	af = c + bc
	c9 = *(*int32)(unsafe.Add(a, uint32(af)))
	if uint32(c9) <= uint32(j) {
		goto e
	}
	da = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if uint32(da) <= uint32(j) {
		goto e
	}
	db = *(*int32)(unsafe.Add(a, uint32(af)+4))
	n = *(*int64)(unsafe.Add(a, uint32(c+db+j<<3)))
	if n == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(n) {
		goto aP
	}
	ap = 1
	ar = base.F64_reinterpret_i64(n)
M:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ap
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = ar
o:
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fq
aQ:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+1048))
	if dg != 1 {
		goto aR
	}
	be = base.I32_wrap_i64(bL)
	if be == 72 {
		goto aS
	}
	if be != 0 {
		goto aT
	}
	Fn3694(m, 42, 85048)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	if al == 0 {
		goto b
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ep
	cR = Fn3680(m, b+592)
	a = m.M
	if cR == 0 {
		goto b
	}
	goto G
f:
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = eS
	goto aL
g:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bJ
	eN = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = eN
	if base.I32_wrap_i64(bJ) != 0 {
		goto aU
	}
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(a8)
	bK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bK
	eO = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eO
	Fn2157(m, b+1008, b+512, i)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
aU:
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = eQ
	goto f
p:
	bI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = bI
	goto g
h:
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eK
	Fn2471(m, b+3248, b+496, b+480)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = eM
	goto f
c:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = am
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = z
	goto h
aI:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = am
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = z
	if N != 72 {
		goto aV
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	if ev != 1 {
		goto h
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	if base.F64_gt(A, float64(-1)) == 0 {
		goto N
	}
	if base.F64_lt(A, float64(4.294967296e+09)) == 0 {
		goto N
	}
	i = base.I32_trunc_sat_f64_u(A)
aW:
	if 2147483646 < uint32(i) {
		goto O
	}
	if base.F64_ne(A, base.F64_convert_i32_u(i)) != 0 {
		goto O
	}
	a8 = base.I32_trunc_sat_f64_u(z)
	ae = c + a8
	c0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(c0) <= uint32(i) {
		goto p
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if uint32(c1) <= uint32(i) {
		goto p
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	l = *(*int64)(unsafe.Add(a, uint32(c+c2+i<<3)))
	if l == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(l) {
		goto aX
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = l
	goto g
aJ:
	a6 = g << 3
	eu = int64(*(*uint8)(unsafe.Add(a, uint32(ad+g+a6&-64))))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = eu
	gn = *(*float64)(unsafe.Add(a, uint32(ad+a6+g&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(o))) = gn
	goto H
aK:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = y
	*(*float64)(unsafe.Add(a, uint32(o))) = bW
	goto H
aV:
	if N&127 != 67 {
		goto h
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	if eA != 1 {
		goto h
	}
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = eE
	Fn1679(m, b+3248, b+576, b+560)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = eG
	goto f
N:
	if base.F64_gt(A, float64(0)) != 0 {
		goto aY
	}
	a7 = 0
aZ:
	i = a7
	goto aW
aY:
	a7 = -1
	goto aZ
O:
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ez
	Fn2471(m, b+1024, b+544, b+528)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto f
aX:
	if l&4398046511104 != 0 {
		a9 = b + 3248
		*(*int64)(unsafe.Add(a, uint32(a9)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a9))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto g
I:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bN
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = R
	eY = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eZ
	Fn2464(m, b+3248, b+432, b+416, b+400)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = e1
	goto aQ
aM:
	if an == 0 {
		goto J
	}
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eX
	c7 = Fn3680(m, b+448)
	a = m.M
	if c7 == 0 {
		goto J
	}
	goto I
n:
	fj = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fm
	Fn2471(m, b+3248, b+352, b+336)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fo
	goto o
aN:
	if ba&-129 != 67 {
		goto n
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	if fc != 1 {
		goto n
	}
	fd = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fg
	Fn1679(m, b+3248, b+384, b+368)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	fh = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fi
	goto o
K:
	if base.F64_gt(B, float64(0)) != 0 {
		goto a0
	}
	bb = 0
a1:
	j = bb
	goto aO
a0:
	bb = -1
	goto a1
L:
	e6 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e9
	Fn2471(m, b+3248, b+320, b+304)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	fa = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fb
	goto o
e:
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(bc)
	bO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bO
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e4
	Fn2157(m, b+3248, b+288, j)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	gs = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	ap = e5
	ar = gs
	goto M
aP:
	if n&4398046511104 == 0 {
		goto a2
	}
	bd = b + 3248
	*(*int64)(unsafe.Add(a, uint32(bd)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(bd))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	gr = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	ao = e3
	bZ = gr
a3:
	if base.I32_wrap_i64(ao) != 0 {
		ap = ao
		ar = bZ
		goto M
	}
	goto e
a2:
	ao = int64(uint64(n)>>43) & 255
	bZ = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto a3
aR:
	if bL == 0 {
		goto aG
	}
	fH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fM
	Fn1764(m, b+3248, b+272, b+256, b+240)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = fN
	gv = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = gv
	goto b
P:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bP
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = b0
	goto b
Q:
	fG = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	gu = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	bP = fG
	b0 = gu
	goto P
aT:
	fA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fF
	Fn1764(m, b+3248, b+160, b+144, b+128)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto Q
aS:
	C = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	if base.F64_gt(C, float64(-1)) == 0 {
		goto R
	}
	if base.F64_lt(C, float64(4.294967296e+09)) == 0 {
		goto R
	}
	O = base.I32_trunc_sat_f64_u(C)
a4:
	if 2147483646 < uint32(O) {
		goto S
	}
	if base.F64_ne(C, base.F64_convert_i32_u(O)) != 0 {
		goto S
	}
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fs
	Fn3771(m, base.I32_trunc_sat_f64_u(gp), O, b+176)
	a = m.M
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	gt = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	bP = ft
	b0 = gt
	goto P
R:
	if base.F64_gt(C, float64(0)) != 0 {
		goto a5
	}
	bf = 0
a6:
	O = bf
	goto a4
a5:
	bf = -1
	goto a6
S:
	fu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fz
	Fn1764(m, b+3248, b+224, b+208, b+192)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto Q
l:
	bh = 2296
	bi = 2304
	goto az
a7:
	if aq == 0 {
		goto l
	}
	fU = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fV
	dp = Fn3680(m, b+80)
	a = m.M
	if dp != 0 {
		goto ay
	}
	goto l
C:
	fS = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fT
	Fn3806(m, b+1136, b+96, 135392, 1142360)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = aq
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = b2
	if 1 < uint64(aq+-1) {
		goto a7
	}
	as = b2
	goto ax
aA:
	w = base.I32_trunc_sat_f64_u(b1)
	goto aB
D:
	fW = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fZ
	Fn1559(m, b+3248, b+48, 135568, b+32, 1142504, 1)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto E
aD:
	x = base.I32_trunc_sat_f64_u(gy)
	goto aE
F:
	f1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b))) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f4
	Fn1559(m, b+3248, b+16, 135608, b, 1142576, 1)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn1070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bO, b, bP, bQ, bR, aw, h, C, ax, I, bS, bT, bU, bV, bW, bX int32
	var J, bY, ay, bZ, b0, b1, b2, b3, b4, X, Y, az, K, Z, b5, aa int32
	var aA, ab, ac, ad, L, k, ae, b6, b7, b8, aB, af, b9, ca, cb, cc int32
	var cd, ce, aC, cf, ag, cg, ch, ci, w, cj, d, aD, aE, ck, ah, cl int32
	var aF, aG, aH, o, cm, cn, co, aI, cp, cq, cr, cs, ct, aJ, cu, aK int32
	var N, cv, cw, cx, aL, aM, aN, aO, cy, cz, aP, aQ, cA, cB, O, cC int32
	var ai, aR, cD, f, D, aS, P, cE, cF, cG, cH, cI, cJ, Q, cK, cL int32
	var cM, cN, cO, cP, cQ, aj, aT, R, ak, cR, aU, l, n, al, am, cS int32
	var cT, cU, aV, cV, cW, cX, cY, cZ, c0, c1, aW, aX, p, aY, an, c2 int32
	var c3, c4, aZ, c5, c6, c7, c8, c9, a0, ao, da, db, dc, dd, x, de int32
	var e, a1, a2, df, ap, dg, a3, a4, a5, q, a6, aq, dh, di, dj, a7 int32
	var dk, dl, dm, dn, do, a8, dp, a9, S, dq, dr, ds, ba, dt, du int32
	var c, dv, dw, bb, bc, dx, dy, dz, dA, dB, dC, bd, dD, dE, dF, dG int64
	var y, r, be, bf, dH, dI, dJ, dK, dL, dM, bg, dN, dO, dP, T, ar int64
	var dQ, dR, dS, dT, dU, dV, E, bh, dW, dX, dY, s, dZ, d0, d1, d2 int64
	var d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, bi, bj, ef, bk int64
	var eg, eh, ei, ej, ek, bl, el, em, en, eo, ep, eq, er, es, et, eu int64
	var bm, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ int64
	var eK, eL, i, eM, eN, U, bn, eO, eP, bo, bp, eQ, eR, eS, eT, eU int64
	var V, eV, eW, eX, eY, eZ, e0, e1, e2, bq, e3, e4, e5, e6, e7, t int64
	var br, bs, e8, e9, fa, fb, fc, fd, bt, fe, ff, as, u, fg, fh, fi int64
	var fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, bu int64
	var bv, fy, bw, fz, fA, fB, z, fC, fD, fE, fF, fG, fH, F, bx, fI int64
	var fJ, fK, fL, fM, v, fN, at, by, fO, fP, fQ, fR, fS, fT, fU, fV int64
	var fW, fX, fY, fZ, f0, f1, au, bz, f2, f3, f4, f5, f6, f7, f8, f9 int64
	var ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl int64
	var gm, gn, gp, gq, A, bA, bB, B, W, gr, bC, gs, gt, G, gu, gv float64
	var bD, gw, j, bE, bF, bG, bH, bI, gx, gy, gz, gA, bJ, bK, g, gB float64
	var gC, bL, gD, gE, bM, gF, gG, gH, bN, gI, av, gJ, H float64
	_, _, _, _ = bU, b1, cG, cN
	bO = m.G0
	b = bO - 3344
	m.G0 = b
	if 33030144 <= uint32(b+1296) {
		goto y
	}
	bP = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bP-(b+1296)) < 131073 {
		goto y
	}
	Fn1427(m, b+1296)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
y:
	c = 0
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
	dv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = c
	bb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bb
	bc = 4680783727163342848
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bc
	dx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bb
	Fn1878(m, b+1136, b+1008, b+992)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	gm = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	if base.F64_ne(gm, float64(0)) != 0 {
		goto P
	}
	aO = 0
Q:
	eM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eN
	Fn3806(m, b+1136, b+592, 91216, 1240928)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = U
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bn
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(l2))) = bn
	if 1 < uint64(U+-1) {
		goto R
	}
	bF = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	bG = float64(0)
	if base.F64_gt(bF, bG)|base.F64_lt(bF, bG) == 1 {
		goto z
	}
f:
	m.G0 = b + 3344
	return
a:
	return
S:
	Fn3694(m, 42, 85048)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn1511(m, b+1280, 2)
	a = m.M
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dC
	aw = 0
	h = *(*int32)(unsafe.Add(a, _consts[6]))
	bd = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1288)))
	if bd != 7 {
		J = aw
		goto m
	}
	gn = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	C = base.I32_trunc_sat_f64_u(gn)
	ax = h + C
	I = int32(*(*uint16)(unsafe.Add(a, uint32(ax)+6)))
	if I == 0 {
		J = C
		goto m
	}
	dD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dE
	bS = Fn1796(m, b+976)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if bS != 0 {
		J = C
		goto m
	}
	bU = 0
	bV = *(*int32)(unsafe.Add(a, _consts[6]))
	bW = *(*int32)(unsafe.Add(a, _consts[31]))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bV+bW+I*24)+22)))
	if bX == 0 {
		goto T
	}
	J = C
m:
	dF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dG
	Fn1594(m, b+1264, b+960)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	gp = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	ay = base.I32_trunc_sat_f64_u(gp)
	bZ = *(*int32)(unsafe.Add(a, uint32(h+ay)))
	X = aw
	Y = J
	az = ay
	K = 65536
	Z = bZ
U:
	b5 = *(*int32)(unsafe.Add(a, _consts[32]))
	if Z != 0 {
		goto V
	}
	aN = X
	bE = float64(0)
W:
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = bE
	aO = aN
	goto Q
T:
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(ax))))
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[6]))
	b3 = *(*int32)(unsafe.Add(a, _consts[31]))
	b4 = *(*int32)(unsafe.Add(a, uint32(b2+b3+I*24)+8))
	X = b4 + 8
	Y = C
	az = 0
	K = I
	Z = b0
	goto U
V:
	aa = h + az
	aA = h + Y
	gq = *(*float64)(unsafe.Add(a, uint32(l3)))
	ab = base.I32_trunc_sat_f64_u(gq)
	ac = h + ab
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	L = X
	k = 0
	A = float64(0)
	ae = h
	y = 0
X:
	if K != 65536 {
		goto Y
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(b6) <= uint32(k) {
		goto n
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if uint32(b7) <= uint32(k) {
		goto n
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	r = *(*int64)(unsafe.Add(a, uint32(ae+b8)))
	if r == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(r) {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = r
o:
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dI
aa:
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(aA)+6)))
	if K == cb {
		goto g
	}
	if bd != 7 {
		goto ab
	}
	cc = *(*int32)(unsafe.Add(a, _consts[32]))
	if cc == b5 {
		goto g
	}
ab:
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dM
	Fn1877(m, b+1104, b+944, b+928)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if 1 < uint64(bg+-1) {
		goto ac
	}
	bA = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	bB = float64(0)
	if base.F64_gt(bA, bB)|base.F64_lt(bA, bB) == 1 {
		goto g
	}
	j = A
	i = y
e:
	aL = L + 12
	aM = k + 1
	if Z != aM {
		L = aL
		k = aM
		A = j
		ae = ae + 8
		y = i
		goto X
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = i
	aN = aL
	bE = j
	goto W
n:
	bf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bf
	goto o
Y:
	af = h + L
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(af+8))))
	if b9&4 == 0 {
		j = A
		i = y
		goto e
	}
	be = int64(*(*uint8)(unsafe.Add(a, uint32(af+9))))
	if be == 5 {
		j = A
		i = y
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = be
	ca = *(*int32)(unsafe.Add(a, uint32(af+4)))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(ca)
	goto aa
Z:
	if r&4398046511104 != 0 {
		aB = b + 1136
		*(*int64)(unsafe.Add(a, uint32(aB)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aB))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto o
g:
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dP
	T = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = T
	B = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	aC = Fn3786(m, b+896, 88000, 3)
	a = m.M
	if aC != 0 {
		goto ad
	}
	W = float64(1)
ae:
	ar = 2
	if aC != 0 {
		j = W
		i = ar
		goto e
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dT
	if ad == 72 {
		goto af
	}
	if ad != 7 {
		goto ag
	}
	if Y != ab {
		goto c
	}
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(aA)+6)))
	if K != cf {
		goto c
	}
	ag = h + L
	cg = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	if cg != base.I32_trunc_sat_f64_u(B) {
		goto c
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(ag+9))))
	if base.I32_wrap_i64(T) != ch {
		goto c
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ag+8))))
	if ci&1 != 0 {
		goto c
	}
	dU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dV
	w = b + 1184
	cj = m.G0
	d = cj - 48
	m.G0 = d
	aD = *(*int32)(unsafe.Add(a, _consts[6]))
	gr = *(*float64)(unsafe.Add(a, uint32(b+832)))
	aE = aD + base.I32_trunc_sat_f64_u(gr)
	ck = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	ah = aD + ck
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(aE)+6)))
	if cl != 0 {
		goto ah
	}
	aF = ah + k*20
	bC = *(*float64)(unsafe.Add(a, uint32(aF)+8))
	E = int64(*(*uint8)(unsafe.Add(a, uint32(aF)+17)))
	if E != 58 {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = E
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = bC
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = E
	bh = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bh
	*(*int64)(unsafe.Add(a, uint32(d))) = bh
	Fn3784(m, d+32, d)
	a = m.M
	dW = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(w))) = dX
A:
	m.G0 = d + 48
aj:
	bl = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1224)))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+1208))
	if ct != 1 {
		goto ak
	}
	aJ = base.I32_wrap_i64(bl)
	if aJ == 72 {
		goto al
	}
	if aJ != 0 {
		goto am
	}
	Fn3694(m, 42, 85048)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	if bg == 0 {
		j = A
		i = y
		goto e
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dO
	ce = Fn3680(m, b+912)
	a = m.M
	if ce == 0 {
		j = A
		i = y
		goto e
	}
	goto g
ad:
	W = float64(0)
	goto ae
h:
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ek
	goto aj
i:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bj
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ef
	if base.I32_wrap_i64(bj) != 0 {
		goto an
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(ab)
	bk = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bk
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eg
	Fn2157(m, b+1152, b+848, o)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
an:
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ei
	goto h
p:
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bi
	goto i
c:
	d9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ec
	Fn2471(m, b+1136, b+816, b+800)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ee
	goto h
ag:
	if ad&-129 != 67 {
		goto c
	}
	if T != 1 {
		goto c
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d6
	Fn1679(m, b+1136, b+784, b+768)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = d8
	goto h
af:
	if T != 1 {
		goto c
	}
	if base.F64_gt(B, float64(-1)) == 0 {
		goto B
	}
	if base.F64_lt(B, float64(4.294967296e+09)) == 0 {
		goto B
	}
	o = base.I32_trunc_sat_f64_u(B)
ao:
	if 2147483646 < uint32(o) {
		goto C
	}
	if base.F64_ne(B, base.F64_convert_i32_u(o)) != 0 {
		goto C
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ac)))
	if uint32(cm) <= uint32(o) {
		goto p
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if uint32(cn) <= uint32(o) {
		goto p
	}
	co = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	s = *(*int64)(unsafe.Add(a, uint32(h+co+o<<3)))
	if s == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(s) {
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = s
	goto i
ah:
	aG = k << 3
	dY = int64(*(*uint8)(unsafe.Add(a, uint32(ah+k+aG&-64))))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = dY
	gs = *(*float64)(unsafe.Add(a, uint32(ah+aG+k&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(w))) = gs
	goto A
ai:
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = E
	*(*float64)(unsafe.Add(a, uint32(w))) = bC
	goto A
B:
	if base.F64_gt(B, float64(0)) != 0 {
		goto aq
	}
	aH = 0
ar:
	o = aH
	goto ao
aq:
	aH = -1
	goto ar
C:
	dZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d2
	Fn2471(m, b+1168, b+880, b+864)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto h
ap:
	if s&4398046511104 != 0 {
		aI = b + 1136
		*(*int64)(unsafe.Add(a, uint32(aI)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aI))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto i
ak:
	if bl == 0 {
		goto S
	}
	eF = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = eK
	Fn1764(m, b+1136, b+752, b+736, b+720)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = eL
	gw = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = gw
	j = W
	i = ar
	goto e
D:
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = eE
	j = W
	i = ar
	goto e
am:
	ev = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eA
	Fn1764(m, b+1136, b+640, b+624, b+608)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = eC
	goto D
al:
	gt = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	G = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	if base.F64_gt(G, float64(-1)) == 0 {
		goto E
	}
	if base.F64_lt(G, float64(4.294967296e+09)) == 0 {
		goto E
	}
	N = base.I32_trunc_sat_f64_u(G)
as:
	if 2147483646 < uint32(N) {
		goto F
	}
	if base.F64_ne(G, base.F64_convert_i32_u(N)) != 0 {
		goto F
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = em
	Fn3771(m, base.I32_trunc_sat_f64_u(gt), N, b+656)
	a = m.M
	en = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	gu = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	bm = en
	bD = gu
at:
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bm
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = bD
	goto D
E:
	if base.F64_gt(G, float64(0)) != 0 {
		goto au
	}
	aK = 0
av:
	N = aK
	goto as
au:
	aK = -1
	goto av
F:
	eo = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = et
	Fn1764(m, b+1136, b+704, b+688, b+672)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	gv = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	bm = eu
	bD = gv
	goto at
aw:
	Fn3694(m, 42, 85048)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bH = *(*float64)(unsafe.Add(a, uint32(l0)))
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bI = *(*float64)(unsafe.Add(a, uint32(l3)))
	bp = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if bp != 1 {
		goto ax
	}
	O = base.B2i32(bo == 1) & base.F64_eq(bH, bI)
G:
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_s(O)
	cC = 0
	ai = *(*int32)(unsafe.Add(a, _consts[6]))
	if O == cC {
		f = ai
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(l1)
	aR = ai + l1
	eU = int64(*(*uint8)(unsafe.Add(a, uint32(aR)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = eU
	gx = *(*float64)(unsafe.Add(a, uint32(aR)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = gx
	Fn1511(m, b+1216, 2)
	a = m.M
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = V
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e0
	Fn2469(m, b+1136, b+528, b+512, b+496, b+480)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e2
	f = ai
H:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bq
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = e3
	if base.I32_wrap_i64(bq) != 7 {
		Q = 0
		goto q
	}
	gy = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	D = base.I32_trunc_sat_f64_u(gy)
	aS = f + D
	P = int32(*(*uint16)(unsafe.Add(a, uint32(aS)+6)))
	if P == 0 {
		Q = D
		goto q
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e5
	cE = Fn1796(m, b+464)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if cE != 0 {
		Q = D
		goto q
	}
	cG = 0
	cH = *(*int32)(unsafe.Add(a, _consts[6]))
	cI = *(*int32)(unsafe.Add(a, _consts[31]))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(cH+cI+P*24)+22)))
	if cJ == 0 {
		goto ay
	}
	Q = D
q:
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e7
	Fn1594(m, b+1248, b+448)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	gz = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	cL = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(gz))))
	aj = cL
	aT = aO
	R = 65536
	ak = Q
az:
	cR = *(*int32)(unsafe.Add(a, _consts[32]))
	if aj == 0 {
		goto f
	}
	aU = f + ak
	l = 0
	n = aT + f + 9
	al = f
aA:
	if R != 65536 {
		goto aB
	}
	gA = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	am = f + base.I32_trunc_sat_f64_u(gA)
	cS = *(*int32)(unsafe.Add(a, uint32(am)))
	if uint32(cS) <= uint32(l) {
		goto r
	}
	cT = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if uint32(cT) <= uint32(l) {
		goto r
	}
	cU = *(*int32)(unsafe.Add(a, uint32(am)+4))
	t = *(*int64)(unsafe.Add(a, uint32(al+cU)))
	if t == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(t) {
		goto aC
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = t
s:
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = e9
aD:
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(aU)+6)))
	if R == cX {
		goto j
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+1272))
	if cY != 7 {
		goto aE
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[32]))
	if cZ == cR {
		goto j
	}
aE:
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fd
	Fn1877(m, b+1056, b+432, b+416)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if 1 < uint64(bt+-1) {
		goto aF
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	bK = float64(0)
	if base.F64_gt(bJ, bK)|base.F64_lt(bJ, bK) == 1 {
		goto j
	}
b:
	ba = l + 1
	if aj != ba {
		l = ba
		n = n + 12
		al = al + 8
		goto aA
	}
	goto f
R:
	if U == 0 {
		goto f
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eP
	cz = Fn3680(m, b+576)
	a = m.M
	if cz == 0 {
		goto f
	}
	goto z
ax:
	aP = base.I32_wrap_i64(bo)
	aQ = base.I32_wrap_i64(bp)
	if aQ&-129 != 67 {
		goto aG
	}
	if aP&-129 == 67 {
		eQ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+568)) = eQ
		eR = *(*int64)(unsafe.Add(a, uint32(l0)))
		*(*int64)(unsafe.Add(a, uint32(b)+560)) = eR
		eS = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(b)+544)) = eS
		eT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+552)) = eT
		cA = Fn3787(m, b+560, b+544)
		a = m.M
		O = cA
		goto G
	}
aG:
	if aQ != aP {
		cB = *(*int32)(unsafe.Add(a, _consts[6]))
		f = cB
		goto H
	}
	O = base.B2i32(base.I32_trunc_sat_f64_u(bH) == base.I32_trunc_sat_f64_u(bI))
	goto G
ay:
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(aS))))
	cN = 0
	cO = *(*int32)(unsafe.Add(a, _consts[6]))
	cP = *(*int32)(unsafe.Add(a, _consts[31]))
	cQ = *(*int32)(unsafe.Add(a, uint32(cO+cP+P*24)+8))
	aj = cM
	aT = cQ + 8
	R = P
	ak = D
	goto az
r:
	bs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bs
	goto s
aB:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(n+-1))))
	if cV&4 == 0 {
		goto b
	}
	br = int64(*(*uint8)(unsafe.Add(a, uint32(n))))
	if br == 5 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = br
	cW = *(*int32)(unsafe.Add(a, uint32(n+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(cW)
	goto aD
aC:
	if t&4398046511104 != 0 {
		aV = b + 1136
		*(*int64)(unsafe.Add(a, uint32(aV)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aV))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto s
j:
	as = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	g = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aW != 72 {
		goto aH
	}
	if as != 1 {
		goto t
	}
	if base.F64_gt(g, float64(-1)) == 0 {
		goto I
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto I
	}
	p = base.I32_trunc_sat_f64_u(g)
aI:
	if 2147483646 < uint32(p) {
		goto J
	}
	if base.F64_ne(g, base.F64_convert_i32_u(p)) != 0 {
		goto J
	}
	gB = *(*float64)(unsafe.Add(a, uint32(l0)))
	aY = base.I32_trunc_sat_f64_u(gB)
	an = f + aY
	c2 = *(*int32)(unsafe.Add(a, uint32(an)))
	if uint32(c2) <= uint32(p) {
		goto u
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if uint32(c3) <= uint32(p) {
		goto u
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	u = *(*int64)(unsafe.Add(a, uint32(f+c4+p<<3)))
	if u == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(u) {
		goto aJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = u
v:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bv
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fy
	if base.I32_wrap_i64(bv) != 0 {
		goto aK
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(aY)
	bw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bw
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fz
	Fn2157(m, b+1200, b+288, p)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
aK:
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fB
	z = 1
w:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+1224))
	if c9 == 0 {
		goto aL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = 0
	goto b
aF:
	if bt == 0 {
		goto b
	}
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ff
	c1 = Fn3680(m, b+400)
	a = m.M
	if c1 == 0 {
		goto b
	}
	goto j
u:
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bu
	goto v
t:
	fs = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fv
	Fn2471(m, b+1136, b+352, b+336)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fx
	z = as
	goto w
aH:
	if aW&-129 != 67 {
		goto t
	}
	if as != 1 {
		goto t
	}
	fm = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fp
	Fn1679(m, b+1136, b+384, b+368)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fr
	z = 1
	goto w
I:
	if base.F64_gt(g, float64(0)) != 0 {
		goto aM
	}
	aX = 0
aN:
	p = aX
	goto aI
aM:
	aX = -1
	goto aN
J:
	fg = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fj
	Fn2471(m, b+1136, b+320, b+304)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fl
	z = 1
	goto w
aJ:
	if u&4398046511104 != 0 {
		aZ = b + 1136
		*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aZ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto v
aL:
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 2
	gC = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	a0 = base.I32_trunc_sat_f64_u(gC)
	if a0 != 0 {
		goto aO
	}
	bL = float64(1)
aP:
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = bL
	if a0 != 0 {
		goto b
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fF
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ao == 72 {
		goto aQ
	}
	if ao != 7 {
		goto aR
	}
	gD = *(*float64)(unsafe.Add(a, uint32(l2)))
	if ak != base.I32_trunc_sat_f64_u(gD) {
		goto d
	}
	da = int32(*(*uint16)(unsafe.Add(a, uint32(aU)+6)))
	if R != da {
		goto d
	}
	db = *(*int32)(unsafe.Add(a, uint32(n+-5)))
	if db != base.I32_trunc_sat_f64_u(g) {
		goto d
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if base.I32_wrap_i64(z) != dc {
		goto d
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(n+-1))))
	if dd&1 != 0 {
		goto d
	}
	fG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fH
	x = b + 1136
	de = m.G0
	e = de - 48
	m.G0 = e
	a1 = *(*int32)(unsafe.Add(a, _consts[6]))
	gE = *(*float64)(unsafe.Add(a, uint32(b+224)))
	a2 = a1 + base.I32_trunc_sat_f64_u(gE)
	df = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	ap = a1 + df
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(a2)+6)))
	if dg != 0 {
		goto aS
	}
	a3 = ap + l*20
	bM = *(*float64)(unsafe.Add(a, uint32(a3)+8))
	F = int64(*(*uint8)(unsafe.Add(a, uint32(a3)+17)))
	if F != 58 {
		goto aT
	}
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = F
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = bM
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = F
	bx = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bx
	*(*int64)(unsafe.Add(a, uint32(e))) = bx
	Fn3784(m, e+32, e)
	a = m.M
	fI = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(x))) = fJ
K:
	m.G0 = e + 48
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fM
aU:
	bz = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1192)))
	do = *(*int32)(unsafe.Add(a, uint32(b)+1176))
	if do != 1 {
		goto aV
	}
	a8 = base.I32_wrap_i64(bz)
	if a8 == 72 {
		goto aW
	}
	if a8 != 0 {
		goto aX
	}
	Fn3694(m, 42, 85048)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	bL = float64(0)
	goto aP
x:
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = au
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = av
	goto aU
k:
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	gI = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	au = f1
	av = gI
	goto x
d:
	fX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f0
	Fn2471(m, b+1136, b+208, b+192)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto k
aR:
	if ao&-129 != 67 {
		goto d
	}
	if z != 1 {
		goto d
	}
	fT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fW
	Fn1679(m, b+1136, b+176, b+160)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto k
aQ:
	if z != 1 {
		goto d
	}
	if base.F64_gt(g, float64(-1)) == 0 {
		goto L
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto L
	}
	q = base.I32_trunc_sat_f64_u(g)
aY:
	if 2147483646 < uint32(q) {
		goto M
	}
	if base.F64_ne(g, base.F64_convert_i32_u(q)) != 0 {
		goto M
	}
	gG = *(*float64)(unsafe.Add(a, uint32(l2)))
	a6 = base.I32_trunc_sat_f64_u(gG)
	aq = f + a6
	dh = *(*int32)(unsafe.Add(a, uint32(aq)))
	if uint32(dh) <= uint32(q) {
		goto l
	}
	di = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if uint32(di) <= uint32(q) {
		goto l
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	v = *(*int64)(unsafe.Add(a, uint32(f+dj+q<<3)))
	if v == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(v) {
		goto aZ
	}
	au = 1
	av = base.F64_reinterpret_i64(v)
	goto x
aS:
	a4 = l << 3
	fK = int64(*(*uint8)(unsafe.Add(a, uint32(ap+l+a4&-64))))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = fK
	gF = *(*float64)(unsafe.Add(a, uint32(ap+a4+l&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(x))) = gF
	goto K
aT:
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = F
	*(*float64)(unsafe.Add(a, uint32(x))) = bM
	goto K
L:
	if base.F64_gt(g, float64(0)) != 0 {
		goto a0
	}
	a5 = 0
a1:
	q = a5
	goto aY
a0:
	a5 = -1
	goto a1
M:
	fP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fS
	Fn2471(m, b+1136, b+272, b+256)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto k
l:
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(a6)
	by = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = by
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fO
	Fn2157(m, b+1136, b+240, q)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto k
aZ:
	if v&4398046511104 == 0 {
		goto a2
	}
	a7 = b + 1136
	*(*int64)(unsafe.Add(a, uint32(a7)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(a7))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	gH = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	at = fN
	bN = gH
a3:
	if base.I32_wrap_i64(at) != 0 {
		au = at
		av = bN
		goto x
	}
	goto l
a2:
	at = int64(uint64(v)>>43) & 255
	bN = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto a3
aV:
	if bz == 0 {
		goto aw
	}
	gg = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gl
	Fn1764(m, b+1136, b+144, b+128, b+112)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto b
aX:
	ga = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b))) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gf
	Fn1764(m, b+1136, b+32, b+16, b)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto b
aW:
	gJ = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	H = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	if base.F64_gt(H, float64(-1)) == 0 {
		goto N
	}
	if base.F64_lt(H, float64(4.294967296e+09)) == 0 {
		goto N
	}
	S = base.I32_trunc_sat_f64_u(H)
a4:
	if 2147483646 < uint32(S) {
		goto O
	}
	if base.F64_ne(H, base.F64_convert_i32_u(S)) != 0 {
		goto O
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f3
	Fn3771(m, base.I32_trunc_sat_f64_u(gJ), S, b+48)
	a = m.M
	goto b
N:
	if base.F64_gt(H, float64(0)) != 0 {
		goto a5
	}
	a9 = 0
a6:
	S = a9
	goto a4
a5:
	a9 = -1
	goto a6
O:
	f4 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f9
	Fn1764(m, b+1136, b+96, b+80, b+64)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var bu, b, bv, bw, d, n, I, bx, by, bz, ac, ad, J, v, bA, bB int32
	var bC, bD, p, bE, ae, w, af, ag, g, x, bF, bG, bH, bI, bJ, ah int32
	var k, ai, K, bK, bL, bM, aj, bN, bO, bP, bQ, bR, bS, ak, al, L int32
	var y, bT, bU, bV, bW, o, am, bX, z, an, N, bY, bZ, b0, ao, ap int32
	var O, A, b1, b2, b3, q, B, aq, b4, ar, as, P, C, b5, b6, b7 int32
	var r, D, at, b8, b9, ca, cb, au, av, Q, E, cc, cd, ce, s, F int32
	var aw, ax, cf, ay, az, cg, aA, e, ch, aB, ci, cj, G, ck, aC, cl int32
	var cm, aD, h, aE, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy int32
	var cz, cA, cB, aF, aG, R, H, cC, cD, cE, t, u, aH, cF, cG, cH int32
	var cI, cJ, cK, cL, cM int32
	var c, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, aI, cX, cY, cZ, c0 int64
	var c1, l, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df int64
	var dg, dh, aJ, aK, di, aL, dj, dk, dl, dm, dn, S, do, dp, dq, dr int64
	var ds, dt, du, aM, dv, dw, dx, dy, dz, dA, dB, i, aN, dC, dD, dE int64
	var dF, dG, dH, dI, j, aO, dJ, dK, dL, dM, dN, dO, dP, aP, aQ, aR int64
	var aS, dQ, dR, dS, dT, dU, dV, aT, dW, dX, dY, dZ, d0, d1, d2, aU int64
	var d3, d4, aV, d5, aW, d6, d7, aX, d8, d9, ea, eb, ec, aY, ed, ee int64
	var ef, eg, aZ, eh, ei, ej, ek, el, a0, em, en, eo, ep, eq, a1, er int64
	var es, et, eu, ev, ew, ex, ey, ez, eA, a2, a3, eB, eC, a4, eD, eE int64
	var a5, a6, eF, eG, eH, eI, a7, a8, a9, ba, eJ, eK, eL, eM, eN, eO int64
	var eP, eQ, eR, eS, eT, eU, bb, bc, eV, eW, eX, eY, eZ, e0, e1, e2 int64
	var e3, e4, e5, e6, e7, e8, e9, fa, bd, fb, fc, fd, fe, ff, fg, fh int64
	var fi, fj, fk, fl, fm, fn, fo, fp, T, U, V, W, be, bf, fq, fr int64
	var fs, ft, fu, fv, bg, fw, X, Y, bh, bi, fx, fy, bj int64
	var Z, bk, fz, fA, bl, f, fB, fC, fD, fE, aa, bm, fF, bn, bo, bp float64
	var ab, fG, fH, fI, fJ, fK, fL, fM, fN, bq, br, bs, bt, fO float64
	_ = bF
	bu = m.G0
	b = bu - 3872
	m.G0 = b
	if 33030144 <= uint32(b+1808) {
		goto h
	}
	bv = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bv-(b+1808)) < 131073 {
		goto h
	}
	Fn1427(m, b+1808)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
h:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = c
	d = *(*int32)(unsafe.Add(a, _consts[6]))
	n = d + l1
	I = int32(*(*uint8)(unsafe.Add(a, uint32(n)+3008)))
	Z = *(*float64)(unsafe.Add(a, uint32(n)+3000))
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = base.I64_extend_i32_u(I) & 255
	if 1 < uint32((I+-1)&255) {
		goto t
	}
	bk = float64(0)
	if base.F64_gt(Z, bk)|base.F64_lt(Z, bk) == 1 {
		goto i
	}
b:
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bj
	*(*int64)(unsafe.Add(a, uint32(l0))) = bj
	m.G0 = b + 3872
	return
a:
	return
i:
	cP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cP != 1 {
		goto j
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cQ != 1 {
		goto j
	}
	fz = *(*float64)(unsafe.Add(a, uint32(l3)))
	fA = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_le(fz, fA) == 0 {
		goto k
	}
	goto b
t:
	if I&255 == 0 {
		goto b
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cO
	bx = Fn3680(m, b+1296)
	a = m.M
	if bx == 0 {
		goto b
	}
	goto i
k:
	bl = base.F64_convert_i32_u(l1)
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(ac<<1)+uint32(_consts[36]))))
	J = ac * 12
	v = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[37])))
	bA = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[38])))
	if uint32(bA) <= uint32(v) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[37]))) = v + ad
	bB = *(*int32)(unsafe.Add(a, _consts[39]))
	bC = 72
	*(*uint8)(unsafe.Add(a, uint32(bB+int32(uint32(v)>>4)))) = uint8(bC)
	p = v
v:
	bE = 0
	ae = *(*int32)(unsafe.Add(a, _consts[6]))
	w = ae + p
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bE
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 4
	af = p + 16
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	base.MemoryFill(m, ae+af, int32(0), int32(32))
	ag = d + p
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = base.F64_convert_i32_u(p)
	g = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	x = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	bF = base.B2i32(x != 72)
	f = float64(0)
w:
	if x != 72 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = 1
	fB = *(*float64)(unsafe.Add(a, uint32(l4)))
	bG = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(fB))))
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = base.F64_convert_i32_u(bG)
y:
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = f
	aI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = aI
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	if cX != aI {
		goto z
	}
	fC = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	if base.F64_lt(f, fC) != 0 {
		goto l
	}
A:
	aU = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aU
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = bl
	d3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = d4
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2992)))
	bm = *(*float64)(unsafe.Add(a, uint32(n)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = bm
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aU
	aV = 255
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = base.I64_extend_i32_u(ay) & aV
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fF = *(*float64)(unsafe.Add(a, uint32(l2)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(n)+3136)))
	bn = *(*float64)(unsafe.Add(a, uint32(n)+3128))
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = base.I64_extend_i32_u(az) & aV
	aW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(aW+-1) {
		goto B
	}
	bo = *(*float64)(unsafe.Add(a, uint32(l5)))
	bp = float64(0)
	if base.F64_gt(bo, bp)|base.F64_lt(bo, bp) != 1 {
		goto c
	}
	ab = float64(175848)
m:
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = ab
	aX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = aX
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ea
	aA = 5
	Fn1511(m, b+1648, aA)
	a = m.M
	fG = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	e = d + base.I32_trunc_sat_f64_u(fG)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = bm
	ch = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(ch)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4680548431674998784
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = bn
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(ay)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(az)
	fH = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = fH
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(eb)
	fI = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = fI
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(ec)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(aA)
	aB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[41])))
	if aB != 0 {
		goto C
	}
	ci = Fn3774(m, 175904)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(ci)
	aY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aY
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ef
	Fn2020(m, b+3856, b+1184, 1069568, b+1168)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
D:
	fJ = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	Fn1511(m, b+1632, 2)
	a = m.M
	fK = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	G = d + base.I32_trunc_sat_f64_u(fK)
	*(*uint8)(unsafe.Add(a, uint32(G)+16)) = uint8(eg)
	*(*float64)(unsafe.Add(a, uint32(G)+24)) = fJ
	ck = 1
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(ck)
	aC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42])))
	if aC != 0 {
		goto E
	}
	cl = Fn3774(m, 175960)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_u(cl)
	aZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aZ
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ej
	Fn2020(m, b+3856, b+1152, 1069640, b+1136)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
F:
	fL = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	aD = 3
	Fn1511(m, b+1616, aD)
	a = m.M
	fM = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	h = d + base.I32_trunc_sat_f64_u(fM)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(d5)
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = fF
	fN = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = fN
	el = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(el)
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(ek)
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = fL
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(aD)
	aE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[43])))
	if aE != 0 {
		goto G
	}
	cn = Fn3774(m, 175984)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(cn)
	a0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = a0
	em = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = eo
	Fn2020(m, b+3856, b+1120, 1069712, b+1104)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
H:
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(l2))) = eq
	a1 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(a1+-1) {
		goto I
	}
	bq = *(*float64)(unsafe.Add(a, uint32(l6)))
	br = float64(0)
	if base.F64_gt(bq, br)|base.F64_lt(bq, br) == 1 {
		goto n
	}
o:
	fo = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fo
	fp = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fp
	Fn3806(m, b+3856, b+640, 92344, 1319120)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = T
	Fn3806(m, b+3856, b+624, 140752, 1319192)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = V
	be = 4685288151424434176
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = be
	bf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = V
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ft
	Fn2469(m, b+3856, b+608, b+592, b+576, b+560)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
J:
	fu = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fu
	fv = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fv
	Fn3806(m, b+3856, b+544, 92344, 1319264)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	fO = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = fO
	bg = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bg
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fw
	Fn3806(m, b+3856, b+528, 159408, 1319336)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = Y
	bh = 4685288151424434176
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bh
	bi = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = X
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fy
	Fn2464(m, b+3856, b+512, b+496, b+480)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto b
j:
	cR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cU
	by = Fn3800(m, b+1280, b+1264)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by < 1 {
		goto b
	}
	goto k
u:
	bD = Fn3696(m, ad, 72)
	a = m.M
	p = bD
	goto v
x:
	cV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cW
	Fn2465(m, b+1776, b+1248)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto y
l:
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = f
	if x != 72 {
		goto K
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto p
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto p
	}
	k = base.I32_trunc_sat_f64_u(f)
L:
	if 2147483646 < uint32(k) {
		goto q
	}
	if base.F64_ne(f, base.F64_convert_i32_u(k)) != 0 {
		goto q
	}
	fD = *(*float64)(unsafe.Add(a, uint32(l4)))
	ai = base.I32_trunc_sat_f64_u(fD)
	K = d + ai
	bK = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(bK) <= uint32(k) {
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if uint32(bL) <= uint32(k) {
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(K)+4))
	l = *(*int64)(unsafe.Add(a, uint32(d+bM+k<<3)))
	if l == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(l) {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = l
e:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aK
	di = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = di
	if base.I32_wrap_i64(aK) != 0 {
		goto N
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_u(ai)
	aL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aL
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dj
	Fn2157(m, b+1728, b+368, k)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
N:
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = dl
f:
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dn
	Fn3806(m, b+3856, b+352, 3152, 1318400)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = S
	do = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = do
	fE = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	bS = 2
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	al = int32(*(*uint16)(unsafe.Add(a, uint32(ak<<1)+uint32(_consts[36]))))
	L = ak * 12
	y = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[37])))
	bT = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[38])))
	if uint32(bT) <= uint32(y) {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[37]))) = y + al
	bU = *(*int32)(unsafe.Add(a, _consts[39]))
	bV = 72
	*(*uint8)(unsafe.Add(a, uint32(bU+int32(uint32(y)>>4)))) = uint8(bV)
	o = y
P:
	am = 0
	bX = *(*int32)(unsafe.Add(a, _consts[6]))
	z = bX + o
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bS
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = o + 16
	*(*int32)(unsafe.Add(a, uint32(z))) = am
	an = d + o
	*(*int32)(unsafe.Add(a, uint32(an))) = 1
	*(*int64)(unsafe.Add(a, uint32(an)+16)) = -536561674306760
	N = base.I32_wrap_i64(S)
	if N != 33 {
		goto Q
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dq
	Fn1896(m, b+1568, b+336)
	a = m.M
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ds
	bY = Fn3786(m, b+320, 26712, 6)
	a = m.M
	aa = base.F64_convert_i32_s(bY)
R:
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = aa
	if base.F64_eq(aa, float64(0)) != 0 {
		goto g
	}
	if S&4294967295 != 7 {
		goto S
	}
	if base.I32_trunc_sat_f64_u(fE) == 0 {
		goto g
	}
S:
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = du
	Fn3806(m, b+3856, b+304, 392, 1318472)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aM
	dv = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = dv
	if aM&4294967167 != 67 {
		goto g
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dx
	Fn3806(m, b+3856, b+288, 392, 1318544)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = dz
	ao = 72
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[36]))))
	O = g * 12
	A = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[37])))
	b1 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[38])))
	if uint32(b1) <= uint32(A) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[37]))) = A + ap
	b2 = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*uint8)(unsafe.Add(a, uint32(b2+int32(uint32(A)>>4)))) = uint8(ao)
	q = A
U:
	B = d + q
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = q + 16
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = aq
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dB
	Fn3768(m, q, aq, b+272)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B))) = 1
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(q)
	aN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = i
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aN
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dE
	Fn1657(m, b+3856, b+256, b+240, b+224, b+208)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = dG
V:
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dP
	Fn3771(m, o, 1, b+112)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = base.F64_convert_i32_u(o)
	b9 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if b9 == 0 {
		goto W
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aP
	Fn3806(m, b+1664, b+96, 88560, 1318616)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dT
	Fn2464(m, b+1696, b+80, b+64, b+48)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
X:
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = d2
	f = base.F64_add(f, float64(1))
	goto w
z:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c1
	bI = Fn3800(m, b+1232, b+1216)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI != -1 {
		goto A
	}
	goto l
d:
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = aJ
	goto e
K:
	if x&-129 != 67 {
		goto Y
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c9
	Fn1679(m, b+3856, b+432, b+416)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = db
	goto f
p:
	if base.F64_gt(f, float64(0)) != 0 {
		goto Z
	}
	ah = 0
aa:
	k = ah
	goto L
Z:
	ah = -1
	goto aa
q:
	c2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c5
	Fn2471(m, b+1744, b+400, b+384)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto f
M:
	if l&4398046511104 != 0 {
		aj = b + 3856
		*(*int64)(unsafe.Add(a, uint32(aj)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aj))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto e
Y:
	dc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = df
	Fn2471(m, b+3856, b+464, b+448)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = dh
	goto f
O:
	bW = Fn3696(m, al, 72)
	a = m.M
	o = bW
	goto P
Q:
	aa = base.F64_convert_i32_u(base.B2i32(2 < uint32(N&-5)) & base.B2i32(N&-129 != 67))
	goto R
g:
	ar = 72
	as = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[36]))))
	P = g * 12
	C = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[37])))
	b5 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[38])))
	if uint32(b5) <= uint32(C) {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[37]))) = C + as
	b6 = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*uint8)(unsafe.Add(a, uint32(b6+int32(uint32(C)>>4)))) = uint8(ar)
	r = C
ac:
	D = d + r
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = r + 16
	at = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = at
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dI
	Fn3768(m, r, at, b+192)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D))) = 1
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(r)
	aO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aO
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dL
	Fn1657(m, b+3856, b+176, b+160, b+144, b+128)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = dN
	goto V
T:
	b3 = Fn3696(m, ap, ao)
	a = m.M
	q = b3
	goto U
ab:
	b7 = Fn3696(m, as, ar)
	a = m.M
	r = b7
	goto ac
W:
	au = 72
	av = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[36]))))
	Q = g * 12
	E = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[37])))
	cc = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[38])))
	if uint32(cc) <= uint32(E) {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[37]))) = E + av
	cd = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*uint8)(unsafe.Add(a, uint32(cd+int32(uint32(E)>>4)))) = uint8(au)
	s = E
ae:
	F = d + s
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 2
	aw = 16
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = s + aw
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = ax
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dV
	Fn3768(m, s, ax, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = base.F64_convert_i32_u(s)
	aT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aT
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b))) = dY
	Fn1774(m, b+3856, b+aw, b)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = d0
	goto X
ad:
	ce = Fn3696(m, av, au)
	a = m.M
	s = ce
	goto ae
c:
	ab = float64(175880)
	goto m
B:
	if aW == 0 {
		goto c
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = d7
	cg = Fn3680(m, b+1200)
	a = m.M
	if cg == 0 {
		goto c
	}
	ab = float64(175848)
	goto m
C:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(aB)
	goto D
E:
	*(*uint16)(unsafe.Add(a, uint32(G)+6)) = uint16(aC)
	goto F
G:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(aE)
	goto H
n:
	et = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ew
	Fn3806(m, b+1760, b+1072, 145608, 1318688)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = ey
	ez = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ez
	eA = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = eA
	Fn3806(m, b+3856, b+1056, 92344, 1318760)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = a2
	Fn3806(m, b+1712, b+1040, 140752, 1318832)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)+1720))
	if ct != 6 {
		goto af
	}
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = eC
	Fn1927(m, b+1392, b+912)
	a = m.M
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	if 1 < uint64(a4+-1) {
		goto ag
	}
	bs = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	bt = float64(0)
	if base.F64_gt(bs, bt)|base.F64_lt(bs, bt) == 1 {
		goto r
	}
s:
	e5 = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = e5
	e6 = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = e6
	Fn3806(m, b+3856, b+768, 92344, 1319048)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = e8
	aF = 72
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[36]))))
	R = g * 12
	H = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[37])))
	cC = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[38])))
	if uint32(cC) <= uint32(H) {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[37]))) = H + aG
	cD = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*uint8)(unsafe.Add(a, uint32(cD+int32(uint32(H)>>4)))) = uint8(aF)
	t = H
ai:
	u = d + t
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = -536561674178664
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = t + 16
	aH = 1
	*(*int32)(unsafe.Add(a, uint32(u))) = aH
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fa
	Fn3768(m, t, aH, b+752)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_u(t)
	bd = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bd
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ff
	Fn1776(m, b+1680, b+736, b+720, b+704)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
aj:
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = fh
ak:
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fn
	Fn2464(m, b+3856, b+688, b+672, b+656)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto J
I:
	if a1 == 0 {
		goto o
	}
	er = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = es
	cp = Fn3680(m, b+1088)
	a = m.M
	if cp == 0 {
		goto o
	}
	goto n
af:
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = eQ
	Fn3806(m, b+3856, b+1024, 86128, 1685024)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = eS
	eT = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = eT
	eU = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = eU
	Fn3806(m, b+1600, b+1008, 92344, 1685096)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	bb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bb
	bc = 4685288151424434176
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bc
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = e2
	Fn3633(m, b+3856, b+992, b+976, b+960, b+944, b+928)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = e4
	goto ak
r:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a5
	Fn3806(m, b+3856, b+880, 86128, 1318904)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = eG
	eH = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = eH
	eI = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = eI
	Fn3806(m, b+3856, b+864, 92344, 1318976)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = a8
	a9 = 4685288151424434176
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = a9
	ba = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = a9
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = a7
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = eO
	Fn3633(m, b+1680, b+848, b+832, b+816, b+800, b+784)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto aj
ag:
	if a4 == 0 {
		goto s
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = eE
	cu = Fn3680(m, b+896)
	a = m.M
	if cu == 0 {
		goto s
	}
	goto r
ah:
	cE = Fn3696(m, aG, aF)
	a = m.M
	t = cE
	goto ai
}
func Fn1736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var z, cM, a1, cN, cO, cP, cQ, cR, a2, cS, cT, a3, cU, a4, cV, cW int64
	var cX, cY, cZ, c0, c1, a5, c2, c3, a6, R, c4, c5, c6, a7, S, c7 int64
	var c8, c9, da, db, dc, a8, dd, de, df, dg, dh, di, dj, t, a9, dk int64
	var dl, dm, ba, bb, dn, do, dp, dq, dr, ds, dt, bc, du, dv, bd, dw int64
	var dx, be, T, dy, dz, dA, bf, U, dB, dC, dD, dE, bg, bh, u, bi int64
	var dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU int64
	var as, dV, dW, dX, dY, dZ, d0, d1, d2, bj, d3, d4, bk, d5, bl, bm int64
	var V, d6, d7, bn, bo, W, d8, d9, ea, eb, bp, X, ec, ed, ee, bq int64
	var Y, ef, eg, eh, br, bs, ei, ej, ek, el, em, en, eo, ep, bt, Z int64
	var eq, er, es, bu, aa, et, eu, ev, bv, bw, ew, ex int64
	var ey, b, v, h, ab, bx, ez, ac, ad, by, bz, G, at, bA, bB, au int32
	var bC, bD, bE, H, bF, e, bG, eA, ae, af, I, bH, bI, J, av, bJ int32
	var bK, aw, bL, bM, bN, j, ag, bO, d, eB, eC, ah, c, eD, eE, eF int32
	var eG, eH, bP, eI, bQ, f, eJ, eK, eL, eM, bR, eN, bS, bT, K, ai int32
	var bU, eO, aj, ak, L, bV, bW, N, ax, bX, bY, ay, bZ, b0, b1, az int32
	var b2, b3, aA, b4, eP, eQ, O, aB, b5, P, eR, eS, eT, eU, b6, eV int32
	var b7, b8, aC, al, aD, aE, b9, am, an, eW, eX, eY, ca, eZ, cb, aF int32
	var g, e0, e1, e2, e3, cc, e4, e5, e6, e7, cd, aG, e8, e9, ce, cf int32
	var A, o, cg, aH, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, ch int32
	var i, ci, fl, fm, aI, fn, fo, aJ, aK, fp, fq int32
	var cj, ao, B, k, fr, ap, C, l, fs, D, ck, aL, w, p, cl, cm float64
	var aM, cn, co, aN, aO, cp, q, cq, cr, aP, cs, ct, aQ, aR, ft, x float64
	var fu, aq, E, n, F, cu, cv, cw, r, cx, cy, aS, cz, cA, aT, aU float64
	var fv, y, aV, fw, cB, aW, s, cC, aX, cD, cE, aY, aZ, fx, cF, cG float64
	var Q, cH, fy, ar, a0, cI, cJ, cK, cL float64
	_, _, _, _, _, _ = eB, eC, eD, eJ, eR, e0
	z = 0
	ey = m.G0
	b = ey - 1152
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = z
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	h = *(*int32)(unsafe.Add(a, _consts[6]))
	cj = *(*float64)(unsafe.Add(a, uint32(l2)))
	ab = h + base.I32_trunc_sat_f64_u(cj)
	bx = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bx != -1 {
		H = bx
		goto o
	}
	ao = float64(0)
	ez = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(h+(ez-ac)+-4)))
	if ad < 0 {
		k = ao
		goto d
	}
	if 83 <= v {
		goto ag
	}
	G = 1
j:
	at = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if -1 < at {
		goto ah
	}
	if ad < ac {
		k = ao
		goto d
	}
	B = base.F64_floor(base.F64_div(base.F64_convert_i32_s(ad-ac), base.F64_convert_i32_u(G)))
	if base.F64_gt(B, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(B, float64(2.147483648e+09)) == 0 {
		goto p
	}
	au = base.I32_trunc_sat_f64_s(B)
ai:
	if au < 0 {
		k = ao
		goto d
	}
	bC = au
aj:
	k = base.F64_convert_i32_u(bC)
d:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto q
	}
	H = base.I32_trunc_sat_f64_s(k)
o:
	fr = *(*float64)(unsafe.Add(a, uint32(l6)))
	bF = base.I32_trunc_sat_f64_u(fr)
	e = h + bF
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	if bG != -1 {
		j = bG
		goto r
	}
	ap = float64(0)
	eA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+8))
	af = *(*int32)(unsafe.Add(a, uint32(h+(eA-ae)+-4)))
	if af < 0 {
		l = ap
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if 83 <= I {
		goto ak
	}
	J = 1
k:
	av = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if -1 < av {
		goto al
	}
	if af < ae {
		l = ap
		goto e
	}
	C = base.F64_floor(base.F64_div(base.F64_convert_i32_s(af-ae), base.F64_convert_i32_u(J)))
	if base.F64_gt(C, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(C, float64(2.147483648e+09)) == 0 {
		goto s
	}
	aw = base.I32_trunc_sat_f64_s(C)
am:
	if aw < 0 {
		l = ap
		goto e
	}
	bL = aw
an:
	l = base.F64_convert_i32_u(bL)
e:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto t
	}
	j = base.I32_trunc_sat_f64_s(l)
r:
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = 0
	if j < 1 {
		goto ao
	}
	fs = *(*float64)(unsafe.Add(a, uint32(l4)))
	ag = h + base.I32_trunc_sat_f64_u(fs)
	bO = *(*int32)(unsafe.Add(a, uint32(ag)))
	D = base.F64_convert_i32_u(bF)
	ck = base.F64_convert_i32_s(H)
	aL = base.F64_convert_i32_s(l3)
	cM = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	d = base.I32_wrap_i64(cM)
	eB = base.B2i32(d != 195)
	eC = base.B2i32(d != 67)
	w = cj
	ah = 0
ap:
	c = ah
aq:
	eD = base.B2i32(c < 0)
	if c < 0 {
		goto u
	}
	if d != 195 {
		goto u
	}
	eE = *(*int32)(unsafe.Add(a, uint32(e)))
	if eE <= c {
		goto v
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(e+c)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(eF)
ar:
	a2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = a2
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cT
	a3 = 4630263366890291200
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a2
	bQ = Fn3801(m, b+896, b+880)
	a = m.M
	if bQ != 2 {
		goto as
	}
	i = c + 1
b:
	if i < j {
		c = i
		goto aq
	}
	aK = ah
at:
	if aK != 0 {
		goto au
	}
ao:
	eo = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ep
av:
	m.G0 = b + 1152
	return
ag:
	if !(85 <= uint32(v)) {
		G = 2
		goto j
	}
	if !(87 <= uint32(v)) {
		G = 4
		goto j
	}
	if v == 90 {
		goto aw
	}
	by = 8
ax:
	if v == 89 {
		goto ay
	}
	bz = by
az:
	G = bz
	goto j
aw:
	by = 4
	goto ax
ay:
	bz = 2
	goto az
p:
	if base.F64_lt(B, float64(0)) != 0 {
		goto aA
	}
	bA = 2147483647
aB:
	if base.F64_ne(B, B) != 0 {
		goto aC
	}
	bB = bA
aD:
	au = bB
	goto ai
ah:
	if at*G+ac <= ad {
		bC = at
		goto aj
	}
	k = ao
	goto d
aA:
	bA = -2147483648
	goto aB
aC:
	bB = 0
	goto aD
q:
	if base.F64_lt(k, float64(0)) != 0 {
		goto aE
	}
	bD = 2147483647
aF:
	if base.F64_ne(k, k) != 0 {
		goto aG
	}
	bE = bD
aH:
	H = bE
	goto o
aE:
	bD = -2147483648
	goto aF
aG:
	bE = 0
	goto aH
ak:
	if !(85 <= uint32(I)) {
		J = 2
		goto k
	}
	if !(87 <= uint32(I)) {
		J = 4
		goto k
	}
	if I == 90 {
		goto aI
	}
	bH = 8
aJ:
	if I == 89 {
		goto aK
	}
	bI = bH
aL:
	J = bI
	goto k
aI:
	bH = 4
	goto aJ
aK:
	bI = 2
	goto aL
s:
	if base.F64_lt(C, float64(0)) != 0 {
		goto aM
	}
	bJ = 2147483647
aN:
	if base.F64_ne(C, C) != 0 {
		goto aO
	}
	bK = bJ
aP:
	aw = bK
	goto am
al:
	if av*J+ae <= af {
		bL = av
		goto an
	}
	l = ap
	goto e
aM:
	bJ = -2147483648
	goto aN
aO:
	bK = 0
	goto aP
t:
	if base.F64_lt(l, float64(0)) != 0 {
		goto aQ
	}
	bM = 2147483647
aR:
	if base.F64_ne(l, l) != 0 {
		goto aS
	}
	bN = bM
aT:
	j = bN
	goto r
aQ:
	bM = -2147483648
	goto aR
aS:
	bN = 0
	goto aT
au:
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 0
	cK = base.F64_convert_i32_s(j)
	cL = base.F64_convert_i32_s(aK)
	if d != 195 {
		goto aU
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = cL
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = cK
	bt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bt
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = Z
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	er = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = es
	Fn2108(m, b+992, b+64, b+48, b+32)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
w:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bw
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ex
	*(*int64)(unsafe.Add(a, uint32(b))) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bw
	Fn1709(m, l0, b+16, b)
	a = m.M
	goto av
l:
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 0
	cI = base.F64_convert_i32_s(c)
	cJ = base.F64_convert_i32_s(ah)
	if d != 195 {
		goto aV
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = cJ
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = cI
	bp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bp
	X = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = X
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = X
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ee
	Fn2108(m, b+992, b+224, b+208, b+192)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
aW:
	br = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bs
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bs
	Fn1709(m, b+1056, b+176, b+160)
	a = m.M
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = en
	Fn1709(m, b+1088, b+144, b+128)
	a = m.M
	aJ = aI + c
	if aJ < j {
		w = a0
		ah = aJ
		goto ap
	}
	aK = aJ
	goto at
f:
	a0 = ar
	aI = 2
	goto l
aX:
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(w))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 0
	if v != 195 {
		goto aY
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = aL
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bl
	bm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bm
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = V
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = V
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d7
	Fn2108(m, b+992, b+688, b+672, b+656)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
aZ:
	ea = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = eb
	ar = w
	goto f
x:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bk
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = d5
	if base.I32_wrap_i64(bk) != 0 {
		goto y
	}
	fy = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	if base.I32_trunc_sat_f64_u(fy) != 0 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = 0
y:
	if b9 != 0 {
		goto a0
	}
	ci = 2
a1:
	a0 = w
	aI = ci
	goto l
g:
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d4
	goto x
m:
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bj
	goto g
c:
	cH = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	as = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	if base.I32_wrap_i64(as) != 0 {
		goto z
	}
	if base.I32_trunc_sat_f64_u(cH) != 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = 0
a2:
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = d2
	ch = g - c + 1
	if ch != 0 {
		a0 = w
		aI = ch
		goto l
	}
	i = f
	goto b
A:
	dR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dU
	Fn1679(m, b+1136, b+448, b+432)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	goto c
a3:
	Fn3694(m, 42, 6608)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	Fn3694(m, 42, 6608)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	Fn3694(m, 42, 6608)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cR
	goto ar
v:
	p = base.F64_convert_i32_s(c)
	eH = *(*int32)(unsafe.Add(a, uint32(e)))
	cl = base.F64_convert_i32_s(eH)
	if c < 0 {
		goto C
	}
	if base.F64_lt(p, cl) == 0 {
		goto C
	}
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) != 0 {
		aN = p
		goto D
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		bP = 0
		goto a6
	}
	cm = float64(4.294967296e+09)
	aM = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), cm)), p)
	if base.F64_lt(aM, float64(0)) != 0 {
		goto a7
	}
	cn = aM
a8:
	bP = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cn))
a6:
	aN = base.F64_convert_i32_s(bP)
D:
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(base.F64_add(aN, D)))+4)))
	aO = base.F64_convert_i32_u(eI)
E:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = aO
	goto B
u:
	if d == 195 {
		goto v
	}
	if d != 67 {
		goto a5
	}
	a1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = a1
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_s(c)
	cN = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = a1
	Fn1654(m, b+1056, b+928, b+912)
	a = m.M
	eG = m.ExcPending
	if eG == 0 {
		goto B
	}
a:
	return
C:
	co = math.Float64frombits(uint64(0x7ff8000000000000))
	if c < 0 {
		aO = co
		goto E
	}
	if base.F64_ge(p, cl) != 0 {
		aO = co
		goto E
	}
	aN = p
	goto D
a7:
	cn = base.F64_add(aM, cm)
	goto a8
as:
	f = c + 1
	if bQ == 0 {
		i = f
		goto b
	}
	if j <= f {
		i = f
		goto b
	}
	eJ = base.B2i32(c < -1)
	if c < -1 {
		goto F
	}
	if d != 195 {
		goto F
	}
	cU = int64(*(*int32)(unsafe.Add(a, uint32(e))))
	if cU <= base.I64_extend_i32_u(f) {
		goto G
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(e+f)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 1
	cp = base.F64_convert_i32_u(eK)
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = cp
	x = cp
a9:
	if base.F64_gt(x, float64(-2.147483649e+09)) == 0 {
		goto H
	}
	if base.F64_lt(x, float64(2.147483648e+09)) == 0 {
		goto H
	}
	K = base.I32_trunc_sat_f64_s(x)
ba:
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = a5
	switch K + -36 {
	case 0:
		goto bb
	case 1:
		goto bc
	case 2:
		goto bd
	case 3:
		goto be
	default:
	}
	if K == 96 {
		goto aX
	}
bc:
	O = K + -48
	if 9 < uint32(O) {
		goto bf
	}
	aB = 2
	b5 = 1
	P = c + aB
	if P < j {
		goto bg
	}
	al = O
	aD = b5
	aE = aB
I:
	b9 = aD | base.B2i32(al <= bO)
	if b9 != 0 {
		goto bh
	}
	am = O
bi:
	if am == 0 {
		i = f
		goto b
	}
	if bO < am {
		i = f
		goto b
	}
	an = am + -1
	aV = base.F64_convert_i32_u(an)
	if base.F64_ne(aV, aV) != 0 {
		goto bj
	}
	eW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if uint32(eW) <= uint32(an) {
		goto m
	}
	eX = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if uint32(eX) <= uint32(an) {
		goto m
	}
	eY = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	t = *(*int64)(unsafe.Add(a, uint32(h+eY+an<<3)))
	if t == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(t) {
		goto bk
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = t
	goto g
J:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c1
	ft = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	x = ft
	goto a9
G:
	q = base.F64_convert_i32_s(f)
	eM = *(*int32)(unsafe.Add(a, uint32(e)))
	cq = base.F64_convert_i32_s(eM)
	if c < -1 {
		goto K
	}
	if base.F64_lt(q, cq) == 0 {
		goto K
	}
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) != 0 {
		aQ = q
		goto L
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		bR = 0
		goto bl
	}
	cr = float64(4.294967296e+09)
	aP = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), cr)), q)
	if base.F64_lt(aP, float64(0)) != 0 {
		goto bm
	}
	cs = aP
bn:
	bR = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cs))
bl:
	aQ = base.F64_convert_i32_s(bR)
L:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(base.F64_add(aQ, D)))+4)))
	aR = base.F64_convert_i32_u(eN)
M:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = aR
	goto J
F:
	if d == 195 {
		goto G
	}
	if d != 67 {
		goto a4
	}
	a4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = a4
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_s(f)
	cV = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	cW = *(*int64)(unsafe.Add(a, uint32(l6)))
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cV
	Fn1654(m, b+1136, b+864, b+848)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cZ
	goto J
K:
	ct = math.Float64frombits(uint64(0x7ff8000000000000))
	if c < -1 {
		aR = ct
		goto M
	}
	if base.F64_ge(q, cq) != 0 {
		aR = ct
		goto M
	}
	aQ = q
	goto L
bm:
	cs = base.F64_add(aP, cr)
	goto bn
H:
	if base.F64_lt(x, float64(0)) != 0 {
		goto bo
	}
	bS = 2147483647
bp:
	if base.F64_ne(x, x) != 0 {
		goto bq
	}
	bT = bS
br:
	K = bT
	goto ba
bo:
	bS = -2147483648
	goto bp
bq:
	bT = 0
	goto br
bb:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = 4664066752374636544
	ar = w
	goto f
be:
	fu = *(*float64)(unsafe.Add(a, uint32(l1)))
	ai = h + base.I32_trunc_sat_f64_u(fu)
	bU = *(*int32)(unsafe.Add(a, uint32(ai)))
	if bU != -1 {
		az = bU
		goto N
	}
	aq = float64(0)
	eO = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(h+(eO-aj)+-4)))
	if ak < 0 {
		n = aq
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 83 <= L {
		goto bs
	}
	N = 1
n:
	ax = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if -1 < ax {
		goto bt
	}
	if ak < aj {
		n = aq
		goto h
	}
	E = base.F64_floor(base.F64_div(base.F64_convert_i32_s(ak-aj), base.F64_convert_i32_u(N)))
	if base.F64_gt(E, float64(-2.147483649e+09)) == 0 {
		goto O
	}
	if base.F64_lt(E, float64(2.147483648e+09)) == 0 {
		goto O
	}
	ay = base.I32_trunc_sat_f64_s(E)
bu:
	if ay < 0 {
		n = aq
		goto h
	}
	bZ = ay
bv:
	n = base.F64_convert_i32_u(bZ)
h:
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto P
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto P
	}
	az = base.I32_trunc_sat_f64_s(n)
N:
	F = base.F64_add(aL, base.F64_convert_i32_s(az))
	if base.F64_gt(F, float64(-2.147483649e+09)) == 0 {
		goto Q
	}
	if base.F64_lt(F, float64(2.147483648e+09)) == 0 {
		goto Q
	}
	aA = base.I32_trunc_sat_f64_s(F)
bw:
	cu = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(cu))
	if aA < H {
		goto bx
	}
	b4 = H
by:
	cv = base.F64_convert_i32_s(b4)
	if v != 195 {
		goto bz
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = cv
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = ck
	a6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = a6
	R = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = R
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = R
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c6
	Fn2108(m, b+992, b+784, b+768, b+752)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
bA:
	da = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = db
	ar = cu
	goto f
bd:
	c2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c3
	ar = w
	goto f
bs:
	if !(85 <= uint32(L)) {
		N = 2
		goto n
	}
	if !(87 <= uint32(L)) {
		N = 4
		goto n
	}
	if L == 90 {
		goto bB
	}
	bV = 8
bC:
	if L == 89 {
		goto bD
	}
	bW = bV
bE:
	N = bW
	goto n
bB:
	bV = 4
	goto bC
bD:
	bW = 2
	goto bE
O:
	if base.F64_lt(E, float64(0)) != 0 {
		goto bF
	}
	bX = 2147483647
bG:
	if base.F64_ne(E, E) != 0 {
		goto bH
	}
	bY = bX
bI:
	ay = bY
	goto bu
bt:
	if ax*N+aj <= ak {
		bZ = ax
		goto bv
	}
	n = aq
	goto h
bF:
	bX = -2147483648
	goto bG
bH:
	bY = 0
	goto bI
P:
	if base.F64_lt(n, float64(0)) != 0 {
		goto bJ
	}
	b0 = 2147483647
bK:
	if base.F64_ne(n, n) != 0 {
		goto bL
	}
	b1 = b0
bM:
	az = b1
	goto N
bJ:
	b0 = -2147483648
	goto bK
bL:
	b1 = 0
	goto bM
Q:
	if base.F64_lt(F, float64(0)) != 0 {
		goto bN
	}
	b2 = 2147483647
bO:
	if base.F64_ne(F, F) != 0 {
		goto bP
	}
	b3 = b2
bQ:
	aA = b3
	goto bw
bN:
	b2 = -2147483648
	goto bO
bP:
	b3 = 0
	goto bQ
bx:
	b4 = aA
	goto by
bz:
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = cv
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = ck
	a7 = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = a7
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = S
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = S
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c9
	Fn2165(m, b+992, b+832, b+816, b+800)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	goto bA
bf:
	if K != 60 {
		i = f
		goto b
	}
	fw = *(*float64)(unsafe.Add(a, uint32(l5)))
	cb = base.I32_trunc_sat_f64_u(fw)
	ba = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	if ba != 0 {
		goto bR
	}
	if cb == 0 {
		i = f
		goto b
	}
bR:
	aF = c + 2
	if j <= aF {
		i = f
		goto b
	}
	g = aF
bS:
	e0 = base.B2i32(g < 0)
	if g < 0 {
		goto R
	}
	if d != 195 {
		goto R
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(e)))
	cB = base.F64_convert_i32_s(e1)
	if base.F64_lt(base.F64_convert_i32_u(g), cB) == 0 {
		aW = cB
		goto S
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(e+g)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(e2)
bT:
	bc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bc
	du = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dv
	bd = 4633922541587529728
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bc
	e7 = Fn3801(m, b+608, b+592)
	a = m.M
	switch e7 {
	case 0, 2:
		goto bU
	default:
	}
	if g == -1 {
		i = f
		goto b
	}
	dw = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dx
	fx = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(fx))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 0
	cF = base.F64_convert_i32_s(g)
	cG = base.F64_convert_i32_s(aF)
	if d != 195 {
		goto bV
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = cG
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = cF
	be = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = be
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = T
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = T
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dA
	Fn2108(m, b+992, b+528, b+512, b+496)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
bW:
	dE = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dE
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bg
	if base.I32_wrap_i64(bg) != 1 {
		goto bX
	}
	ce = base.I32_wrap_i64(ba)
	switch ce + -67 {
	case 0:
		goto A
	case 1, 2, 3, 4:
		goto bY
	case 5:
		goto bZ
	default:
	}
	if ce == 195 {
		goto A
	}
bY:
	dJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dM
	Fn1759(m, b+1136, b+384, b+368)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	goto c
bg:
	eR = base.B2i32(c < -2)
	if c < -2 {
		goto T
	}
	if d != 195 {
		goto T
	}
	dc = int64(*(*int32)(unsafe.Add(a, uint32(e))))
	if dc <= base.I64_extend_i32_u(P) {
		goto U
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(e+P)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 1
	cw = base.F64_convert_i32_u(eS)
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = cw
	y = cw
b0:
	if base.F64_gt(y, float64(-2.147483649e+09)) == 0 {
		goto V
	}
	if base.F64_lt(y, float64(2.147483648e+09)) == 0 {
		goto V
	}
	aC = base.I32_trunc_sat_f64_s(y)
b1:
	if 9 < uint32(aC+-48) {
		al = O
		aD = b5
		aE = aB
		goto I
	}
	al = O*10 + aC + -48
	aD = 0
	aE = 3
	goto I
W:
	di = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dj
	fv = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	y = fv
	goto b0
U:
	r = base.F64_convert_i32_s(P)
	eU = *(*int32)(unsafe.Add(a, uint32(e)))
	cx = base.F64_convert_i32_s(eU)
	if c < -2 {
		goto X
	}
	if base.F64_lt(r, cx) == 0 {
		goto X
	}
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) != 0 {
		aT = r
		goto Y
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		b6 = 0
		goto b2
	}
	cy = float64(4.294967296e+09)
	aS = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), cy)), r)
	if base.F64_lt(aS, float64(0)) != 0 {
		goto b3
	}
	cz = aS
b4:
	b6 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cz))
b2:
	aT = base.F64_convert_i32_s(b6)
Y:
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(base.F64_add(aT, D)))+4)))
	aU = base.F64_convert_i32_u(eV)
Z:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = aU
	goto W
T:
	if d == 195 {
		goto U
	}
	if d != 67 {
		goto a3
	}
	a8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = a8
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_s(P)
	dd = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	de = *(*int64)(unsafe.Add(a, uint32(l6)))
	df = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dd
	Fn1654(m, b+1136, b+336, b+320)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dh
	goto W
X:
	cA = math.Float64frombits(uint64(0x7ff8000000000000))
	if c < -2 {
		aU = cA
		goto Z
	}
	if base.F64_ge(r, cx) != 0 {
		aU = cA
		goto Z
	}
	aT = r
	goto Y
b3:
	cz = base.F64_add(aS, cy)
	goto b4
V:
	if base.F64_lt(y, float64(0)) != 0 {
		goto b5
	}
	b7 = 2147483647
b6:
	if base.F64_ne(y, y) != 0 {
		goto b7
	}
	b8 = b7
b8:
	aC = b8
	goto b1
b5:
	b7 = -2147483648
	goto b6
b7:
	b8 = 0
	goto b8
bh:
	am = al
	goto bi
bj:
	a9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = a9
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = aV
	dk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a9
	Fn1759(m, b+1072, b+304, b+288)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	goto x
bk:
	if t&4398046511104 != 0 {
		ca = b + 1136
		*(*int64)(unsafe.Add(a, uint32(ca)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ca))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto g
aa:
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dt
	goto bT
b9:
	bb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bb
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_s(g)
	dn = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	do = *(*int64)(unsafe.Add(a, uint32(l6)))
	dp = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dn
	Fn1654(m, b+1136, b+640, b+624)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dr
	goto aa
ca:
	Fn3694(m, 42, 6608)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	s = base.F64_convert_i32_s(g)
	if g < 0 {
		goto ab
	}
	if base.F64_gt(aW, s) == 0 {
		goto ab
	}
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) != 0 {
		aY = s
		goto ac
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		cc = 0
		goto cb
	}
	cC = float64(4.294967296e+09)
	aX = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), cC)), s)
	if base.F64_lt(aX, float64(0)) != 0 {
		goto cc
	}
	cD = aX
cd:
	cc = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cD))
cb:
	aY = base.F64_convert_i32_s(cc)
ac:
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(base.F64_add(aY, D)))+4)))
	aZ = base.F64_convert_i32_u(e4)
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = aZ
	goto aa
R:
	if d == 67 {
		goto b9
	}
	if d != 195 {
		goto ca
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(e)))
	aW = base.F64_convert_i32_s(e3)
	goto S
ab:
	cE = math.Float64frombits(uint64(0x7ff8000000000000))
	if g < 0 {
		aZ = cE
		goto ad
	}
	if base.F64_le(aW, s) != 0 {
		aZ = cE
		goto ad
	}
	aY = s
	goto ac
cc:
	cD = base.F64_add(aX, cC)
	goto cd
bU:
	cd = g + 1
	if cd < g {
		goto ce
	}
	aG = cd
cf:
	if aG < j {
		g = aG
		goto bS
	}
	i = f
	goto b
ce:
	aG = 2147483647
	goto cf
bV:
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = cG
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = cF
	bf = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bf
	U = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = U
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = U
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dD
	Fn2165(m, b+992, b+576, b+560, b+544)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	goto bW
bX:
	dN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dQ
	Fn1759(m, b+1136, b+480, b+464)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	goto c
bZ:
	Q = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	if base.F64_gt(Q, float64(-1)) == 0 {
		goto ae
	}
	if base.F64_lt(Q, float64(4.294967296e+09)) == 0 {
		goto ae
	}
	A = base.I32_trunc_sat_f64_u(Q)
cg:
	if 2147483646 < uint32(A) {
		goto af
	}
	if base.F64_ne(Q, base.F64_convert_i32_u(A)) != 0 {
		goto af
	}
	o = b + 1136
	cg = *(*int32)(unsafe.Add(a, _consts[6]))
	aH = cg + cb
	fa = *(*int32)(unsafe.Add(a, uint32(aH)))
	if uint32(fa) <= uint32(A) {
		goto ch
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if uint32(A) < uint32(fb) {
		goto ci
	}
ch:
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bh
	*(*int64)(unsafe.Add(a, uint32(o))) = bh
i:
	goto c
ae:
	if base.F64_gt(Q, float64(0)) != 0 {
		goto cj
	}
	cf = 0
ck:
	A = cf
	goto cg
cj:
	cf = -1
	goto ck
af:
	dF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dI
	Fn1759(m, b+1136, b+416, b+400)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	goto c
ci:
	fc = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	u = *(*int64)(unsafe.Add(a, uint32(cg+fc+A<<3)))
	if u == 0 {
		bi = 0
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = bi
		*(*int64)(unsafe.Add(a, uint32(o))) = bi
		goto i
	}
	if !(18444492273895866367 < uint64(u)) {
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(o))) = u
		goto i
	}
	if u&4398046511104 != 0 {
		Fn3675(m, o, u)
		a = m.M
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto i
z:
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = as
	if as&4294967167 != 67 {
		goto cl
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dW
cm:
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d0
	goto a2
cl:
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dY
	Fn1506(m, b+1120, b+352)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	goto cm
a0:
	ci = aE
	goto a1
aY:
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = aL
	bn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bn
	bo = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bo
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = W
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = W
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d9
	Fn2165(m, b+992, b+736, b+720, b+704)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	goto aZ
aV:
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = cJ
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = cI
	bq = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bq
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = Y
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Y
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eh
	Fn2165(m, b+992, b+272, b+256, b+240)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	goto aW
aU:
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = cL
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = cK
	bu = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bu
	aa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aa
	et = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ev
	Fn2165(m, b+992, b+112, b+96, b+80)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	goto w
	goto w
}
func Fn1747(m *base.Module) int32 {
	a := m.M
	var bI, bJ, b, f, Q, bK, ai, bL, bM, aj, bN, c, ak, bO, bP, R int32
	var bQ, al, bR, bS, am, S, bT, an, g, bU, ao, x, T, j, bV, bW int32
	var bX, bY, bZ, b0, b1, r, ap, U, b2, b3, aq, ar, b4, b5, b6, as int32
	var at, au, b7, b8, b9, av, V, ca, cb, aw, W, cc, ax, h, cd, ay int32
	var y, X, k, ce, cf, cg, ch, ci, cj, ck, s, az, Y, cl, cm, aA int32
	var aB, cn, aC, co, aD, cp, aE, cq, cr, z, A, cs, ct, Z, B, cu int32
	var cv, aF, cw, aG, aH, aa, C, cx, cy, cz, cA, D, cB, aI, E, aJ int32
	var cC, aK, cD, aL, F, G, cE, aM, cF, cG, ab, aN, l, cH, cI, cJ int32
	var aO, cK, cL, cM, aP, aQ, aR, aS, aT, aU, aV, aW, cN, cO, aX, ac int32
	var cP, aY, i, cQ, aZ, H, ad, n, cR, cS, cT, cU, cV, cW, cX, t int32
	var a0, ae, cY, cZ, a1, a2, c0, c1, c2, a3, a4, a5, a6, c3, c4, c5 int32
	var c6, a7, a8, c7, a9, c8, ba, bb, af, I, c9, da, db, dc, J, dd int32
	var bc, K, bd, be, bf, ag, L, de, df, dg, dh, N, di, bg, O, bh int32
	var dj, bi, dk, dl, dm, dn, bj, do, dp, bk, dq, dr, ds, dt, du, dv int32
	var dw, dx, o, dy int32
	var ah, bl, bm, bn, dz, u, bo, dA, v, bp, dB, bq, dC, dD, P, dE float64
	var e, dF, d, w, br, dG, dH, dI, bs, bt, bu float64
	var bv, bw, p, q, bx, by, bz, bA, bB, bC, dJ, dK, dL, dM, dN, dO int64
	var bD, dP, bE, bF, bG, bH int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bI, bK, bM, bR, b4, b5, b7, ca, cn, co, cq, cC, cE, cN, c0, c1
	_, _, _, _, _, _ = c3, c5, c6, dj, dn, ds
	bI = 0
	bJ = m.G0
	b = bJ - 224
	m.G0 = b
	*(*int64)(unsafe.Add(a, _consts[46])) = 1
	*(*int64)(unsafe.Add(a, _consts[47])) = 0
	f = *(*int32)(unsafe.Add(a, _consts[48]))
	Q = *(*int32)(unsafe.Add(a, _consts[49]))
	if Q <= f {
		goto v
	}
	ah = *(*float64)(unsafe.Add(a, _consts[50]))
	if base.F64_eq(ah, float64(0)) != 0 {
		goto w
	}
	bK = 0
	ai = *(*int32)(unsafe.Add(a, _consts[6]))
	bl = *(*float64)(unsafe.Add(a, _consts[51]))
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(ai+base.I32_trunc_sat_f64_u(bl)+f<<1)+4)))
	c = ai
	bn = bl
	ak = bL
x:
	switch ak&65535 + -91 {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
v:
	dw = Fn1746(m)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	o = dw
b:
	m.G0 = b + 224
	return o
i:
	bG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bG
	bH = 4679720499419283456
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bG
	Fn1718(m, b, b+112)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bM = 0
	aj = *(*int32)(unsafe.Add(a, _consts[6]))
	bm = *(*float64)(unsafe.Add(a, _consts[51]))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(aj+base.I32_trunc_sat_f64_u(bm)+f)+4)))
	c = aj
	bn = bm
	ak = bN
	goto x
z:
	z = f + 1
	if Q <= z {
		bk = -1
		goto j
	}
	A = c + base.I32_trunc_sat_f64_u(bn)
	if base.F64_eq(ah, float64(0)) != 0 {
		goto A
	}
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(A+z<<1)+4)))
	Z = cs
B:
	if Z != 113 {
		bk = Z
		goto j
	}
	B = f + 2
	*(*int32)(unsafe.Add(a, _consts[48])) = B
	if Q <= B {
		goto i
	}
	if base.F64_eq(ah, float64(0)) != 0 {
		goto C
	}
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(A+B<<1)+4)))
	aF = cu
D:
	if aF != 123 {
		goto i
	}
	cw = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = f + 3
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<1)+uint32(_consts[36]))))
	aa = aG * 12
	C = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[37])))
	cx = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[38])))
	if uint32(cx) <= uint32(C) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[37]))) = C + aH
	cy = *(*int32)(unsafe.Add(a, _consts[39]))
	cz = 72
	*(*uint8)(unsafe.Add(a, uint32(cy+int32(uint32(C)>>4)))) = uint8(cz)
	D = C
F:
	cB = 0
	aI = *(*int32)(unsafe.Add(a, _consts[6]))
	E = aI + D
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = cB
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 4
	aJ = D + 16
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(E))) = cw
	base.MemoryFill(m, aI+aJ, int32(0), int32(32))
	cC = 0
	aK = *(*int32)(unsafe.Add(a, _consts[48]))
	cD = *(*int32)(unsafe.Add(a, _consts[49]))
	if cD <= aK {
		goto e
	}
	aL = aK
	F = D
G:
	bq = base.F64_convert_i32_u(F)
	G = aL
H:
	cE = 0
	dC = *(*float64)(unsafe.Add(a, _consts[51]))
	aM = c + base.I32_trunc_sat_f64_u(dC)
	dD = *(*float64)(unsafe.Add(a, _consts[50]))
	if base.F64_eq(dD, float64(0)) != 0 {
		goto I
	}
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(aM+G<<1)+4)))
	ab = cF
J:
	if ab&65534 != 124 {
		goto K
	}
	aN = 1
	*(*int32)(unsafe.Add(a, _consts[48])) = G + aN
	l = c + F
	cH = *(*int32)(unsafe.Add(a, uint32(l)))
	if cH != aN {
		goto L
	}
	P = float64(0)
	cI = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if cI == 0 {
		e = P
		goto d
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	p = *(*int64)(unsafe.Add(a, uint32(c+cJ)))
	if p == 0 {
		e = float64(0)
		goto d
	}
	if 18444492273895866367 < uint64(p) {
		goto M
	}
	e = base.F64_reinterpret_i64(p)
d:
	cK = *(*int32)(unsafe.Add(a, uint32(l)))
	if cK == 0 {
		d = P
		goto c
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if cL == 0 {
		d = P
		goto c
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	q = *(*int64)(unsafe.Add(a, uint32(c+cM)))
	if q == 0 {
		d = P
		goto c
	}
	if 18444492273895866367 < uint64(q) {
		goto N
	}
	d = base.F64_reinterpret_i64(q)
c:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto k
	}
	aS = base.I32_trunc_sat_f64_s(e)
O:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto l
	}
	aV = base.I32_trunc_sat_f64_s(d)
P:
	aW = b + 208
	cN = 0
	cO = *(*int32)(unsafe.Add(a, _consts[52]))
	aX = (cO + 1) << 3
	ac = *(*int32)(unsafe.Add(a, _consts[53]))
	if aX <= ac {
		goto Q
	}
	if ac != 0 {
		goto R
	}
	w = float64(4096)
S:
	if base.F64_gt(w, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(w, float64(2.147483648e+09)) == 0 {
		goto m
	}
	aY = base.I32_trunc_sat_f64_s(w)
T:
	i = aY
U:
	if i < aX {
		i = i << 1
		goto U
	}
	if uint32(i) < 8193 {
		goto V
	}
	cQ = Fn3696(m, i, 0)
	a = m.M
	t = cQ
f:
	a0 = 2147483647
	if uint32(t) < uint32(a0) {
		goto W
	}
	ae = a0
X:
	br = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(br, float64(0)) != 0 {
		goto n
	}
	cY = 0
	cZ = *(*int32)(unsafe.Add(a, _consts[52]))
	a1 = cZ << 3
	if a1 == cY {
		goto n
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[6]))
	base.MemoryCopy(m, a2+ae, a2+base.I32_trunc_sat_f64_u(br), a1)
n:
	*(*int64)(unsafe.Add(a, _consts[55])) = 195
	c0 = 0
	*(*float64)(unsafe.Add(a, _consts[54])) = base.F64_convert_i32_u(ae)
	*(*int32)(unsafe.Add(a, _consts[53])) = i
Q:
	bx = 0
	*(*int64)(unsafe.Add(a, uint32(aW)+8)) = bx
	*(*int64)(unsafe.Add(a, uint32(aW))) = bx
	c1 = 0
	c2 = *(*int32)(unsafe.Add(a, _consts[52]))
	dG = *(*float64)(unsafe.Add(a, _consts[54]))
	a3 = c2<<3 + base.I32_trunc_sat_f64_u(dG)
	a4 = 2147483647
	if uint32(a3) < uint32(a4) {
		goto Y
	}
	a5 = a4
Z:
	a6 = c + a5
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(a6))) = aS
	c3 = 0
	c4 = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, _consts[52])) = c4 + 1
o:
	if ab != 125 {
		goto aa
	}
	o = -2
	goto b
y:
	*(*int32)(unsafe.Add(a, _consts[48])) = f + 1
	bO = Fn1748(m)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	dz = *(*float64)(unsafe.Add(a, _consts[56]))
	R = c + bO*24 + base.I32_trunc_sat_f64_u(dz)
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bQ != 3 {
		goto ab
	}
	al = b + 208
	bR = 0
	bS = *(*int32)(unsafe.Add(a, _consts[52]))
	am = (bS + 1) << 3
	S = *(*int32)(unsafe.Add(a, _consts[53]))
	if am <= S {
		goto ac
	}
	if S != 0 {
		goto ad
	}
	u = float64(4096)
ae:
	if base.F64_gt(u, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(u, float64(2.147483648e+09)) == 0 {
		goto p
	}
	an = base.I32_trunc_sat_f64_s(u)
af:
	g = an
ag:
	if g < am {
		g = g << 1
		goto ag
	}
	if uint32(g) < 8193 {
		goto ah
	}
	bU = Fn3696(m, g, 0)
	a = m.M
	r = bU
g:
	ap = 2147483647
	if uint32(r) < uint32(ap) {
		goto ai
	}
	U = ap
aj:
	bo = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(bo, float64(0)) != 0 {
		goto q
	}
	b2 = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[52]))
	aq = b3 << 3
	if aq == b2 {
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, _consts[6]))
	base.MemoryCopy(m, ar+U, ar+base.I32_trunc_sat_f64_u(bo), aq)
q:
	*(*int64)(unsafe.Add(a, _consts[55])) = 195
	b4 = 0
	*(*float64)(unsafe.Add(a, _consts[54])) = base.F64_convert_i32_u(U)
	*(*int32)(unsafe.Add(a, _consts[53])) = g
ac:
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = bv
	*(*int64)(unsafe.Add(a, uint32(al))) = bv
	b5 = 0
	b6 = *(*int32)(unsafe.Add(a, _consts[52]))
	dA = *(*float64)(unsafe.Add(a, _consts[54]))
	as = b6<<3 + base.I32_trunc_sat_f64_u(dA)
	at = 2147483647
	if uint32(as) < uint32(at) {
		goto ak
	}
	au = at
al:
	*(*int64)(unsafe.Add(a, uint32(c+au))) = 4785070309113856
	b7 = 0
	b8 = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, _consts[52])) = b8 + 1
	o = -2
	goto b
ab:
	b9 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	av = b + 208
	V = *(*int32)(unsafe.Add(a, uint32(R)+8))
	ca = 0
	cb = *(*int32)(unsafe.Add(a, _consts[52]))
	aw = (cb + V) << 3
	W = *(*int32)(unsafe.Add(a, _consts[53]))
	if aw <= W {
		goto am
	}
	if W != 0 {
		goto an
	}
	v = float64(4096)
ao:
	if base.F64_gt(v, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(v, float64(2.147483648e+09)) == 0 {
		goto r
	}
	ax = base.I32_trunc_sat_f64_s(v)
ap:
	h = ax
aq:
	if h < aw {
		h = h << 1
		goto aq
	}
	if uint32(h) < 8193 {
		goto ar
	}
	cd = Fn3696(m, h, 0)
	a = m.M
	s = cd
h:
	az = 2147483647
	if uint32(s) < uint32(az) {
		goto as
	}
	Y = az
at:
	bp = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(bp, float64(0)) != 0 {
		goto s
	}
	cl = 0
	cm = *(*int32)(unsafe.Add(a, _consts[52]))
	aA = cm << 3
	if aA == cl {
		goto s
	}
	aB = *(*int32)(unsafe.Add(a, _consts[6]))
	base.MemoryCopy(m, aB+Y, aB+base.I32_trunc_sat_f64_u(bp), aA)
s:
	*(*int64)(unsafe.Add(a, _consts[55])) = 195
	cn = 0
	*(*float64)(unsafe.Add(a, _consts[54])) = base.F64_convert_i32_u(Y)
	*(*int32)(unsafe.Add(a, _consts[53])) = h
am:
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = bw
	*(*int64)(unsafe.Add(a, uint32(av))) = bw
	aC = V << 3
	if aC == 0 {
		goto au
	}
	co = 0
	dB = *(*float64)(unsafe.Add(a, _consts[54]))
	aD = c + base.I32_trunc_sat_f64_u(dB)
	cp = *(*int32)(unsafe.Add(a, _consts[52]))
	aE = 3
	base.MemoryCopy(m, aD+cp<<(uint(aE)%32), aD+b9<<(uint(aE)%32), aC)
au:
	cq = 0
	cr = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, _consts[52])) = cr + V
	o = -2
	goto b
a:
	return 0
p:
	bT = Fn3683(m, u)
	a = m.M
	an = bT
	goto af
ad:
	u = base.F64_convert_i32_s(S)
	goto ae
ah:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+7)>>3))+uint32(_consts[57]))))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(ao<<1)+uint32(_consts[36]))))
	T = ao * 12
	j = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[37])))
	bV = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[38])))
	if uint32(bV) <= uint32(j) {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[37]))) = j + x
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[39]))
	bY = 254
	*(*uint8)(unsafe.Add(a, uint32(bX+int32(uint32(j)>>4)))) = uint8(bY)
	if x == bW {
		r = j
		goto g
	}
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[6]))
	base.MemoryFill(m, b0+j, bZ, x)
	r = j
	goto g
av:
	b1 = Fn3696(m, x, 0)
	a = m.M
	r = b1
	goto g
ai:
	U = r
	goto aj
ak:
	au = as
	goto al
r:
	cc = Fn3683(m, v)
	a = m.M
	ax = cc
	goto ap
an:
	v = base.F64_convert_i32_s(W)
	goto ao
ar:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[57]))))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(ay<<1)+uint32(_consts[36]))))
	X = ay * 12
	k = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[37])))
	ce = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[38])))
	if uint32(ce) <= uint32(k) {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[37]))) = k + y
	cf = 0
	cg = *(*int32)(unsafe.Add(a, _consts[39]))
	ch = 254
	*(*uint8)(unsafe.Add(a, uint32(cg+int32(uint32(k)>>4)))) = uint8(ch)
	if y == cf {
		s = k
		goto h
	}
	ci = 0
	cj = *(*int32)(unsafe.Add(a, _consts[6]))
	base.MemoryFill(m, cj+k, ci, y)
	s = k
	goto h
aw:
	ck = Fn3696(m, y, 0)
	a = m.M
	s = ck
	goto h
as:
	Y = s
	goto at
j:
	*(*int32)(unsafe.Add(a, _consts[48])) = z
	dq = Fn1989(m, bk)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	if dq <= -1 {
		goto ax
	}
	o = -2
	goto b
A:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(A+z)+4)))
	Z = ct
	goto B
C:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(A+B)+4)))
	aF = cv
	goto D
E:
	cA = Fn3696(m, aH, 72)
	a = m.M
	D = cA
	goto F
e:
	bE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bE
	bF = 4679723248198352896
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bF
	*(*int64)(unsafe.Add(a, uint32(b))) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bE
	Fn1718(m, b, b)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	goto e
I:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(aM+G)+4)))
	ab = cG
	goto J
K:
	dl = Fn1746(m)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_s(dl)
	bD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bD
	dP = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dP
	Fn3779(m, b+208, F, b+96)
	a = m.M
	dn = 0
	bj = *(*int32)(unsafe.Add(a, _consts[48]))
	do = *(*int32)(unsafe.Add(a, _consts[49]))
	if bj < do {
		G = bj
		goto H
	}
	goto ay
L:
	c5 = 0
	by = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = by
	c6 = 8
	bz = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bz
	dH = *(*float64)(unsafe.Add(a, _consts[47]))
	bA = int64(*(*uint32)(unsafe.Add(a, _consts[46])))
	bB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bB
	bC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bB
	a7 = Fn3801(m, b+80, b+64)
	a = m.M
	if a7 != 2 {
		a9 = a7
		goto az
	}
	if bA == 2 {
		goto t
	}
	if bA&4294967167 != 67 {
		goto t
	}
	a8 = base.I32_trunc_sat_f64_u(dH)
	if a8 == 0 {
		goto u
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c+a8)))
	a9 = base.B2i32(c7 == 0)
az:
	if a9 != 0 {
		goto u
	}
t:
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dM
	Fn2171(m, b+128, b+48, b+32)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	dI = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if base.F64_ne(dI, float64(0)) != 0 {
		goto o
	}
u:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = bq
	bs = *(*float64)(unsafe.Add(a, _consts[47]))
	if base.F64_ne(bs, float64(0)) != 0 {
		bu = bs
		goto aA
	}
	ba = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(ba<<1)+uint32(_consts[36]))))
	af = ba * 12
	I = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[37])))
	c9 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[38])))
	if uint32(c9) <= uint32(I) {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[37]))) = I + bb
	da = *(*int32)(unsafe.Add(a, _consts[39]))
	db = 72
	*(*uint8)(unsafe.Add(a, uint32(da+int32(uint32(I)>>4)))) = uint8(db)
	J = I
aC:
	dd = 0
	bc = *(*int32)(unsafe.Add(a, _consts[6]))
	K = bc + J
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = dd
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 4
	bd = J + 16
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	base.MemoryFill(m, bc+bd, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, _consts[46])) = 72
	bt = base.F64_convert_i32_u(J)
	*(*float64)(unsafe.Add(a, _consts[47])) = bt
	bu = bt
aA:
	dN = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dO
	Fn3779(m, b+208, base.I32_trunc_sat_f64_u(bu), b+16)
	a = m.M
	goto o
M:
	if p&4398046511104 != 0 {
		aO = b + 208
		*(*int64)(unsafe.Add(a, uint32(aO)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aO))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		dE = *(*float64)(unsafe.Add(a, uint32(b)+208))
		e = dE
		goto d
	}
	e = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto d
N:
	if q&4398046511104 != 0 {
		aP = b + 208
		*(*int64)(unsafe.Add(a, uint32(aP)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aP))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		dF = *(*float64)(unsafe.Add(a, uint32(b)+208))
		d = dF
		goto c
	}
	d = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto c
k:
	if base.F64_lt(e, float64(0)) != 0 {
		goto aD
	}
	aQ = 2147483647
aE:
	if base.F64_ne(e, e) != 0 {
		goto aF
	}
	aR = aQ
aG:
	aS = aR
	goto O
aD:
	aQ = -2147483648
	goto aE
aF:
	aR = 0
	goto aG
l:
	if base.F64_lt(d, float64(0)) != 0 {
		goto aH
	}
	aT = 2147483647
aI:
	if base.F64_ne(d, d) != 0 {
		goto aJ
	}
	aU = aT
aK:
	aV = aU
	goto P
aH:
	aT = -2147483648
	goto aI
aJ:
	aU = 0
	goto aK
m:
	cP = Fn3683(m, w)
	a = m.M
	aY = cP
	goto T
R:
	w = base.F64_convert_i32_s(ac)
	goto S
V:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[57]))))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(aZ<<1)+uint32(_consts[36]))))
	ad = aZ * 12
	n = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[37])))
	cR = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[38])))
	if uint32(cR) <= uint32(n) {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[37]))) = n + H
	cS = 0
	cT = *(*int32)(unsafe.Add(a, _consts[39]))
	cU = 254
	*(*uint8)(unsafe.Add(a, uint32(cT+int32(uint32(n)>>4)))) = uint8(cU)
	if H == cS {
		t = n
		goto f
	}
	cV = 0
	cW = *(*int32)(unsafe.Add(a, _consts[6]))
	base.MemoryFill(m, cW+n, cV, H)
	t = n
	goto f
aL:
	cX = Fn3696(m, H, 0)
	a = m.M
	t = cX
	goto f
W:
	ae = t
	goto X
Y:
	a5 = a3
	goto Z
aB:
	dc = Fn3696(m, bb, 72)
	a = m.M
	J = dc
	goto aC
aa:
	be = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(be<<1)+uint32(_consts[36]))))
	ag = be * 12
	L = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[37])))
	de = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[38])))
	if uint32(de) <= uint32(L) {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[37]))) = L + bf
	df = *(*int32)(unsafe.Add(a, _consts[39]))
	dg = 72
	*(*uint8)(unsafe.Add(a, uint32(df+int32(uint32(L)>>4)))) = uint8(dg)
	N = L
aN:
	di = 0
	bg = *(*int32)(unsafe.Add(a, _consts[6]))
	O = bg + N
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = di
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = 4
	bh = N + 16
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	base.MemoryFill(m, bg+bh, int32(0), int32(32))
	dj = 0
	bi = *(*int32)(unsafe.Add(a, _consts[48]))
	dk = *(*int32)(unsafe.Add(a, _consts[49]))
	if bi < dk {
		aL = bi
		F = N
		goto G
	}
	goto e
aM:
	dh = Fn3696(m, bf, 72)
	a = m.M
	N = dh
	goto aN
ax:
	ds = 0
	dt = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = dt + -1
	du = Fn1745(m)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	o = du
	goto b
}
func Fn1748(m *base.Module) int32 {
	a := m.M
	var gK, gL, b, r, bZ, gM, gN, gO, gP, gQ, gR, b0, b1, b2, s, aJ int32
	var c, gS, gT, gU, gV, gW, gX, b3, b4, S, b5, gY, T, gZ, g0, b6 int32
	var b7, aK, b8, b9, ca, aL, aM, cb, g1, g2, g3, g4, g5, cc, cd, ce int32
	var F, g6, g7, f, h, g8, g9, ha, hb, hc, hd, he, U, aN, hf, hg int32
	var hh, hi, hj, hk, aO, V, k, n, t, hl, u, aP, hm, hn, cf, aQ int32
	var ho, hp, cg, W, hq, hr, ch, ci, hs, aR, aS, cj, v, aT, ck, ht int32
	var cl, G, cm, cn, co, cp, cq, cr, cs, hu, ct, cu, aU, cv, cw, cx int32
	var cy, cz, aV, hv, X, Y, cA, Z, w, cB, aW, aX, cC, cD, cE, hw int32
	var cF, cG, cH, cI, cJ, cK, cL, cM, aa, cN, aY, cO, g, aZ, hx, cP int32
	var hy, hz, cQ, a0, hA, cR, o, hB, cS, ab, a1, x, hC, hD, hE, hF int32
	var hG, hH, hI, H, cT, a2, hJ, hK, cU, cV, hL, hM, hN, cW, cX, cY int32
	var cZ, hO, hP, c0, c1, hQ, c2, hR, hS, a3, c3, hT, a4, a5, c4, y int32
	var a6, c5, hU, c6, I, c7, c8, c9, da, db, dc, dd, hV, de, df, a7 int32
	var dg, dh, di, dj, dk, a8, hW, ac, ad, dl, ae, z, dm, a9, ba, dn int32
	var do, dp, hX, dq, dr, ds, dt, du, dv, dw, dx, af, dy, bb, dz, J int32
	var hY, bc, dA, dB, dC, bd, be, dD, dE, dF, dG, dH, dI, bf, ag, ah int32
	var hZ, bg, h0, h1, dJ, dK, dL, dM, h2, h3, dN, ai, dO, dP, aj, ak int32
	var dQ, dR, h4, bh, bi, dS, al, bj, dT, h5, dU, h6, h7, dV, h8, h9 int32
	var dW, dX, ia, dY, ib, ic, dZ, d0, id, ie, am, l, p, K, ig, an int32
	var d1, ih, ii, d2, bk, ij, ik, d3, d4, d5, il, bl, bm, d6, A, bn int32
	var d7, im, d8, L, d9, ea, eb, ec, ed, ee, ef, in, eg, eh, bo, ei int32
	var ej, ek, el, em, bp, io, ao, ap, en, aq, B, eo, bq, br, ep, eq int32
	var er, ip, es, et, eu, ev, ew, ex, ey, ez, ar, eA, bs, eB, d, bt int32
	var iq, eC, ir, is, eD, bu, it, eE, q, iu, eF, as, bv, C, iv, iw int32
	var ix, iy, iz, iA, iB, N, eG, bw, iC, iD, eH, eI, iE, iF, iG, eJ int32
	var eK, eL, eM, iH, iI, eN, eO, iJ, eP, iK, iL, bx, eQ, iM, by, bz int32
	var eR, D, bA, eS, iN, eT, O, eU, eV, eW, eX, eY, eZ, e0, iO, e1 int32
	var e2, bB, e3, e4, e5, e6, e7, bC, iP, at, au, e8, av, E, e9, bD int32
	var bE, fa, fb, fc, iQ, fd, fe, ff, fg, fh, fi, fj, fk, aw, fl, bF int32
	var fm, iR, ax, bG, iS, ay, iT, fn, az, bH, bI, fo, fp, fq, iU, iV int32
	var fr, fs, ft, fu, fv, iW, iX, fw, aA, fx, fy, bJ, aB, bK, iY, iZ int32
	var i0, fz, fA, fB, fC, i1, i2, fD, fE, fF, P, i3, bL, fG, fH, fI int32
	var bM, bN, fJ, fK, fL, fM, fN, fO, bO, aC, aD, i4, bP, i5, i6, fP int32
	var fQ, fR, fS, i7, i8, fT, aE, fU, fV, aF, aG, fW, fX, i9, bQ, bR int32
	var e, i, j, ja, fY, jb, jc, fZ, jd, f0, f1, je, f2, f3, jf, f4 int32
	var jg, aH, f5, jh, aI, ji, jj, f6, f7, bS, f8, f9, ga, bT, bU, gb int32
	var jk, jl, jm, jn, jo, gc, gd, ge, gf, jp, jq int32
	var jr, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG float64
	var jH, jI, jJ, jK, Q, gg, jL, jM, jN, jO, jP, bV, gh, gi, jQ, jR float64
	var jS, jT, jU, jV, jW, jX, R, gj, jY, jZ, j0, j1, j2, bW, gk, gl float64
	var j3, j4, bX, gm, gn, j5, j6, j7, j8, j9, ka, kb, kc, kd float64
	var ke, kf, kg, kh, gp, ki, kj, kk, kl, gq, gr, gs, km, kn, ko, kp int64
	var kq, kr, ks, kt, ku, kv, gt, gu, kw, kx, gv, ky, kz, kA, kB, kC int64
	var kD, kE, kF, gw, gx, gy, gz, gA, kG, kH, bY, kI, kJ, gB, gC, kK int64
	var kL, kM, kN, kO, kP, kQ, kR, gD, kS, kT, gE, gF, kU, kV, kW, kX int64
	var gG, gH, gI, gJ int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gK, gM, gP, gS, gV, g7, g8, g9, hc, hf, hi, hl, hs, hv, hy, hL
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hM, hO, hT, hW, h0, h2, h4, h5, ic, ig, il, io, ir, iE, iF, iH
	_, _, _, _, _, _, _, _, _, _, _ = iM, iP, iU, iW, iY, i1, i5, i7, i9, ja, jc
	gK = 0
	gL = m.G0
	b = gL - 496
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = 0
	r = *(*int32)(unsafe.Add(a, _consts[48]))
	bZ = *(*int32)(unsafe.Add(a, _consts[49]))
	if r < bZ {
		goto M
	}
	s = r
	aJ = 0
n:
	c = *(*int32)(unsafe.Add(a, _consts[52]))
	if bZ <= s {
		goto o
	}
	ju = *(*float64)(unsafe.Add(a, _consts[50]))
	if base.F64_eq(ju, float64(0)) != 0 {
		goto N
	}
	gS = 0
	gT = *(*int32)(unsafe.Add(a, _consts[6]))
	jv = *(*float64)(unsafe.Add(a, _consts[51]))
	gU = int32(*(*uint16)(unsafe.Add(a, uint32(gT+base.I32_trunc_sat_f64_u(jv)+s<<1)+4)))
	b3 = gU
O:
	if b3 != 93 {
		goto o
	}
	*(*int64)(unsafe.Add(a, _consts[46])) = 1
	b4 = 0
	*(*int64)(unsafe.Add(a, _consts[47])) = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = s + 1
	ke = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b))) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = kf
	S = Fn1723(m, c, b4)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, _consts[58]))
	if b5&2 == b4 {
		T = S
		goto p
	}
	if S < 1 {
		T = S
		goto p
	}
	gY = Fn1722(m, c, S, base.B2i32(b5&144 == 0))
	a = m.M
	T = gY
p:
	jx = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(jx, float64(0)) != 0 {
		goto P
	}
	gZ = *(*int32)(unsafe.Add(a, _consts[6]))
	aL = T
	aM = gZ
Q:
	if aL != 1 {
		goto c
	}
	jz = *(*float64)(unsafe.Add(a, _consts[54]))
	cb = aM + base.I32_trunc_sat_f64_u(jz) + c<<3
	g1 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if g1 != 0 {
		goto c
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	if g2 < 1114111 {
		goto c
	}
	g3 = 0
	*(*int32)(unsafe.Add(a, _consts[52])) = c
	g4 = Fn1607(m, 3, g3)
	a = m.M
	ce = g4
R:
	gf = ce
S:
	m.G0 = b + 496
	return gf
M:
	jr = *(*float64)(unsafe.Add(a, _consts[50]))
	if base.F64_eq(jr, float64(0)) != 0 {
		goto T
	}
	gM = 0
	gN = *(*int32)(unsafe.Add(a, _consts[6]))
	js = *(*float64)(unsafe.Add(a, _consts[51]))
	gO = int32(*(*uint16)(unsafe.Add(a, uint32(gN+base.I32_trunc_sat_f64_u(js)+r<<1)+4)))
	b0 = gO
U:
	if b0 != 94 {
		s = r
		aJ = 0
		goto n
	}
	b1 = 1
	b2 = r + b1
	*(*int32)(unsafe.Add(a, _consts[48])) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = 4607182418800017408
	s = b2
	aJ = b1
	goto n
T:
	gP = 0
	gQ = *(*int32)(unsafe.Add(a, _consts[6]))
	jt = *(*float64)(unsafe.Add(a, _consts[51]))
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(gQ+base.I32_trunc_sat_f64_u(jt)+r)+4)))
	b0 = gR
	goto U
q:
	gI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gI
	gJ = 4676464845489438720
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gI
	Fn1718(m, b, b+96)
	a = m.M
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	gG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gG
	gH = 4679737541849513984
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gH
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gH
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gG
	Fn1718(m, b, b+48)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	F = Fn1749(m)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	kg = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = kg
	g7 = 0
	kh = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = kh
	f = *(*int32)(unsafe.Add(a, _consts[48]))
	h = *(*int32)(unsafe.Add(a, _consts[49]))
	g8 = base.B2i32(h <= f)
	if h <= f {
		U = -1
		goto r
	}
	jB = *(*float64)(unsafe.Add(a, _consts[50]))
	if base.F64_eq(jB, float64(0)) != 0 {
		goto V
	}
	g9 = 0
	ha = *(*int32)(unsafe.Add(a, _consts[6]))
	jC = *(*float64)(unsafe.Add(a, _consts[51]))
	hb = int32(*(*uint16)(unsafe.Add(a, uint32(ha+base.I32_trunc_sat_f64_u(jC)+f<<1)+4)))
	U = hb
r:
	aN = f + 1
	if h <= aN {
		goto e
	}
	jE = *(*float64)(unsafe.Add(a, _consts[50]))
	if base.F64_eq(jE, float64(0)) != 0 {
		goto W
	}
	hf = 0
	hg = *(*int32)(unsafe.Add(a, _consts[6]))
	jF = *(*float64)(unsafe.Add(a, _consts[51]))
	hh = int32(*(*uint16)(unsafe.Add(a, uint32(hg+base.I32_trunc_sat_f64_u(jF)+aN<<1)+4)))
	aO = hh
X:
	if U != 38 {
		goto s
	}
	if aO != 38 {
		goto s
	}
	if h <= f {
		e = f
		i = F
		j = h
		goto b
	}
	V = *(*int32)(unsafe.Add(a, _consts[6]))
	k = f
	n = F
	t = h
Y:
	hl = 0
	jH = *(*float64)(unsafe.Add(a, _consts[51]))
	u = V + base.I32_trunc_sat_f64_u(jH)
	jI = *(*float64)(unsafe.Add(a, _consts[50]))
	aP = base.F64_eq(jI, float64(0))
	if aP != 0 {
		goto Z
	}
	hm = int32(*(*uint16)(unsafe.Add(a, uint32(u+k<<1)+4)))
	cf = hm
aa:
	if cf != 38 {
		e = k
		i = n
		j = t
		goto b
	}
	aQ = k + 1
	if t <= aQ {
		e = k
		i = n
		j = t
		goto b
	}
	if aP != 0 {
		goto ab
	}
	ho = int32(*(*uint16)(unsafe.Add(a, uint32(u+aQ<<1)+4)))
	cg = ho
ac:
	if cg != 38 {
		e = k
		i = n
		j = t
		goto b
	}
	W = k + 2
	*(*int32)(unsafe.Add(a, _consts[48])) = W
	if t <= W {
		goto ad
	}
	if aP != 0 {
		goto ae
	}
	hq = int32(*(*uint16)(unsafe.Add(a, uint32(u+W<<1)+4)))
	ch = hq
af:
	if ch == 38 {
		goto ag
	}
ad:
	ci = n + c
	if n < 2 {
		goto ah
	}
	hs = 0
	aR = *(*int32)(unsafe.Add(a, _consts[6]))
	jJ = *(*float64)(unsafe.Add(a, _consts[54]))
	aS = base.I32_trunc_sat_f64_u(jJ)
	cj = aR + aS
	v = c + 1
ai:
	aT = v << 3
	ck = cj + aT
	ht = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	if v <= c {
		aU = aT
		goto t
	}
	G = aT
	cm = v + -1
aj:
	cn = cj + G
	co = *(*int32)(unsafe.Add(a, uint32(cn+-8)))
	if co <= cl {
		aU = G
		goto t
	}
	cp = aS + G
	cq = 2147483647
	if uint32(cp) < uint32(cq) {
		goto ak
	}
	cr = cq
al:
	cs = aR + cr
	hu = *(*int32)(unsafe.Add(a, uint32(cn+-4)))
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = hu
	*(*int32)(unsafe.Add(a, uint32(cs))) = co
	ct = G + -8
	cu = cm + -1
	if c <= cu {
		G = ct
		cm = cu
		goto aj
	}
	aU = ct
t:
	cv = aU + aS
	cw = 2147483647
	if uint32(cv) < uint32(cw) {
		goto am
	}
	cx = cw
an:
	cy = aR + cx
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = ht
	*(*int32)(unsafe.Add(a, uint32(cy))) = cl
	cz = v + 1
	if cz < v {
		goto ao
	}
	aV = cz
ap:
	if aV < ci {
		v = aV
		goto ai
	}
ah:
	if n < 1 {
		aY = c
		goto aq
	}
	hv = 0
	X = *(*int32)(unsafe.Add(a, _consts[6]))
	jK = *(*float64)(unsafe.Add(a, _consts[54]))
	Y = base.I32_trunc_sat_f64_u(jK)
	cA = X + Y
	Z = X + (Y + c<<3)
	w = c
	cB = c
ar:
	aW = w << 3
	aX = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	cC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if w <= c {
		goto u
	}
	cD = *(*int32)(unsafe.Add(a, uint32(cA+aW+-4)))
	if cD+1 < cC {
		goto u
	}
	if aX <= cD {
		aa = w
		goto v
	}
	cE = aW + -8
	hw = *(*int32)(unsafe.Add(a, uint32(cA+cE)))
	cF = cE + Y
	cG = 2147483647
	if uint32(cF) < uint32(cG) {
		goto as
	}
	cH = cG
at:
	cI = X + cH
	*(*int32)(unsafe.Add(a, uint32(cI)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(cI))) = hw
	aa = w
v:
	cN = cB + 1
	if cN < ci {
		Z = Z + 8
		w = aa
		cB = cN
		goto ar
	}
	aY = aa
aq:
	*(*int32)(unsafe.Add(a, _consts[52])) = aY
	cO = aY - c
	g = *(*int32)(unsafe.Add(a, _consts[52]))
	aZ = Fn1747(m)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	if aZ < 0 {
		goto au
	}
	cP = b + 480
	hy = 0
	hz = *(*int32)(unsafe.Add(a, _consts[52]))
	cQ = (hz + 1) << 3
	a0 = *(*int32)(unsafe.Add(a, _consts[53]))
	if cQ <= a0 {
		goto av
	}
	if a0 != 0 {
		goto aw
	}
	Q = float64(4096)
ax:
	if base.F64_gt(Q, float64(-2.147483649e+09)) == 0 {
		goto w
	}
	if base.F64_lt(Q, float64(2.147483648e+09)) == 0 {
		goto w
	}
	cR = base.I32_trunc_sat_f64_s(Q)
ay:
	o = cR
az:
	if o < cQ {
		o = o << 1
		goto az
	}
	if uint32(o) < 8193 {
		goto aA
	}
	hB = Fn3696(m, o, 0)
	a = m.M
	H = hB
f:
	cT = 2147483647
	if uint32(H) < uint32(cT) {
		goto aB
	}
	a2 = cT
aC:
	gg = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(gg, float64(0)) != 0 {
		goto x
	}
	hJ = 0
	hK = *(*int32)(unsafe.Add(a, _consts[52]))
	cU = hK << 3
	if cU == hJ {
		goto x
	}
	cV = *(*int32)(unsafe.Add(a, _consts[6]))
	base.MemoryCopy(m, cV+a2, cV+base.I32_trunc_sat_f64_u(gg), cU)
x:
	*(*int64)(unsafe.Add(a, _consts[55])) = 195
	hL = 0
	*(*float64)(unsafe.Add(a, _consts[54])) = base.F64_convert_i32_u(a2)
	*(*int32)(unsafe.Add(a, _consts[53])) = o
av:
	gp = 0
	*(*int64)(unsafe.Add(a, uint32(cP)+8)) = gp
	*(*int64)(unsafe.Add(a, uint32(cP))) = gp
	hM = 0
	hN = *(*int32)(unsafe.Add(a, _consts[52]))
	jL = *(*float64)(unsafe.Add(a, _consts[54]))
	cW = hN<<3 + base.I32_trunc_sat_f64_u(jL)
	cX = 2147483647
	if uint32(cW) < uint32(cX) {
		goto aD
	}
	cY = cX
aE:
	cZ = V + cY
	*(*int32)(unsafe.Add(a, uint32(cZ)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(cZ))) = aZ
	hO = 0
	hP = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, _consts[52])) = hP + 1
au:
	ki = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ki
	kj = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = kj
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = 4607182418800017408
	kk = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = kl
	gq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gq
	gr = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gq
	jM = *(*float64)(unsafe.Add(a, uint32(b)+416))
	gs = int64(*(*uint32)(unsafe.Add(a, uint32(b)+424)))
	c0 = Fn3801(m, b+176, b+160)
	a = m.M
	if c0 != 2 {
		c2 = c0
		goto aF
	}
	if gs == 2 {
		goto g
	}
	if gs&4294967167 != 67 {
		goto g
	}
	c1 = base.I32_trunc_sat_f64_u(jM)
	if c1 == 0 {
		goto aG
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(V+c1)))
	c2 = base.B2i32(hQ == 0)
aF:
	if c2 == 0 {
		goto g
	}
aG:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = 0
aH:
	ks = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = kt
	hS = *(*int32)(unsafe.Add(a, _consts[52]))
	a3 = hS - g
	c3 = a3 + g
	if a3 < 2 {
		goto aI
	}
	hT = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[6]))
	jN = *(*float64)(unsafe.Add(a, _consts[54]))
	a5 = base.I32_trunc_sat_f64_u(jN)
	c4 = a4 + a5
	y = g + 1
aJ:
	a6 = y << 3
	c5 = c4 + a6
	hU = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if y <= g {
		a7 = a6
		goto y
	}
	I = a6
	c7 = y + -1
aK:
	c8 = c4 + I
	c9 = *(*int32)(unsafe.Add(a, uint32(c8+-8)))
	if c9 <= c6 {
		a7 = I
		goto y
	}
	da = a5 + I
	db = 2147483647
	if uint32(da) < uint32(db) {
		goto aL
	}
	dc = db
aM:
	dd = a4 + dc
	hV = *(*int32)(unsafe.Add(a, uint32(c8+-4)))
	*(*int32)(unsafe.Add(a, uint32(dd)+4)) = hV
	*(*int32)(unsafe.Add(a, uint32(dd))) = c9
	de = I + -8
	df = c7 + -1
	if g <= df {
		I = de
		c7 = df
		goto aK
	}
	a7 = de
y:
	dg = a7 + a5
	dh = 2147483647
	if uint32(dg) < uint32(dh) {
		goto aN
	}
	di = dh
aO:
	dj = a4 + di
	*(*int32)(unsafe.Add(a, uint32(dj)+4)) = hU
	*(*int32)(unsafe.Add(a, uint32(dj))) = c6
	dk = y + 1
	if dk < y {
		goto aP
	}
	a8 = dk
aQ:
	if a8 < c3 {
		y = a8
		goto aJ
	}
aI:
	if a3 < 1 {
		bb = g
		goto aR
	}
	hW = 0
	ac = *(*int32)(unsafe.Add(a, _consts[6]))
	jO = *(*float64)(unsafe.Add(a, _consts[54]))
	ad = base.I32_trunc_sat_f64_u(jO)
	dl = ac + ad
	ae = ac + (ad + g<<3)
	z = g
	dm = g
aS:
	a9 = z << 3
	ba = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	dn = *(*int32)(unsafe.Add(a, uint32(ae)))
	if z <= g {
		goto z
	}
	do = *(*int32)(unsafe.Add(a, uint32(dl+a9+-4)))
	if do+1 < dn {
		goto z
	}
	if ba <= do {
		af = z
		goto A
	}
	dp = a9 + -8
	hX = *(*int32)(unsafe.Add(a, uint32(dl+dp)))
	dq = dp + ad
	dr = 2147483647
	if uint32(dq) < uint32(dr) {
		goto aT
	}
	ds = dr
aU:
	dt = ac + ds
	*(*int32)(unsafe.Add(a, uint32(dt)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(dt))) = hX
	af = z
A:
	dy = dm + 1
	if dy < c3 {
		ae = ae + 8
		z = af
		dm = dy
		goto aS
	}
	bb = af
aR:
	*(*int32)(unsafe.Add(a, _consts[52])) = bb
	dz = bb - g
	J = *(*int32)(unsafe.Add(a, _consts[52]))
	hY = m.G0
	bc = hY - 16
	m.G0 = bc
	if cO < 1 {
		aj = J
		goto h
	}
	if dz < 1 {
		aj = J
		goto h
	}
	dA = 0
	jP = *(*float64)(unsafe.Add(a, _consts[54]))
	dB = *(*int32)(unsafe.Add(a, _consts[6]))
	dC = J
	bV = jP
	bd = dA
	be = dA
aV:
	dD = dB + base.I32_trunc_sat_f64_u(bV)
	dE = 3
	dF = dD + (be+c)<<(uint(dE)%32)
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = dD + (bd+g)<<(uint(dE)%32)
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	if dI < dG {
		goto aW
	}
	bf = dI
aX:
	ag = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	hZ = base.B2i32(ag < ah)
	if ag < ah {
		goto aY
	}
	bg = ah
aZ:
	if bg < bf {
		ai = dC
		gi = bV
		goto a0
	}
	Fn1609(m, bc, 1)
	a = m.M
	h0 = 0
	h1 = *(*int32)(unsafe.Add(a, _consts[52]))
	gh = *(*float64)(unsafe.Add(a, _consts[54]))
	dJ = h1<<3 + base.I32_trunc_sat_f64_u(gh)
	dK = 2147483647
	if uint32(dJ) < uint32(dK) {
		goto a1
	}
	dL = dK
a2:
	dM = dB + dL
	*(*int32)(unsafe.Add(a, uint32(dM)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(dM))) = bf
	h2 = 0
	h3 = *(*int32)(unsafe.Add(a, _consts[52]))
	dN = h3 + 1
	*(*int32)(unsafe.Add(a, _consts[52])) = dN
	ai = dN
	gi = gh
a0:
	dO = be + hZ
	if cO <= dO {
		aj = ai
		goto h
	}
	dP = bd + base.B2i32(ah <= ag)
	if dP < dz {
		dC = ai
		bV = gi
		bd = dP
		be = dO
		goto aV
	}
	aj = ai
h:
	m.G0 = bc + 16
	ak = aj - J
	dQ = ak << 3
	if dQ == 0 {
		goto a3
	}
	jQ = *(*float64)(unsafe.Add(a, _consts[54]))
	dR = V + base.I32_trunc_sat_f64_u(jQ)
	base.MemoryCopy(m, dR+c<<3, dR+J<<3, dQ)
a3:
	h4 = 0
	*(*int32)(unsafe.Add(a, _consts[52])) = ak + c
	bh = *(*int32)(unsafe.Add(a, _consts[48]))
	bi = *(*int32)(unsafe.Add(a, _consts[49]))
	if bh < bi {
		k = bh
		n = ak
		t = bi
		goto Y
	}
	e = bh
	i = ak
	j = bi
b:
	if j <= e {
		goto q
	}
	j6 = *(*float64)(unsafe.Add(a, _consts[50]))
	if base.F64_eq(j6, float64(0)) != 0 {
		goto a4
	}
	ja = 0
	fY = *(*int32)(unsafe.Add(a, _consts[6]))
	j7 = *(*float64)(unsafe.Add(a, _consts[51]))
	jb = int32(*(*uint16)(unsafe.Add(a, uint32(fY+base.I32_trunc_sat_f64_u(j7)+e<<1)+4)))
	f0 = jb
	f1 = fY
a5:
	if f0 != 93 {
		goto q
	}
	je = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = e + 1
	if aJ == je {
		goto B
	}
	gD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gD
	kS = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kT
	gE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gE
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gE
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gD
	j9 = *(*float64)(unsafe.Add(a, uint32(b)+416))
	gF = int64(*(*uint32)(unsafe.Add(a, uint32(b)+424)))
	f2 = Fn3801(m, b+80, b+64)
	a = m.M
	if f2 != 2 {
		f4 = f2
		goto a6
	}
	if gF == 2 {
		goto d
	}
	if gF&4294967167 != 67 {
		goto d
	}
	f3 = base.I32_trunc_sat_f64_u(j9)
	if f3 == 0 {
		goto B
	}
	jf = *(*int32)(unsafe.Add(a, uint32(f1+f3)))
	f4 = base.B2i32(jf == 0)
a6:
	if f4 == 0 {
		goto d
	}
B:
	kU = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = kV
	jg = 0
	aH = Fn1723(m, c, i)
	a = m.M
	f5 = *(*int32)(unsafe.Add(a, _consts[58]))
	if f5&2 == jg {
		aI = aH
		goto C
	}
	if aH < 1 {
		aI = aH
		goto C
	}
	jh = Fn1722(m, c, aH, base.B2i32(f5&144 == 0))
	a = m.M
	aI = jh
C:
	ka = *(*float64)(unsafe.Add(a, uint32(b+32)))
	if base.F64_ne(ka, float64(0)) != 0 {
		goto a7
	}
	ji = *(*int32)(unsafe.Add(a, _consts[6]))
	bT = aI
	bU = ji
a8:
	if bT != 1 {
		goto i
	}
	kc = *(*float64)(unsafe.Add(a, _consts[54]))
	gb = bU + base.I32_trunc_sat_f64_u(kc) + c<<3
	jk = *(*int32)(unsafe.Add(a, uint32(gb)))
	if jk != 0 {
		goto i
	}
	jl = *(*int32)(unsafe.Add(a, uint32(gb)+4))
	if jl < 1114111 {
		goto i
	}
	jm = 0
	*(*int32)(unsafe.Add(a, _consts[52])) = c
	jn = Fn1607(m, 3, jm)
	a = m.M
	ge = jn
a9:
	kW = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, _consts[46])) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, _consts[47])) = kX
	gf = ge
	goto S
N:
	gV = 0
	gW = *(*int32)(unsafe.Add(a, _consts[6]))
	jw = *(*float64)(unsafe.Add(a, _consts[51]))
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(gW+base.I32_trunc_sat_f64_u(jw)+s)+4)))
	b3 = gX
	goto O
P:
	g0 = 0
	b6 = *(*int32)(unsafe.Add(a, _consts[6]))
	b7 = Fn1723(m, c, T)
	a = m.M
	aK = Fn1725(m, c, b7, 1114111)
	a = m.M
	b8 = aK << 3
	if b8 == g0 {
		goto ba
	}
	jy = *(*float64)(unsafe.Add(a, _consts[54]))
	b9 = b6 + base.I32_trunc_sat_f64_u(jy)
	ca = 3
	base.MemoryCopy(m, b9+c<<(uint(ca)%32), b9+(b7+c)<<(uint(ca)%32), b8)
ba:
	*(*int32)(unsafe.Add(a, _consts[52])) = aK + c
	aL = aK
	aM = b6
	goto Q
c:
	g5 = 0
	cc = Fn1607(m, 2, g5)
	a = m.M
	jA = *(*float64)(unsafe.Add(a, _consts[56]))
	cd = aM + cc*24 + base.I32_trunc_sat_f64_u(jA)
	*(*int32)(unsafe.Add(a, uint32(cd)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = c
	ce = cc
	goto R
a:
	return 0
V:
	hc = 0
	hd = *(*int32)(unsafe.Add(a, _consts[6]))
	jD = *(*float64)(unsafe.Add(a, _consts[51]))
	he = int32(*(*uint8)(unsafe.Add(a, uint32(hd+base.I32_trunc_sat_f64_u(jD)+f)+4)))
	U = he
	goto r
bb:
	if h <= f {
		e = f
		i = F
		j = h
		goto b
	}
	am = *(*int32)(unsafe.Add(a, _consts[6]))
	l = f
	p = F
	K = h
bc:
	ig = 0
	jU = *(*float64)(unsafe.Add(a, _consts[51]))
	an = am + base.I32_trunc_sat_f64_u(jU)
	jV = *(*float64)(unsafe.Add(a, _consts[50]))
	d1 = base.F64_eq(jV, float64(0))
	if d1 != 0 {
		goto bd
	}
	ih = int32(*(*uint16)(unsafe.Add(a, uint32(an+l<<1)+4)))
	d2 = ih
be:
	if d2 != 45 {
		e = l
		i = p
		j = K
		goto b
	}
	bk = l + 1
	if K <= bk {
		e = l
		i = p
		j = K
		goto b
	}
	if d1 != 0 {
		goto bf
	}
	ij = int32(*(*uint16)(unsafe.Add(a, uint32(an+bk<<1)+4)))
	d3 = ij
bg:
	if d3 != 45 {
		e = l
		i = p
		j = K
		goto b
	}
	d4 = 2
	*(*int32)(unsafe.Add(a, _consts[48])) = l + d4
	d5 = p + c
	if p < d4 {
		goto bh
	}
	il = 0
	bl = *(*int32)(unsafe.Add(a, _consts[6]))
	jW = *(*float64)(unsafe.Add(a, _consts[54]))
	bm = base.I32_trunc_sat_f64_u(jW)
	d6 = bl + bm
	A = c + 1
bi:
	bn = A << 3
	d7 = d6 + bn
	im = *(*int32)(unsafe.Add(a, uint32(d7)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	if A <= c {
		bo = bn
		goto D
	}
	L = bn
	d9 = A + -1
bj:
	ea = d6 + L
	eb = *(*int32)(unsafe.Add(a, uint32(ea+-8)))
	if eb <= d8 {
		bo = L
		goto D
	}
	ec = bm + L
	ed = 2147483647
	if uint32(ec) < uint32(ed) {
		goto bk
	}
	ee = ed
bl:
	ef = bl + ee
	in = *(*int32)(unsafe.Add(a, uint32(ea+-4)))
	*(*int32)(unsafe.Add(a, uint32(ef)+4)) = in
	*(*int32)(unsafe.Add(a, uint32(ef))) = eb
	eg = L + -8
	eh = d9 + -1
	if c <= eh {
		L = eg
		d9 = eh
		goto bj
	}
	bo = eg
D:
	ei = bo + bm
	ej = 2147483647
	if uint32(ei) < uint32(ej) {
		goto bm
	}
	ek = ej
bn:
	el = bl + ek
	*(*int32)(unsafe.Add(a, uint32(el)+4)) = im
	*(*int32)(unsafe.Add(a, uint32(el))) = d8
	em = A + 1
	if em < A {
		goto bo
	}
	bp = em
bp:
	if bp < d5 {
		A = bp
		goto bi
	}
bh:
	if p < 1 {
		bs = c
		goto bq
	}
	io = 0
	ao = *(*int32)(unsafe.Add(a, _consts[6]))
	jX = *(*float64)(unsafe.Add(a, _consts[54]))
	ap = base.I32_trunc_sat_f64_u(jX)
	en = ao + ap
	aq = ao + (ap + c<<3)
	B = c
	eo = c
br:
	bq = B << 3
	br = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	ep = *(*int32)(unsafe.Add(a, uint32(aq)))
	if B <= c {
		goto E
	}
	eq = *(*int32)(unsafe.Add(a, uint32(en+bq+-4)))
	if eq+1 < ep {
		goto E
	}
	if br <= eq {
		ar = B
		goto F
	}
	er = bq + -8
	ip = *(*int32)(unsafe.Add(a, uint32(en+er)))
	es = er + ap
	et = 2147483647
	if uint32(es) < uint32(et) {
		goto bs
	}
	eu = et
bt:
	ev = ao + eu
	*(*int32)(unsafe.Add(a, uint32(ev)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(ev))) = ip
	ar = B
F:
	eA = eo + 1
	if eA < d5 {
		aq = aq + 8
		B = ar
		eo = eA
		goto br
	}
	bs = ar
bq:
	*(*int32)(unsafe.Add(a, _consts[52])) = bs
	eB = bs - c
	d = *(*int32)(unsafe.Add(a, _consts[52]))
	bt = Fn1747(m)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	if bt < 0 {
		goto bu
	}
	eC = b + 480
	ir = 0
	is = *(*int32)(unsafe.Add(a, _consts[52]))
	eD = (is + 1) << 3
	bu = *(*int32)(unsafe.Add(a, _consts[53]))
	if eD <= bu {
		goto bv
	}
	if bu != 0 {
		goto bw
	}
	R = float64(4096)
bx:
	if base.F64_gt(R, float64(-2.147483649e+09)) == 0 {
		goto G
	}
	if base.F64_lt(R, float64(2.147483648e+09)) == 0 {
		goto G
	}
	eE = base.I32_trunc_sat_f64_s(R)
by:
	q = eE
bz:
	if q < eD {
		q = q << 1
		goto bz
	}
	if uint32(q) < 8193 {
		goto bA
	}
	iu = Fn3696(m, q, 0)
	a = m.M
	N = iu
j:
	eG = 2147483647
	if uint32(N) < uint32(eG) {
		goto bB
	}
	bw = eG
bC:
	gj = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(gj, float64(0)) != 0 {
		goto H
	}
	iC = 0
	iD = *(*int32)(unsafe.Add(a, _consts[52]))
	eH = iD << 3
	if eH == iC {
		goto H
	}
	eI = *(*int32)(unsafe.Add(a, _consts[6]))
	base.MemoryCopy(m, eI+bw, eI+base.I32_trunc_sat_f64_u(gj), eH)
H:
	*(*int64)(unsafe.Add(a, _consts[55])) = 195
	iE = 0
	*(*float64)(unsafe.Add(a, _consts[54])) = base.F64_convert_i32_u(bw)
	*(*int32)(unsafe.Add(a, _consts[53])) = q
bv:
	gA = 0
	*(*int64)(unsafe.Add(a, uint32(eC)+8)) = gA
	*(*int64)(unsafe.Add(a, uint32(eC))) = gA
	iF = 0
	iG = *(*int32)(unsafe.Add(a, _consts[52]))
	jY = *(*float64)(unsafe.Add(a, _consts[54]))
	eJ = iG<<3 + base.I32_trunc_sat_f64_u(jY)
	eK = 2147483647
	if uint32(eJ) < uint32(eK) {
		goto bD
	}
	eL = eK
bE:
	eM = am + eL
	*(*int32)(unsafe.Add(a, uint32(eM)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(eM))) = bt
	iH = 0
	iI = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, _consts[52])) = iI + 1
bu:
	kG = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = kG
	kH = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = kH
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 2
	bY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bY
	kI = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = kJ
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bY
	gB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bY
	jZ = *(*float64)(unsafe.Add(a, uint32(b)+416))
	gC = int64(*(*uint32)(unsafe.Add(a, uint32(b)+424)))
	eN = Fn3801(m, b+256, b+240)
	a = m.M
	if eN != 2 {
		eP = eN
		goto bF
	}
	if gC == 2 {
		goto k
	}
	if gC&4294967167 != 67 {
		goto k
	}
	eO = base.I32_trunc_sat_f64_u(jZ)
	if eO == 0 {
		goto bG
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(am+eO)))
	eP = base.B2i32(iJ == 0)
bF:
	if eP == 0 {
		goto k
	}
bG:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = 0
bH:
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = kR
	iL = *(*int32)(unsafe.Add(a, _consts[52]))
	bx = iL - d
	eQ = bx + d
	if bx < 2 {
		goto bI
	}
	iM = 0
	by = *(*int32)(unsafe.Add(a, _consts[6]))
	j0 = *(*float64)(unsafe.Add(a, _consts[54]))
	bz = base.I32_trunc_sat_f64_u(j0)
	eR = by + bz
	D = d + 1
bJ:
	bA = D << 3
	eS = eR + bA
	iN = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	if D <= d {
		bB = bA
		goto I
	}
	O = bA
	eU = D + -1
bK:
	eV = eR + O
	eW = *(*int32)(unsafe.Add(a, uint32(eV+-8)))
	if eW <= eT {
		bB = O
		goto I
	}
	eX = bz + O
	eY = 2147483647
	if uint32(eX) < uint32(eY) {
		goto bL
	}
	eZ = eY
bM:
	e0 = by + eZ
	iO = *(*int32)(unsafe.Add(a, uint32(eV+-4)))
	*(*int32)(unsafe.Add(a, uint32(e0)+4)) = iO
	*(*int32)(unsafe.Add(a, uint32(e0))) = eW
	e1 = O + -8
	e2 = eU + -1
	if d <= e2 {
		O = e1
		eU = e2
		goto bK
	}
	bB = e1
I:
	e3 = bB + bz
	e4 = 2147483647
	if uint32(e3) < uint32(e4) {
		goto bN
	}
	e5 = e4
bO:
	e6 = by + e5
	*(*int32)(unsafe.Add(a, uint32(e6)+4)) = iN
	*(*int32)(unsafe.Add(a, uint32(e6))) = eT
	e7 = D + 1
	if e7 < D {
		goto bP
	}
	bC = e7
bQ:
	if bC < eQ {
		D = bC
		goto bJ
	}
bI:
	if bx < 1 {
		bF = d
		goto bR
	}
	iP = 0
	at = *(*int32)(unsafe.Add(a, _consts[6]))
	j1 = *(*float64)(unsafe.Add(a, _consts[54]))
	au = base.I32_trunc_sat_f64_u(j1)
	e8 = at + au
	av = at + (au + d<<3)
	E = d
	e9 = d
bS:
	bD = E << 3
	bE = *(*int32)(unsafe.Add(a, uint32(av+4)))
	fa = *(*int32)(unsafe.Add(a, uint32(av)))
	if E <= d {
		goto J
	}
	fb = *(*int32)(unsafe.Add(a, uint32(e8+bD+-4)))
	if fb+1 < fa {
		goto J
	}
	if bE <= fb {
		aw = E
		goto K
	}
	fc = bD + -8
	iQ = *(*int32)(unsafe.Add(a, uint32(e8+fc)))
	fd = fc + au
	fe = 2147483647
	if uint32(fd) < uint32(fe) {
		goto bT
	}
	ff = fe
bU:
	fg = at + ff
	*(*int32)(unsafe.Add(a, uint32(fg)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(fg))) = iQ
	aw = E
K:
	fl = e9 + 1
	if fl < eQ {
		av = av + 8
		E = aw
		e9 = fl
		goto bS
	}
	bF = aw
bR:
	*(*int32)(unsafe.Add(a, _consts[52])) = bF
	fm = bF - d
	iR = 0
	ax = *(*int32)(unsafe.Add(a, _consts[52]))
	bG = 1114111
	iS = m.G0
	ay = iS - 16
	m.G0 = ay
	if fm < 1 {
		aB = iR
		bK = ax
		goto L
	}
	iT = 0
	fn = *(*int32)(unsafe.Add(a, _consts[6]))
	j2 = *(*float64)(unsafe.Add(a, _consts[54]))
	az = fn + d<<3
	bH = d + 1
	bI = iT
	fo = ax
	bW = j2
bV:
	fp = base.I32_trunc_sat_f64_u(bW)
	fq = *(*int32)(unsafe.Add(a, uint32(az+fp)))
	if fq <= bI {
		aA = fo
		gl = bW
		fx = fp
		goto bW
	}
	Fn1609(m, ay, 1)
	a = m.M
	iU = 0
	iV = *(*int32)(unsafe.Add(a, _consts[52]))
	gk = *(*float64)(unsafe.Add(a, _consts[54]))
	fr = base.I32_trunc_sat_f64_u(gk)
	fs = iV<<3 + fr
	ft = 2147483647
	if uint32(fs) < uint32(ft) {
		goto bX
	}
	fu = ft
bY:
	fv = fn + fu
	*(*int32)(unsafe.Add(a, uint32(fv)+4)) = fq + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = bI
	iW = 0
	iX = *(*int32)(unsafe.Add(a, _consts[52]))
	fw = iX + 1
	*(*int32)(unsafe.Add(a, _consts[52])) = fw
	aA = fw
	gl = gk
	fx = fr
bW:
	fy = *(*int32)(unsafe.Add(a, uint32(az+fx+4)))
	bJ = fy + 1
	if bG <= fy {
		aB = bJ
		bK = aA
		goto L
	}
	if bH < fm+d {
		az = az + 8
		bH = bH + 1
		bI = bJ
		fo = aA
		bW = gl
		goto bV
	}
	aB = bJ
	bK = aA
L:
	if bG < aB {
		fE = bK
		goto bZ
	}
	Fn1609(m, ay, 1)
	a = m.M
	iY = 0
	iZ = *(*int32)(unsafe.Add(a, _consts[6]))
	i0 = *(*int32)(unsafe.Add(a, _consts[52]))
	j3 = *(*float64)(unsafe.Add(a, _consts[54]))
	fz = i0<<3 + base.I32_trunc_sat_f64_u(j3)
	fA = 2147483647
	if uint32(fz) < uint32(fA) {
		goto b0
	}
	fB = fA
b1:
	fC = iZ + fB
	*(*int32)(unsafe.Add(a, uint32(fC)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(fC))) = aB
	i1 = 0
	i2 = *(*int32)(unsafe.Add(a, _consts[52]))
	fD = i2 + 1
	*(*int32)(unsafe.Add(a, _consts[52])) = fD
	fE = fD
bZ:
	m.G0 = ay + 16
	fF = fE - ax
	P = *(*int32)(unsafe.Add(a, _consts[52]))
	i3 = m.G0
	bL = i3 - 16
	m.G0 = bL
	if eB < 1 {
		aF = P
		goto l
	}
	if fF < 1 {
		aF = P
		goto l
	}
	fG = 0
	j4 = *(*float64)(unsafe.Add(a, _consts[54]))
	fH = *(*int32)(unsafe.Add(a, _consts[6]))
	fI = P
	bX = j4
	bM = fG
	bN = fG
b2:
	fJ = fH + base.I32_trunc_sat_f64_u(bX)
	fK = 3
	fL = fJ + (bN+c)<<(uint(fK)%32)
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = fJ + (bM+ax)<<(uint(fK)%32)
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	if fO < fM {
		goto b3
	}
	bO = fO
b4:
	aC = *(*int32)(unsafe.Add(a, uint32(fL)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(fN)+4))
	i4 = base.B2i32(aC < aD)
	if aC < aD {
		goto b5
	}
	bP = aD
b6:
	if bP < bO {
		aE = fI
		gn = bX
		goto b7
	}
	Fn1609(m, bL, 1)
	a = m.M
	i5 = 0
	i6 = *(*int32)(unsafe.Add(a, _consts[52]))
	gm = *(*float64)(unsafe.Add(a, _consts[54]))
	fP = i6<<3 + base.I32_trunc_sat_f64_u(gm)
	fQ = 2147483647
	if uint32(fP) < uint32(fQ) {
		goto b8
	}
	fR = fQ
b9:
	fS = fH + fR
	*(*int32)(unsafe.Add(a, uint32(fS)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(fS))) = bO
	i7 = 0
	i8 = *(*int32)(unsafe.Add(a, _consts[52]))
	fT = i8 + 1
	*(*int32)(unsafe.Add(a, _consts[52])) = fT
	aE = fT
	gn = gm
b7:
	fU = bN + i4
	if eB <= fU {
		aF = aE
		goto l
	}
	fV = bM + base.B2i32(aD <= aC)
	if fV < fF {
		fI = aE
		bX = gn
		bM = fV
		bN = fU
		goto b2
	}
	aF = aE
l:
	m.G0 = bL + 16
	aG = aF - P
	fW = aG << 3
	if fW == 0 {
		goto ca
	}
	j5 = *(*float64)(unsafe.Add(a, _consts[54]))
	fX = am + base.I32_trunc_sat_f64_u(j5)
	base.MemoryCopy(m, fX+c<<3, fX+P<<3, fW)
ca:
	i9 = 0
	*(*int32)(unsafe.Add(a, _consts[52])) = aG + c
	bQ = *(*int32)(unsafe.Add(a, _consts[48]))
	bR = *(*int32)(unsafe.Add(a, _consts[49]))
	if bQ < bR {
		l = bQ
		p = aG
		K = bR
		goto bc
	}
	e = bQ
	i = aG
	j = bR
	goto b
ag:
	gy = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gy
	gz = 4679735342826258432
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gy
	Fn1718(m, b, b+16)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if h <= f {
		goto cb
	}
	dS = *(*int32)(unsafe.Add(a, _consts[6]))
	al = f
	bj = F
	dT = h
cc:
	h5 = 0
	jR = *(*float64)(unsafe.Add(a, _consts[51]))
	dU = dS + base.I32_trunc_sat_f64_u(jR)
	jS = *(*float64)(unsafe.Add(a, _consts[50]))
	if base.F64_eq(jS, float64(0)) != 0 {
		goto cd
	}
	h6 = int32(*(*uint16)(unsafe.Add(a, uint32(dU+al<<1)+4)))
	dV = h6
ce:
	if dV == 93 {
		e = al
		i = bj
		j = dT
		goto b
	}
	h8 = Fn1749(m)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	ku = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ku
	kv = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = kv
	gt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gt
	gu = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gu
	kw = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = kx
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gt
	jT = *(*float64)(unsafe.Add(a, uint32(b)+416))
	gv = int64(*(*uint32)(unsafe.Add(a, uint32(b)+424)))
	dW = Fn3801(m, b+336, b+320)
	a = m.M
	if dW != 2 {
		dY = dW
		goto cf
	}
	if gv == 2 {
		goto m
	}
	if gv&4294967167 != 67 {
		goto m
	}
	dX = base.I32_trunc_sat_f64_u(jT)
	if dX == 0 {
		goto cg
	}
	ia = *(*int32)(unsafe.Add(a, uint32(dS+dX)))
	dY = base.B2i32(ia == 0)
cf:
	if dY == 0 {
		goto m
	}
cg:
	ky = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = kz
ch:
	kE = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = kF
	ic = 0
	dZ = *(*int32)(unsafe.Add(a, _consts[48]))
	d0 = *(*int32)(unsafe.Add(a, _consts[49]))
	if dZ < d0 {
		al = dZ
		bj = h8 + bj
		dT = d0
		goto cc
	}
cb:
	gw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gw
	gx = 4676464845489438720
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gw
	Fn1718(m, b, b+272)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	hi = 0
	hj = *(*int32)(unsafe.Add(a, _consts[6]))
	jG = *(*float64)(unsafe.Add(a, _consts[51]))
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(hj+base.I32_trunc_sat_f64_u(jG)+aN)+4)))
	aO = hk
	goto X
s:
	if U != 45 {
		goto e
	}
	if aO == 45 {
		goto bb
	}
	goto e
Z:
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(u+k)+4)))
	cf = hn
	goto aa
ab:
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(u+aQ)+4)))
	cg = hp
	goto ac
ae:
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(u+W)+4)))
	ch = hr
	goto af
ak:
	cr = cp
	goto al
am:
	cx = cv
	goto an
ao:
	aV = 2147483647
	goto ap
u:
	cJ = aW + Y
	cK = 2147483647
	if uint32(cJ) < uint32(cK) {
		goto ci
	}
	cL = cK
cj:
	cM = X + cL
	*(*int32)(unsafe.Add(a, uint32(cM)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(cM))) = cC
	aa = w + 1
	goto v
as:
	cH = cF
	goto at
ci:
	cL = cJ
	goto cj
w:
	hA = Fn3683(m, Q)
	a = m.M
	cR = hA
	goto ay
aw:
	Q = base.F64_convert_i32_s(a0)
	goto ax
aA:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[57]))))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(cS<<1)+uint32(_consts[36]))))
	a1 = cS * 12
	x = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[37])))
	hC = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[38])))
	if uint32(hC) <= uint32(x) {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[37]))) = x + ab
	hD = 0
	hE = *(*int32)(unsafe.Add(a, _consts[39]))
	hF = 254
	*(*uint8)(unsafe.Add(a, uint32(hE+int32(uint32(x)>>4)))) = uint8(hF)
	if ab == hD {
		H = x
		goto f
	}
	hG = 0
	hH = *(*int32)(unsafe.Add(a, _consts[6]))
	base.MemoryFill(m, hH+x, hG, ab)
	H = x
	goto f
ck:
	hI = Fn3696(m, ab, 0)
	a = m.M
	H = hI
	goto f
aB:
	a2 = H
	goto aC
aD:
	cY = cW
	goto aE
g:
	km = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = kr
	Fn1613(m, b+480, b+144, b+128, b+112)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	goto aH
aL:
	dc = da
	goto aM
aN:
	di = dg
	goto aO
aP:
	a8 = 2147483647
	goto aQ
z:
	du = a9 + ad
	dv = 2147483647
	if uint32(du) < uint32(dv) {
		goto cl
	}
	dw = dv
cm:
	dx = ac + dw
	*(*int32)(unsafe.Add(a, uint32(dx)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(dx))) = dn
	af = z + 1
	goto A
aT:
	ds = dq
	goto aU
cl:
	dw = du
	goto cm
aW:
	bf = dG
	goto aX
aY:
	bg = ag
	goto aZ
a1:
	dL = dJ
	goto a2
cd:
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(dU+al)+4)))
	dV = h7
	goto ce
m:
	kA = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = kD
	Fn1612(m, b+480, b+304, b+288)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	goto ch
bd:
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(an+l)+4)))
	d2 = ii
	goto be
bf:
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(an+bk)+4)))
	d3 = ik
	goto bg
bk:
	ee = ec
	goto bl
bm:
	ek = ei
	goto bn
bo:
	bp = 2147483647
	goto bp
E:
	ew = bq + ap
	ex = 2147483647
	if uint32(ew) < uint32(ex) {
		goto cn
	}
	ey = ex
co:
	ez = ao + ey
	*(*int32)(unsafe.Add(a, uint32(ez)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(ez))) = ep
	ar = B + 1
	goto F
bs:
	eu = es
	goto bt
cn:
	ey = ew
	goto co
G:
	it = Fn3683(m, R)
	a = m.M
	eE = it
	goto by
bw:
	R = base.F64_convert_i32_s(bu)
	goto bx
bA:
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q+7)>>3))+uint32(_consts[57]))))
	as = int32(*(*uint16)(unsafe.Add(a, uint32(eF<<1)+uint32(_consts[36]))))
	bv = eF * 12
	C = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[37])))
	iv = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[38])))
	if uint32(iv) <= uint32(C) {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[37]))) = C + as
	iw = 0
	ix = *(*int32)(unsafe.Add(a, _consts[39]))
	iy = 254
	*(*uint8)(unsafe.Add(a, uint32(ix+int32(uint32(C)>>4)))) = uint8(iy)
	if as == iw {
		N = C
		goto j
	}
	iz = 0
	iA = *(*int32)(unsafe.Add(a, _consts[6]))
	base.MemoryFill(m, iA+C, iz, as)
	N = C
	goto j
cp:
	iB = Fn3696(m, as, 0)
	a = m.M
	N = iB
	goto j
bB:
	bw = N
	goto bC
bD:
	eL = eJ
	goto bE
k:
	kK = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = kP
	Fn1613(m, b+480, b+224, b+208, b+192)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	goto bH
bL:
	eZ = eX
	goto bM
bN:
	e5 = e3
	goto bO
bP:
	bC = 2147483647
	goto bQ
J:
	fh = bD + au
	fi = 2147483647
	if uint32(fh) < uint32(fi) {
		goto cq
	}
	fj = fi
cr:
	fk = at + fj
	*(*int32)(unsafe.Add(a, uint32(fk)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(fk))) = fa
	aw = E + 1
	goto K
bT:
	ff = fd
	goto bU
cq:
	fj = fh
	goto cr
bX:
	fu = fs
	goto bY
b0:
	fB = fz
	goto b1
b3:
	bO = fM
	goto b4
b5:
	bP = aC
	goto b6
b8:
	fR = fP
	goto b9
a4:
	jc = 0
	fZ = *(*int32)(unsafe.Add(a, _consts[6]))
	j8 = *(*float64)(unsafe.Add(a, _consts[51]))
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(fZ+base.I32_trunc_sat_f64_u(j8)+e)+4)))
	f0 = jd
	f1 = fZ
	goto a5
a7:
	jj = 0
	f6 = *(*int32)(unsafe.Add(a, _consts[6]))
	f7 = Fn1723(m, c, aI)
	a = m.M
	bS = Fn1725(m, c, f7, 1114111)
	a = m.M
	f8 = bS << 3
	if f8 == jj {
		goto cs
	}
	kb = *(*float64)(unsafe.Add(a, _consts[54]))
	f9 = f6 + base.I32_trunc_sat_f64_u(kb)
	ga = 3
	base.MemoryCopy(m, f9+c<<(uint(ga)%32), f9+(f7+c)<<(uint(ga)%32), f8)
cs:
	*(*int32)(unsafe.Add(a, _consts[52])) = bS + c
	bT = bS
	bU = f6
	goto a8
i:
	jo = 0
	gc = Fn1607(m, 2, jo)
	a = m.M
	kd = *(*float64)(unsafe.Add(a, _consts[56]))
	gd = bU + gc*24 + base.I32_trunc_sat_f64_u(kd)
	*(*int32)(unsafe.Add(a, uint32(gd)+8)) = bT
	*(*int32)(unsafe.Add(a, uint32(gd)+4)) = c
	ge = gc
	goto a9
}
func Fn1749(m *base.Module) int32 {
	a := m.M
	var at, b, au, h, av, aw, ax, o, A, ay, az, B, aA, aB, C, aC int32
	var c, D, p, E, F, aD, aE, G, aF, aG, H, s, aH, I, aI, aJ int32
	var J, t, aK, K, d, aL, L, q, u, f, aM, aN, aO, aP, aQ, aR int32
	var aS, i, N, v, aT, aU, O, P, aV, aW, aX, Q, R, S, T, aY int32
	var aZ, U, a0, a1, j, V, a2, a3, W, w, a4, X, e, a5, Y, r int32
	var x, g, a6, a7, a8, a9, ba, bb, bc, k, Z, y, bd, be, aa, ab int32
	var bf, bg, bh, ac, ad, ae, af, bi, bj, ag, z int32
	var ah, ai, aj, ak, l, al, bk, n, am, bl float64
	var an, ao, ap, aq, ar, as int64
	_, _, _, _, _, _, _, _, _, _, _ = ax, az, aB, aI, aV, aW, aY, a2, bf, bg, bi
	at = m.G0
	b = at - 80
	m.G0 = b
	au = *(*int32)(unsafe.Add(a, _consts[52]))
	h = Fn1747(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if -1 < h {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, _consts[52]))
	z = aw
e:
	m.G0 = b + 80
	return z - au
j:
	ax = 0
	o = *(*int32)(unsafe.Add(a, _consts[48]))
	A = *(*int32)(unsafe.Add(a, _consts[49]))
	if o < A {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, _consts[6]))
	j = ay
b:
	V = b + 64
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[52]))
	W = (a3 + 1) << 3
	w = *(*int32)(unsafe.Add(a, _consts[53]))
	if W <= w {
		goto l
	}
	if w != 0 {
		goto m
	}
	n = float64(4096)
n:
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto f
	}
	X = base.I32_trunc_sat_f64_s(n)
o:
	e = X
p:
	if e < W {
		e = e << 1
		goto p
	}
	if uint32(e) < 8193 {
		goto q
	}
	a5 = Fn3696(m, e, 0)
	a = m.M
	k = a5
c:
	Z = 2147483647
	if uint32(k) < uint32(Z) {
		goto r
	}
	y = Z
s:
	am = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(am, float64(0)) != 0 {
		goto g
	}
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[52]))
	aa = be << 3
	if aa == bd {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, _consts[6]))
	base.MemoryCopy(m, ab+y, ab+base.I32_trunc_sat_f64_u(am), aa)
g:
	*(*int64)(unsafe.Add(a, _consts[55])) = 195
	bf = 0
	*(*float64)(unsafe.Add(a, _consts[54])) = base.F64_convert_i32_u(y)
	*(*int32)(unsafe.Add(a, _consts[53])) = e
l:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(V))) = as
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[52]))
	bl = *(*float64)(unsafe.Add(a, _consts[54]))
	ac = bh<<3 + base.I32_trunc_sat_f64_u(bl)
	ad = 2147483647
	if uint32(ac) < uint32(ad) {
		goto t
	}
	ae = ad
u:
	af = j + ae
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(af))) = h
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[52]))
	ag = bj + 1
	*(*int32)(unsafe.Add(a, _consts[52])) = ag
	z = ag
	goto e
a:
	return 0
k:
	ah = *(*float64)(unsafe.Add(a, _consts[50]))
	if base.F64_eq(ah, float64(0)) != 0 {
		goto v
	}
	az = 0
	B = *(*int32)(unsafe.Add(a, _consts[6]))
	ai = *(*float64)(unsafe.Add(a, _consts[51]))
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(B+base.I32_trunc_sat_f64_u(ai)+o<<1)+4)))
	c = B
	ak = ai
	D = aA
w:
	if D != 45 {
		j = c
		goto b
	}
	p = o + 1
	if A <= p {
		goto x
	}
	E = c + base.I32_trunc_sat_f64_u(ak)
	if base.F64_eq(ah, float64(0)) != 0 {
		goto y
	}
	F = E + p<<1
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(F)+4)))
	if aD == 93 {
		j = c
		goto b
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(F)+4)))
	H = aE
z:
	if H == 45 {
		j = c
		goto b
	}
x:
	*(*int32)(unsafe.Add(a, _consts[48])) = p
	s = Fn1747(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if s <= -1 {
		goto A
	}
	if uint32(s) < uint32(h) {
		goto B
	}
	I = b + 64
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[52]))
	J = (aJ + 1) << 3
	t = *(*int32)(unsafe.Add(a, _consts[53]))
	if J <= t {
		goto C
	}
	if t != 0 {
		goto D
	}
	l = float64(4096)
E:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto h
	}
	K = base.I32_trunc_sat_f64_s(l)
F:
	d = K
G:
	if d < J {
		d = d << 1
		goto G
	}
	if uint32(d) < 8193 {
		goto H
	}
	aL = Fn3696(m, d, 0)
	a = m.M
	i = aL
d:
	N = 2147483647
	if uint32(i) < uint32(N) {
		goto I
	}
	v = N
J:
	al = *(*float64)(unsafe.Add(a, _consts[54]))
	if base.F64_eq(al, float64(0)) != 0 {
		goto i
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[52]))
	O = aU << 3
	if O == aT {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, _consts[6]))
	base.MemoryCopy(m, P+v, P+base.I32_trunc_sat_f64_u(al), O)
i:
	*(*int64)(unsafe.Add(a, _consts[55])) = 195
	aV = 0
	*(*float64)(unsafe.Add(a, _consts[54])) = base.F64_convert_i32_u(v)
	*(*int32)(unsafe.Add(a, _consts[53])) = d
C:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(I))) = an
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[52]))
	bk = *(*float64)(unsafe.Add(a, _consts[54]))
	Q = aX<<3 + base.I32_trunc_sat_f64_u(bk)
	R = 2147483647
	if uint32(Q) < uint32(R) {
		goto K
	}
	S = R
L:
	T = c + S
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(T))) = h
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[52]))
	U = aZ + 1
	*(*int32)(unsafe.Add(a, _consts[52])) = U
	z = U
	goto e
v:
	aB = 0
	C = *(*int32)(unsafe.Add(a, _consts[6]))
	aj = *(*float64)(unsafe.Add(a, _consts[51]))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(C+base.I32_trunc_sat_f64_u(aj)+o)+4)))
	c = C
	ak = aj
	D = aC
	goto w
y:
	G = E + p
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if aF == 93 {
		j = c
		goto b
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	H = aG
	goto z
B:
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aq
	ar = 4676481338163855360
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	Fn1718(m, b, b+16)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	ap = 4676475840605716480
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ap
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	Fn1718(m, b, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aK = Fn3683(m, l)
	a = m.M
	K = aK
	goto F
D:
	l = base.F64_convert_i32_s(t)
	goto E
H:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d+7)>>3))+uint32(_consts[57]))))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1)+uint32(_consts[36]))))
	u = L * 12
	f = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[37])))
	aM = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[38])))
	if uint32(aM) <= uint32(f) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[37]))) = f + q
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[39]))
	aP = 254
	*(*uint8)(unsafe.Add(a, uint32(aO+int32(uint32(f)>>4)))) = uint8(aP)
	if q == aN {
		i = f
		goto d
	}
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[6]))
	base.MemoryFill(m, aR+f, aQ, q)
	i = f
	goto d
M:
	aS = Fn3696(m, q, 0)
	a = m.M
	i = aS
	goto d
I:
	v = i
	goto J
K:
	S = Q
	goto L
f:
	a4 = Fn3683(m, n)
	a = m.M
	X = a4
	goto o
m:
	n = base.F64_convert_i32_s(w)
	goto n
q:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[57]))))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(Y<<1)+uint32(_consts[36]))))
	x = Y * 12
	g = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[37])))
	a6 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[38])))
	if uint32(a6) <= uint32(g) {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[37]))) = g + r
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[39]))
	a9 = 254
	*(*uint8)(unsafe.Add(a, uint32(a8+int32(uint32(g)>>4)))) = uint8(a9)
	if r == a7 {
		k = g
		goto c
	}
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[6]))
	base.MemoryFill(m, bb+g, ba, r)
	k = g
	goto c
N:
	bc = Fn3696(m, r, 0)
	a = m.M
	k = bc
	goto c
r:
	y = k
	goto s
t:
	ae = ac
	goto u
}
func Fn1777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var dd, b, l, de, df, dg, dh, a2, di, dj, dk, dl, dm, aj, a3, d int32
	var t, P, dn, ak, B, a4, a5, a6, a7, Q, a8, do, dp, a9, ba, C int32
	var al, dq, bb, dr, bc, bd, ds, be, R, dt, am, an, S, bf, bg, du int32
	var T, ao, U, dv, bh, D, bi, bj, dw, bk, bl, dx, bm, ap, dy, dz int32
	var bn, aq, bo, bp, E, bq, dA, dB, ar, as, at, dC, br, dD, u, dE int32
	var bs, dF, dG, dH, V, au, dI, dJ, bt, bu, bv, bw, bx, W, dK, av int32
	var aw, dL, by, bz, dM, X, bA, dN, bB, bC, dO, bD, bE, ax, bF, dP int32
	var dQ, dR, dS, bG, dT, dU, dV, dW, bH, dX, dY, dZ, d0, bI, d1, d2 int32
	var d3, n, bJ, bK, c, F, o, d4, ay, az, d5, d6, d7, bL, v, f int32
	var bM, aA, d8, d9, ea, eb, ec, ed, ee, bN, bO, aB, ef, eg, eh, ei int32
	var ej, ek, aC, g, Y, aD, aE, w, bP, Z, bQ, el, em, bR, bS, G int32
	var aF, en, bT, eo, bU, aG, aH, aa, bV, bW, bX, ab, aI, ac, ep, bY int32
	var H, bZ, b0, eq, b1, b2, er, b3, aJ, es, et, b4, aK, b5, b6, I int32
	var b7, eu, ev, aL, aM, aN, ew, b8, ex, x, ey, b9, ez, eA, eB, ad int32
	var aO, eC, eD, ca, cb, cc, cd, ce, ae, eE, aP, aQ, eF, cf, cg, eG int32
	var af, ch, eH, ci, cj, eI, ck, cl, aR, cm, eJ, eK, eL, cn, eM, eN int32
	var co, eO, eP, eQ, cp, h, e, p, ag, cq, cr, cs, aS, eR, eS, eT int32
	var eU, eV, eW, ct, cu, cv, eX, eY, cw, cx int32
	var J, eZ, K, i, e0, L, y, e1, e2, e3, cy, N, e4, q, aT, cz float64
	var cA, cB, e5, cC, r, z, e6, e7, e8, cD, aU, e9, cE, fa float64
	var ah, fb, fc, fd, fe, ff, fg, fh, cF, cG, fi, fj, fk, fl, fm, fn int64
	var fo, fp, fq, fr, fs, A, ft, fu, fv, fw, ai, j, cH, fx, fy, fz int64
	var fA, cI, cJ, fB, fC, cK, fD, fE, cL, fF, fG, fH, fI, fJ, cM, fK int64
	var fL, cN, cO, fM, fN, fO, fP, fQ, fR, fS, aV, fT, fU, cP, fV, fW int64
	var fX, fY, fZ, f0, k, aW, aX, f1, f2, f3, cQ, s, cR, cS, f4, f5 int64
	var f6, f7, f8, cT, f9, ga, cU, aY, gb, cV, cW, gc, gd, cX, cY, ge int64
	var gf, cZ, gg, gh, c0, c1, c2, gi, gj, aZ, gk, c3, c4, gl, gm, c5 int64
	var gn, gp, c6, gq, gr, c7, gs, gt, gu, gv, gw, c8, gx, gy, a0, gz int64
	var gA, gB, a1, gC, gD, gE, gF, gG, gH, c9, da, gI, gJ, db, gK, gL int64
	var gM, gN, O, dc, gO, gP, gQ int64
	dd = m.G0
	b = dd - 928
	m.G0 = b
	J = *(*float64)(unsafe.Add(a, uint32(l1)))
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	l = base.I32_wrap_i64(ah)
	switch l {
	case 0:
		goto O
	default:
	case 7:
		goto P
	case 9:
		goto Q
	case 33:
		goto R
	}
	if 4294967283 < uint32(l+-92) {
		goto k
	}
	switch l + -67 {
	case 0, 5:
		goto k
	case 1, 2, 3, 4:
		goto q
	default:
	}
	if l == 195 {
		goto k
	}
	if l != 36 {
		goto q
	}
k:
	fk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fn
	Fn1759(m, l0, b+704, b+688)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
d:
	m.G0 = b + 928
	return
r:
	ft = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fw
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ai
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = A
	aj = *(*int32)(unsafe.Add(a, uint32(b)+808))
	if base.I32_wrap_i64(A) != 7 {
		goto b
	}
	a3 = base.I32_trunc_sat_f64_u(K)
	if a3 == 0 {
		goto b
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+824))
	i = *(*float64)(unsafe.Add(a, uint32(b)+816))
	d = *(*int32)(unsafe.Add(a, _consts[6]))
	t = d + a3
	P = int32(*(*uint16)(unsafe.Add(a, uint32(t)+6)))
	if P != 0 {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = K
	dn = *(*int32)(unsafe.Add(a, uint32(t)))
	ak = dn * 20
	B = *(*int32)(unsafe.Add(a, uint32(t)+12))
	a4 = ak + B
	if base.I32_wrap_i64(j) != 5 {
		goto T
	}
	if ak < 1 {
		goto b
	}
	a5 = base.I32_trunc_sat_f64_u(i)
	a6 = 2147483647
	if uint32(a5) < uint32(a6) {
		goto U
	}
	a7 = a6
V:
	Q = B
W:
	a8 = d + Q
	do = *(*int32)(unsafe.Add(a, uint32(a8+4)))
	if do != a7 {
		goto X
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(a8+18))))
	if dp&255 == 5 {
		u = Q
		goto g
	}
X:
	a9 = Q + 20
	if a9 < a4 {
		Q = a9
		goto W
	}
b:
	if aj != 7 {
		goto Y
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cL
	fF = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fF
	bF = base.I32_wrap_i64(cL)
	if bF == 7 {
		goto s
	}
	if bF != 33 {
		goto Z
	}
	fG = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fH
	Fn1769(m, b+896, b+496)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
t:
	fL = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fL
	cN = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cN
	if base.I32_wrap_i64(cN) != 0 {
		goto l
	}
	dU = Fn1830(m)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(dU)
l:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if base.I32_wrap_i64(cP) != 33 {
		goto aa
	}
	fV = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b))) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f0
	Fn1766(m, l0, b+32, b+16, b)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	goto d
u:
	eZ = *(*float64)(unsafe.Add(a, uint32(b)+896))
	fs = *(*int64)(unsafe.Add(a, uint32(b)+904))
	K = eZ
	A = fs
	goto r
ab:
	fq = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fr
	Fn1927(m, b+896, b+672)
	a = m.M
	goto u
m:
	fo = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fp
	Fn1767(m, b+896, b+656)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto u
n:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = J
	goto m
Q:
	dh = *(*int32)(unsafe.Add(a, _consts[6]))
	a2 = dh + base.I32_trunc_sat_f64_u(J)
	di = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+20)))
	if di != 0 {
		goto n
	}
	fh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fh&4294967167 != 67 {
		goto n
	}
	cF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cF
	cG = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cG
	fi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cF
	dj = Fn3787(m, b+784, b+768)
	a = m.M
	if dj == 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	dk = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(dk)
	goto d
O:
	Fn3694(m, 42, 2872)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	if base.I32_trunc_sat_f64_u(J) != 0 {
		K = J
		A = ah
		goto r
	}
	Fn3694(m, 42, 2872)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	fb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fg
	Fn1766(m, l0, b+752, b+736, b+720)
	a = m.M
	de = m.ExcPending
	if de == 0 {
		goto d
	}
a:
	return
q:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = J
	if uint32(l+-38) < 11 {
		goto m
	}
	switch l + -6 {
	case 0, 3:
		goto m
	default:
		goto ab
	}
e:
	gI = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gJ
	p = h + -1
	e9 = *(*float64)(unsafe.Add(a, uint32(b)+848))
	ag = e + base.I32_trunc_sat_f64_u(e9)
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(ag)+6)))
	if cq != 0 {
		goto ac
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	cs = p * 20
	aS = e + cr + cs
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(aS+16))))
	if eR&1 == 0 {
		goto ad
	}
	ct = cs + 8
	cu = cr
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 6
	cv = *(*int32)(unsafe.Add(a, uint32(e+ct+cu)))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(cv)
	if cv != 0 {
		goto af
	}
	db = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = db
	*(*int64)(unsafe.Add(a, uint32(l0))) = db
	goto d
ag:
	h = au + 1
	e = d
	goto e
v:
	if ax != 0 {
		h = ax
		e = d
		goto e
	}
	goto b
w:
	if base.F64_lt(y, float64(0)) != 0 {
		goto ah
	}
	bD = 2147483647
ai:
	if base.F64_ne(y, y) != 0 {
		goto aj
	}
	bE = bD
ak:
	ax = bE
	goto v
S:
	if base.I32_wrap_i64(j) != 5 {
		goto al
	}
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if bs == 0 {
		goto b
	}
	dF = 0
	dG = *(*int32)(unsafe.Add(a, _consts[31]))
	dH = *(*int32)(unsafe.Add(a, uint32(d+dG+P*24)+8))
	V = dH + d + 17
	au = dF
am:
	dI = *(*int32)(unsafe.Add(a, uint32(V+-5)))
	if dI != base.I32_trunc_sat_f64_u(i) {
		goto an
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if dJ&255 == 5 {
		goto ag
	}
an:
	bt = au + 1
	if bs != bt {
		V = V + 12
		au = bt
		goto am
	}
	goto b
g:
	if u == 0 {
		goto b
	}
	dE = *(*int32)(unsafe.Add(a, uint32(t)+12))
	y = base.F64_add(base.F64_div(base.F64_convert_i32_s(u-dE), float64(20)), float64(1))
	if base.F64_gt(y, float64(-2.147483649e+09)) == 0 {
		goto w
	}
	if base.F64_lt(y, float64(2.147483648e+09)) == 0 {
		goto w
	}
	ax = base.I32_trunc_sat_f64_s(y)
	goto v
T:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if ba&8 != 0 {
		goto ao
	}
	if ak < 1 {
		goto b
	}
	C = B
ap:
	al = d + C
	dq = *(*int32)(unsafe.Add(a, uint32(al)))
	if dq != l3 {
		goto aq
	}
	bb = *(*int32)(unsafe.Add(a, uint32(al+4)))
	if bb == base.I32_trunc_sat_f64_u(i) {
		u = C
		goto g
	}
	cH = int64(*(*uint8)(unsafe.Add(a, uint32(al+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_s(bb)
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cH
	fx = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fy
	dr = Fn3787(m, b+560, b+544)
	a = m.M
	if dr != 0 {
		u = C
		goto g
	}
aq:
	bc = C + 20
	if bc < a4 {
		C = bc
		goto ap
	}
	goto b
U:
	a7 = a5
	goto V
ao:
	if ba&32 == 0 {
		goto ar
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fA
	bd = b + 912
	ds = 0
	be = *(*int32)(unsafe.Add(a, _consts[6]))
	e0 = *(*float64)(unsafe.Add(a, uint32(b+608)))
	R = be + base.I32_trunc_sat_f64_u(e0)
	dt = *(*int32)(unsafe.Add(a, uint32(R)+12))
	am = be + dt
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am)+19)))
	S = an & 31
	bf = *(*int32)(unsafe.Add(a, uint32(R)))
	bg = int32(1) << (uint(an) % 32)
	if bg < 16 {
		T = ds
		goto x
	}
	if 15 < uint32(S) {
		goto as
	}
	L = base.F64_convert_i32_u(int32(5) << (uint(S) % 32))
at:
	if base.F64_gt(L, float64(-2.147483649e+09)) == 0 {
		goto y
	}
	if base.F64_lt(L, float64(2.147483648e+09)) == 0 {
		goto y
	}
	T = base.I32_trunc_sat_f64_s(L)
x:
	ao = int32(int64(am) + int64(int32(20)<<(uint(an)%32)))
	if T == 0 {
		goto au
	}
	base.MemoryFill(m, ao, int32(0), T)
au:
	if bf < 1 {
		goto av
	}
	U = 0
aw:
	dv = *(*int32)(unsafe.Add(a, uint32(am+U*20)))
	bh = dv
ax:
	D = bh & int32(int64(int32(2)<<(uint(S)%32))+int64(int32(-1)))
	if bg < 32769 {
		goto ay
	}
	bi = 2
	bj = ao + int32(uint32(D)>>(uint(bi)%32))*20 + D<<(uint(bi)%32)&12
	dw = *(*int32)(unsafe.Add(a, uint32(bj)))
	if dw != 0 {
		goto z
	}
	bk = U + 1
	*(*int32)(unsafe.Add(a, uint32(bj))) = bk
	ap = bk
az:
	if ap != bf {
		U = ap
		goto aw
	}
av:
	cI = 0
	*(*int64)(unsafe.Add(a, uint32(bd))) = cI
	*(*int64)(unsafe.Add(a, uint32(bd)+8)) = cI
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	dz = dy & 223
	*(*uint8)(unsafe.Add(a, uint32(R)+4)) = uint8(dz)
ar:
	bn = d + B
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+19)))
	bo = int32(int64(bn) + int64(int32(20)<<(uint(aq)%32)))
	bp = l3
aA:
	E = bp & int32(int64(int32(2)<<(uint(aq)%32))+int64(int32(-1)))
	if int32(1)<<(uint(aq)%32) < 32769 {
		goto aB
	}
	bq = 2
	dA = *(*int32)(unsafe.Add(a, uint32(bo+int32(uint32(E)>>(uint(bq)%32))*20+E<<(uint(bq)%32)&12)))
	ar = dA
aC:
	if ar == 0 {
		goto b
	}
	as = B + -20 + ar*20
	at = d + as
	dC = *(*int32)(unsafe.Add(a, uint32(at)))
	if dC != l3 {
		goto aD
	}
	br = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if br == base.I32_trunc_sat_f64_u(i) {
		u = as
		goto g
	}
	cJ = int64(*(*uint8)(unsafe.Add(a, uint32(at)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_s(br)
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cJ
	fB = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fC
	dD = Fn3787(m, b+592, b+576)
	a = m.M
	if dD != 0 {
		u = as
		goto g
	}
aD:
	bp = E + 1
	goto aA
y:
	du = Fn3683(m, L)
	a = m.M
	T = du
	goto x
as:
	L = base.F64_convert_i32_s(int32(10) << (uint(S) % 32))
	goto at
aE:
	bm = U + 1
	*(*uint16)(unsafe.Add(a, uint32(bl))) = uint16(bm)
	ap = bm
	goto az
z:
	bh = D + 1
	goto ax
ay:
	bl = ao + D>>3*20 + D<<1&14
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(bl))))
	if dx == 0 {
		goto aE
	}
	goto z
aB:
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(bo+E>>3*20+E<<1&14))))
	ar = dB
	goto aC
al:
	if P == 1 {
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, _consts[31]))
	bv = P * 24
	bw = bu + bv
	bx = d + bw
	W = int32(*(*uint16)(unsafe.Add(a, uint32(bx)+6)))
	if 11 < uint32(W) {
		goto aF
	}
	if W == 0 {
		goto b
	}
	dK = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	av = d + dK + 8
	aw = 0
aG:
	dL = *(*int32)(unsafe.Add(a, uint32(av)))
	if dL == l3 {
		goto aH
	}
	by = aw + 1
	if W != by {
		av = av + 12
		aw = by
		goto aG
	}
	goto b
A:
	dN = *(*int32)(unsafe.Add(a, uint32(d+bA+bv)+8))
	bB = d + dN + X*12
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if bC == base.I32_trunc_sat_f64_u(i) {
		h = X
		e = d
		goto e
	}
	cK = int64(*(*uint8)(unsafe.Add(a, uint32(bB+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_s(bC)
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cK
	fD = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fE
	dO = Fn3787(m, b+640, b+624)
	a = m.M
	if dO == 0 {
		goto b
	}
	h = X
	e = d
	goto e
aH:
	X = aw + 1
	bA = bu
	goto A
aF:
	bz = Fn2050(m, bw, W, l3)
	a = m.M
	if bz == 0 {
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, _consts[31]))
	X = bz
	bA = dM
	goto A
ah:
	bD = -2147483648
	goto ai
aj:
	bE = 0
	goto ak
Y:
	if A == 0 {
		goto aI
	}
	if A != 7 {
		goto B
	}
	if base.I32_trunc_sat_f64_u(K) != 0 {
		goto B
	}
aI:
	Fn1880(m, b+864, aj)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	goto l
s:
	dS = *(*int32)(unsafe.Add(a, _consts[6]))
	e1 = *(*float64)(unsafe.Add(a, uint32(b)+912))
	bG = dS + base.I32_trunc_sat_f64_u(e1)
	fK = int64(*(*uint8)(unsafe.Add(a, uint32(bG)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fK
	dT = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_s(dT)
	goto t
Z:
	fI = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fJ
	Fn1767(m, b+912, b+480)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if dR == 7 {
		goto s
	}
	cM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cM
	goto t
B:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cO
	fM = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fM
	bH = base.I32_wrap_i64(cO)
	if bH == 7 {
		goto C
	}
	if bH != 33 {
		goto aJ
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fO
	Fn1769(m, b+896, b+528)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	fP = *(*int64)(unsafe.Add(a, uint32(b)+904))
	e2 = *(*float64)(unsafe.Add(a, uint32(b)+896))
	cy = e2
	aV = fP
aK:
	if base.I32_wrap_i64(aV) == 0 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aV
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = cy
aL:
	fT = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fU
	goto l
D:
	Fn1880(m, b+912, aj)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	goto aL
C:
	d0 = *(*int32)(unsafe.Add(a, _consts[6]))
	e3 = *(*float64)(unsafe.Add(a, uint32(b)+912))
	bI = d0 + base.I32_trunc_sat_f64_u(e3)
	fS = int64(*(*uint8)(unsafe.Add(a, uint32(bI)+5)))
	d1 = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	cy = base.F64_convert_i32_s(d1)
	aV = fS
	goto aK
aJ:
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fR
	Fn1767(m, b+912, b+512)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if dZ != 7 {
		goto D
	}
	goto C
aa:
	N = *(*float64)(unsafe.Add(a, uint32(b)+816))
	n = base.I32_trunc_sat_f64_u(N)
	bJ = 2147483647
	if uint32(n) < uint32(bJ) {
		goto aM
	}
	bK = bJ
aN:
	k = *(*int64)(unsafe.Add(a, uint32(b)+824))
	aW = k & 4294967295
	c = *(*int32)(unsafe.Add(a, _consts[6]))
	e4 = *(*float64)(unsafe.Add(a, uint32(b)+864))
	q = e4
	aX = cP
aO:
	F = base.I32_wrap_i64(aX)
	if F == 7 {
		c3 = aX
		cC = q
		goto E
	}
	if F == 36 {
		goto aP
	}
	if F != 72 {
		goto f
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f2
	o = Fn1676(m, b+352)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	if o == -1 {
		goto aQ
	}
	ay = base.I32_trunc_sat_f64_u(q)
	az = c + ay
	d5 = *(*int32)(unsafe.Add(a, uint32(az)))
	if uint32(d5) <= uint32(o) {
		goto f
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if uint32(d6) <= uint32(o) {
		goto f
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	f3 = *(*int64)(unsafe.Add(a, uint32(c+d7+o<<3)))
	if f3 == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(ay)
	aT = base.F64_convert_i32_s(o)
	if -1 < o {
		v = o
		goto aR
	}
	if base.F64_gt(aT, float64(0)) != 0 {
		goto aS
	}
	bL = 0
aT:
	v = bL
aR:
	if 2147483646 < uint32(v) {
		goto F
	}
	if base.F64_ne(aT, base.F64_convert_i32_u(v)) != 0 {
		goto F
	}
	f = b + 832
	bM = *(*int32)(unsafe.Add(a, _consts[6]))
	aA = bM + ay
	d8 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if uint32(d8) <= uint32(v) {
		goto aU
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if uint32(v) < uint32(d9) {
		goto aV
	}
aU:
	cQ = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cQ
	*(*int64)(unsafe.Add(a, uint32(f))) = cQ
h:
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(l0))) = f8
	goto d
aM:
	bK = n
	goto aN
aW:
	h = aO + 1
	e = c
	goto e
o:
	da = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = da
	*(*int64)(unsafe.Add(a, uint32(l0))) = da
	goto d
E:
	aC = base.I32_trunc_sat_f64_u(cC)
	if c3 != 7 {
		goto aX
	}
	if aC == 0 {
		goto o
	}
aX:
	if aC == 0 {
		goto c
	}
	g = c + aC
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(g)+6)))
	if Y != 0 {
		goto aY
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	aE = aD * 20
	w = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bP = aE + w
	if aW != 5 {
		goto aZ
	}
	if aE < 1 {
		goto c
	}
	Z = w
a0:
	bQ = c + Z
	el = *(*int32)(unsafe.Add(a, uint32(bQ+4)))
	if el != bK {
		goto a1
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(bQ+18))))
	if em&255 == 5 {
		x = Z
		goto i
	}
a1:
	bR = Z + 20
	if bR < bP {
		Z = bR
		goto a0
	}
c:
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c7
	gs = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gs
	cm = base.I32_wrap_i64(c7)
	if cm == 7 {
		goto G
	}
	if cm != 33 {
		goto a2
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gu
	Fn1769(m, b+896, b+112)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
H:
	gy = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gy
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a0
	if base.I32_wrap_i64(a0) != 0 {
		a1 = a0
		goto a3
	}
	Fn1880(m, b+912, F)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	gz = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gA
	e7 = *(*float64)(unsafe.Add(a, uint32(b)+864))
	co = base.I32_trunc_sat_f64_u(q)
	if base.I32_trunc_sat_f64_u(e7) == co {
		goto a4
	}
	gB = *(*int64)(unsafe.Add(a, uint32(b)+872))
	a1 = gB
a3:
	if base.I32_wrap_i64(a1) == 33 {
		goto a5
	}
	e8 = *(*float64)(unsafe.Add(a, uint32(b)+864))
	cp = base.I32_trunc_sat_f64_u(q)
	aU = e8
	c9 = a1
a6:
	if cp != base.I32_trunc_sat_f64_u(aU) {
		q = aU
		aX = c9
		goto aO
	}
	goto o
f:
	gi = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gj
	Fn1767(m, b+912, b+272)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aZ
	gk = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gk
	if aZ == 0 {
		goto o
	}
	e5 = *(*float64)(unsafe.Add(a, uint32(b)+864))
	c3 = aZ
	cC = e5
	goto E
aP:
	cz = *(*float64)(unsafe.Add(a, uint32(b)+816))
	aY = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 0
	bN = base.I32_trunc_sat_f64_u(q)
	bO = *(*int32)(unsafe.Add(a, uint32(c+bN)))
	gb = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gb
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aY
	aB = Fn1676(m, b+464)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	if aB == -1 {
		goto a7
	}
	if bO <= aB {
		goto j
	}
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(bN)
	cA = base.F64_convert_i32_s(aB)
	if F != 195 {
		goto a8
	}
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = cA
	cV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cV
	cW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cW
	gc = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cW
	gd = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gd
	Fn1679(m, b+896, b+416, b+400)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
p:
	cB = *(*float64)(unsafe.Add(a, uint32(b)+896))
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if base.I32_wrap_i64(c2) != 0 {
		goto a9
	}
	if base.I32_trunc_sat_f64_u(cB) == 0 {
		goto f
	}
a9:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c2
	*(*float64)(unsafe.Add(a, uint32(l0))) = cB
	goto d
aQ:
	if aW != 195 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = N
	ec = *(*int32)(unsafe.Add(a, uint32(c+n)))
	if ec != 6 {
		goto f
	}
	cT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cT
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ga
	cU = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cT
	ed = Fn3787(m, b+304, b+288)
	a = m.M
	if ed == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	ee = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(q))))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(ee)
	goto d
aS:
	bL = -1
	goto aT
F:
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = aT
	cS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cS
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f5
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cS
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f6
	Fn1759(m, b+832, b+336, b+320)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	goto h
aV:
	ea = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	s = *(*int64)(unsafe.Add(a, uint32(bM+ea+v<<3)))
	if s == 0 {
		cR = 0
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = cR
		*(*int64)(unsafe.Add(a, uint32(f))) = cR
		goto h
	}
	if !(18444492273895866367 < uint64(s)) {
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(f))) = s
		goto h
	}
	if s&4398046511104 != 0 {
		Fn3675(m, f, s)
		a = m.M
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto h
j:
	c1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c1
	goto p
a7:
	if base.I32_wrap_i64(aY) != 195 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aY
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = cz
	ei = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cz))))
	if ei != 6 {
		goto j
	}
	cZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cZ
	gg = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gh
	c0 = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cZ
	ej = Fn3787(m, b+384, b+368)
	a = m.M
	if ej == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_s(bO)
	goto p
a8:
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = cA
	cX = 67
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cX
	cY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cY
	ge = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ge
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cY
	gf = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gf
	Fn1679(m, b+896, b+448, b+432)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	goto p
I:
	if aR != 0 {
		h = aR
		e = c
		goto e
	}
	goto c
J:
	if base.F64_lt(z, float64(0)) != 0 {
		goto ba
	}
	ck = 2147483647
bb:
	if base.F64_ne(z, z) != 0 {
		goto bc
	}
	cl = ck
bd:
	aR = cl
	goto I
aY:
	if aW != 5 {
		goto be
	}
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if b9 == 0 {
		goto c
	}
	ez = 0
	eA = *(*int32)(unsafe.Add(a, _consts[31]))
	eB = *(*int32)(unsafe.Add(a, uint32(c+eA+Y*24)+8))
	ad = c + 17 + eB
	aO = ez
bf:
	eC = *(*int32)(unsafe.Add(a, uint32(ad+-5)))
	if eC != n {
		goto bg
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if eD&255 == 5 {
		goto aW
	}
bg:
	ca = aO + 1
	if b9 != ca {
		ad = ad + 12
		aO = ca
		goto bf
	}
	goto c
i:
	if x == 0 {
		goto c
	}
	ey = *(*int32)(unsafe.Add(a, uint32(g)+12))
	z = base.F64_add(base.F64_div(base.F64_convert_i32_s(x-ey), float64(20)), float64(1))
	if base.F64_gt(z, float64(-2.147483649e+09)) == 0 {
		goto J
	}
	if base.F64_lt(z, float64(2.147483648e+09)) == 0 {
		goto J
	}
	aR = base.I32_trunc_sat_f64_s(z)
	goto I
aZ:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bS&8 != 0 {
		goto bh
	}
	if aE < 1 {
		goto c
	}
	G = w
bi:
	aF = c + G
	en = *(*int32)(unsafe.Add(a, uint32(aF)))
	if en != l3 {
		goto bj
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aF+4)))
	if bT == n {
		x = G
		goto i
	}
	c4 = int64(*(*uint8)(unsafe.Add(a, uint32(aF+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_s(bT)
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c4
	gl = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gm
	eo = Fn3787(m, b+192, b+176)
	a = m.M
	if eo != 0 {
		x = G
		goto i
	}
bj:
	bU = G + 20
	if bU < bP {
		G = bU
		goto bi
	}
	goto c
bh:
	if bS&32 == 0 {
		goto bk
	}
	aG = c + w
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+19)))
	aa = aH & 31
	bV = int32(1) << (uint(aH) % 32)
	if bV < 16 {
		ab = 0
		goto K
	}
	if 15 < uint32(aa) {
		goto bl
	}
	r = base.F64_convert_i32_u(int32(5) << (uint(aa) % 32))
bm:
	if base.F64_gt(r, float64(-2.147483649e+09)) == 0 {
		goto L
	}
	if base.F64_lt(r, float64(2.147483648e+09)) == 0 {
		goto L
	}
	ab = base.I32_trunc_sat_f64_s(r)
K:
	aI = int32(int64(aG) + int64(int32(20)<<(uint(aH)%32)))
	if ab == 0 {
		goto bn
	}
	base.MemoryFill(m, aI, int32(0), ab)
bn:
	if aD < 1 {
		goto bo
	}
	ac = 0
bp:
	ep = *(*int32)(unsafe.Add(a, uint32(aG+ac*20)))
	bY = ep
bq:
	H = bY & int32(int64(int32(2)<<(uint(aa)%32))+int64(int32(-1)))
	if bV < 32769 {
		goto br
	}
	bZ = 2
	b0 = aI + int32(uint32(H)>>(uint(bZ)%32))*20 + H<<(uint(bZ)%32)&12
	eq = *(*int32)(unsafe.Add(a, uint32(b0)))
	if eq != 0 {
		goto M
	}
	b1 = ac + 1
	*(*int32)(unsafe.Add(a, uint32(b0))) = b1
	aJ = b1
bs:
	if aJ != aD {
		ac = aJ
		goto bp
	}
bo:
	es = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	et = es & 223
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(et)
bk:
	b4 = c + w
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+19)))
	b5 = int32(int64(b4) + int64(int32(20)<<(uint(aK)%32)))
	b6 = l3
bt:
	I = b6 & int32(int64(int32(2)<<(uint(aK)%32))+int64(int32(-1)))
	if int32(1)<<(uint(aK)%32) < 32769 {
		goto bu
	}
	b7 = 2
	eu = *(*int32)(unsafe.Add(a, uint32(b5+int32(uint32(I)>>(uint(b7)%32))*20+I<<(uint(b7)%32)&12)))
	aL = eu
bv:
	if aL == 0 {
		goto c
	}
	aM = w + -20 + aL*20
	aN = c + aM
	ew = *(*int32)(unsafe.Add(a, uint32(aN)))
	if ew != l3 {
		goto bw
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if b8 == n {
		x = aM
		goto i
	}
	c5 = int64(*(*uint8)(unsafe.Add(a, uint32(aN)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_s(b8)
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c5
	gn = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gp
	ex = Fn3787(m, b+224, b+208)
	a = m.M
	if ex != 0 {
		x = aM
		goto i
	}
bw:
	b6 = I + 1
	goto bt
L:
	if base.F64_lt(r, float64(0)) != 0 {
		goto bx
	}
	bW = 2147483647
by:
	if base.F64_ne(r, r) != 0 {
		goto bz
	}
	bX = bW
bA:
	ab = bX
	goto K
bl:
	r = base.F64_convert_i32_s(int32(10) << (uint(aa) % 32))
	goto bm
bx:
	bW = -2147483648
	goto by
bz:
	bX = 0
	goto bA
bB:
	b3 = ac + 1
	*(*uint16)(unsafe.Add(a, uint32(b2))) = uint16(b3)
	aJ = b3
	goto bs
M:
	bY = H + 1
	goto bq
br:
	b2 = aI + H>>3*20 + H<<1&14
	er = int32(*(*uint16)(unsafe.Add(a, uint32(b2))))
	if er == 0 {
		goto bB
	}
	goto M
bu:
	ev = int32(*(*uint16)(unsafe.Add(a, uint32(b5+I>>3*20+I<<1&14))))
	aL = ev
	goto bv
be:
	if Y == 1 {
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, _consts[31]))
	cc = Y * 24
	cd = cb + cc
	ce = c + cd
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ce)+6)))
	if 11 < uint32(ae) {
		goto bC
	}
	if ae == 0 {
		goto c
	}
	eE = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	aP = c + eE + 8
	aQ = 0
bD:
	eF = *(*int32)(unsafe.Add(a, uint32(aP)))
	if eF == l3 {
		goto bE
	}
	cf = aQ + 1
	if ae != cf {
		aP = aP + 12
		aQ = cf
		goto bD
	}
	goto c
N:
	eH = *(*int32)(unsafe.Add(a, uint32(c+ch+cc)+8))
	ci = c + eH + af*12
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	if cj == n {
		h = af
		e = c
		goto e
	}
	c6 = int64(*(*uint8)(unsafe.Add(a, uint32(ci+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_s(cj)
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c6
	gq = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gr
	eI = Fn3787(m, b+256, b+240)
	a = m.M
	if eI == 0 {
		goto c
	}
	h = af
	e = c
	goto e
bE:
	af = aQ + 1
	ch = cb
	goto N
bC:
	cg = Fn2050(m, cd, ae, l3)
	a = m.M
	if cg == 0 {
		goto c
	}
	eG = *(*int32)(unsafe.Add(a, _consts[31]))
	af = cg
	ch = eG
	goto N
ba:
	ck = -2147483648
	goto bb
bc:
	cl = 0
	goto bd
G:
	e6 = *(*float64)(unsafe.Add(a, uint32(b)+912))
	cn = c + base.I32_trunc_sat_f64_u(e6)
	gx = int64(*(*uint8)(unsafe.Add(a, uint32(cn)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gx
	eM = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_s(eM)
	goto H
a2:
	gv = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gw
	Fn1767(m, b+912, b+96)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	eL = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if eL == 7 {
		goto G
	}
	c8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c8
	goto H
a4:
	eP = Fn1830(m)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 7
	cD = base.F64_convert_i32_u(eP)
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = cD
	cp = co
	aU = cD
	c9 = 7
	goto a6
a5:
	gC = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gH
	Fn1766(m, l0, b+80, b+64, b+48)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	goto d
bF:
	eY = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	cw = e + eY
	cx = p << 3
	gQ = int64(*(*uint8)(unsafe.Add(a, uint32(cw+p+cx&-64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gQ
	fa = *(*float64)(unsafe.Add(a, uint32(cw+cx+p&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = fa
	goto d
ad:
	cE = *(*float64)(unsafe.Add(a, uint32(aS)+8))
	O = int64(*(*uint8)(unsafe.Add(a, uint32(aS)+17)))
	if O != 58 {
		goto bG
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = O
	dc = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dc
	Fn3784(m, b+912, b+128)
	a = m.M
	gO = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gP
	goto d
ac:
	eS = 0
	eT = *(*int32)(unsafe.Add(a, _consts[31]))
	eU = *(*int32)(unsafe.Add(a, uint32(e+eT+cq*24)+8))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(e+eU+p*12+16))))
	if eV&1 == eS {
		goto bF
	}
	eW = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ct = p<<3 + p&-8 + 8
	cu = eW
	goto ae
af:
	gK = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gN
	Fn2475(m, l0, b+160, b+144)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	goto d
bG:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*float64)(unsafe.Add(a, uint32(l0))) = cE
	goto d
}
func Fn2254(m *base.Module, l0 int32) {
	b := m.M
	var aP, a, G, aQ, aR, aS, e, H, I, z, r, aT, aU, aV, aW, o int32
	var aX, J, s, K, L, aY, aZ, a0, a1, t, a2, a3, a4, a5, a6, N int32
	var h, O, A, a7, a8, a9, P, ba, bb, bc, bd, be, bf, bg, bh, bi int32
	var u, bj, bk, bl, bm, bn, Q, i, R, B, bo, bp, bq, S, br, bs int32
	var bt, bu, bv, bw, C, bx, by, bz, bA, bB, bC, bD, bE, bF, T, bG int32
	var U, v, bH, bI, bJ, w, bK, bL, bM, V, bN, W, x, bO, bP, bQ int32
	var bR, bS, X, g, bT, Y, bU, bV int32
	var c, l, Z, aa, ab, n, ac, bW, bX, y, ad, ae, bY, bZ, b0, D int64
	var b1, b2, b3, b4, b5, j, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf int64
	var cg, ch, ci, cj, ck, cl, af, ag, cm, ah, cn, co, cp, ai, aj, cq int64
	var cr, ak, al, cs, ct, cu, cv, cw, am, cx, cy, an, cz, cA, cB, cC int64
	var cD, cE, ao, ap, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int64
	var k, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5 int64
	var c6, aq, ar, c7, as, c8, c9, da, at, au, av, aw, ax, db, dc, ay int64
	var az, dd, de, df, dg, dh, di, aA, aB, dj, dk, dl, dm, dn, do, dp int64
	var E, dq, dr, aC, ds, dt, aD, du, dv, dw, dx, dy, dz, dA, dB, aE int64
	var dC, dD, dE, dF, dG, dH, dI, aF, dJ, aG, dK, dL, dM, dN, dO, dP int64
	var dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5 int64
	var d6, d7, d8, d9, ea, eb, ec, ed, ee, aH, ef, eg, eh, ei, ej, ek int64
	var el, aI, aJ, em, en, eo, ep, eq, er, es, et, aK, eu, ev, ew, ex int64
	var ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN int64
	var eO, eP, eQ, eR, eS, eT, aL, eU, eV, eW int64
	var aM, f, eX, eY, F, eZ, e0, e1, d, e2, e3, e4, e5, aN, aO, e6 float64
	var e7, e8, e9, fa, p, fb, fc, fd, q, fe, ff, fg float64
	_, _ = a2, bj
	aP = m.G0
	a = aP - 5984
	m.G0 = a
	G = 33030144
	if uint32(G) <= uint32(a+1840) {
		goto k
	}
	aQ = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(aQ-(a+1840)) < 131073 {
		goto k
	}
	Fn1427(m, a+1840)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
k:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = c
	aS = 0
	e = *(*int32)(unsafe.Add(b, _consts[6]))
	H = int32(*(*uint8)(unsafe.Add(b, _consts[35])))
	I = int32(*(*uint16)(unsafe.Add(b, uint32(H<<1)+uint32(_consts[36]))))
	z = H * 12
	r = *(*int32)(unsafe.Add(b, uint32(z)+uint32(_consts[37])))
	aT = *(*int32)(unsafe.Add(b, uint32(z)+uint32(_consts[38])))
	if uint32(aT) <= uint32(r) {
		goto D
	}
	*(*int32)(unsafe.Add(b, uint32(z)+uint32(_consts[37]))) = r + I
	aU = *(*int32)(unsafe.Add(b, _consts[39]))
	aV = 72
	*(*uint8)(unsafe.Add(b, uint32(aU+int32(uint32(r)>>4)))) = uint8(aV)
	o = r
E:
	aX = 0
	J = *(*int32)(unsafe.Add(b, _consts[6]))
	s = J + o
	*(*int32)(unsafe.Add(b, uint32(s)+12)) = aX
	*(*int32)(unsafe.Add(b, uint32(s)+8)) = 4
	K = o + 16
	*(*int32)(unsafe.Add(b, uint32(s)+4)) = K
	*(*int32)(unsafe.Add(b, uint32(s))) = aS
	base.MemoryFill(m, J+K, int32(0), int32(32))
	L = e + o
	aY = 0
	*(*int32)(unsafe.Add(b, uint32(L))) = aY
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = l
	Z = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = Z
	aa = *(*int64)(unsafe.Add(b, _consts[59]))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = aa
	ab = *(*int64)(unsafe.Add(b, _consts[60]))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = l
	Fn2464(m, a+1824, a+1280, a+1264, a+1248)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = n
	ac = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = ac
	bW = *(*int64)(unsafe.Add(b, _consts[59]))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = bW
	bX = *(*int64)(unsafe.Add(b, _consts[60]))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = bX
	Fn2464(m, a+1792, a+1232, a+1216, a+1200)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = y
	ad = 4689989250827943936
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = y
	ae = 4690524987868577792
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = y
	Fn2240(m, a+1776, a+1184, a+1168)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	aM = base.F64_convert_i32_u(o)
	t = *(*int32)(unsafe.Add(b, uint32(a)+1784))
	a2 = base.B2i32(t != 72)
	f = float64(0)
F:
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1808)) = f
	if t != 72 {
		goto G
	}
	eX = *(*float64)(unsafe.Add(b, uint32(a)+1776))
	a3 = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(eX))))
	D = 1
	F = base.F64_convert_i32_u(a3)
H:
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = D
	*(*float64)(unsafe.Add(b, uint32(a)+3936)) = F
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	if b1 != 1 {
		goto l
	}
	if D != 1 {
		goto l
	}
	eZ = *(*float64)(unsafe.Add(b, uint32(a)+1808))
	if base.F64_lt(eZ, F) != 0 {
		goto m
	}
I:
	eO = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	fe = *(*float64)(unsafe.Add(b, uint32(a)+1824))
	X = 3
	Fn1511(m, a+3936, X)
	b = m.M
	eR = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(l0))) = eS
	ff = *(*float64)(unsafe.Add(b, uint32(l0)))
	g = e + base.I32_trunc_sat_f64_u(ff)
	*(*float64)(unsafe.Add(b, uint32(g)+32)) = fe
	bT = 72
	*(*uint8)(unsafe.Add(b, uint32(g)+16)) = uint8(bT)
	*(*float64)(unsafe.Add(b, uint32(g)+24)) = aM
	*(*uint8)(unsafe.Add(b, uint32(g)+17)) = uint8(eQ)
	fg = *(*float64)(unsafe.Add(b, uint32(a)+1760))
	*(*float64)(unsafe.Add(b, uint32(g)+40)) = fg
	eT = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*uint8)(unsafe.Add(b, uint32(g)+18)) = uint8(eT)
	*(*uint16)(unsafe.Add(b, uint32(g))) = uint16(X)
	Y = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[61])))
	if Y != 0 {
		goto J
	}
	bU = Fn3774(m, 401192)
	b = m.M
	aL = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = aL
	*(*float64)(unsafe.Add(b, uint32(a)+1296)) = base.F64_convert_i32_u(bU)
	eU = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = eU
	eV = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = eW
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = aL
	Fn2020(m, a+3936, a+1104, 1699712, a+1088)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
K:
	m.G0 = a + 5984
	return
a:
	return
D:
	aW = Fn3696(m, I, 72)
	b = m.M
	o = aW
	goto E
G:
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = bZ
	Fn2465(m, a+3936, a+1152)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	eY = *(*float64)(unsafe.Add(b, uint32(a)+3936))
	D = b0
	F = eY
	goto H
m:
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1760)) = f
	if t != 72 {
		goto L
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto n
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto n
	}
	h = base.I32_trunc_sat_f64_u(f)
M:
	if 2147483646 < uint32(h) {
		goto o
	}
	if base.F64_ne(f, base.F64_convert_i32_u(h)) != 0 {
		goto o
	}
	e0 = *(*float64)(unsafe.Add(b, uint32(a)+1776))
	O = base.I32_trunc_sat_f64_u(e0)
	A = e + O
	a7 = *(*int32)(unsafe.Add(b, uint32(A)))
	if uint32(a7) <= uint32(h) {
		goto c
	}
	a8 = *(*int32)(unsafe.Add(b, uint32(A)+8))
	if uint32(a8) <= uint32(h) {
		goto c
	}
	a9 = *(*int32)(unsafe.Add(b, uint32(A)+4))
	j = *(*int64)(unsafe.Add(b, uint32(e+a9+h<<3)))
	if j == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(j) {
		goto N
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3936)) = j
d:
	ag = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = ag
	cm = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = cm
	if base.I32_wrap_i64(ag) != 0 {
		goto O
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1472)) = base.F64_convert_i32_u(O)
	ah = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = ah
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = cn
	Fn2157(m, a+1744, a+976, h)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
O:
	co = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(l0))) = cp
e:
	ai = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = ai
	aj = 4690635213909262336
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = aj
	cq = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = cr
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = ai
	Fn2472(m, a+1728, a+960, a+944)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ak = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = ak
	al = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = al
	cs = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = ct
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = ak
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = cv
	Fn2467(m, a+1712, a+928, a+912, a+896)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	if cw != 1 {
		goto P
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = 1
	e1 = *(*float64)(unsafe.Add(b, uint32(a)+1728))
	*(*float64)(unsafe.Add(b, uint32(a)+1760)) = base.F64_add(e1, float64(1))
Q:
	cz = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = cC
	Fn2470(m, a+3936, a+848, a+832)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(l0))) = cE
	ao = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = ao
	ap = 4690020174592475136
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = ap
	cF = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	cG = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = cG
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = cF
	Fn2240(m, a+1696, a+816, a+800)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(a)+1704))
	d = float64(0)
b:
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1760)) = d
	bj = base.B2i32(u != 72)
	if u != 72 {
		goto R
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 1
	e2 = *(*float64)(unsafe.Add(b, uint32(a)+1696))
	bk = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(e2))))
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_convert_i32_u(bk)
S:
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	if cL != 1 {
		goto p
	}
	cM = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	if cM != 1 {
		goto p
	}
	e3 = *(*float64)(unsafe.Add(b, uint32(a)+1760))
	e4 = *(*float64)(unsafe.Add(b, uint32(l0)))
	if base.F64_lt(e3, e4) != 0 {
		goto q
	}
T:
	f = base.F64_add(f, float64(1))
	goto F
l:
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = b5
	a5 = Fn3800(m, a+1136, a+1120)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 != -1 {
		goto I
	}
	goto m
c:
	af = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+3936)) = af
	goto d
L:
	if t&-129 != 67 {
		goto U
	}
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = cd
	Fn1679(m, a+3936, a+1040, a+1024)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(l0))) = cf
	goto e
n:
	if base.F64_gt(f, float64(0)) != 0 {
		goto V
	}
	N = 0
W:
	h = N
	goto M
V:
	N = -1
	goto W
o:
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = b9
	Fn2471(m, l0, a+1008, a+992)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto e
N:
	if j&4398046511104 != 0 {
		P = a + 3936
		*(*int64)(unsafe.Add(b, uint32(P)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(P))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3936)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto d
U:
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = cj
	Fn2471(m, a+3936, a+1072, a+1056)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(l0))) = cl
	goto e
P:
	am = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = am
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = cy
	an = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = am
	Fn1974(m, a+1760, a+880, a+864)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto Q
X:
	Fn3694(m, 42, 363568)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Fn3694(m, 42, 363568)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = cI
	Fn2465(m, a+3936, a+784)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(l0))) = cK
	goto S
q:
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1744)) = d
	if u != 72 {
		goto Z
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto r
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto r
	}
	i = base.I32_trunc_sat_f64_u(d)
aa:
	if 2147483646 < uint32(i) {
		goto s
	}
	if base.F64_ne(d, base.F64_convert_i32_u(i)) != 0 {
		goto s
	}
	e5 = *(*float64)(unsafe.Add(b, uint32(a)+1696))
	R = base.I32_trunc_sat_f64_u(e5)
	B = e + R
	bo = *(*int32)(unsafe.Add(b, uint32(B)))
	if uint32(bo) <= uint32(i) {
		goto f
	}
	bp = *(*int32)(unsafe.Add(b, uint32(B)+8))
	if uint32(bp) <= uint32(i) {
		goto f
	}
	bq = *(*int32)(unsafe.Add(b, uint32(B)+4))
	k = *(*int64)(unsafe.Add(b, uint32(e+bq+i<<3)))
	if k == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(k) {
		goto ab
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3936)) = k
g:
	ar = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = ar
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = c7
	if base.I32_wrap_i64(ar) != 0 {
		goto ac
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1392)) = base.F64_convert_i32_u(R)
	as = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = as
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = c8
	Fn2157(m, a+1648, a+640, i)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
ac:
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = da
h:
	at = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = au
	av = 4689990350339571712
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = av
	aw = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = aw
	Fn2472(m, a+1632, a+624, a+608)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	if 1 < uint64(ax+-1) {
		goto ad
	}
	aN = *(*float64)(unsafe.Add(b, uint32(a)+1712))
	aO = float64(0)
	if base.F64_gt(aN, aO)|base.F64_lt(aN, aO) == 1 {
		goto t
	}
u:
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = 0
ae:
	dn = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = dp
	E = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = E
	if E == 1 {
		goto af
	}
	if base.I32_wrap_i64(E) == 1 {
		goto v
	}
ag:
	aC = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = aC
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = dt
	aD = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aC
	du = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = dv
	Fn2467(m, a+1600, a+512, a+496, a+480)
	b = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
ah:
	dw = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	if dw != 1 {
		goto w
	}
	dx = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	if dx != 1 {
		goto w
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = 1
	e8 = *(*float64)(unsafe.Add(b, uint32(a)+1664))
	e9 = *(*float64)(unsafe.Add(b, uint32(a)+1600))
	*(*float64)(unsafe.Add(b, uint32(a)+1616)) = base.F64_add(e8, e9)
ai:
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+3888)) = aM
	if uint32(G) <= uint32(a+3936) {
		goto x
	}
	bB = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(bB-(a+3936)) < 131073 {
		goto x
	}
	Fn1427(m, a+3936)
	b = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
x:
	bD = *(*int32)(unsafe.Add(b, uint32(L)))
	*(*float64)(unsafe.Add(b, uint32(a)+3920)) = base.F64_convert_i32_u(bD)
	aE = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = aE
	dC = *(*int64)(unsafe.Add(b, uint32(a)+3888))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+3896))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = dD
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aE
	dE = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = dG
	Fn2466(m, a+3904, a+432, a+416, a+400)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = dI
	Fn2370(m, a+3936, a+384)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = aF
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = dJ
	aG = int64(*(*uint32)(unsafe.Add(b, uint32(a)+1832)))
	if base.I32_wrap_i64(aF) != 1 {
		goto aj
	}
	T = base.I32_wrap_i64(aG)
	if T == 72 {
		goto ak
	}
	if T != 0 {
		goto al
	}
	Fn3694(m, 42, 363568)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = cQ
	bm = Fn3800(m, a+768, a+752)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm != -1 {
		goto T
	}
	goto q
f:
	aq = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+3936)) = aq
	goto g
Z:
	if u&-129 != 67 {
		goto am
	}
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = cY
	Fn1679(m, a+3936, a+704, a+688)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = c0
	goto h
r:
	if base.F64_gt(d, float64(0)) != 0 {
		goto an
	}
	Q = 0
ao:
	i = Q
	goto aa
an:
	Q = -1
	goto ao
s:
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = cU
	Fn2471(m, a+1664, a+672, a+656)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto h
ab:
	if k&4398046511104 != 0 {
		S = a + 3936
		*(*int64)(unsafe.Add(b, uint32(S)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(S))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3936)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto g
am:
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = c4
	Fn2471(m, a+3936, a+736, a+720)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = c6
	goto h
t:
	C = *(*int32)(unsafe.Add(b, uint32(a)+1720))
	if C < 6 {
		goto i
	}
	e6 = *(*float64)(unsafe.Add(b, uint32(a)+1712))
	if base.B2i32(C == 7)&base.B2i32(base.I32_trunc_sat_f64_u(e6) == 0) != 0 {
		goto i
	}
	if C|128 == 195 {
		goto i
	}
	ay = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = ay
	az = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = az
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = de
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = az
	Fn1765(m, a+3936, a+576, a+560)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = dg
ap:
	aA = 4690635351348215808
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = aA
	aB = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = aB
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = dk
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = aB
	Fn1710(m, a+3936, a+544, a+528)
	b = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = dm
	goto ae
ad:
	if ax == 0 {
		goto u
	}
	db = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = dc
	bw = Fn3680(m, a+592)
	b = m.M
	if bw == 0 {
		goto u
	}
	goto t
i:
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = di
	goto ap
v:
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = dr
	goto ah
af:
	e7 = *(*float64)(unsafe.Add(b, uint32(a)+1648))
	if base.F64_ne(e7, float64(-1)) != 0 {
		goto ag
	}
	goto v
w:
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = dB
	Fn1974(m, a+1616, a+464, a+448)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto ai
j:
	ee = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = ee
	aH = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = aH
	ef = *(*int64)(unsafe.Add(b, uint32(w)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(w)))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = eg
	if aH != 1 {
		goto aq
	}
	fb = *(*float64)(unsafe.Add(b, uint32(a)+1744))
	if base.F64_eq(fb, float64(-1)) != 0 {
		goto y
	}
aq:
	eh = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	if el != 1 {
		goto ar
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = 1
	fc = *(*float64)(unsafe.Add(b, uint32(a)+1632))
	*(*float64)(unsafe.Add(b, uint32(a)+1600)) = base.F64_add(fc, float64(1))
as:
	eq = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = es
	et = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = et
	Fn2470(m, a+1584, a+176, a+160)
	b = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aK = int64(*(*uint32)(unsafe.Add(b, uint32(a)+1672)))
	bM = *(*int32)(unsafe.Add(b, uint32(a)+1656))
	if bM != 1 {
		goto at
	}
	V = base.I32_wrap_i64(aK)
	if V == 72 {
		goto au
	}
	if V != 0 {
		goto av
	}
	Fn3694(m, 42, 363568)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	if aG == 0 {
		goto Y
	}
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = eb
	Fn1764(m, a+3936, a+368, a+352, a+336)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	ec = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = ed
	w = a + 1600
	goto j
al:
	dY = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = d3
	Fn1764(m, a+3936, a+256, a+240, a+224)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = d5
	w = a + 1648
	goto j
ak:
	fa = *(*float64)(unsafe.Add(b, uint32(a)+1824))
	p = *(*float64)(unsafe.Add(b, uint32(a)+1744))
	if base.F64_gt(p, float64(-1)) == 0 {
		goto z
	}
	if base.F64_lt(p, float64(4.294967296e+09)) == 0 {
		goto z
	}
	v = base.I32_trunc_sat_f64_u(p)
aw:
	if 2147483646 < uint32(v) {
		goto A
	}
	if base.F64_ne(p, base.F64_convert_i32_u(v)) != 0 {
		goto A
	}
	dK = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = dL
	Fn3771(m, base.I32_trunc_sat_f64_u(fa), v, a+272)
	b = m.M
	dM = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = dN
ax:
	dW = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = dX
	w = a + 1648
	goto j
z:
	if base.F64_gt(p, float64(0)) != 0 {
		goto ay
	}
	U = 0
az:
	v = U
	goto aw
ay:
	U = -1
	goto az
A:
	dO = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = dT
	Fn1764(m, a+3936, a+320, a+304, a+288)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = dV
	goto ax
y:
	d = base.F64_add(d, float64(1))
	goto b
ar:
	aI = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = aI
	aJ = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = aJ
	em = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = em
	en = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = en
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aJ
	Fn1974(m, a+3936, a+208, a+192)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	eo = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = ep
	goto as
at:
	if aK == 0 {
		goto X
	}
	eI = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = eM
	eN = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = eN
	Fn1764(m, a+3936, a+144, a+128, a+112)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto y
av:
	eC = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a))) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = eH
	Fn1764(m, a+3936, a+32, a+16, a)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	d = base.F64_add(d, float64(1))
	goto b
au:
	fd = *(*float64)(unsafe.Add(b, uint32(a)+1664))
	q = *(*float64)(unsafe.Add(b, uint32(a)+1648))
	if base.F64_gt(q, float64(-1)) == 0 {
		goto B
	}
	if base.F64_lt(q, float64(4.294967296e+09)) == 0 {
		goto B
	}
	x = base.I32_trunc_sat_f64_u(q)
aA:
	if 2147483646 < uint32(x) {
		goto C
	}
	if base.F64_ne(q, base.F64_convert_i32_u(x)) != 0 {
		goto C
	}
	eu = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ev
	Fn3771(m, base.I32_trunc_sat_f64_u(fd), x, a+48)
	b = m.M
	d = base.F64_add(d, float64(1))
	goto b
B:
	if base.F64_gt(q, float64(0)) != 0 {
		goto aB
	}
	W = 0
aC:
	x = W
	goto aA
aB:
	W = -1
	goto aC
C:
	ew = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = eB
	Fn1764(m, a+3936, a+96, a+80, a+64)
	b = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	d = base.F64_add(d, float64(1))
	goto b
J:
	*(*uint16)(unsafe.Add(b, uint32(g)+6)) = uint16(Y)
	goto K
}
func Fn2255(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ap, b, D, aq, ar, as, at, e, E, F, s, o, au, av, aw, ax int32
	var l, ay, G, p, H, I, az, aA, aB, aC, aD, aE, aF, aG, J, K int32
	var f, L, t, aH, aI, aJ, N, aK, aL, aM, aN, O, P, g, Q, u int32
	var aO, aP, aQ, R, aR, aS, aT, aU, S, T, aV, aW, U, V, h, W int32
	var v, aX, aY, aZ, X, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var c, a9, ba, bb, bc, bd, be, Y, Z, bf, bg, bh, bi, bj, bk, bl int64
	var bm, i, bn, w, aa, bo, bp, x, bq, br, bs, bt, bu, bv, bw, bx int64
	var by, bz, bA, bB, bC, bD, bE, bF, bG, j, bH, bI, y, ab, bJ, bK int64
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, q, ac, ad int64
	var bY, bZ, b0, b1, b2, b3, k, b4, z, ae, b5, b6, b7, b8, b9, ca int64
	var cb, cc, cd, ce, cf, cg, ch, ci, A, af, cj, ck, cl, cm, cn, co int64
	var cp int64
	var ag, d, cq, ah, ai, cr, cs, aj, ct, B, n, cu, cv, cw, ak, cx float64
	var r, al, am, an, cy, cz, ao, cA, C float64
	ap = m.G0
	b = ap - 4944
	m.G0 = b
	D = 33030144
	if uint32(D) <= uint32(b+784) {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aq-(b+784)) < 131073 {
		goto k
	}
	Fn1427(m, b+784)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
k:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	a9 = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a9
	ba = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	Fn2475(m, b+768, b+560, b+544)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = 0
	e = *(*int32)(unsafe.Add(a, _consts[6]))
	E = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[36]))))
	s = E * 12
	o = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[37])))
	au = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[38])))
	if uint32(au) <= uint32(o) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[37]))) = o + F
	av = *(*int32)(unsafe.Add(a, _consts[39]))
	aw = 72
	*(*uint8)(unsafe.Add(a, uint32(av+int32(uint32(o)>>4)))) = uint8(aw)
	l = o
x:
	ay = 0
	G = *(*int32)(unsafe.Add(a, _consts[6]))
	p = G + l
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 4
	H = l + 16
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(p))) = at
	base.MemoryFill(m, G+H, int32(0), int32(32))
	I = e + l
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 72
	ag = base.F64_convert_i32_u(l)
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = ag
	d = float64(0)
y:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bc
	Fn3806(m, b+736, b+528, 401160, 1714976)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if aA != 72 {
		goto z
	}
	cq = *(*float64)(unsafe.Add(a, uint32(b)+736))
	aB = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(cq))))
	ai = base.F64_convert_i32_u(aB)
A:
	if base.F64_lt(d, ai) != 0 {
		goto l
	}
B:
	co = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cp
	Fn2325(m, l0, b+464)
	a = m.M
	a8 = m.ExcPending
	if a8 == 0 {
		m.G0 = b + 4944
		return
	}
a:
	return
w:
	ax = Fn3696(m, F, 72)
	a = m.M
	l = ax
	goto x
l:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bk
	Fn3806(m, b+720, b+448, 370832, 1715048)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bm
	Fn3806(m, b+704, b+432, 401160, 1715120)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = d
	J = *(*int32)(unsafe.Add(a, uint32(b)+712))
	if J != 72 {
		goto C
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto m
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto m
	}
	f = base.I32_trunc_sat_f64_u(d)
D:
	if 2147483646 < uint32(f) {
		goto n
	}
	if base.F64_ne(d, base.F64_convert_i32_u(f)) != 0 {
		goto n
	}
	cr = *(*float64)(unsafe.Add(a, uint32(b)+704))
	L = base.I32_trunc_sat_f64_u(cr)
	t = e + L
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(aH) <= uint32(f) {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(aI) <= uint32(f) {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	i = *(*int64)(unsafe.Add(a, uint32(e+aJ+f<<3)))
	if i == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(i) {
		goto E
	}
	B = base.F64_reinterpret_i64(i)
	x = 1
o:
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = B
h:
	O = *(*int32)(unsafe.Add(a, uint32(b)+728))
	if O != 72 {
		goto F
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if bG != 1 {
		goto i
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.F64_gt(n, float64(-1)) == 0 {
		goto p
	}
	if base.F64_lt(n, float64(4.294967296e+09)) == 0 {
		goto p
	}
	g = base.I32_trunc_sat_f64_u(n)
G:
	if 2147483646 < uint32(g) {
		goto q
	}
	if base.F64_ne(n, base.F64_convert_i32_u(g)) != 0 {
		goto q
	}
	cu = *(*float64)(unsafe.Add(a, uint32(b)+720))
	Q = base.I32_trunc_sat_f64_u(cu)
	u = e + Q
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(aO) <= uint32(g) {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(aP) <= uint32(g) {
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	j = *(*int64)(unsafe.Add(a, uint32(e+aQ+g<<3)))
	if j == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(j) {
		goto H
	}
	bH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cv = *(*float64)(unsafe.Add(a, uint32(l1)))
	am = base.F64_reinterpret_i64(j)
	ad = bH
	an = cv
I:
	if ad != 1 {
		goto b
	}
	if base.F64_eq(am, an) != 0 {
		goto j
	}
b:
	d = base.F64_add(d, float64(1))
	goto y
J:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bi
	aD = Fn3800(m, b+496, b+480)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != -1 {
		goto B
	}
	goto l
z:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = be
	Fn2465(m, b+2896, b+512)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = ah
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = Z
	if Y != Z {
		goto J
	}
	ai = ah
	goto A
C:
	if J&-129 != 67 {
		goto K
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bx
	Fn1679(m, b+2896, b+384, b+368)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bz
	goto h
m:
	if base.F64_gt(d, float64(0)) != 0 {
		goto L
	}
	K = 0
M:
	f = K
	goto D
L:
	K = -1
	goto M
n:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bt
	Fn2471(m, b+672, b+352, b+336)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto h
d:
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(L)
	aa = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aa
	bo = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bo
	Fn2157(m, b+2896, b+320, f)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	ct = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	B = ct
	x = bp
	goto o
E:
	if i&4398046511104 == 0 {
		goto N
	}
	N = b + 2896
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(N))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	cs = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	aj = cs
	w = bn
O:
	if base.I32_wrap_i64(w) != 0 {
		B = aj
		x = w
		goto o
	}
	goto d
N:
	aj = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	w = int64(uint64(i)>>43) & 255
	goto O
K:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bD
	Fn2471(m, b+2896, b+416, b+400)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bF
	goto h
j:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b3
	Fn3806(m, b+656, b+160, 401160, 1715192)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = d
	U = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if U != 72 {
		goto P
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto r
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto r
	}
	h = base.I32_trunc_sat_f64_u(d)
Q:
	if 2147483646 < uint32(h) {
		goto s
	}
	if base.F64_ne(d, base.F64_convert_i32_u(h)) != 0 {
		goto s
	}
	cy = *(*float64)(unsafe.Add(a, uint32(b)+656))
	W = base.I32_trunc_sat_f64_u(cy)
	v = e + W
	aX = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(aX) <= uint32(h) {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(aY) <= uint32(h) {
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	k = *(*int64)(unsafe.Add(a, uint32(e+aZ+h<<3)))
	if k == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(k) {
		goto R
	}
	C = base.F64_reinterpret_i64(k)
	A = 1
t:
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = C
	if uint32(D) <= uint32(b+2896) {
		goto u
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a4-(b+2896)) < 131073 {
		goto u
	}
	Fn1427(m, b+2896)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
u:
	a6 = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = base.F64_convert_i32_u(a6)
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = af
	cj = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	cl = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b))) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cn
	Fn2466(m, b+2864, b+32, b+16, b)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
S:
	S = base.I32_wrap_i64(ac)
	T = base.I32_wrap_i64(q)
	if T&-129 != 67 {
		goto T
	}
	if S&-129 == 67 {
		goto U
	}
T:
	if T != S {
		goto b
	}
	if base.I32_trunc_sat_f64_u(r) == base.I32_trunc_sat_f64_u(al) {
		goto j
	}
	goto b
v:
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = q
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	al = *(*float64)(unsafe.Add(a, uint32(l1)))
	if q != 1 {
		goto S
	}
	am = r
	ad = ac
	an = al
	goto I
g:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	cx = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	r = cx
	q = bX
	goto v
i:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bW
	Fn2471(m, b+2896, b+272, b+256)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto g
F:
	if O&-129 != 67 {
		goto i
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if bO != 1 {
		goto i
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bS
	Fn1679(m, b+2896, b+304, b+288)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto g
p:
	if base.F64_gt(n, float64(0)) != 0 {
		goto V
	}
	P = 0
W:
	g = P
	goto G
V:
	P = -1
	goto W
q:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bN
	Fn2471(m, b+2896, b+240, b+224)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto g
e:
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(Q)
	ab = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ab
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bJ
	Fn2157(m, b+2896, b+208, g)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto g
H:
	if j&4398046511104 == 0 {
		goto X
	}
	R = b + 2896
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(R))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	cw = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	ak = cw
	y = bI
Y:
	if base.I32_wrap_i64(y) != 0 {
		r = ak
		q = y
		goto v
	}
	goto e
X:
	ak = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	y = int64(uint64(j)>>43) & 255
	goto Y
U:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b1
	aV = Fn3787(m, b+192, b+176)
	a = m.M
	if aV == 0 {
		goto b
	}
	goto j
c:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	cA = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	C = cA
	A = ci
	goto t
P:
	if U&-129 != 67 {
		goto Z
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cd
	Fn1679(m, b+2896, b+112, b+96)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto c
r:
	if base.F64_gt(d, float64(0)) != 0 {
		goto aa
	}
	V = 0
ab:
	h = V
	goto Q
aa:
	V = -1
	goto ab
s:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b9
	Fn2471(m, b+2896, b+80, b+64)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto c
f:
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(W)
	ae = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b5
	Fn2157(m, b+2896, b+48, h)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto c
R:
	if k&4398046511104 == 0 {
		goto ac
	}
	X = b + 2896
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(X))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	cz = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	ao = cz
	z = b4
ad:
	if base.I32_wrap_i64(z) != 0 {
		C = ao
		A = z
		goto t
	}
	goto f
ac:
	ao = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	z = int64(uint64(k)>>43) & 255
	goto ad
Z:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ch
	Fn2471(m, b+2896, b+144, b+128)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto c
	goto c
}
