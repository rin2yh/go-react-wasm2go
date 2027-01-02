package p157

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p156"
	"unsafe"
)

func Fn117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bD, b, bE, bF, e, c, bG, bH, an, bI, F, bJ, G, bK, bL, bM int32
	var bN, bO, n, o, ao, bP, bQ, bR, p, ap, bS, bT, bU, bV, bW, q int32
	var r, aq, bX, bY, bZ, s, ar, b0, b1, b2, b3, b4, t, u, as, b5 int32
	var b6, b7, v, at, b8, b9, ca, cb, cc, w, x, au, cd, ce, cf, y int32
	var av, cg, ch, ci, cj, ck, z, A, aw, cl, cm, cn, B, ax, g, C int32
	var co, f, ay, cp, cq, cr, cs, az, ct, cu, cv, cw, cx, cy, cz, D int32
	var E, aA, aB, cA, cB, cC, cD, cE, cF, cG, cH, cI int32
	var d, aC, aD, H, aE, cJ, I, aF, aG, aH, cK, cL, cM, cN, aI, aJ int64
	var cO, cP, cQ, cR, aK, aL, aM, aN, aO, cS, cT, cU, cV, cW, cX, cY int64
	var cZ, aP, c0, c1, c2, c3, c4, c5, c6, aQ, aR, aS, aT, c7, c8, c9 int64
	var da, db, dc, h, dd, J, aU, aV, K, L, de, df, dg, dh, di, dj int64
	var dk, dl, aW, dm, dn, do, dp, dq, dr, ds, aX, aY, aZ, a0, dt, du int64
	var dv, dw, dx, dy, dz, dA, i, dB, N, a1, a2, O, P, dC, dD, dE int64
	var dF, dG, dH, dI, dJ, a3, dK, dL, dM, dN, dO, dP, dQ, a4, a5, Q int64
	var R, dR, dS, dT, dU, dV, dW, dX, dY, j, dZ, S, a6, a7, T, U int64
	var d0, d1, d2, d3, d4, d5, d6, d7, a8, d8, d9, ea, eb, ec, ed, ee int64
	var a9, ba, V, W, ef, eg, eh, ei, ej, ek, el, em, k, en, X, bb int64
	var bc, Y, Z, eo, ep, eq, er, es, et, eu, ev, bd, ew, ex, ey, ez int64
	var eA, eB, eC, be, bf, aa, ab, eD, eE, eF, eG, eH, eI, bg, eJ, eK int64
	var eL, eM, eN, bh, eO, eP, eQ, eR, eS, eT, bi, bj, eU, eV, bk, bl int64
	var bm, eW, ac, bn, bo, eX, eY, bp, bq, eZ, e0, e1, e2, e3, e4, e5 int64
	var e6, br, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk int64
	var fl, fm int64
	var fn, fo, bs, bt, ad, bu, fp, ae, fq, bv, bw, af, ag, bx, ah, ai float64
	var by, aj, ak, bz, al, am, bA, fr, fs, bB, bC, l, ft float64
	bD = m.G0
	b = bD - 3744
	m.G0 = b
	if 33030144 <= uint32(b+1696) {
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bE-(b+1696)) < 131073 {
		goto c
	}
	Fn8678(m, b+1696)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = d
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if base.I32_wrap_i64(aC) != 0 {
		H = aC
		goto s
	}
	Fn9120(m, b+1504, 2)
	a = m.M
	fn = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aD
	*(*float64)(unsafe.Add(a, uint32(l3))) = fn
	H = aD
s:
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	c = e + l1
	fo = *(*float64)(unsafe.Add(a, uint32(c)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = fo
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(c)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aE
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cJ
	Fn9067(m, b+1504, b+1344)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = I
	bs = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = bs
	bt = base.F64_convert_i32_u(l1)
	if base.I32_wrap_i64(I) != 4 {
		goto t
	}
	aF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aF
	aG = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aF
	Fn9085(m, b+1648, b+1328)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
u:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cN
	Fn9558(m, b+1632, b+1312, b+1296)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bu = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	F = *(*int32)(unsafe.Add(a, uint32(b)+1640))
	*(*uint8)(unsafe.Add(a, uint32(c)+192)) = uint8(F)
	*(*float64)(unsafe.Add(a, uint32(c)+184)) = bu
	if uint32(F) < 3 {
		ae = bu
		G = F
		goto d
	}
	Fn10056(m, l1)
	a = m.M
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+192)))
	fp = *(*float64)(unsafe.Add(a, uint32(c)+184))
	ae = fp
	G = bJ
d:
	fq = *(*float64)(unsafe.Add(a, uint32(c)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = fq
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(c)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = bt
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = ae
	aJ = base.I64_extend_i32_u(G) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aI
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cP
	Fn9901(m, b+1504, b+1280, b+1264, b+1248)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(c)+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = aK
	bv = *(*float64)(unsafe.Add(a, uint32(c)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = bv
	if aK != 72 {
		goto v
	}
	bL = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(bv))+12))
	if bL == 0 {
		goto w
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aL
	Fn10157(m, b+1616, b+1168, 111680, 2978952)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aN
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cV
	Fn9870(m, b+1504, b+1152, b+1136, b+1120)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = cX
x:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = c6
y:
	bw = *(*float64)(unsafe.Add(a, uint32(c)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = bw
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+224)))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = base.I64_extend_i32_u(p)
	if p == 0 {
		goto e
	}
	ap = base.I32_trunc_sat_f64_u(bw)
	if p != 7 {
		goto z
	}
	if ap == 0 {
		goto e
	}
z:
	db = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dc
	Fn10157(m, b+1504, b+1056, 246176, 2979024)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = h
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = dd
	if h == 0 {
		goto A
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	if h != 7 {
		ag = af
		J = h
		goto f
	}
	if base.I32_trunc_sat_f64_u(af) != 0 {
		ag = af
		J = h
		goto f
	}
A:
	ag = float64(-1)
	J = 1
f:
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = ag
	if p != 72 {
		goto B
	}
	bT = *(*int32)(unsafe.Add(a, uint32(e+ap)+12))
	if bT == 0 {
		goto C
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aU
	Fn10157(m, b+1504, b+976, 111680, 2979096)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = K
	de = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dh
	Fn9870(m, b+1504, b+960, b+944, b+928)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = dj
D:
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ds
E:
	bx = *(*float64)(unsafe.Add(a, uint32(c)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = bx
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = base.I64_extend_i32_u(s)
	if s == 0 {
		goto g
	}
	ar = base.I32_trunc_sat_f64_u(bx)
	if s != 7 {
		goto F
	}
	if ar == 0 {
		goto g
	}
F:
	dz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dA
	Fn10157(m, b+1504, b+864, 246088, 2979168)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = i
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = dB
	if i == 0 {
		goto G
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	if i != 7 {
		ai = ah
		N = i
		goto h
	}
	if base.I32_trunc_sat_f64_u(ah) != 0 {
		ai = ah
		N = i
		goto h
	}
G:
	ai = float64(0)
	N = 2
h:
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = ai
	if s != 72 {
		goto H
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(e+ar)+12))
	if b1 == 0 {
		goto I
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = a1
	Fn10157(m, b+1504, b+784, 111680, 2979240)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = O
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dF
	Fn9870(m, b+1504, b+768, b+752, b+736)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = dH
J:
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dQ
K:
	by = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = by
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = base.I64_extend_i32_u(v)
	if v == 0 {
		goto i
	}
	at = base.I32_trunc_sat_f64_u(by)
	if v != 7 {
		goto L
	}
	if at == 0 {
		goto i
	}
L:
	dX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dY
	Fn10157(m, b+1504, b+672, 246104, 2979312)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = j
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = dZ
	if j == 0 {
		goto M
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	if j != 7 {
		ak = aj
		S = j
		goto j
	}
	if base.I32_trunc_sat_f64_u(aj) != 0 {
		ak = aj
		S = j
		goto j
	}
M:
	ak = float64(0)
	S = 2
j:
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = ak
	if v != 72 {
		goto N
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(e+at)+12))
	if b9 == 0 {
		goto O
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a6
	Fn10157(m, b+1504, b+592, 111680, 2979384)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = T
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d3
	Fn9870(m, b+1504, b+576, b+560, b+544)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = d5
P:
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ee
Q:
	bz = *(*float64)(unsafe.Add(a, uint32(c)+264))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = bz
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = base.I64_extend_i32_u(y)
	if y == 0 {
		goto k
	}
	av = base.I32_trunc_sat_f64_u(bz)
	if y != 7 {
		goto R
	}
	if av == 0 {
		goto k
	}
R:
	el = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = em
	Fn10157(m, b+1504, b+480, 142880, 2979456)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = k
	en = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = en
	if k == 0 {
		goto S
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	if k != 7 {
		am = al
		X = k
		goto l
	}
	if base.I32_trunc_sat_f64_u(al) != 0 {
		am = al
		X = k
		goto l
	}
S:
	am = float64(0)
	X = 2
l:
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = X
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = am
	if y != 72 {
		goto T
	}
	ch = *(*int32)(unsafe.Add(a, uint32(e+av)+12))
	if ch == 0 {
		goto U
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bb
	Fn10157(m, b+1504, b+400, 111680, 2979528)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Y
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = er
	Fn9870(m, b+1504, b+384, b+368, b+352)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = et
V:
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = eC
W:
	bA = *(*float64)(unsafe.Add(a, uint32(c)+280))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = bA
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+288)))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = base.I64_extend_i32_u(B)
	if B == 0 {
		goto m
	}
	ax = base.I32_trunc_sat_f64_u(bA)
	if B != 7 {
		goto X
	}
	if ax == 0 {
		goto m
	}
X:
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = bt
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(c)+304)))
	fr = *(*float64)(unsafe.Add(a, uint32(c)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bg
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eJ
	g = b + 1392
	C = b + 288
	co = m.G0
	f = co - 48
	m.G0 = f
	ay = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if ay == 6 {
		goto Y
	}
	if ay != 33 {
		goto Z
	}
	eK = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = eL
	Fn8721(m, f+32, f+16)
	a = m.M
	eM = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f))) = eN
	Fn8779(m, g, f)
	a = m.M
n:
	m.G0 = f + 48
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	if 1 < uint64(bh+-1) {
		goto aa
	}
	bB = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	bC = float64(0)
	if base.F64_gt(bB, bC)|base.F64_lt(bB, bC) == 1 {
		goto o
	}
p:
	Fn10017(m, 42, 243456)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
t:
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = 4607182418800017408
	aH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aH
	if I != aH {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = 1
	ad = base.F64_add(bs, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = ad
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+192)) = uint8(an)
	*(*float64)(unsafe.Add(a, uint32(c)+184)) = ad
	ae = ad
	G = an
	goto d
v:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aQ
	Fn10157(m, b+1584, b+1232, 111680, 6197352)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aT
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = da
	Fn9870(m, b+1664, b+1216, b+1200, b+1184)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto y
w:
	bO = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	n = Fn10049(m, bO, 72)
	a = m.M
	o = e + n
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = n + 16
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	cY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cZ
	Fn10109(m, n, ao, b+1104)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(n)
	aP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aP
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c2
	Fn9301(m, b+1504, b+1088, b+1072)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = c4
	goto x
m:
	Fn10017(m, 42, 97192)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn10017(m, 42, 97192)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn10017(m, 42, 97192)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10017(m, 42, 97192)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 97192)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aX
	Fn10157(m, b+1552, b+1040, 111680, 6197424)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aZ
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dw
	Fn9870(m, b+1504, b+1024, b+1008, b+992)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dy
	goto E
C:
	bW = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	q = Fn10049(m, bW, 72)
	a = m.M
	r = e + q
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = q + 16
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dl
	Fn10109(m, q, aq, b+912)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = base.F64_convert_i32_u(q)
	aW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aW
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = do
	Fn9301(m, b+1504, b+896, b+880)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = dq
	goto D
H:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = a4
	Fn10157(m, b+1504, b+848, 111680, 6197496)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = Q
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dU
	Fn9870(m, b+1504, b+832, b+816, b+800)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dW
	goto K
I:
	b4 = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	t = Fn10049(m, b4, 72)
	a = m.M
	u = e + t
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = t + 16
	as = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = as
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dJ
	Fn10109(m, t, as, b+720)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(t)
	a3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a3
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dM
	Fn9301(m, b+1504, b+704, b+688)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = dO
	goto J
N:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a9
	Fn10157(m, b+1504, b+656, 111680, 6197568)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = V
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ei
	Fn9870(m, b+1504, b+640, b+624, b+608)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ek
	goto Q
O:
	cc = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	w = Fn10049(m, cc, 72)
	a = m.M
	x = e + w
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = w + 16
	au = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = au
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d7
	Fn10109(m, w, au, b+528)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_u(w)
	a8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a8
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ea
	Fn9301(m, b+1504, b+512, b+496)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ec
	goto P
T:
	be = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = be
	Fn10157(m, b+1504, b+464, 111680, 6197640)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aa
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eG
	Fn9870(m, b+1504, b+448, b+432, b+416)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = eI
	goto W
U:
	ck = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	z = Fn10049(m, ck, 72)
	a = m.M
	A = e + z
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = z + 16
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = aw
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ev
	Fn10109(m, z, aw, b+336)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(z)
	bd = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bd
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ey
	Fn9301(m, b+1504, b+320, b+304)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = eA
	goto V
Y:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	cp = *(*int32)(unsafe.Add(a, _consts[0]))
	fs = *(*float64)(unsafe.Add(a, uint32(C)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+base.I32_trunc_sat_f64_u(fs))))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+uint32(_consts[3]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(cr)>>4) & 1)
	goto n
Z:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto n
o:
	az = b + 1504
	Fn9120(m, az, 16)
	a = m.M
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eT
	Fn10157(m, az, b+256, 376, 2979600)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = bj
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bi
	Fn9306(m, b+1504, b+240, b+224)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = -536561674354320
	l = *(*float64)(unsafe.Add(a, uint32(l3)))
	bk = H + -1
	if 3 < uint64(bk) {
		goto b
	}
	switch base.I32_wrap_i64(bk) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto ab
	}
	bl = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(bl) {
		goto ac
	}
	bm = bl
ad:
	ac = bm
q:
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ac
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bo
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eY
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bo
	Fn9895(m, b+1600, b+208, b+192, b+176, 2, b+1376)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if B != 72 {
		goto ae
	}
	cw = *(*int32)(unsafe.Add(a, uint32(e+ax)+12))
	if cw == 0 {
		goto af
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bp
	Fn10157(m, b+1536, b+96, 111680, 2979672)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e4
	Fn9870(m, b+1568, b+80, b+64, b+48)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
r:
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = fb
ag:
	fm = int64(*(*uint8)(unsafe.Add(a, uint32(c)+192)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fm
	ft = *(*float64)(unsafe.Add(a, uint32(c)+184))
	*(*float64)(unsafe.Add(a, uint32(l0))) = ft
	m.G0 = b + 3744
	return
aa:
	if bh == 0 {
		goto p
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eP
	cs = Fn10003(m, b+272)
	a = m.M
	if cs == 0 {
		goto p
	}
	goto o
b:
	ac = H<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto q
ab:
	if base.F64_ge(l, float64(0)) == 0 {
		goto ah
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto b
	}
ah:
	eW = Fn9997(m, l)
	a = m.M
	ac = eW
	goto q
ac:
	bm = 9221120237041090560
	goto ad
ae:
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fd
	Fn10157(m, b+1520, b+160, 111680, 6197712)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fj
	Fn9870(m, b+1504, b+144, b+128, b+112)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = fl
	goto ag
af:
	cz = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	D = Fn10049(m, cz, 72)
	a = m.M
	E = e + D
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 2
	aA = 16
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = D + aA
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = aB
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e6
	Fn10109(m, D, aB, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_u(D)
	br = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = br
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b))) = e9
	Fn9301(m, b+1568, b+aA, b)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto r
	goto r
}
func Fn696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bK, b, bL, bM, S, c, g, bN, h, E, bO, T, U, V, bP, bQ int32
	var bR, bS, bT, f, e, bU, bV, bW, W, bX, bY, bZ, X, b0, b1, b2 int32
	var Y, b3, b4, b5, Z, b6, b7, b8, aa, b9, ab, i, ca, j, F, cb int32
	var ac, ad, ae, cc, cd, af, ce, ag, ah, k, cf, l, G, cg, ai, aj int32
	var ak, ch, ci, al, n, cj, o, H, ck, am, an, ao, cl, cm, cn, co int32
	var ap, p, cp, q, I, cq, aq, ar, as, cr, cs, ct, cu, cv, cw, cx int32
	var cy, at, r, cz, s, J, cA, au, av, aw, cB, cC, cD, cE, cF, ax int32
	var t, cG, u, K, cH, ay, az, aA, cI, cJ, cK, cL, cM, aB, v, cN int32
	var w, L, cO, aC, aD, aE, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY int32
	var aF, x, cZ, y, N, c0, aG, aH, aI, c1, c2, c3, aJ, z, c4, A int32
	var O, c5, aK, aL, aM, c6, c7, c8, c9, da, aN, B, db, C, P, dc int32
	var aO, aP, aQ, dd, de, df, D, dg, dh, aR, di, dj, dk int32
	var d, dl, dm, dn, do, dp, dq, Q, R, dr, ds, dt, du, dv, dw, aS int64
	var dx, dy, dz, dA, dB, dC, aT, aU, dD, dE, aV, aW, dF, dG, aX, aY int64
	var dH, dI, aZ, a0, dJ, dK, a1, a2, dL, dM, a3, a4, dN, dO, dP, dQ int64
	var a5, a6, dR, dS, a7, dT, dU, a8, a9, dV, dW, dX, dY, dZ, d0, d1 int64
	var d2, d3, d4, d5, d6, d7, d8, ba, d9, ea, eb, ec, ed, ee, ef, eg int64
	var eh, ei, bb, bc, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu int64
	var ev, ew, bd, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ int64
	var eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, be, bf, bg int64
	var bh, eX, eY, bi, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, bj, bk int64
	var bl, bm, bn, bo, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk int64
	var fl, fm, bp, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, bq, br, fx int64
	var fy, fz, fA, fB, fC, fD, fE, fF, fG, bs, bt, bu, bv, fH, fI, bw int64
	var fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, bx, by, fT, fU, fV, fW int64
	var bz, fX, fY, fZ int64
	var f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, bA, bB, gc, gd float64
	var bC, bD, ge, gf, gg, gh, bE, bF, gi, gj, bG, bH, gk, gl, gm, gn float64
	var bI, bJ, gp, gq, gr float64
	bK = m.G0
	b = bK - 3632
	m.G0 = b
	if 33030144 <= uint32(b+1584) {
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bL-(b+1584)) < 131073 {
		goto g
	}
	Fn8678(m, b+1584)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
g:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = d
	dl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = d
	S = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	f0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	dn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dn == 7 {
		goto B
	}
	g = S
C:
	if g == 0 {
		h = S
		goto D
	}
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = bN
D:
	if h == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[4])))
	if int32(uint32(E)>>16) != h {
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	T = c + bO
	U = E & 65535
	V = U << 3
	do = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = do
	f1 = *(*float64)(unsafe.Add(a, uint32(T+V+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = f1
E:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = R
	dr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dw
	Fn9876(m, b+1424, b+1200, b+1184, b+1168, b+1152)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aS == 0 {
		goto i
	}
	if aS != 7 {
		goto F
	}
	f2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(f2) == 0 {
		goto i
	}
F:
	dx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dy
	Fn10157(m, l0, b+1136, 594632, 6134712)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dC
	Fn10157(m, b+1568, b+1120, 3152, 6134784)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aT
	Fn10157(m, b+1424, b+1104, 139696, 6134856)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dE
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f|128 != 195 {
		goto b
	}
	f3 = *(*float64)(unsafe.Add(a, uint32(l0)))
	e = c + base.I32_trunc_sat_f64_u(f3)
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	switch bU + -9 {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	default:
	case 4:
		goto J
	case 6:
		goto K
	case 7:
		goto L
	}
b:
	Fn9120(m, b+1424, 2)
	a = m.M
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fW
	gr = *(*float64)(unsafe.Add(a, uint32(l0)))
	D = c + base.I32_trunc_sat_f64_u(gr)
	dg = 195
	*(*uint8)(unsafe.Add(a, uint32(D)+16)) = uint8(dg)
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = 4695741345908654080
	dh = 1
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(dh)
	aR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[5])))
	if aR != 0 {
		goto M
	}
	di = Fn10115(m, 897256)
	a = m.M
	bz = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bz
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(di)
	fX = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b))) = fZ
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bz
	Fn9394(m, b+1424, b+16, 2615424, b)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
N:
	m.G0 = b + 3632
	return
a:
	return
B:
	g = base.I32_trunc_sat_f64_u(f0)
	goto C
h:
	dp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dq
	Fn9162(m, b+1424, b+1216, 872064, 6134640)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto E
i:
	Fn10017(m, 42, 96968)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aJ = 0
	gm = *(*float64)(unsafe.Add(a, uint32(l1)))
	fz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if fz == 7 {
		goto O
	}
	z = aJ
P:
	if z == 0 {
		A = aJ
		goto Q
	}
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = c4
Q:
	if A == 0 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[6])))
	if int32(uint32(O)>>16) != A {
		goto k
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	aK = c + c5
	aL = O & 65535
	aM = aL << 3
	fA = int64(*(*uint8)(unsafe.Add(a, uint32(aK+aL+aM&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = fA
	gn = *(*float64)(unsafe.Add(a, uint32(aK+aM+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = gn
R:
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fG
	Fn10157(m, b+1424, b+880, 594416, 6136656)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bs
	Fn10157(m, b+1424, b+864, 183536, 6136728)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = bv
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = fI
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bu
	Fn9886(m, b+1248, b+848, b+832)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	if 1 < uint64(bw+-1) {
		goto S
	}
	bI = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	bJ = float64(0)
	if base.F64_gt(bI, bJ)|base.F64_lt(bI, bJ) == 1 {
		goto l
	}
	goto b
m:
	if ag == 0 {
		goto b
	}
	goto j
n:
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fg
	Fn10157(m, b+1552, b+1040, 594416, 6136296)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fi
	Fn10157(m, b+1504, b+1024, 183536, 6136368)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = fm
	Fn9886(m, b+1264, b+1008, b+992)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	if 1 < uint64(bp+-1) {
		goto T
	}
	bG = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	bH = float64(0)
	if base.F64_gt(bG, bH)|base.F64_lt(bG, bH) == 1 {
		goto o
	}
d:
	if a7 != 7 {
		goto j
	}
	goto m
p:
	fb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fc
	Fn9162(m, b+1424, b+1056, 897200, 6136224)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto n
q:
	en = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eq
	Fn10157(m, b+1552, b+688, 3152, 6135288)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = es
	Fn10157(m, b+1504, b+672, 183536, 6135360)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ew
	Fn9886(m, b+1296, b+656, b+640)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	if 1 < uint64(bd+-1) {
		goto U
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	bD = float64(0)
	if base.F64_gt(bC, bD)|base.F64_lt(bC, bD) == 1 {
		goto r
	}
e:
	ax = 0
	gg = *(*float64)(unsafe.Add(a, uint32(l1)))
	eP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if eP == 7 {
		goto V
	}
	t = ax
W:
	if t == 0 {
		u = ax
		goto X
	}
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = cG
X:
	if u == 0 {
		goto s
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[7])))
	if int32(uint32(K)>>16) != u {
		goto s
	}
	cH = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	ay = c + cH
	az = K & 65535
	aA = az << 3
	eQ = int64(*(*uint8)(unsafe.Add(a, uint32(ay+az+aA&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = eQ
	gh = *(*float64)(unsafe.Add(a, uint32(ay+aA+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = gh
Y:
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = eW
	Fn10157(m, b+1424, b+496, 3152, 6135792)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = be
	Fn10157(m, b+1424, b+480, 183536, 6135864)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = bh
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eY
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bg
	Fn9886(m, b+1280, b+464, b+448)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if 1 < uint64(bi+-1) {
		goto Z
	}
	bE = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	bF = float64(0)
	if base.F64_gt(bE, bF)|base.F64_lt(bE, bF) == 1 {
		goto t
	}
	goto b
u:
	el = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = em
	Fn9162(m, b+1424, b+704, 897200, 6135216)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto q
c:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+1544))
	if ci != 7 {
		goto aa
	}
	f9 = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	if base.I32_trunc_sat_f64_u(f9) == 0 {
		goto b
	}
aa:
	al = 0
	ga = *(*float64)(unsafe.Add(a, uint32(l1)))
	dX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dX == 7 {
		goto ab
	}
	n = al
ac:
	if n == 0 {
		o = al
		goto ad
	}
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = cj
ad:
	if o == 0 {
		goto v
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[8])))
	if int32(uint32(H)>>16) != o {
		goto v
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	am = c + ck
	an = H & 65535
	ao = an << 3
	dY = int64(*(*uint8)(unsafe.Add(a, uint32(am+an+ao&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dY
	gb = *(*float64)(unsafe.Add(a, uint32(am+ao+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = gb
ae:
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d4
	Fn10157(m, b+1552, b+144, 183536, 6135000)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d8
	Fn9887(m, b+1424, b+128, b+112)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(ba+-1) {
		goto af
	}
	bA = *(*float64)(unsafe.Add(a, uint32(l3)))
	bB = float64(0)
	if base.F64_gt(bA, bB)|base.F64_lt(bA, bB) != 1 {
		goto f
	}
	goto b
ag:
	a8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = a8
	a9 = 4693453537089159168
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = a9
	dV = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a8
	ch = Fn10130(m, b+256, b+240)
	a = m.M
	if ch == 0 {
		goto b
	}
	goto c
G:
	if f != 195 {
		goto ah
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	af = cc
ai:
	if af != 76 {
		goto b
	}
	a5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = a5
	a6 = 4693353069214171136
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = a6
	dR = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = a5
	ce = Fn10130(m, b+1088, b+1072)
	a = m.M
	if ce == 0 {
		goto b
	}
	f6 = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	ag = base.I32_trunc_sat_f64_u(f6)
	a7 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1544)))
	if a7 != 7 {
		goto aj
	}
	if ag == 0 {
		goto m
	}
aj:
	ah = 0
	f7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	dT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dT == 7 {
		goto ak
	}
	k = ah
al:
	if k == 0 {
		l = ah
		goto am
	}
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = cf
am:
	if l == 0 {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[9])))
	if int32(uint32(G)>>16) != l {
		goto p
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	ai = c + cg
	aj = G & 65535
	ak = aj << 3
	dU = int64(*(*uint8)(unsafe.Add(a, uint32(ai+aj+ak&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dU
	f8 = *(*float64)(unsafe.Add(a, uint32(ai+ak+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = f8
	goto n
H:
	if f != 195 {
		goto an
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	aa = b7
ao:
	if aa != 83 {
		goto b
	}
	a3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = a3
	a4 = 4693360284759228416
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = a4
	dN = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a3
	b9 = Fn10130(m, b+736, b+720)
	a = m.M
	if b9 == 0 {
		goto b
	}
	ab = 0
	f4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	dP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dP == 7 {
		goto ap
	}
	i = ab
aq:
	if i == 0 {
		j = ab
		goto ar
	}
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = ca
ar:
	if j == 0 {
		goto u
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[10])))
	if int32(uint32(F)>>16) != j {
		goto u
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	ac = c + cb
	ad = F & 65535
	ae = ad << 3
	dQ = int64(*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dQ
	f5 = *(*float64)(unsafe.Add(a, uint32(ac+ae+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = f5
	goto q
I:
	if f != 195 {
		goto as
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	Z = b4
at:
	if Z != 74 {
		goto b
	}
	a1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = a1
	a2 = 4693454636600786944
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = a2
	dL = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a1
	b6 = Fn10130(m, b+320, b+304)
	a = m.M
	if b6 != 0 {
		goto c
	}
	goto b
J:
	if f != 195 {
		goto au
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	Y = b1
av:
	switch Y&65535 + -74 {
	case 0:
		goto ag
	default:
		goto b
	case 4:
		goto aw
	}
L:
	if f != 195 {
		goto ax
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	X = bY
ay:
	if X != 79 {
		goto b
	}
	aX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aX
	aY = 4681739752523694080
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aY
	dH = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aX
	b0 = Fn10130(m, b+224, b+208)
	a = m.M
	if b0 != 0 {
		goto c
	}
	goto b
K:
	if f != 195 {
		goto az
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	W = bV
aA:
	if W != 65 {
		goto b
	}
	aV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aV
	aW = 4681450031209775104
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aW
	dF = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aV
	bX = Fn10130(m, b+192, b+176)
	a = m.M
	if bX != 0 {
		goto c
	}
	goto b
az:
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	W = bW
	goto aA
ax:
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	X = bZ
	goto ay
au:
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	Y = b2
	goto av
aw:
	aZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aZ
	a0 = 4681765591046946816
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = a0
	dJ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aZ
	b3 = Fn10130(m, b+288, b+272)
	a = m.M
	if b3 != 0 {
		goto c
	}
	goto b
as:
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	Z = b5
	goto at
an:
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	aa = b8
	goto ao
ap:
	i = base.I32_trunc_sat_f64_u(f4)
	goto aq
ah:
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	af = cd
	goto ai
ak:
	k = base.I32_trunc_sat_f64_u(f7)
	goto al
ab:
	n = base.I32_trunc_sat_f64_u(ga)
	goto ac
v:
	dZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d0
	Fn9162(m, b+1424, b+160, 897200, 6134928)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto ae
f:
	ap = 0
	gc = *(*float64)(unsafe.Add(a, uint32(l1)))
	eb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if eb == 7 {
		goto aB
	}
	p = ap
aC:
	if p == 0 {
		q = ap
		goto aD
	}
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = cp
aD:
	if q == 0 {
		goto w
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[11])))
	if int32(uint32(I)>>16) != q {
		goto w
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	aq = c + cq
	ar = I & 65535
	as = ar << 3
	ec = int64(*(*uint8)(unsafe.Add(a, uint32(aq+ar+as&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ec
	gd = *(*float64)(unsafe.Add(a, uint32(aq+as+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = gd
aE:
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ei
	Fn10157(m, b+1424, b+64, 183536, 6135144)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bc
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bb
	Fn9887(m, b+1424, b+48, b+32)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto b
af:
	if ba == 0 {
		goto f
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ea
	co = Fn10003(m, b+96)
	a = m.M
	if co != 0 {
		goto b
	}
	goto f
aB:
	p = base.I32_trunc_sat_f64_u(gc)
	goto aC
w:
	ed = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ee
	Fn9162(m, b+1424, b+80, 897232, 6135072)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto aE
r:
	at = 0
	ge = *(*float64)(unsafe.Add(a, uint32(l1)))
	ez = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ez == 7 {
		goto aF
	}
	r = at
aG:
	if r == 0 {
		s = at
		goto aH
	}
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = cz
aH:
	if s == 0 {
		goto x
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[12])))
	if int32(uint32(J)>>16) != s {
		goto x
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	au = c + cA
	av = J & 65535
	aw = av << 3
	eA = int64(*(*uint8)(unsafe.Add(a, uint32(au+av+aw&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = eA
	gf = *(*float64)(unsafe.Add(a, uint32(au+aw+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = gf
aI:
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eG
	Fn10157(m, b+1472, b+592, 594632, 6135504)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eI
	Fn10157(m, b+1456, b+576, 594416, 6135576)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eK
	Fn10157(m, b+1440, b+560, 183536, 6135648)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eO
	Fn9887(m, b+1424, b+544, b+528)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto e
U:
	if bd == 0 {
		goto e
	}
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ey
	cy = Fn10003(m, b+624)
	a = m.M
	if cy == 0 {
		goto e
	}
	goto r
aF:
	r = base.I32_trunc_sat_f64_u(ge)
	goto aG
x:
	eB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eC
	Fn9162(m, b+1424, b+608, 897200, 6135432)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto aI
V:
	t = base.I32_trunc_sat_f64_u(gg)
	goto W
s:
	eR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eS
	Fn9162(m, b+1424, b+512, 897232, 6135720)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto Y
t:
	aB = 0
	gi = *(*float64)(unsafe.Add(a, uint32(l1)))
	e1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if e1 == 7 {
		goto aJ
	}
	v = aB
aK:
	if v == 0 {
		w = aB
		goto aL
	}
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = cN
aL:
	if w == 0 {
		goto y
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[13])))
	if int32(uint32(L)>>16) != w {
		goto y
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	aC = c + cO
	aD = L & 65535
	aE = aD << 3
	e2 = int64(*(*uint8)(unsafe.Add(a, uint32(aC+aD+aE&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = e2
	gj = *(*float64)(unsafe.Add(a, uint32(aC+aE+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = gj
aM:
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e8
	Fn10157(m, b+1424, b+400, 594632, 6136008)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bj
	Fn10157(m, b+1424, b+384, 594416, 6136080)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bl
	Fn10157(m, b+1424, b+368, 183536, 6136152)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bo
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bn
	Fn9887(m, b+1424, b+352, b+336)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto b
Z:
	if bi == 0 {
		goto b
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e0
	cM = Fn10003(m, b+432)
	a = m.M
	if cM == 0 {
		goto b
	}
	goto t
aJ:
	v = base.I32_trunc_sat_f64_u(gi)
	goto aK
y:
	e3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e4
	Fn9162(m, b+1424, b+416, 897232, 6135936)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto aM
o:
	aF = 0
	gk = *(*float64)(unsafe.Add(a, uint32(l1)))
	fp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if fp == 7 {
		goto aN
	}
	x = aF
aO:
	if x == 0 {
		y = aF
		goto aP
	}
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = cZ
aP:
	if y == 0 {
		goto z
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[14])))
	if int32(uint32(N)>>16) != y {
		goto z
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	aG = c + c0
	aH = N & 65535
	aI = aH << 3
	fq = int64(*(*uint8)(unsafe.Add(a, uint32(aG+aH+aI&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = fq
	gl = *(*float64)(unsafe.Add(a, uint32(aG+aI+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = gl
aQ:
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = fw
	Fn10157(m, b+1424, b+944, 183536, 6136512)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = br
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fy
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bq
	Fn9887(m, b+1424, b+928, b+912)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto d
T:
	if bp == 0 {
		goto d
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fo
	cY = Fn10003(m, b+976)
	a = m.M
	if cY == 0 {
		goto d
	}
	goto o
aN:
	x = base.I32_trunc_sat_f64_u(gk)
	goto aO
z:
	fr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fs
	Fn9162(m, b+1424, b+960, 897200, 6136440)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto aQ
O:
	z = base.I32_trunc_sat_f64_u(gm)
	goto P
k:
	fB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fC
	Fn9162(m, b+1424, b+896, 897232, 6136584)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto R
l:
	aN = 0
	gp = *(*float64)(unsafe.Add(a, uint32(l1)))
	fL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if fL == 7 {
		goto aR
	}
	B = aN
aS:
	if B == 0 {
		C = aN
		goto aT
	}
	db = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = db
aT:
	if C == 0 {
		goto A
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[15])))
	if int32(uint32(P)>>16) != C {
		goto A
	}
	dc = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	aO = c + dc
	aP = P & 65535
	aQ = aP << 3
	fM = int64(*(*uint8)(unsafe.Add(a, uint32(aO+aP+aQ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = fM
	gq = *(*float64)(unsafe.Add(a, uint32(aO+aQ+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = gq
aU:
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fS
	Fn10157(m, b+1424, b+784, 183536, 6136872)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = by
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = fU
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bx
	Fn9887(m, b+1424, b+768, b+752)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto b
S:
	if bw == 0 {
		goto b
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fK
	da = Fn10003(m, b+816)
	a = m.M
	if da == 0 {
		goto b
	}
	goto l
aR:
	B = base.I32_trunc_sat_f64_u(gp)
	goto aS
A:
	fN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fO
	Fn9162(m, b+1424, b+800, 897232, 6136800)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto aU
M:
	*(*uint16)(unsafe.Add(a, uint32(D)+6)) = uint16(aR)
	goto N
}
func Fn1776(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bf, b, bg, bh, bi, bj, bk, t, O, e, n, P, u, bl, bm, bn int32
	var bo, bp, bq, v, br, Q, bs, bt, bu, bv, bw, bx, R, A, S, w int32
	var B, by, T, C, D, E, f, g, F, bz, bA, bB, U, bC, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, l, b6, d, V, W int32
	var b7, G, b8, X, Y, Z, h, b9, ca, cb, aa, cc, cd, ce, cf, cg int32
	var H, ch, ab, x, ci, cj, ck, ac, y, ad, ae, I, cl, cm, o, af int32
	var ag, cn, co, cp, ah, ai, aj, ak, al, cq, am, an, cr, cs, ao, ct int32
	var z, cu int32
	var c, ap, cv, cw, cx, cy, aq, cz, cA, ar, as, J, at, cB, au, cC int64
	var cD, cE, cF, i, av, aw, cG, cH, cI, cJ, cK, cL, ax, cM, cN, cO int64
	var cP, ay, cQ, cR, cS, az, cT, cU, aA, aB, cV, aC, aD, cW, cX, cY int64
	var cZ, c0, aE, aF, c1, aG, aH, c2, c3, c4, c5, c6, aI, aJ, c7, c8 int64
	var c9, da, db, dc, dd, de, aK, df, dg, aL, aM, aN, aO, dh, di, dj int64
	var dk, dl, dm, dn, do, aP, aQ, K, dp, dq, dr, ds, dt, L, du, dv int64
	var dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, p, aR, dJ int64
	var dK, dL, dM, j, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY int64
	var dZ, d0, d1, d2, d3, d4, d5, aS, aT, d6, aU, d7, d8, d9, ea, eb int64
	var aV, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq int64
	var er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG int64
	var eH, eI, eJ, eK, eL, eM, eN, eO, aW, aX, eP, eQ, eR, eS, eT, eU int64
	var aY, aZ, a0, a1, eV, eW, eX, a2, a3, a4, a5, a6, a7, a8, a9, ba float64
	var bb, eY, eZ, bc, e0, q, e1, r, e2, e3, k, s, e4, e5, bd, N float64
	var be float64
	_, _ = bn, bu
	bf = m.G0
	b = bf - 3280
	m.G0 = b
	if 33030144 <= uint32(b+1216) {
		goto q
	}
	bg = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bg-(b+1216)) < 131073 {
		goto q
	}
	Fn8678(m, b+1216)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
q:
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
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(ap+-1) {
		goto E
	}
	aY = *(*float64)(unsafe.Add(a, uint32(l1)))
	aZ = float64(0)
	if base.F64_gt(aY, aZ)|base.F64_lt(aY, aZ) == 1 {
		goto r
	}
d:
	Fn9120(m, b+3264, 2)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ar
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if J == 0 {
		goto h
	}
	eV = *(*float64)(unsafe.Add(a, uint32(l1)))
	t = base.I32_trunc_sat_f64_u(eV)
	if J != 7 {
		goto F
	}
	if t == 0 {
		goto h
	}
F:
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = at
	cB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cB
	O = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	au = at & 4294967295
	if au != 7 {
		v = O
		goto i
	}
	eW = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	n = base.I32_trunc_sat_f64_u(eW)
	P = e + n
	u = int32(*(*uint16)(unsafe.Add(a, uint32(P)+6)))
	if u == 0 {
		v = n
		goto i
	}
	cC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cD
	bl = Fn9094(m, b+864)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl != 0 {
		v = n
		goto i
	}
	bn = 0
	bo = *(*int32)(unsafe.Add(a, _consts[0]))
	bp = *(*int32)(unsafe.Add(a, _consts[16]))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(bo+bp+u*24)+22)))
	if bq == 0 {
		goto G
	}
	v = n
i:
	cE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cF
	Fn8826(m, b+3264, b+848)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	eX = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	Q = base.I32_trunc_sat_f64_u(eX)
	bs = *(*int32)(unsafe.Add(a, uint32(e+Q)))
	R = O
	A = v
	S = Q
	w = 65536
	B = bs
H:
	by = *(*int32)(unsafe.Add(a, _consts[17]))
	if B == 0 {
		goto h
	}
	T = e + A
	C = e + S
	D = e + t
	E = base.I32_wrap_i64(J)
	f = R + e + 9
	g = 0
	F = e
I:
	if w != 65536 {
		goto J
	}
	bz = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(bz) <= uint32(g) {
		goto j
	}
	bA = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(bA) <= uint32(g) {
		goto j
	}
	bB = *(*int32)(unsafe.Add(a, uint32(C)+4))
	i = *(*int64)(unsafe.Add(a, uint32(F+bB)))
	if i == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(i) {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = i
k:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cH
L:
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(T)+6)))
	if w == bE {
		goto e
	}
	if au != 7 {
		goto M
	}
	bF = *(*int32)(unsafe.Add(a, _consts[17]))
	if bF == by {
		goto e
	}
M:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cL
	Fn9434(m, b+960, b+832, b+816)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if 1 < uint64(ax+-1) {
		goto N
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+960))
	a3 = float64(0)
	if base.F64_gt(a2, a3)|base.F64_lt(a2, a3) == 1 {
		goto e
	}
b:
	ao = g + 1
	if B != ao {
		f = f + 12
		g = ao
		F = F + 8
		goto I
	}
h:
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eS
	Fn9166(m, b+3264, b+16, 6328, b, 2345064, 1)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	z = b + 1184
s:
	eT = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eU
	m.G0 = b + 3280
	return
a:
	return
O:
	Fn10017(m, 42, 96824)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cy
	Fn10157(m, b+1200, b+896, 96784, 4526160)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	if 1 < uint64(aq+-1) {
		goto P
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	a1 = float64(0)
	if base.F64_gt(a0, a1)|base.F64_lt(a0, a1) != 1 {
		goto d
	}
	z = l1
	goto s
E:
	if ap == 0 {
		goto d
	}
	cv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cw
	bi = Fn10003(m, b+912)
	a = m.M
	if bi == 0 {
		goto d
	}
	goto r
P:
	if aq == 0 {
		goto d
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cA
	bk = Fn10003(m, b+880)
	a = m.M
	if bk != 0 {
		z = l1
		goto s
	}
	goto d
G:
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	bu = 0
	bv = *(*int32)(unsafe.Add(a, _consts[0]))
	bw = *(*int32)(unsafe.Add(a, _consts[16]))
	bx = *(*int32)(unsafe.Add(a, uint32(bv+bw+u*24)+8))
	R = bx + 8
	A = n
	S = 0
	w = u
	B = bt
	goto H
j:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = aw
	goto k
J:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(f+-1))))
	if bC&4 == 0 {
		goto b
	}
	av = int64(*(*uint8)(unsafe.Add(a, uint32(f))))
	if av == 5 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = av
	bD = *(*int32)(unsafe.Add(a, uint32(f+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(bD)
	goto L
K:
	if i&4398046511104 != 0 {
		U = b + 3264
		*(*int64)(unsafe.Add(a, uint32(U)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(U))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto k
e:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cP
	bI = Fn9364(m)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(bI)
	ay = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ay
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cQ
	Fn10157(m, b+1120, b+784, 96544, 2344992)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+1128))
	if bL != 6 {
		goto Q
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cS
	Fn8778(m, b+944, b+688)
	a = m.M
	az = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if 1 < uint64(az+-1) {
		goto R
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+944))
	a5 = float64(0)
	if base.F64_gt(a4, a5)|base.F64_lt(a4, a5) == 1 {
		goto t
	}
u:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aI
	c7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	c8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c7
	Fn9870(m, b+3264, b+576, b+560, b+544)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dc
S:
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = de
T:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if 1 < uint64(aK+-1) {
		goto U
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	a7 = float64(0)
	if base.F64_gt(a6, a7)|base.F64_lt(a6, a7) == 1 {
		goto v
	}
	goto b
N:
	if ax == 0 {
		goto b
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cN
	bH = Fn10003(m, b+800)
	a = m.M
	if bH == 0 {
		goto b
	}
	goto e
Q:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aE
	Fn10157(m, b+1008, b+768, 96720, 6258120)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c1
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aH
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c6
	Fn9876(m, b+1104, b+752, b+736, b+720, b+704)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto T
t:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aA
	Fn10157(m, b+1056, b+656, 96720, 4526232)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cV
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aD
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c0
	Fn9876(m, b+1088, b+640, b+624, b+608, b+592)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto S
R:
	if az == 0 {
		goto u
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cU
	bM = Fn10003(m, b+672)
	a = m.M
	if bM == 0 {
		goto u
	}
	goto t
v:
	aL = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = aL
	aM = 4680878285163331584
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aL
	bT = Fn10003(m, b+512)
	a = m.M
	if bT == 0 {
		goto w
	}
	aN = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = aN
	aO = 4680880484186587136
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aN
	bU = Fn10003(m, b+496)
	a = m.M
	if bU == 0 {
		goto w
	}
	dh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dk
	Fn9305(m, b+3264, b+480, b+464)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dm
V:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aP
	Fn10157(m, b+3264, b+448, 3120, 4526304)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = K
	dp = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dp
	if 1 < uint64(K+-1) {
		goto W
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	a9 = float64(0)
	if base.F64_gt(a8, a9)|base.F64_lt(a8, a9) != 1 {
		goto l
	}
m:
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dC
	Fn9304(m, b+3264, b+384, b+368, b+352)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto b
U:
	if aK == 0 {
		goto b
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dg
	bS = Fn10003(m, b+528)
	a = m.M
	if bS == 0 {
		goto b
	}
	goto v
w:
	Fn9120(m, b+1072, 2)
	a = m.M
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = do
	goto V
n:
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dG
	if E == 72 {
		goto X
	}
	if E != 7 {
		goto Y
	}
	if A != t {
		goto c
	}
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(T)+6)))
	if w != b1 {
		goto c
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(f+-5)))
	eY = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	if b2 != base.I32_trunc_sat_f64_u(eY) {
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+1160))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if b3 != b4 {
		goto c
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(f+-1))))
	if b5&1 != 0 {
		goto c
	}
	dH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dI
	l = b + 1040
	b6 = m.G0
	d = b6 - 48
	m.G0 = d
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	eZ = *(*float64)(unsafe.Add(a, uint32(b+288)))
	W = V + base.I32_trunc_sat_f64_u(eZ)
	b7 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	G = V + b7
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(W)+6)))
	if b8 != 0 {
		goto Z
	}
	X = G + g*20
	bc = *(*float64)(unsafe.Add(a, uint32(X)+8))
	p = int64(*(*uint8)(unsafe.Add(a, uint32(X)+17)))
	if p != 58 {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = p
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = bc
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = p
	aR = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aR
	*(*int64)(unsafe.Add(a, uint32(d))) = aR
	Fn10127(m, d+32, d)
	a = m.M
	dJ = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(l))) = dK
x:
	m.G0 = d + 48
ab:
	aV = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1080)))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+1064))
	if cg != 1 {
		goto ac
	}
	H = base.I32_wrap_i64(aV)
	if H == 72 {
		goto ad
	}
	if H == 81 {
		goto ae
	}
	if H != 0 {
		goto af
	}
	Fn10017(m, 42, 96824)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dt
	Fn10157(m, b+3264, b+416, 3128, 4526376)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = L
	du = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = du
	if 1 < uint64(L+-1) {
		goto ag
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	bb = float64(0)
	if base.F64_gt(ba, bb)|base.F64_lt(ba, bb) == 1 {
		goto m
	}
	goto n
W:
	if K == 0 {
		goto l
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dr
	bX = Fn10003(m, b+432)
	a = m.M
	if bX != 0 {
		goto m
	}
	goto l
ag:
	if L == 0 {
		goto n
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dw
	bZ = Fn10003(m, b+400)
	a = m.M
	if bZ == 0 {
		goto n
	}
	goto m
f:
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = eb
	goto ab
g:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aT
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = d6
	if base.I32_wrap_i64(aT) != 0 {
		goto ah
	}
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(t)
	aU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aU
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d7
	Fn9424(m, b+992, b+304, h)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
ah:
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = d9
	goto f
o:
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = aS
	goto g
c:
	d0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d3
	Fn9878(m, b+3264, b+272, b+256)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = d5
	goto f
Y:
	if E&-129 != 67 {
		goto c
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	if dT != 1 {
		goto c
	}
	dU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dX
	Fn9060(m, b+3264, b+240, b+224)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dZ
	goto f
X:
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	if dM != 1 {
		goto c
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	if base.F64_gt(q, float64(-1)) == 0 {
		goto y
	}
	if base.F64_lt(q, float64(4.294967296e+09)) == 0 {
		goto y
	}
	h = base.I32_trunc_sat_f64_u(q)
ai:
	if 2147483646 < uint32(h) {
		goto z
	}
	if base.F64_ne(q, base.F64_convert_i32_u(h)) != 0 {
		goto z
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(b9) <= uint32(h) {
		goto o
	}
	ca = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(ca) <= uint32(h) {
		goto o
	}
	cb = *(*int32)(unsafe.Add(a, uint32(D)+4))
	j = *(*int64)(unsafe.Add(a, uint32(e+cb+h<<3)))
	if j == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(j) {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = j
	goto g
Z:
	Y = g << 3
	dL = int64(*(*uint8)(unsafe.Add(a, uint32(G+g+Y&-64))))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = dL
	e0 = *(*float64)(unsafe.Add(a, uint32(G+Y+g&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(l))) = e0
	goto x
aa:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = p
	*(*float64)(unsafe.Add(a, uint32(l))) = bc
	goto x
y:
	if base.F64_gt(q, float64(0)) != 0 {
		goto ak
	}
	Z = 0
al:
	h = Z
	goto ai
ak:
	Z = -1
	goto al
z:
	dN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dQ
	Fn9878(m, b+3264, b+336, b+320)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dS
	goto f
aj:
	if j&4398046511104 != 0 {
		aa = b + 3264
		*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aa))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto g
ac:
	if aV == 0 {
		goto O
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eO
	Fn9292(m, b+3264, b+208, b+192, b+176)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aW
	goto b
p:
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = eI
	goto b
af:
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eE
	Fn9292(m, b+3264, b+64, b+48, b+32)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = eG
	goto p
ae:
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if eo != 1 {
		goto am
	}
	e2 = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	k = e2
an:
	s = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	if base.F64_gt(s, float64(-1)) == 0 {
		goto A
	}
	if base.F64_lt(s, float64(4.294967296e+09)) == 0 {
		goto A
	}
	y = base.I32_trunc_sat_f64_u(s)
ao:
	if base.F64_ne(s, base.F64_convert_i32_u(y)) != 0 {
		goto B
	}
	e4 = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	ad = e + base.I32_trunc_sat_f64_u(e4)
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ae != -1 {
		al = ae
		goto ap
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eu
	I = b + 144
	cl = 0
	cm = m.G0
	o = cm - 16
	m.G0 = o
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	e5 = *(*float64)(unsafe.Add(a, uint32(I)))
	ag = af + base.I32_trunc_sat_f64_u(e5)
	cn = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	co = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(cn-co+af)))
	if cp&2147483647 == 2147483646 {
		ak = cl
		goto aq
	}
	ev = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(o))) = ew
	ah = Fn9061(m, o)
	a = m.M
	ai = 0
	if ai < ah {
		goto ar
	}
	aj = ai
as:
	ak = aj
aq:
	m.G0 = o + 16
	al = ak
ap:
	if uint32(al) <= uint32(y) {
		goto B
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto at
	}
	an = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
au:
	*(*uint8)(unsafe.Add(a, uint32(e+cq+y)+4)) = uint8(an)
B:
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ey
	goto p
ad:
	e1 = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	r = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	if base.F64_gt(r, float64(-1)) == 0 {
		goto C
	}
	if base.F64_lt(r, float64(4.294967296e+09)) == 0 {
		goto C
	}
	x = base.I32_trunc_sat_f64_u(r)
av:
	if 2147483646 < uint32(x) {
		goto D
	}
	if base.F64_ne(r, base.F64_convert_i32_u(x)) != 0 {
		goto D
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ed
	Fn10112(m, base.I32_trunc_sat_f64_u(e1), x, b+80)
	a = m.M
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ef
aw:
	em = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = en
	goto p
C:
	if base.F64_gt(r, float64(0)) != 0 {
		goto ax
	}
	ab = 0
ay:
	x = ab
	goto av
ax:
	ab = -1
	goto ay
D:
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = el
	Fn9292(m, b+976, b+128, b+112, b+96)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto aw
am:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+1048))
	if cj != 1 {
		goto az
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = eq
aA:
	e3 = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	k = e3
	goto an
az:
	er = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = es
	Fn9062(m, b+3264, b+160)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto aA
A:
	if base.F64_gt(s, float64(0)) != 0 {
		goto aB
	}
	ac = 0
aC:
	y = ac
	goto ao
aB:
	ac = -1
	goto aC
ar:
	aj = ah
	goto as
at:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		am = 0
		goto aD
	}
	bd = float64(4.294967296e+09)
	N = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), bd)), k)
	if base.F64_lt(N, float64(0)) != 0 {
		goto aE
	}
	be = N
aF:
	am = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(be))
aD:
	an = am
	goto au
aE:
	be = base.F64_add(N, bd)
	goto aF
}
func Fn3417(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var cq, b, cr, cs, ct, cu, cv, av, aw, cw, c, ax, cx, ay, aa, d int32
	var az, cy, cz, aA, cA, ab, cB, cC, cD, aB, cE, cF, cG, aC, G, aD int32
	var ac, w, aE, cH, cI, aF, cJ, cK, cL, aG, aH, i, aI, ad, cM, cN int32
	var cO, aJ, cP, cQ, cR, cS, ae, cT, aK, H, cU, cV, aL, I, aM, aN int32
	var af, cW, cX, x, aO, aP, cY, cZ, c0, aQ, aR, aS, aT, aU, c1, aV int32
	var aW, c2, c3, aX, aY, c4, aZ, J, a0, a1, a2, ag, ah, y, a3, c5 int32
	var c6, a4, c7, c8, a5, K, c9, da, a6, L, a7, ai, db, dc, z, a8 int32
	var a9, dd, de, df, ba, bb, bc, bd, be, dg, bf, bg, dh, di, bh, bi int32
	var dj, dk, dl, dm, g, bj, bk, j, bl, aj, dn, do, dp, bm, dq, dr int32
	var ds, dt, ak, du, bn, N, dv, dw, bo, O, bp, bq, al, dx, dy, A int32
	var br, bs, dz, dA, dB, bt, bu, bv, bw, bx, dC, by, bz, dD, dE, dF int32
	var e, dG, dH, dI, dJ, am, dK, dL, dM, an, bA, dN, dO, dP, dQ, dR int64
	var k, dS, dT, dU, dV, l, bB, bC, dW, dX, dY, dZ, d0, d1, d2, d3 int64
	var d4, n, d5, ao, bD, d6, d7, r, bE, bF, d8, bG, d9, ea, o, eb int64
	var ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, bH int64
	var bI, er, bJ, es, et, eu, ev, ew, bK, ex, bL, bM, ey, bN, B, P int64
	var ez, eA, eB, eC, eD, bO, Q, eE, eF, eG, eH, bP, R, eI, eJ, eK int64
	var eL, eM, eN, S, eO, eP, eQ, eR, eS, eT, eU, eV, eW, bQ, p, eX int64
	var ap, bR, eY, eZ, T, aq, ar, bS, bT, e0, e1, e2, e3, e4, e5, e6 int64
	var e7, bU, bV, e8, e9, fa, fb, bW, bX, fc, fd, fe, ff, fg, fh, fi int64
	var fj, bY, bZ, fk, fl, fm, fn, fo, fp, fq, b0, b1, b2, fr, b3, fs int64
	var ft, U, q, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG int64
	var fH, fI, fJ, fK, fL, b4, b5, fM, b6, fN, fO, fP, b7, fQ, b8, b9 int64
	var fR, ca, V, W, fS, fT, fU, fV, X, fW, fX, fY, fZ, Y, f0, f1 int64
	var f2, f3, Z, f4, f5, f6, f7 int64
	var cb, cc, f8, f9, ga, cd, ce, gb, gc, gd, cf, ge, h, cg, ch, gf float64
	var gg, gh, C, gi, ci, s, D, gj, gk, cj, as, ck, gl, gm, gn, gp float64
	var cl, gq, f, t, gr, cm, at, cn, gs, u, gt, gu, gv, E, v, F float64
	var gw, gx, co, au, cp float64
	cq = m.G0
	b = cq - 3568
	m.G0 = b
	if 33030144 <= uint32(b+1504) {
		goto w
	}
	cr = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(cr-(b+1504)) < 131073 {
		goto w
	}
	Fn8678(m, b+1504)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
w:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = e
	ct = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if ct != 0 {
		goto S
	}
	Fn9120(m, b+1488, 2)
	a = m.M
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(l5))) = dH
S:
	dI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dJ
	Fn10157(m, b+3552, b+1024, 211232, 2923368)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = am
	dK = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = dK
	if 1 < uint64(am+-1) {
		goto T
	}
	cb = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	cc = float64(0)
	if base.F64_gt(cb, cc)|base.F64_lt(cb, cc) != 1 {
		goto f
	}
U:
	av = 16
	aw = 8
V:
	cw = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = c + l1
	an = int64(*(*uint8)(unsafe.Add(a, uint32(ax+av))))
	f8 = *(*float64)(unsafe.Add(a, uint32(ax+aw)))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = f8
	bA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = an
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = dN
	if an == 72 {
		goto W
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dP
	Fn9115(m, b+1472, b+992)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dR
	Fn10116(m, b+976)
	a = m.M
W:
	f9 = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	ay = base.I32_trunc_sat_f64_u(f9)
	aa = c + ay
	d = cw
b:
	if an != 72 {
		goto X
	}
	az = *(*int32)(unsafe.Add(a, uint32(aa)))
	if az <= d {
		goto g
	}
	if uint32(az) <= uint32(d) {
		goto h
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if uint32(cy) <= uint32(d) {
		goto h
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	k = *(*int64)(unsafe.Add(a, uint32(c+cz+d<<3)))
	if k == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(k) {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = k
i:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = b2
	fr = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fr
	if base.I32_wrap_i64(b2) != 0 {
		goto Z
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_u(ay)
	b3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b3
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fs
	Fn9424(m, b+1440, b+304, d)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
Z:
	g = d + 1
j:
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ft
	U = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = U
	u = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = u
	bj = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if bj != 72 {
		goto aa
	}
	if U != 1 {
		goto k
	}
	if base.F64_gt(u, float64(-1)) == 0 {
		goto x
	}
	if base.F64_lt(u, float64(4.294967296e+09)) == 0 {
		goto x
	}
	j = base.I32_trunc_sat_f64_u(u)
ab:
	if 2147483646 < uint32(j) {
		goto y
	}
	if base.F64_ne(u, base.F64_convert_i32_u(j)) != 0 {
		goto y
	}
	gt = *(*float64)(unsafe.Add(a, uint32(l4)))
	bl = base.I32_trunc_sat_f64_u(gt)
	aj = c + bl
	dn = *(*int32)(unsafe.Add(a, uint32(aj)))
	if uint32(dn) <= uint32(j) {
		goto l
	}
	do = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if uint32(do) <= uint32(j) {
		goto l
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	q = *(*int64)(unsafe.Add(a, uint32(c+dp+j<<3)))
	if q == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(q) {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = q
m:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = b5
	fM = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fM
	if base.I32_wrap_i64(b5) != 0 {
		goto ad
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(bl)
	b6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b6
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fN
	Fn9424(m, b+1408, b+192, j)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
ad:
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fP
n:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	if b7 == 0 {
		d = g
		goto b
	}
	if b7 != 7 {
		goto ae
	}
	gu = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	if base.I32_trunc_sat_f64_u(gu) == 0 {
		d = g
		goto b
	}
ae:
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fQ
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = b9
	fR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fR
	ca = b9 & 4294967295
	if base.I32_wrap_i64(b8) != 1 {
		goto af
	}
	ak = base.I32_wrap_i64(ca)
	if ak == 72 {
		goto ag
	}
	if ak == 81 {
		goto ah
	}
	if ak != 0 {
		goto ai
	}
	Fn10017(m, 42, 96824)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
	av = 32
	aw = 24
	goto V
T:
	if am == 0 {
		goto f
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dM
	cv = Fn10003(m, b+1008)
	a = m.M
	if cv != 0 {
		goto U
	}
	goto f
z:
	Fn10017(m, 42, 96824)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	b1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = b1
	goto i
g:
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	if dY != 0 {
		goto aj
	}
	gb = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	if base.I32_trunc_sat_f64_u(gb) == 0 {
		goto ak
	}
aj:
	Fn10117(m)
	a = m.M
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d0
	Fn9116(m, b+3552, b+928)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
ak:
	d1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d2
	Fn9551(m, b+3552, b+912)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = d4
	gc = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	aC = base.I32_trunc_sat_f64_u(gc)
	G = c + aC
	aD = *(*int32)(unsafe.Add(a, uint32(G)))
	if aD < 1 {
		goto al
	}
	ac = c
	w = 0
	aE = aD
am:
	if uint32(aE) <= uint32(w) {
		goto d
	}
	cH = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if uint32(cH) <= uint32(w) {
		goto d
	}
	cI = *(*int32)(unsafe.Add(a, uint32(G)+4))
	n = *(*int64)(unsafe.Add(a, uint32(ac+cI)))
	if n == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(n) {
		goto an
	}
	r = 1
	h = base.F64_reinterpret_i64(n)
A:
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = r
	bE = 4686476173738246144
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bE
	bF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bF
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = d8
	Fn9903(m, b+1216, b+880, b+864)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if 1 < uint64(bG+-1) {
		goto ao
	}
	cg = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	ch = float64(0)
	if base.F64_gt(cg, ch)|base.F64_lt(cg, ch) == 1 {
		goto B
	}
c:
	aX = w + 1
	aY = *(*int32)(unsafe.Add(a, uint32(G)))
	if aX < aY {
		ac = ac + 8
		w = aX
		aE = aY
		goto am
	}
al:
	eT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eU
	Fn9554(m, b+1376, b+528)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = eW
	gm = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	aZ = base.I32_trunc_sat_f64_u(gm)
	J = c + aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a0 < 1 {
		goto C
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	gn = *(*float64)(unsafe.Add(a, uint32(l4)))
	a1 = base.I32_trunc_sat_f64_u(gn)
	a2 = c + a1
	ag = base.I32_wrap_i64(bQ)
	ah = c
	y = 0
	a3 = a0
ap:
	if uint32(a3) <= uint32(y) {
		goto e
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if uint32(c5) <= uint32(y) {
		goto e
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	p = *(*int64)(unsafe.Add(a, uint32(ah+c6)))
	if p == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(p) {
		goto aq
	}
	T = 1
	f = base.F64_reinterpret_i64(p)
D:
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = T
	if base.I32_wrap_i64(T) != 1 {
		goto ar
	}
	if ag == 72 {
		goto as
	}
	if ag == 81 {
		goto at
	}
	if ag != 0 {
		goto au
	}
	Fn10017(m, 42, 96824)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dT
	Fn9207(m, b+3552, b+960)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = dV
	ga = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	ab = c + base.I32_trunc_sat_f64_u(ga)
	cB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(cB) < 3 {
		goto o
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if uint32(cC) <= 2 {
		goto o
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	l = *(*int64)(unsafe.Add(a, uint32(c+cD)+16))
	if l == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(l) {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = l
p:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	if 1 < uint64(bC+-1) {
		goto aw
	}
	cd = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	ce = float64(0)
	if base.F64_gt(cd, ce)|base.F64_lt(cd, ce) != 1 {
		g = d
		goto j
	}
	goto g
Y:
	if k&4398046511104 != 0 {
		aA = b + 3552
		*(*int64)(unsafe.Add(a, uint32(aA)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aA))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto i
o:
	bB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bB
	goto p
av:
	if l&4398046511104 != 0 {
		aB = b + 1344
		*(*int64)(unsafe.Add(a, uint32(aB)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aB))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto p
aw:
	if bC == 0 {
		g = d
		goto j
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dX
	cE = Fn10003(m, b+944)
	a = m.M
	if cE == 0 {
		g = d
		goto j
	}
	goto g
ax:
	Fn10017(m, 42, 96824)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	Fn10017(m, 42, 96824)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(aC)
	bD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bD
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = d6
	Fn9424(m, b+3552, b+896, w)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	ge = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	r = d7
	h = ge
	goto A
an:
	if n&4398046511104 == 0 {
		goto az
	}
	aF = b + 3552
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aF))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	gd = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	ao = d5
	cf = gd
aA:
	if base.I32_wrap_i64(ao) != 0 {
		r = ao
		h = cf
		goto A
	}
	goto d
az:
	ao = int64(uint64(n)>>43) & 255
	cf = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto aA
B:
	aG = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if aG != 72 {
		goto aB
	}
	if r != 1 {
		goto q
	}
	if base.F64_gt(h, float64(-1)) == 0 {
		goto E
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto E
	}
	i = base.I32_trunc_sat_f64_u(h)
aC:
	if 2147483646 < uint32(i) {
		goto F
	}
	if base.F64_ne(h, base.F64_convert_i32_u(i)) != 0 {
		goto F
	}
	gf = *(*float64)(unsafe.Add(a, uint32(l4)))
	aI = base.I32_trunc_sat_f64_u(gf)
	ad = c + aI
	cM = *(*int32)(unsafe.Add(a, uint32(ad)))
	if uint32(cM) <= uint32(i) {
		goto r
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if uint32(cN) <= uint32(i) {
		goto r
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	o = *(*int64)(unsafe.Add(a, uint32(c+cO+i<<3)))
	if o == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(o) {
		goto aD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = o
s:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bI
	er = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = er
	if base.I32_wrap_i64(bI) != 0 {
		goto aE
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(aI)
	bJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bJ
	es = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = es
	Fn9424(m, b+3552, b+736, i)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = eu
aE:
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ew
t:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	if bK == 0 {
		goto c
	}
	if bK != 7 {
		goto aF
	}
	gg = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	if base.I32_trunc_sat_f64_u(gg) == 0 {
		goto c
	}
aF:
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ex
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bM
	ey = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ey
	bN = bM & 4294967295
	if base.I32_wrap_i64(bL) != 1 {
		goto aG
	}
	ae = base.I32_wrap_i64(bN)
	if ae == 72 {
		goto aH
	}
	if ae == 81 {
		goto aI
	}
	if ae != 0 {
		goto aJ
	}
	Fn10017(m, 42, 96824)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	if bG == 0 {
		goto c
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ea
	cL = Fn10003(m, b+848)
	a = m.M
	if cL == 0 {
		goto c
	}
	goto B
r:
	bH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = bH
	goto s
q:
	el = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = eo
	Fn9878(m, b+3552, b+800, b+784)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = eq
	goto t
aB:
	if aG&-129 != 67 {
		goto q
	}
	if r != 1 {
		goto q
	}
	ef = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ei
	Fn9060(m, b+3552, b+832, b+816)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ek
	goto t
E:
	if base.F64_gt(h, float64(0)) != 0 {
		goto aK
	}
	aH = 0
aL:
	i = aH
	goto aC
aK:
	aH = -1
	goto aL
F:
	eb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ee
	Fn9878(m, b+1456, b+768, b+752)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto t
aD:
	if o&4398046511104 != 0 {
		aJ = b + 3552
		*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aJ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto s
aG:
	if bN == 0 {
		goto ay
	}
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = S
	eO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = S
	Fn9292(m, b+3552, b+720, b+704, b+688)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = eS
	gl = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = gl
	goto c
u:
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = eN
	goto c
aJ:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = R
	eI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = R
	Fn9292(m, b+1392, b+576, b+560, b+544)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto u
aI:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = Q
	Fn9062(m, b+1280, b+672)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	D = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	if base.F64_gt(D, float64(-1)) == 0 {
		goto G
	}
	if base.F64_lt(D, float64(4.294967296e+09)) == 0 {
		goto G
	}
	I = base.I32_trunc_sat_f64_u(D)
aM:
	if base.F64_ne(D, base.F64_convert_i32_u(I)) != 0 {
		goto H
	}
	gj = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	aM = c + base.I32_trunc_sat_f64_u(gj)
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if aN != -1 {
		aU = aN
		goto aN
	}
	eE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eF
	af = b + 656
	cW = 0
	cX = m.G0
	x = cX - 16
	m.G0 = x
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	gk = *(*float64)(unsafe.Add(a, uint32(af)))
	aP = aO + base.I32_trunc_sat_f64_u(gk)
	cY = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(cY-cZ+aO)))
	if c0&2147483647 == 2147483646 {
		aT = cW
		goto aO
	}
	eG = *(*int64)(unsafe.Add(a, uint32(af)+8))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(x))) = eH
	aQ = Fn9061(m, x)
	a = m.M
	aR = 0
	if aR < aQ {
		goto aP
	}
	aS = aR
aQ:
	aT = aS
aO:
	m.G0 = x + 16
	aU = aT
aN:
	if uint32(aU) <= uint32(I) {
		goto H
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) == 0 {
		goto aR
	}
	aW = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
aS:
	*(*uint8)(unsafe.Add(a, uint32(c+c1+I)+4)) = uint8(aW)
H:
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bP
	goto u
aH:
	gh = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	C = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	if base.F64_gt(C, float64(-1)) == 0 {
		goto I
	}
	if base.F64_lt(C, float64(4.294967296e+09)) == 0 {
		goto I
	}
	H = base.I32_trunc_sat_f64_u(C)
aT:
	if 2147483646 < uint32(H) {
		goto J
	}
	if base.F64_ne(C, base.F64_convert_i32_u(H)) != 0 {
		goto J
	}
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = B
	Fn10112(m, base.I32_trunc_sat_f64_u(gh), H, b+592)
	a = m.M
	bO = B
	ci = float64(0)
aU:
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bO
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = ci
	goto u
I:
	if base.F64_gt(C, float64(0)) != 0 {
		goto aV
	}
	aK = 0
aW:
	H = aK
	goto aT
aV:
	aK = -1
	goto aW
J:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = P
	ez = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = P
	Fn9292(m, b+3552, b+640, b+624, b+608)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	gi = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	bO = eD
	ci = gi
	goto aU
G:
	if base.F64_gt(D, float64(0)) != 0 {
		goto aX
	}
	aL = 0
aY:
	I = aL
	goto aM
aX:
	aL = -1
	goto aY
aP:
	aS = aQ
	goto aQ
aR:
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		aV = 0
		goto aZ
	}
	cj = float64(4.294967296e+09)
	as = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), cj)), s)
	if base.F64_lt(as, float64(0)) != 0 {
		goto a0
	}
	ck = as
a1:
	aV = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ck))
aZ:
	aW = aV
	goto aS
a0:
	ck = base.F64_add(as, cj)
	goto a1
C:
	dj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dj == 0 {
		goto a2
	}
	fp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fq
a3:
	m.G0 = b + 3568
	return
e:
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(aZ)
	bR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bR
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eY
	Fn9424(m, b+3552, b+512, y)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	gq = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	T = eZ
	f = gq
	goto D
aq:
	if p&4398046511104 == 0 {
		goto a4
	}
	a4 = b + 3552
	*(*int64)(unsafe.Add(a, uint32(a4)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(a4))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
	eX = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	gp = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	ap = eX
	cl = gp
a5:
	if base.I32_wrap_i64(ap) != 0 {
		T = ap
		f = cl
		goto D
	}
	goto e
a4:
	ap = int64(uint64(p)>>43) & 255
	cl = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto a5
K:
	bh = y + 1
	bi = *(*int32)(unsafe.Add(a, uint32(J)))
	if bh < bi {
		ah = ah + 8
		y = bh
		a3 = bi
		goto ap
	}
	goto C
ar:
	if bQ&4294967295 == 0 {
		goto ax
	}
	bY = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bY
	bZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bZ
	fk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	fl = *(*int64)(unsafe.Add(a, uint32(l4)))
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fk
	Fn9292(m, b+3552, b+496, b+480, b+464)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	fo = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fo
	gs = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = gs
	goto K
v:
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fj
	goto K
au:
	bW = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bW
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bX
	fc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	fd = *(*int64)(unsafe.Add(a, uint32(l4)))
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fc
	Fn9292(m, b+3552, b+352, b+336, b+320)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	fg = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fh
	goto v
at:
	bU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bU
	bV = 7
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = bU
	Fn9062(m, b+1280, b+448)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	if base.F64_gt(f, float64(-1)) == 0 {
		goto L
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto L
	}
	L = base.I32_trunc_sat_f64_u(f)
a6:
	if base.F64_ne(f, base.F64_convert_i32_u(L)) != 0 {
		goto M
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if a7 != -1 {
		be = a7
		goto a7
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e9
	ai = b + 432
	db = 0
	dc = m.G0
	z = dc - 16
	m.G0 = z
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	gr = *(*float64)(unsafe.Add(a, uint32(ai)))
	a9 = a8 + base.I32_trunc_sat_f64_u(gr)
	dd = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	de = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	df = *(*int32)(unsafe.Add(a, uint32(dd-de+a8)))
	if df&2147483647 == 2147483646 {
		bd = db
		goto a8
	}
	fa = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(z))) = fb
	ba = Fn9061(m, z)
	a = m.M
	bb = 0
	if bb < ba {
		goto a9
	}
	bc = bb
ba:
	bd = bc
a8:
	m.G0 = z + 16
	be = bd
a7:
	if uint32(be) <= uint32(L) {
		goto M
	}
	dg = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if base.F64_lt(base.F64_abs(t), float64(9.223372036854776e+18)) == 0 {
		goto bb
	}
	bg = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(t))
bc:
	*(*uint8)(unsafe.Add(a, uint32(c+dg+L)+4)) = uint8(bg)
M:
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = 0
	goto v
as:
	if base.F64_gt(f, float64(-1)) == 0 {
		goto N
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto N
	}
	K = base.I32_trunc_sat_f64_u(f)
bd:
	if 2147483646 < uint32(K) {
		goto O
	}
	if base.F64_ne(f, base.F64_convert_i32_u(K)) != 0 {
		goto O
	}
	aq = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aq
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aq
	Fn10112(m, a1, K, b+368)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ar
be:
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = e7
	goto v
N:
	if base.F64_gt(f, float64(0)) != 0 {
		goto bf
	}
	a5 = 0
bg:
	K = a5
	goto bd
bf:
	a5 = -1
	goto bg
O:
	bS = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bS
	bT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bT
	e0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	e1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e0
	Fn9292(m, b+3552, b+416, b+400, b+384)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = e5
	goto be
L:
	if base.F64_gt(f, float64(0)) != 0 {
		goto bh
	}
	a6 = 0
bi:
	L = a6
	goto a6
bh:
	a6 = -1
	goto bi
a9:
	bc = ba
	goto ba
bb:
	if 9218868437227405311 < base.I64_reinterpret_f64(t)&9223372036854775807 {
		bf = 0
		goto bj
	}
	cm = float64(4.294967296e+09)
	at = base.F64_copysign(base.F64_sub(t, base.F64_mul(base.F64_trunc(base.F64_mul(t, float64(2.3283064365386963e-10))), cm)), t)
	if base.F64_lt(at, float64(0)) != 0 {
		goto bk
	}
	cn = at
bl:
	bf = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cn))
bj:
	bg = bf
	goto bc
bk:
	cn = base.F64_add(at, cm)
	goto bl
a2:
	b0 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b0
	*(*int64)(unsafe.Add(a, uint32(l0))) = b0
	goto a3
l:
	b4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = b4
	goto m
k:
	fG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fJ
	Fn9878(m, b+3552, b+256, b+240)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	fK = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fL
	goto n
aa:
	if bj&-129 != 67 {
		goto k
	}
	if U != 1 {
		goto k
	}
	fA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fD
	Fn9060(m, b+3552, b+288, b+272)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	fE = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fF
	goto n
x:
	if base.F64_gt(u, float64(0)) != 0 {
		goto bm
	}
	bk = 0
bn:
	j = bk
	goto ab
bm:
	bk = -1
	goto bn
y:
	fu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fx
	Fn9878(m, b+3552, b+224, b+208)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	fy = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fz
	goto n
ac:
	if q&4398046511104 != 0 {
		bm = b + 3552
		*(*int64)(unsafe.Add(a, uint32(bm)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bm))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto m
af:
	if ca == 0 {
		goto z
	}
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = Z
	f4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f7
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Z
	Fn9292(m, b+3552, b+176, b+160, b+144)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	d = g
	goto b
ai:
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = Y
	f0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f3
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	Fn9292(m, b+3552, b+32, b+16, b)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	d = g
	goto b
ah:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = X
	Fn9062(m, b+1280, b+128)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	F = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	if base.F64_gt(F, float64(-1)) == 0 {
		goto P
	}
	if base.F64_lt(F, float64(4.294967296e+09)) == 0 {
		goto P
	}
	O = base.I32_trunc_sat_f64_u(F)
bo:
	if base.F64_ne(F, base.F64_convert_i32_u(O)) != 0 {
		d = g
		goto b
	}
	gw = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	bp = c + base.I32_trunc_sat_f64_u(gw)
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if bq != -1 {
		bx = bq
		goto bp
	}
	fW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fX
	al = b + 112
	dx = 0
	dy = m.G0
	A = dy - 16
	m.G0 = A
	br = *(*int32)(unsafe.Add(a, _consts[0]))
	gx = *(*float64)(unsafe.Add(a, uint32(al)))
	bs = br + base.I32_trunc_sat_f64_u(gx)
	dz = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(dz-dA+br)))
	if dB&2147483647 == 2147483646 {
		bw = dx
		goto bq
	}
	fY = *(*int64)(unsafe.Add(a, uint32(al)+8))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(A))) = fZ
	bt = Fn9061(m, A)
	a = m.M
	bu = 0
	if bu < bt {
		goto br
	}
	bv = bu
bs:
	bw = bv
bq:
	m.G0 = A + 16
	bx = bw
bp:
	if uint32(bx) <= uint32(O) {
		d = g
		goto b
	}
	dC = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if base.F64_lt(base.F64_abs(v), float64(9.223372036854776e+18)) == 0 {
		goto bt
	}
	bz = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
bu:
	*(*uint8)(unsafe.Add(a, uint32(c+dC+O)+4)) = uint8(bz)
	d = g
	goto b
ag:
	gv = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	E = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	if base.F64_gt(E, float64(-1)) == 0 {
		goto Q
	}
	if base.F64_lt(E, float64(4.294967296e+09)) == 0 {
		goto Q
	}
	N = base.I32_trunc_sat_f64_u(E)
bv:
	if 2147483646 < uint32(N) {
		goto R
	}
	if base.F64_ne(E, base.F64_convert_i32_u(N)) != 0 {
		goto R
	}
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	Fn10112(m, base.I32_trunc_sat_f64_u(gv), N, b+48)
	a = m.M
	d = g
	goto b
Q:
	if base.F64_gt(E, float64(0)) != 0 {
		goto bw
	}
	bn = 0
bx:
	N = bn
	goto bv
bw:
	bn = -1
	goto bx
R:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = W
	fS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fV
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	Fn9292(m, b+3552, b+96, b+80, b+64)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	d = g
	goto b
P:
	if base.F64_gt(F, float64(0)) != 0 {
		goto by
	}
	bo = 0
bz:
	O = bo
	goto bo
by:
	bo = -1
	goto bz
br:
	bv = bt
	goto bs
bt:
	if 9218868437227405311 < base.I64_reinterpret_f64(v)&9223372036854775807 {
		by = 0
		goto bA
	}
	co = float64(4.294967296e+09)
	au = base.F64_copysign(base.F64_sub(v, base.F64_mul(base.F64_trunc(base.F64_mul(v, float64(2.3283064365386963e-10))), co)), v)
	if base.F64_lt(au, float64(0)) != 0 {
		goto bB
	}
	cp = au
bC:
	by = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cp))
bA:
	bz = by
	goto bu
bB:
	cp = base.F64_add(au, co)
	goto bC
	goto z
}
func Fn3926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var bx, b, by, bz, R, c, e, bA, f, y, bB, S, T, U, bC, bD int32
	var bE, bF, bG, bH, bI, bJ, bK, g, h, V, bL, bM, bN, bO, bP, W int32
	var i, bQ, j, z, bR, X, Y, Z, bS, bT, aa, bU, bV, bW, bX, ab int32
	var k, bY, l, A, bZ, ac, ad, ae, b0, b1, af, b2, b3, n, b4, ag int32
	var b5, b6, b7, b8, b9, ah, o, ca, p, B, cb, ai, aj, ak, cc, cd int32
	var al, ce, cf, cg, ch, am, q, ci, r, C, cj, an, ao, ap, ck, cl int32
	var aq, cm, cn, ar, s, co, t, D, cp, as, at, au, cq, cr, cs, ct int32
	var cu, av, u, cv, v, E, cw, aw, ax, ay, cx, az, aA, cy, cz, cA int32
	var cB, cC, cD, aB, w, cE, x, F, cF, aC, aD, aE, cG, aF, aG, cH int32
	var cI, aH, cJ, cK, cL, cM int32
	var d, cN, cO, cP, cQ, cR, cS, G, H, cT, cU, cV, cW, aI, cX, cY int64
	var cZ, c0, aJ, aK, c1, c2, c3, c4, c5, c6, c7, c8, aL, c9, da, db int64
	var dc, dd, de, df, dg, dh, aM, aN, di, dj, dk, dl, dm, dn, I, do int64
	var dp, dq, dr, ds, dt, du, dv, dw, aO, aP, aQ, dx, dy, dz, dA, dB int64
	var dC, dD, dE, dF, dG, dH, J, dI, dJ, dK, dL, dM, dN, dO, dP, dQ int64
	var dR, dS, aR, dT, dU, dV, dW, dX, dY, aS, dZ, d0, d1, d2, d3, d4 int64
	var d5, d6, d7, d8, d9, ea, eb, ec, ed, K, ee, ef, eg, eh, ei, ej int64
	var ek, el, em, en, eo, aT, ep, aU, aV, eq, er, es, et, eu, ev, ew int64
	var ex, L, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, aW, eJ, aX int64
	var aY, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, aZ, a0, N, eU, eV int64
	var eW, eX, eY, O, eZ, e0, e1, e2, e3, e4, e5, e6, e7, a1, a2, a3 int64
	var e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, P, fj, fk, fl, fm int64
	var fn, Q, fo, fp, fq, fr, fs, ft, fu, fv, fw, a4, a5, a6, fx, a7 int64
	var a8, fy, fz, fA, fB, fC, fD, a9, fE, ba, bb, bc, bd, fF, fG, fH int64
	var fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, be int64
	var fV, fW, bf, bg, fX, bh, bi, fY, fZ, f0, bj, bk, f1, f2, f3, f4 float64
	var f5, bl, bm, f6, f7, f8, bn, bo, f9, ga, gb, gc, gd, bp, bq, br float64
	var bs, ge, gf, gg, bt, bu, bv, bw, gh, gi, gj, gk float64
	bx = m.G0
	b = bx - 3648
	m.G0 = b
	if 33030144 <= uint32(b+1600) {
		goto j
	}
	by = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(by-(b+1600)) < 131073 {
		goto j
	}
	Fn8678(m, b+1600)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
j:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = d
	cN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = cO
	R = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	fV = *(*float64)(unsafe.Add(a, uint32(l2)))
	cP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cP == 7 {
		goto B
	}
	e = R
C:
	if e == 0 {
		f = R
		goto D
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = bA
D:
	if f == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[18])))
	if int32(uint32(y)>>16) != f {
		goto k
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	S = c + bB
	T = y & 65535
	U = T << 3
	cQ = int64(*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cQ
	fW = *(*float64)(unsafe.Add(a, uint32(S+U+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = fW
E:
	G = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = H
	cT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cW
	Fn9870(m, b+1584, b+1328, b+1312, b+1296)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	if 1 < uint64(aI+-1) {
		goto F
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	bg = float64(0)
	if base.F64_gt(bf, bg)|base.F64_lt(bf, bg) == 1 {
		goto l
	}
m:
	ar = 0
	gc = *(*float64)(unsafe.Add(a, uint32(l2)))
	eQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eQ == 7 {
		goto G
	}
	s = ar
H:
	if s == 0 {
		t = ar
		goto I
	}
	co = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = co
I:
	if t == 0 {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[19])))
	if int32(uint32(D)>>16) != t {
		goto n
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	as = c + cp
	at = D & 65535
	au = at << 3
	eR = int64(*(*uint8)(unsafe.Add(a, uint32(as+at+au&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = eR
	gd = *(*float64)(unsafe.Add(a, uint32(as+au+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = gd
J:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aZ
	Fn10157(m, b+1424, b+480, 263488, 3579576)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = N
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = eU
	if 1 < uint64(N+-1) {
		goto K
	}
	bp = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	bq = float64(0)
	if base.F64_gt(bp, bq)|base.F64_lt(bp, bq) != 1 {
		goto e
	}
b:
	fh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fi
	Fn10157(m, b+1424, b+320, 149944, 3579864)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = P
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = fj
	if 1 < uint64(P+-1) {
		goto L
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	bu = float64(0)
	if base.F64_gt(bt, bu)|base.F64_lt(bt, bu) == 1 {
		goto o
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_u(l1)
	aH = c + l1
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(aH)+16)))
	gk = *(*float64)(unsafe.Add(a, uint32(aH)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = gk
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a9
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fE
	Fn10157(m, b+1424, b+160, 376, 3580152)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ba
	Fn8763(m, b+1376, b+144)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	bc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bc
	bd = 4688815659604246528
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bc
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fI
	Fn9218(m, b+1520, b+128, b+112, b+96)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fU
	Fn9924(m, b+1424, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
d:
	be = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = be
	*(*int64)(unsafe.Add(a, uint32(l0))) = be
	m.G0 = b + 3648
	return
a:
	return
B:
	e = base.I32_trunc_sat_f64_u(fV)
	goto C
k:
	cR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cS
	Fn9162(m, b+1424, b+1344, 306224, 3578352)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto E
l:
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = c0
	Fn10157(m, b+1568, b+1264, 127048, 3578424)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+1576))
	if bG != 72 {
		goto M
	}
	fX = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	bH = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(fX))+12))
	if bH == 0 {
		goto N
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aJ
	Fn10157(m, b+1504, b+1184, 111680, 3578496)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = c6
	Fn9870(m, b+1536, b+1168, b+1152, b+1136)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
O:
	de = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = df
P:
	dm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dn
	Fn10157(m, b+1424, b+1072, 146256, 3578568)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = I
	do = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = do
	if 1 < uint64(I+-1) {
		goto Q
	}
	bh = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	bi = float64(0)
	if base.F64_gt(bh, bi)|base.F64_lt(bh, bi) == 1 {
		goto p
	}
f:
	dG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dH
	Fn10157(m, b+1424, b+944, 149920, 3578784)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = J
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = dI
	if 1 < uint64(J+-1) {
		goto R
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	bk = float64(0)
	if base.F64_gt(bj, bk)|base.F64_lt(bj, bk) == 1 {
		goto q
	}
g:
	ec = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ed
	Fn10157(m, b+1424, b+752, 135424, 3579072)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = K
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ee
	if 1 < uint64(K+-1) {
		goto S
	}
	bl = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	bm = float64(0)
	if base.F64_gt(bl, bm)|base.F64_lt(bl, bm) == 1 {
		goto r
	}
h:
	ew = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ex
	Fn10157(m, b+1424, b+624, 149944, 3579288)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = L
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ey
	if 1 < uint64(L+-1) {
		goto T
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	bo = float64(0)
	if base.F64_gt(bn, bo)|base.F64_lt(bn, bo) == 1 {
		goto s
	}
	goto d
F:
	if aI == 0 {
		goto m
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cY
	bE = Fn10003(m, b+1280)
	a = m.M
	if bE == 0 {
		goto m
	}
	goto l
M:
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dh
	Fn10157(m, b+1488, b+1248, 111680, 6208656)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aM
	di = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dl
	Fn9870(m, b+1552, b+1232, b+1216, b+1200)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto P
N:
	bK = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	g = Fn10049(m, bK, 72)
	a = m.M
	h = c + g
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g + 16
	V = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = c8
	Fn10109(m, g, V, b+1120)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(g)
	aL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aL
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = db
	Fn9301(m, b+1424, b+1104, b+1088)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dd
	goto O
p:
	dr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ds
	W = 0
	fY = *(*float64)(unsafe.Add(a, uint32(l2)))
	dt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dt == 7 {
		goto U
	}
	i = W
V:
	if i == 0 {
		j = W
		goto W
	}
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = bQ
W:
	if j == 0 {
		goto t
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[20])))
	if int32(uint32(z)>>16) != j {
		goto t
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	X = c + bR
	Y = z & 65535
	Z = Y << 3
	du = int64(*(*uint8)(unsafe.Add(a, uint32(X+Y+Z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = du
	fZ = *(*float64)(unsafe.Add(a, uint32(X+Z+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = fZ
X:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = base.F64_convert_i32_u(l1)
	bT = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	aa = c + bT
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(aa)+1232)))
	f0 = *(*float64)(unsafe.Add(a, uint32(aa)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = f0
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aQ
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dx
	Fn10157(m, b+1472, b+1024, 301824, 3578712)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dB = *(*int64)(unsafe.Add(a, uint32(l2)))
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dA
	dE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dF
	Fn9876(m, b+1424, b+1008, b+992, b+976, b+960)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto f
Q:
	if I == 0 {
		goto f
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dq
	bP = Fn10003(m, b+1056)
	a = m.M
	if bP == 0 {
		goto f
	}
	goto p
U:
	i = base.I32_trunc_sat_f64_u(fY)
	goto V
t:
	dv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dw
	Fn9162(m, b+1424, b+1040, 245448, 3578640)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto X
q:
	dL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = dM
	ab = 0
	f1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	dN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dN == 7 {
		goto Y
	}
	k = ab
Z:
	if k == 0 {
		l = ab
		goto aa
	}
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = bY
aa:
	if l == 0 {
		goto u
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[21])))
	if int32(uint32(A)>>16) != l {
		goto u
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	ac = c + bZ
	ad = A & 65535
	ae = ad << 3
	dO = int64(*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dO
	f2 = *(*float64)(unsafe.Add(a, uint32(ac+ae+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = f2
ab:
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = base.F64_convert_i32_u(l1)
	b1 = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	af = c + b1
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(af)+1232)))
	f3 = *(*float64)(unsafe.Add(a, uint32(af)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aR
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dT
	Fn10157(m, b+1424, b+896, 301856, 3578928)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dX
	Fn10157(m, b+1424, b+880, 149920, 3579000)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	f4 = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	Fn9120(m, b+1440, 2)
	a = m.M
	f5 = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	n = c + base.I32_trunc_sat_f64_u(f5)
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(dY)
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = f4
	b4 = 1
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(b4)
	ag = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	if ag != 0 {
		goto ac
	}
	b5 = Fn10115(m, 309384)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(b5)
	aS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aS
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = d1
	Fn9394(m, b+1424, b+864, 2224752, b+848)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
ad:
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d4
	d8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = eb
	Fn9933(m, b+1424, b+832, b+816, b+800, b+784, b+768)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto g
R:
	if J == 0 {
		goto g
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dK
	bX = Fn10003(m, b+928)
	a = m.M
	if bX == 0 {
		goto g
	}
	goto q
Y:
	k = base.I32_trunc_sat_f64_u(f1)
	goto Z
u:
	dP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dQ
	Fn9162(m, b+1424, b+912, 245448, 3578856)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto ab
ac:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(ag)
	goto ad
r:
	eh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ei
	ah = 0
	f6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ej = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ej == 7 {
		goto ae
	}
	o = ah
af:
	if o == 0 {
		p = ah
		goto ag
	}
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = ca
ag:
	if p == 0 {
		goto v
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[23])))
	if int32(uint32(B)>>16) != p {
		goto v
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	ai = c + cb
	aj = B & 65535
	ak = aj << 3
	ek = int64(*(*uint8)(unsafe.Add(a, uint32(ai+aj+ak&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ek
	f7 = *(*float64)(unsafe.Add(a, uint32(ai+ak+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = f7
ah:
	en = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = base.F64_convert_i32_u(l1)
	cd = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	al = c + cd
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(al)+1232)))
	f8 = *(*float64)(unsafe.Add(a, uint32(al)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = f8
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aT
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ep
	Fn10157(m, b+1424, b+704, 301896, 3579216)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = aV
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	et = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = es
	eu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ev
	Fn9876(m, b+1424, b+688, b+672, b+656, b+640)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto h
S:
	if K == 0 {
		goto h
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = eg
	b9 = Fn10003(m, b+736)
	a = m.M
	if b9 == 0 {
		goto h
	}
	goto r
ae:
	o = base.I32_trunc_sat_f64_u(f6)
	goto af
v:
	el = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = em
	Fn9162(m, b+1424, b+720, 245448, 3579144)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto ah
s:
	eB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = eC
	am = 0
	f9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	eD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eD == 7 {
		goto ai
	}
	q = am
aj:
	if q == 0 {
		r = am
		goto ak
	}
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = ci
ak:
	if r == 0 {
		goto w
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[24])))
	if int32(uint32(C)>>16) != r {
		goto w
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	an = c + cj
	ao = C & 65535
	ap = ao << 3
	eE = int64(*(*uint8)(unsafe.Add(a, uint32(an+ao+ap&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = eE
	ga = *(*float64)(unsafe.Add(a, uint32(an+ap+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = ga
al:
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = base.F64_convert_i32_u(l1)
	cl = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	aq = c + cl
	aW = int64(*(*uint8)(unsafe.Add(a, uint32(aq)+1232)))
	gb = *(*float64)(unsafe.Add(a, uint32(aq)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = gb
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aW
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eJ
	Fn10157(m, b+1424, b+576, 301928, 3579432)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = aY
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eM
	eO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eP
	Fn9876(m, b+1424, b+560, b+544, b+528, b+512)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto d
T:
	if L == 0 {
		goto d
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eA
	ch = Fn10003(m, b+608)
	a = m.M
	if ch == 0 {
		goto d
	}
	goto s
ai:
	q = base.I32_trunc_sat_f64_u(f9)
	goto aj
w:
	eF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eG
	Fn9162(m, b+1424, b+592, 245448, 3579360)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto al
G:
	s = base.I32_trunc_sat_f64_u(gc)
	goto H
n:
	eS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eT
	Fn9162(m, b+1424, b+496, 245536, 3579504)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto J
e:
	eX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eY
	Fn10157(m, b+1424, b+448, 146256, 3579648)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = O
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = eZ
	if 1 < uint64(O+-1) {
		goto am
	}
	br = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	bs = float64(0)
	if base.F64_gt(br, bs)|base.F64_lt(br, bs) == 1 {
		goto x
	}
	goto b
K:
	if N == 0 {
		goto e
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eW
	cs = Fn10003(m, b+464)
	a = m.M
	if cs != 0 {
		goto b
	}
	goto e
x:
	e2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = e3
	av = 0
	ge = *(*float64)(unsafe.Add(a, uint32(l2)))
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if e4 == 7 {
		goto an
	}
	u = av
ao:
	if u == 0 {
		v = av
		goto ap
	}
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = cv
ap:
	if v == 0 {
		goto y
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[25])))
	if int32(uint32(E)>>16) != v {
		goto y
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	aw = c + cw
	ax = E & 65535
	ay = ax << 3
	e5 = int64(*(*uint8)(unsafe.Add(a, uint32(aw+ax+ay&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = e5
	gf = *(*float64)(unsafe.Add(a, uint32(aw+ay+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = gf
aq:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = 37
	az = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = base.F64_convert_i32_u(az)
	aA = c + az
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(aA)+1232)))
	gg = *(*float64)(unsafe.Add(a, uint32(aA)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = gg
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a3
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e8
	Fn10157(m, b+1456, b+400, 302424, 3579792)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fc = *(*int64)(unsafe.Add(a, uint32(l2)))
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fb
	ff = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fg
	Fn9876(m, b+1424, b+384, b+368, b+352, b+336)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto b
am:
	if O == 0 {
		goto b
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e1
	cu = Fn10003(m, b+432)
	a = m.M
	if cu == 0 {
		goto b
	}
	goto x
an:
	u = base.I32_trunc_sat_f64_u(ge)
	goto ao
y:
	e6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e7
	Fn9162(m, b+1424, b+416, 245448, 3579720)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto aq
o:
	fm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fn
	Fn10157(m, b+1424, b+288, 295144, 3579936)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = Q
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fo
	if 1 < uint64(Q+-1) {
		goto ar
	}
	bv = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	bw = float64(0)
	if base.F64_gt(bv, bw)|base.F64_lt(bv, bw) != 1 {
		goto i
	}
	goto c
L:
	if P == 0 {
		goto c
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fl
	cB = Fn10003(m, b+304)
	a = m.M
	if cB == 0 {
		goto c
	}
	goto o
i:
	fr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fs
	aB = 0
	gh = *(*float64)(unsafe.Add(a, uint32(l2)))
	ft = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ft == 7 {
		goto as
	}
	w = aB
at:
	if w == 0 {
		x = aB
		goto au
	}
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = cE
au:
	if x == 0 {
		goto z
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[26])))
	if int32(uint32(F)>>16) != x {
		goto z
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	aC = c + cF
	aD = F & 65535
	aE = aD << 3
	fu = int64(*(*uint8)(unsafe.Add(a, uint32(aC+aD+aE&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = fu
	gi = *(*float64)(unsafe.Add(a, uint32(aC+aE+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = gi
A:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = 37
	aF = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = base.F64_convert_i32_u(aF)
	aG = c + aF
	a6 = int64(*(*uint8)(unsafe.Add(a, uint32(aG)+1232)))
	gj = *(*float64)(unsafe.Add(a, uint32(aG)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = gj
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a6
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fx
	Fn10157(m, b+1424, b+240, 302544, 3580080)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = a8
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fB
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fA
	fC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fD
	Fn9876(m, b+1424, b+224, b+208, b+192, b+176)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto c
ar:
	if Q == 0 {
		goto i
	}
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fq
	cD = Fn10003(m, b+272)
	a = m.M
	if cD != 0 {
		goto c
	}
	goto i
as:
	w = base.I32_trunc_sat_f64_u(gh)
	goto at
z:
	fv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fw
	Fn9162(m, b+1424, b+256, 245448, 3580008)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto A
	goto A
}
func Fn4633(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var bs, b, bt, bu, bv, bw, bx, by, bz, E, bA, G, bB, bC, bD, H int32
	var bE, I, e, l, bF, J, bG, bH, bI, n, bJ, bK, bL, bM, bN, o int32
	var bO, bP, bQ, bR, bS, K, bT, bU, bV, bW, bX, L, bY, p, bZ, N int32
	var b0, b1, b2, b3, b4, b5, O, b6, q, b7, P, b8, b9, ca, cb, cc int32
	var cd, ce, cf, cg, ch, ci, cj, ck, r, cl, cm, cn, co, cp, cq, cr int32
	var cs, ct, cu, cv, cw, cx, cy, cz int32
	var d, s, Q, cA, cB, cC, cD, cE, cF, R, cG, cH, cI, cJ, S, h int64
	var cK, cL, cM, T, U, F, V, cN, cO, cP, cQ, cR, cS, cT, cU, t int64
	var W, X, cV, cW, cX, cY, Y, cZ, c0, c1, c2, Z, c3, c4, c5, c6 int64
	var c7, c8, c9, aa, da, ab, ac, u, db, dc, dd, de, df, dg, ad, dh int64
	var di, dj, dk, ae, dl, dm, af, dn, ag, ah, ai, aj, v, do, dp, dq int64
	var dr, ak, ds, dt, du, dv, al, dw, dx, am, dy, an, ao, ap, aq, w int64
	var dz, dA, ar, dB, dC, dD, dE, as, dF, dG, at, dH, dI, dJ, dK, dL int64
	var dM, dN, dO, au, dP, dQ, dR, av, aw, x, dS, dT, dU, dV, dW, dX int64
	var ax, dY, dZ, d0, d1, ay, d2, d3, az, d4, d5, d6, d7, d8, d9, ea int64
	var eb, aA, ec, ed, ee, aB, aC, y, ef, eg, eh, ei, ej, ek, aD, el int64
	var em, en, eo, aE, aF, ep, aG, aH, aI, aJ, z, eq, er, es, et, aK int64
	var eu, ev, ew, ex, aL, aM, ey, aN, aO, aP, aQ, A, ez, eA, eB, eC int64
	var aR, eD, eE, eF, eG, aS, aT, eH, eI, eJ, eK, eL, B, eM, eN, eO int64
	var eP, aU, eQ, eR, aV, eS, eT, eU, f, aW, eV, eW, eX, eY, aX, eZ int64
	var e0, e1, e2, e3, e4, e5, e6, aY, e7, e8, e9, fa, fb, aZ, a0, a1 int64
	var a2, a3, a4, a5, g, a6, fc, fd, fe, ff, a7 int64
	var a8, a9, fg, fh, i, fi, ba, bb, j, fj, bc, bd, C, fk, be, bf float64
	var D, fl, fm, fn, bg, bh, k, fo, fp, fq, bi, bj, fr, bk, bl, fs float64
	var bm, bn, c, ft, bo, bp, fu, bq, br float64
	bs = m.G0
	b = bs - 4352
	m.G0 = b
	if 33030144 <= uint32(b+2304) {
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bt-(b+2304)) < 131073 {
		goto i
	}
	Fn8678(m, b+2304)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
i:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = d
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = s
	Q = 4683931079197851648
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = d
	Fn9329(m, b+2272, b+1488, b+1472)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = cB
	Fn9896(m, b+2256, b+1456)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cF
	Fn9603(m, b+2288, b+1440, b+1424)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	if 1 < uint64(R+-1) {
		goto o
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	a9 = float64(0)
	if base.F64_gt(a8, a9)|base.F64_lt(a8, a9) != 1 {
		goto f
	}
p:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = h
	cK = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	E = base.I32_wrap_i64(cK)
	if uint32(E+-80) < 12 {
		t = h
		goto d
	}
	if E == 72 {
		t = h
		goto d
	}
	if E == 195 {
		t = h
		goto d
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cM
	Fn9115(m, b+2096, b+1392)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = T
	Fn10116(m, b+1376)
	a = m.M
	fg = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	G = base.I32_trunc_sat_f64_u(fg)
	F = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	V = F & 4294967295
	if V != 0 {
		goto q
	}
	if G == 0 {
		t = F
		goto d
	}
q:
	cN = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = cO
	Fn8912(m, b+2096, b+1360)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cS
	Fn9207(m, b+2096, b+1344)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = cU
	H = base.B2i32(V == 0) | base.B2i32(G != 0)
	Y = F
r:
	if Y != 0 {
		goto s
	}
	if H == 0 {
		goto t
	}
s:
	Fn10117(m)
	a = m.M
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = c0
	Fn9116(m, b+2096, b+1296)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
t:
	I = 2
	Fn9120(m, b+2096, I)
	a = m.M
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = c2
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	fh = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	l = e + base.I32_trunc_sat_f64_u(fh)
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(I)
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 0
	bF = 1
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(bF)
	J = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27])))
	if J != 0 {
		goto u
	}
	bG = Fn10115(m, 136544)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(bG)
	Z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = Z
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = c5
	Fn9394(m, b+2096, b+1280, 2112360, b+1264)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
v:
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = c9
	bI = Fn10129(m, b+1248, 111688, 8)
	a = m.M
	if bI == 0 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = 37
	i = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = i
	n = e + l1
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(n)+64)))
	fi = *(*float64)(unsafe.Add(a, uint32(n)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aa
	da = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = da
	Fn10157(m, b+2224, b+1232, 6328, 2712624)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	ab = 4681738103256252416
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = ab
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ac
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ab
	db = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dg
	Fn9933(m, b+2048, b+1216, b+1200, b+1184, b+1168, b+1152)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	if 1 < uint64(ad+-1) {
		goto x
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	bb = float64(0)
	if base.F64_gt(ba, bb)|base.F64_lt(ba, bb) == 1 {
		goto j
	}
k:
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = i
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(n)+64)))
	fs = *(*float64)(unsafe.Add(a, uint32(n)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aM
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ey
	Fn10157(m, b+2096, b+1120, 6328, 2712696)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = aO
	aP = 4681778235430666240
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = aP
	aQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aQ
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aN
	ez = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = eC
	Fn9933(m, b+2000, b+1104, b+1088, b+1072, b+1056, b+1040)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	if 1 < uint64(aR+-1) {
		goto y
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	bn = float64(0)
	if base.F64_gt(bm, bn)|base.F64_lt(bm, bn) == 1 {
		goto l
	}
	c = i
c:
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = c
	r = e + l1
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(r)+80)))
	ft = *(*float64)(unsafe.Add(a, uint32(r)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = ft
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aT
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eH
	Fn10157(m, b+2096, b+336, 123464, 2713128)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eL
	Fn10157(m, b+2208, b+320, 368, 2713200)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = B
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eP
	Fn9870(m, b+1680, b+304, b+288, b+272)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	if 1 < uint64(aU+-1) {
		goto z
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	bp = float64(0)
	if base.F64_gt(bo, bp)|base.F64_lt(bo, bp) != 1 {
		goto g
	}
h:
	e1 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e2
	Fn10157(m, b+2192, b+128, 368, 2713416)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e4
	cu = Fn10129(m, b+112, 111704, 4)
	a = m.M
	if cu != 0 {
		goto e
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e6
	Fn10157(m, b+2096, b+96, 368, 2713488)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = aY
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = e7
	if aY&4294967167 != 67 {
		goto A
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = e9
B:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = a0
	a1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = 4683926956029247488
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = 4683936301878083584
	Fn10143(m, b+2096, 3, b+1568)
	a = m.M
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = a3
	a4 = 4680777130093576192
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = a4
	a5 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = a5
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = g
	a6 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	Fn9125(m, b+1552, b+64, b+48, b+32, b+16)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b))) = fd
	Fn10015(m, b)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	m.G0 = b + 4352
	return
f:
	bz = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bz == 0 {
		goto C
	}
	cI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cJ
	goto b
o:
	if R == 0 {
		goto f
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cH
	by = Fn10003(m, b+1408)
	a = m.M
	if by != 0 {
		goto p
	}
	goto f
C:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
	goto b
d:
	W = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = W
	X = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = X
	cV = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = X
	Fn9878(m, b+2096, b+1328, b+1312)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = cY
	H = 0
	Y = t
	goto r
u:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(J)
	goto v
w:
	dl = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dm
	bN = Fn10129(m, b+1008, 130592, 3)
	a = m.M
	if bN == 0 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = 37
	j = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = j
	o = e + l1
	af = int64(*(*uint8)(unsafe.Add(a, uint32(o)+64)))
	fj = *(*float64)(unsafe.Add(a, uint32(o)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = af
	dn = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dn
	Fn10157(m, b+2096, b+992, 6328, 2712768)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = ah
	ai = 4683932453587386368
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ai
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aj
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ag
	do = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dr
	Fn9933(m, b+1952, b+976, b+960, b+944, b+928, b+912)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	if 1 < uint64(ak+-1) {
		goto E
	}
	bc = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	bd = float64(0)
	if base.F64_gt(bc, bd)|base.F64_lt(bc, bd) == 1 {
		goto m
	}
n:
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = j
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(o)+64)))
	fr = *(*float64)(unsafe.Add(a, uint32(o)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aF
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ep
	Fn10157(m, b+2096, b+880, 6328, 2712840)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = aH
	aI = 4683933003343200256
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = aI
	aJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = aJ
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aG
	eq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = et
	Fn9933(m, b+1904, b+864, b+848, b+832, b+816, b+800)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	if 1 < uint64(aK+-1) {
		goto F
	}
	bk = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	bl = float64(0)
	if base.F64_gt(bk, bl)|base.F64_lt(bk, bl) != 1 {
		c = j
		goto c
	}
G:
	cg = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cg == 0 {
		goto H
	}
	ew = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ex
	goto b
j:
	bM = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bM == 0 {
		goto I
	}
	dj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dk
	goto b
x:
	if ad == 0 {
		goto k
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = di
	bL = Fn10003(m, b+1136)
	a = m.M
	if bL == 0 {
		goto k
	}
	goto j
I:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
	goto b
D:
	dw = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dx
	bS = Fn10129(m, b+768, 136600, 8)
	a = m.M
	if bS == 0 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = 37
	C = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = C
	K = e + l1
	am = int64(*(*uint8)(unsafe.Add(a, uint32(K)+64)))
	fk = *(*float64)(unsafe.Add(a, uint32(K)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = am
	dy = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dy
	Fn10157(m, b+2096, b+752, 6328, 2712912)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = ao
	ap = 4681725458872532992
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ap
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = aq
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = an
	dz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dA
	Fn9876(m, b+1856, b+736, b+720, b+704, b+688)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	if 1 < uint64(ar+-1) {
		goto K
	}
	be = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	bf = float64(0)
	if base.F64_gt(be, bf)|base.F64_lt(be, bf) != 1 {
		c = C
		goto c
	}
L:
	bW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bW == 0 {
		goto M
	}
	dD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dE
	goto b
m:
	bR = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bR == 0 {
		goto N
	}
	du = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dv
	goto b
E:
	if ak == 0 {
		goto n
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dt
	bQ = Fn10003(m, b+896)
	a = m.M
	if bQ == 0 {
		goto n
	}
	goto m
N:
	al = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
	goto b
J:
	dF = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dG
	bX = Fn10129(m, b+656, 136616, 8)
	a = m.M
	if bX == 0 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = 37
	D = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = D
	L = e + l1
	at = int64(*(*uint8)(unsafe.Add(a, uint32(L)+64)))
	fl = *(*float64)(unsafe.Add(a, uint32(L)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = at
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dH
	Fn10157(m, b+2096, b+640, 6328, 2712984)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = dN
	Fn9120(m, b+2176, 2)
	a = m.M
	fm = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	p = e + base.I32_trunc_sat_f64_u(fm)
	fn = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	*(*float64)(unsafe.Add(a, uint32(p)+24)) = fn
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(dO)
	bZ = 1
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(bZ)
	N = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[28])))
	if N != 0 {
		goto P
	}
	b0 = Fn10115(m, 136632)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = base.F64_convert_i32_u(b0)
	au = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = au
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dR
	Fn9394(m, b+2096, b+624, 2112432, b+608)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
Q:
	av = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = av
	aw = 4681932167058554880
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = av
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = aw
	dS = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = x
	dU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dX
	Fn9933(m, b+1792, b+592, b+576, b+560, b+544, b+528)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	if 1 < uint64(ax+-1) {
		goto R
	}
	bg = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	bh = float64(0)
	if base.F64_gt(bg, bh)|base.F64_lt(bg, bh) != 1 {
		c = D
		goto c
	}
S:
	b4 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if b4 == 0 {
		goto T
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d1
	goto b
K:
	if ar == 0 {
		c = C
		goto c
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dC
	bV = Fn10003(m, b+672)
	a = m.M
	if bV == 0 {
		c = C
		goto c
	}
	goto L
M:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	goto b
O:
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d3
	k = base.F64_convert_i32_u(l1)
	b5 = Fn10129(m, b+496, 111672, 4)
	a = m.M
	if b5 == 0 {
		c = k
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = k
	O = e + l1
	az = int64(*(*uint8)(unsafe.Add(a, uint32(O)+64)))
	fo = *(*float64)(unsafe.Add(a, uint32(O)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = az
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d4
	Fn10157(m, b+2096, b+480, 6328, 2713056)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = ea
	Fn9120(m, b+2176, 2)
	a = m.M
	fp = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	q = e + base.I32_trunc_sat_f64_u(fp)
	fq = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	*(*float64)(unsafe.Add(a, uint32(q)+24)) = fq
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(eb)
	b7 = 1
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(b7)
	P = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[29])))
	if P != 0 {
		goto U
	}
	b8 = Fn10115(m, 136656)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_u(b8)
	aA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aA
	ec = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ee
	Fn9394(m, b+2096, b+464, 2112504, b+448)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
V:
	aB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aB
	aC = 4681773837384155136
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aB
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = aC
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = y
	eh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ek
	Fn9933(m, b+1728, b+432, b+416, b+400, b+384, b+368)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	if 1 < uint64(aD+-1) {
		goto W
	}
	bi = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	bj = float64(0)
	if base.F64_gt(bi, bj)|base.F64_lt(bi, bj) != 1 {
		c = k
		goto c
	}
X:
	cc = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cc == 0 {
		goto Y
	}
	en = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eo
	goto b
P:
	*(*uint16)(unsafe.Add(a, uint32(p)+6)) = uint16(N)
	goto Q
R:
	if ax == 0 {
		c = D
		goto c
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dZ
	b3 = Fn10003(m, b+512)
	a = m.M
	if b3 == 0 {
		c = D
		goto c
	}
	goto S
T:
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
	*(*int64)(unsafe.Add(a, uint32(l0))) = ay
	goto b
U:
	*(*uint16)(unsafe.Add(a, uint32(q)+6)) = uint16(P)
	goto V
W:
	if aD == 0 {
		c = k
		goto c
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = em
	cb = Fn10003(m, b+352)
	a = m.M
	if cb == 0 {
		c = k
		goto c
	}
	goto X
Y:
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aE
	*(*int64)(unsafe.Add(a, uint32(l0))) = aE
	goto b
F:
	if aK == 0 {
		c = j
		goto c
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ev
	cf = Fn10003(m, b+784)
	a = m.M
	if cf == 0 {
		c = j
		goto c
	}
	goto G
H:
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
	*(*int64)(unsafe.Add(a, uint32(l0))) = aL
	goto b
l:
	ck = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ck == 0 {
		goto Z
	}
	eF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eG
	goto b
y:
	if aR == 0 {
		c = i
		goto c
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = eE
	cj = Fn10003(m, b+1024)
	a = m.M
	if cj == 0 {
		c = i
		goto c
	}
	goto l
Z:
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aS
	*(*int64)(unsafe.Add(a, uint32(l0))) = aS
	goto b
e:
	cz = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cz == 0 {
		goto aa
	}
	fe = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ff
	goto b
g:
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = c
	aV = int64(*(*uint8)(unsafe.Add(a, uint32(r)+80)))
	fu = *(*float64)(unsafe.Add(a, uint32(r)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aV
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eS
	Fn10157(m, b+2160, b+240, 123480, 2713272)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	eT = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eU
	Fn10157(m, b+2144, b+224, 368, 2713344)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = f
	aW = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eY
	Fn9876(m, b+1648, b+208, b+192, b+176, b+160)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	if 1 < uint64(aX+-1) {
		goto ab
	}
	bq = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	br = float64(0)
	if base.F64_gt(bq, br)|base.F64_lt(bq, br) == 1 {
		goto h
	}
	goto e
z:
	if aU == 0 {
		goto g
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eR
	co = Fn10003(m, b+256)
	a = m.M
	if co != 0 {
		goto h
	}
	goto g
ab:
	if aX == 0 {
		goto e
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e0
	cs = Fn10003(m, b+144)
	a = m.M
	if cs == 0 {
		goto e
	}
	goto h
A:
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fb
	Fn9072(m, b+2096, b+80)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto B
aa:
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a7
	*(*int64)(unsafe.Add(a, uint32(l0))) = a7
	goto b
}
func Fn4735(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bE, b, bF, bG, P, d, p, bH, q, B, bI, Q, R, S, bJ, bK int32
	var bL, bM, bN, T, C, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY int32
	var bZ, U, r, b0, s, D, b1, V, W, X, b2, b3, Y, t, Z, l int32
	var aa, b4, b5, ab, b6, b7, b8, b9, ac, u, ca, v, E, cb, ad, ae int32
	var af, cc, ag, ah, g, ai, F, cd, ce, cf, aj, cg, ch, ci, cj, ck int32
	var cl, cm, cn, co, ak, w, cp, x, G, cq, al, am, an, cr, cs, ct int32
	var cu, cv, cw, cx, cy, ao, y, cz, z, H, cA, ap, aq, ar, cB, cC int32
	var cD, cE, cF, as, I, at, J, au, e, av, cG, cH, aw, cI, K, cJ int32
	var cK, cL, ax, cM, cN, cO, n, cP, A, L, cQ, ay, az, aA, cR, cS int32
	var cT, cU, cV, cW, cX, aB, aC int32
	var c, cY, cZ, c0, c1, aD, aE, c2, c3, aF, c4, c5, aG, c6, c7, aH int64
	var aI, N, c8, aJ, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk int64
	var dl, dm, dn, do, aK, aL, aM, aN, dp, dq, aO, dr, ds, dt, du, aP int64
	var aQ, dv, dw, dx, dy, aR, dz, dA, dB, dC, dD, dE, aS, aT, dF, dG int64
	var h, dH, O, aU, dI, dJ, o, aV, aW, aX, aY, dK, dL, dM, dN, aZ int64
	var dO, dP, dQ, dR, dS, dT, a0, dU, i, dV, dW, dX, dY, dZ, d0, d1 int64
	var d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, a1, a2, ed, a3, ee int64
	var ef, eg, a4, a5, eh, ei, ej, ek, a6, a7, a8, a9, el, em, en, eo int64
	var ep, eq, ba, bb, er, es, et, eu, ev, ew, ex, ey, ez, eA, bc, bd int64
	var eB, eC, be, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP int64
	var eQ, eR, bf, bg, eS, eT, bh, eU, bi, bj, eV, eW, eX, eY, eZ, j int64
	var e0, e1, e2, e3, k, bk, bl, e4, e5, e6, e7, e8, bm, bn, e9, bo int64
	var fa, fb, fc, fd, fe, ff, fg, fh, bp, bq, fi, fj, fk, fl, fm, fn int64
	var fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz int64
	var fA, fB, br, bs, bt, bu, bv, bw, bx, by, fC, fD, fE, fF, bz, fG float64
	var f, bA, bB, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, bC, bD float64
	var fS, fT, fU, fV float64
	bE = m.G0
	b = bE - 3632
	m.G0 = b
	if 33030144 <= uint32(b+1552) {
		goto u
	}
	bF = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bF-(b+1552)) < 131073 {
		goto u
	}
	Fn8678(m, b+1552)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
u:
	c = 0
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
	P = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	fA = *(*float64)(unsafe.Add(a, uint32(l1)))
	cY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cY == 7 {
		goto I
	}
	p = P
J:
	if p == 0 {
		q = P
		goto K
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(d+p)+6)))
	q = bH
K:
	if q == 0 {
		goto v
	}
	B = *(*int32)(unsafe.Add(a, uint32(d+q<<2&28)+uint32(_consts[30])))
	if int32(uint32(B)>>16) != q {
		goto v
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d+p)+12))
	Q = d + bI
	R = B & 65535
	S = R << 3
	cZ = int64(*(*uint8)(unsafe.Add(a, uint32(Q+R+S&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = cZ
	fB = *(*float64)(unsafe.Add(a, uint32(Q+S+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = fB
L:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aD
	c2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c3
	Fn9881(m, b+1536, b+1088, b+1072)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	if 1 < uint64(aF+-1) {
		goto M
	}
	br = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	bs = float64(0)
	if base.F64_gt(br, bs)|base.F64_lt(br, bs) != 1 {
		goto g
	}
N:
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c7
	Fn10157(m, b+1520, b+1040, 268120, 4063848)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aH
	Fn10157(m, b+3616, b+1024, 430584, 4063920)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = N
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = c8
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	bt = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	bu = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	if N != 1 {
		goto O
	}
	if aJ != 1 {
		goto c
	}
	if base.F64_eq(bu, bt) != 0 {
		goto d
	}
c:
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = do
	Fn10157(m, b+3616, b+912, 430584, 4064136)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aK
	Fn10157(m, b+3616, b+896, 106808, 4064208)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aM
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dq
	Fn9881(m, b+1216, b+880, b+864)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if 1 < uint64(aO+-1) {
		goto P
	}
	bv = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	bw = float64(0)
	if base.F64_gt(bv, bw)|base.F64_lt(bv, bw) != 1 {
		goto h
	}
i:
	U = 0
	fC = *(*float64)(unsafe.Add(a, uint32(l1)))
	dB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dB == 7 {
		goto Q
	}
	r = U
R:
	if r == 0 {
		s = U
		goto S
	}
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(d+r)+6)))
	s = b0
S:
	if s == 0 {
		goto w
	}
	D = *(*int32)(unsafe.Add(a, uint32(d+s<<2&28)+uint32(_consts[31])))
	if int32(uint32(D)>>16) != s {
		goto w
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d+r)+12))
	V = d + b1
	W = D & 65535
	X = W << 3
	dC = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = dC
	fD = *(*float64)(unsafe.Add(a, uint32(V+X+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = fD
T:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aS
	Fn9551(m, b+3616, b+736)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dG
	fE = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	Y = base.I32_trunc_sat_f64_u(fE)
	t = d + Y
	Z = *(*int32)(unsafe.Add(a, uint32(t)))
	if Z < 1 {
		goto e
	}
	l = 0
	aa = Z
U:
	if uint32(aa) <= uint32(l) {
		goto f
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(b4) <= uint32(l) {
		goto f
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	h = *(*int64)(unsafe.Add(a, uint32(d+b5+l<<3)))
	if h == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(h) {
		goto V
	}
	o = 1
	f = base.F64_reinterpret_i64(h)
x:
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = f
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aW
	Fn10157(m, b+1408, b+704, 435008, 4064496)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aX
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dN
	Fn9870(m, b+1168, b+688, b+672, b+656)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if 1 < uint64(aZ+-1) {
		goto W
	}
	bA = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	bB = float64(0)
	if base.F64_gt(bA, bB)|base.F64_lt(bA, bB) == 1 {
		goto y
	}
b:
	aB = l + 1
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if aB < aC {
		l = aB
		aa = aC
		goto U
	}
e:
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fz
X:
	m.G0 = b + 3632
	return
a:
	return
I:
	p = base.I32_trunc_sat_f64_u(fA)
	goto J
v:
	c0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c1
	Fn9162(m, b+3616, b+1104, 455352, 4063776)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto L
g:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
	goto X
M:
	if aF == 0 {
		goto g
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = c5
	bL = Fn10003(m, b+1056)
	a = m.M
	if bL != 0 {
		goto N
	}
	goto g
d:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = di
	Fn10157(m, b+1488, b+944, 268120, 4063992)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dk
	Fn10157(m, b+1472, b+928, 317016, 4064064)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = dm
	goto c
O:
	T = base.I32_wrap_i64(aJ)
	C = base.I32_wrap_i64(N)
	if C&-129 != 67 {
		goto Y
	}
	if T&-129 == 67 {
		goto Z
	}
Y:
	if C != T {
		goto c
	}
	if C != 4 {
		goto aa
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dc
	bO = Fn10146(m, b+1008, b+992)
	a = m.M
	if bO == 0 {
		goto d
	}
	goto c
Z:
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dg
	bP = Fn10130(m, b+976, b+960)
	a = m.M
	if bP == 0 {
		goto c
	}
	goto d
aa:
	if base.I32_trunc_sat_f64_u(bu) == base.I32_trunc_sat_f64_u(bt) {
		goto d
	}
	goto c
h:
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = du
	Fn10157(m, b+3616, b+832, 430584, 4064280)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aP
	Fn10157(m, b+1456, b+816, 103912, 4064352)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dy
	Fn9881(m, b+1200, b+800, b+784)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	if 1 < uint64(aR+-1) {
		goto ab
	}
	bx = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	by = float64(0)
	if base.F64_gt(bx, by)|base.F64_lt(bx, by) == 1 {
		goto i
	}
	goto e
P:
	if aO == 0 {
		goto h
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ds
	bV = Fn10003(m, b+848)
	a = m.M
	if bV != 0 {
		goto i
	}
	goto h
ab:
	if aR == 0 {
		goto e
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dA
	bZ = Fn10003(m, b+768)
	a = m.M
	if bZ == 0 {
		goto e
	}
	goto i
Q:
	r = base.I32_trunc_sat_f64_u(fC)
	goto R
w:
	dD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dE
	Fn9162(m, b+3616, b+752, 430656, 4064424)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto T
f:
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(Y)
	aU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aU
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dI
	Fn9424(m, b+3616, b+720, l)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	fG = *(*float64)(unsafe.Add(a, uint32(b)+3616))
	o = dJ
	f = fG
	goto x
V:
	if h&4398046511104 == 0 {
		goto ac
	}
	ab = b + 3616
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ab))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
	dH = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	fF = *(*float64)(unsafe.Add(a, uint32(b)+3616))
	O = dH
	bz = fF
ad:
	if base.I32_wrap_i64(O) != 0 {
		o = O
		f = bz
		goto x
	}
	goto f
ac:
	O = int64(uint64(h)>>43) & 255
	bz = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto ad
y:
	ac = 0
	fH = *(*float64)(unsafe.Add(a, uint32(l1)))
	dQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dQ == 7 {
		goto ae
	}
	u = ac
af:
	if u == 0 {
		v = ac
		goto ag
	}
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(d+u)+6)))
	v = ca
ag:
	if v == 0 {
		goto z
	}
	E = *(*int32)(unsafe.Add(a, uint32(d+4064568+v<<2&28)))
	if int32(uint32(E)>>16) != v {
		goto z
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d+u)+12))
	ad = d + cb
	ae = E & 65535
	af = ae << 3
	dR = int64(*(*uint8)(unsafe.Add(a, uint32(ad+ae+af&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = dR
	fI = *(*float64)(unsafe.Add(a, uint32(ad+af+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = fI
ah:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = a0
	dU = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dU
	ag = base.I32_wrap_i64(a0)
	if ag != 72 {
		goto ai
	}
	if o != 1 {
		goto j
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto A
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto A
	}
	g = base.I32_trunc_sat_f64_u(f)
aj:
	if 2147483646 < uint32(g) {
		goto B
	}
	if base.F64_ne(f, base.F64_convert_i32_u(g)) != 0 {
		goto B
	}
	fJ = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	ai = base.I32_trunc_sat_f64_u(fJ)
	F = d + ai
	cd = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(cd) <= uint32(g) {
		goto k
	}
	ce = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(ce) <= uint32(g) {
		goto k
	}
	cf = *(*int32)(unsafe.Add(a, uint32(F)+4))
	i = *(*int64)(unsafe.Add(a, uint32(d+cf+g<<3)))
	if i == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(i) {
		goto ak
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = i
l:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = a2
	ed = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ed
	if base.I32_wrap_i64(a2) != 0 {
		goto al
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(ai)
	a3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a3
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ee
	Fn9424(m, b+1392, b+512, g)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
al:
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = eg
m:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a4
	Fn10157(m, b+1424, b+496, 139696, 4064640)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ei
	cl = Fn10129(m, b+480, 132904, 5)
	a = m.M
	if cl != 0 {
		goto b
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ek
	Fn10157(m, b+3616, b+464, 430584, 4064712)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a6
	Fn10157(m, b+3616, b+448, 453312, 4064784)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a8
	co = Fn10129(m, b+432, 135176, 6)
	a = m.M
	if co != 0 {
		goto b
	}
	el = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = em
	ak = 0
	fK = *(*float64)(unsafe.Add(a, uint32(l1)))
	en = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if en == 7 {
		goto am
	}
	w = ak
an:
	if w == 0 {
		x = ak
		goto ao
	}
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(d+w)+6)))
	x = cp
ao:
	if x == 0 {
		goto C
	}
	G = *(*int32)(unsafe.Add(a, uint32(d+4064856+x<<2&28)))
	if int32(uint32(G)>>16) != x {
		goto C
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d+w)+12))
	al = d + cq
	am = G & 65535
	an = am << 3
	eo = int64(*(*uint8)(unsafe.Add(a, uint32(al+am+an&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = eo
	fL = *(*float64)(unsafe.Add(a, uint32(al+an+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = fL
ap:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ba
	er = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = es
	Fn10157(m, b+1344, b+400, 430584, 4064928)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ew = *(*int64)(unsafe.Add(a, uint32(l1)))
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ev
	Fn9870(m, b+1360, b+384, b+368, b+352)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eA
	Fn10157(m, b+3616, b+336, 130592, 4065000)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bc
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eC
	Fn10157(m, b+3616, b+320, 130592, 4065072)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = be
	eD = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	if eE != 1 {
		goto D
	}
	if be != 1 {
		goto D
	}
	fM = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	fN = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	if base.F64_ge(fM, fN) == 0 {
		goto b
	}
aq:
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cy == 0 {
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = 4607182418800017408
	ao = 0
	fO = *(*float64)(unsafe.Add(a, uint32(l1)))
	eJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if eJ == 7 {
		goto as
	}
	y = ao
at:
	if y == 0 {
		z = ao
		goto au
	}
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(d+y)+6)))
	z = cz
au:
	if z == 0 {
		goto E
	}
	H = *(*int32)(unsafe.Add(a, uint32(d+4065144+z<<2&28)))
	if int32(uint32(H)>>16) != z {
		goto E
	}
	cA = *(*int32)(unsafe.Add(a, uint32(d+y)+12))
	ap = d + cA
	aq = H & 65535
	ar = aq << 3
	*(*int64)(unsafe.Add(a, uint32(ap+ar+H&65528)+8)) = 4607182418800017408
	cB = 2
	*(*uint8)(unsafe.Add(a, uint32(ap+aq+ar&524224))) = uint8(cB)
av:
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eR
	Fn10157(m, b+3616, b+240, 430584, 4065216)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bf
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eT
	Fn10157(m, b+3616, b+224, 431136, 4065288)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bh
	eU = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = eU
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bi
	fP = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	bj = bh & 4294967295
	if bj == 72 {
		goto aw
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eW
	Fn9115(m, b+1328, b+208)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eY
	Fn10116(m, b+192)
	a = m.M
aw:
	as = base.I32_trunc_sat_f64_u(fP)
	I = d + as
	at = 0
	fQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	eZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if eZ == 7 {
		goto ax
	}
	J = at
ay:
	au = d + J
	e = at
n:
	if bj != 72 {
		goto az
	}
	av = *(*int32)(unsafe.Add(a, uint32(I)))
	if av <= e {
		goto o
	}
	if uint32(av) <= uint32(e) {
		goto p
	}
	cG = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if uint32(cG) <= uint32(e) {
		goto p
	}
	cH = *(*int32)(unsafe.Add(a, uint32(I)+4))
	j = *(*int64)(unsafe.Add(a, uint32(d+cH+e<<3)))
	if j == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(j) {
		goto aA
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = j
q:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bn
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = e9
	if base.I32_wrap_i64(bn) != 0 {
		goto aB
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(as)
	bo = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bo
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fa
	Fn9424(m, b+1296, b+128, e)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
aB:
	n = e + 1
r:
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = fe
	if J != 0 {
		goto aC
	}
	A = 0
aD:
	if A == 0 {
		goto F
	}
	L = *(*int32)(unsafe.Add(a, uint32(d+4065360+A<<2&28)))
	if int32(uint32(L)>>16) != A {
		goto F
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(au)+12))
	ay = d + cQ
	az = L & 65535
	aA = az << 3
	ff = int64(*(*uint8)(unsafe.Add(a, uint32(ay+az+aA&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = ff
	fT = *(*float64)(unsafe.Add(a, uint32(ay+aA+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = fT
aE:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bp
	fi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	fj = *(*int64)(unsafe.Add(a, uint32(l1)))
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fi
	Fn9870(m, b+1264, b+96, b+80, b+64)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fn
	Fn10157(m, b+1248, b+48, 130592, 4065432)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fp
	Fn10157(m, b+1232, b+32, 130592, 4065504)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	if fq != 1 {
		goto G
	}
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	if fr != 1 {
		goto G
	}
	fU = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	fV = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	if base.F64_gt(fU, fV) == 0 {
		e = n
		goto n
	}
H:
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fx
	e = n
	goto n
W:
	if aZ == 0 {
		goto b
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dP
	b9 = Fn10003(m, b+640)
	a = m.M
	if b9 == 0 {
		goto b
	}
	goto y
ae:
	u = base.I32_trunc_sat_f64_u(fH)
	goto af
z:
	dS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dT
	Fn9162(m, b+3616, b+624, 430656, 4064568)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto ah
k:
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = a1
	goto l
j:
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ea
	Fn9878(m, b+3616, b+576, b+560)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ec
	goto m
ai:
	if ag&-129 != 67 {
		goto j
	}
	if o != 1 {
		goto j
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d4
	Fn9060(m, b+3616, b+608, b+592)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = d6
	goto m
A:
	if base.F64_gt(f, float64(0)) != 0 {
		goto aF
	}
	ah = 0
aG:
	g = ah
	goto aj
aF:
	ah = -1
	goto aG
B:
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dY
	Fn9878(m, b+3616, b+544, b+528)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = d0
	goto m
ak:
	if i&4398046511104 != 0 {
		aj = b + 3616
		*(*int64)(unsafe.Add(a, uint32(aj)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aj))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto l
am:
	w = base.I32_trunc_sat_f64_u(fK)
	goto an
C:
	ep = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eq
	Fn9162(m, b+3616, b+416, 455376, 4064856)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto ap
D:
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eI
	cw = Fn10149(m, b+304, b+288)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if 1 < uint32(cw) {
		goto b
	}
	goto aq
ar:
	Fn10017(m, 42, 96824)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
as:
	y = base.I32_trunc_sat_f64_u(fO)
	goto at
E:
	eK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eN
	Fn9166(m, b+3616, b+272, 455264, b+256, 4065144, 1)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto av
ax:
	J = base.I32_trunc_sat_f64_u(fQ)
	goto ay
p:
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = bm
	goto q
o:
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	if e6 != 0 {
		goto aH
	}
	fS = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	if base.I32_trunc_sat_f64_u(fS) == 0 {
		goto b
	}
aH:
	Fn10117(m)
	a = m.M
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e8
	Fn9116(m, b+3616, b+144)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto b
az:
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e1
	Fn9207(m, b+3616, b+176)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = e3
	fR = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	K = d + base.I32_trunc_sat_f64_u(fR)
	cJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(cJ) < 3 {
		goto s
	}
	cK = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if uint32(cK) <= 2 {
		goto s
	}
	cL = *(*int32)(unsafe.Add(a, uint32(K)+4))
	k = *(*int64)(unsafe.Add(a, uint32(d+cL)+16))
	if k == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(k) {
		goto aI
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = k
t:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	if 1 < uint64(bl+-1) {
		goto aJ
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	bD = float64(0)
	if base.F64_gt(bC, bD)|base.F64_lt(bC, bD) != 1 {
		n = e
		goto r
	}
	goto o
aA:
	if j&4398046511104 != 0 {
		aw = b + 3616
		*(*int64)(unsafe.Add(a, uint32(aw)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aw))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto q
s:
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bk
	goto t
aI:
	if k&4398046511104 != 0 {
		ax = b + 1120
		*(*int64)(unsafe.Add(a, uint32(ax)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ax))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto t
aJ:
	if bl == 0 {
		n = e
		goto r
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e5
	cM = Fn10003(m, b+160)
	a = m.M
	if cM == 0 {
		n = e
		goto r
	}
	goto o
aC:
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(au)+6)))
	A = cP
	goto aD
F:
	fg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fh
	Fn9162(m, b+3616, b+112, 455376, 4065360)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto aE
G:
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b))) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fv
	cV = Fn10149(m, b+16, b)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if cV != 1 {
		e = n
		goto n
	}
	goto H
	goto H
}
func Fn5802(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var a0, a, a1, a2, r, f, i, a3, j, n, a4, s, t, u, a5, a6 int32
	var a7, a8, a9, g, d, ba, bb, bc, v, bd, be, bf, bg, bh, bi, bj int32
	var bk, w, bl, bm, bn, bo, bp, bq, br, x, bs, bt, bu, bv, bw, bx int32
	var by, y, z, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch int32
	var ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx int32
	var cy, cz, cA, cB, cC, cD, cE int32
	var c, cF, cG, cH, cI, cJ, cK, o, p, cL, cM, cN, cO, cP, cQ, A int64
	var cR, cS, cT, cU, cV, cW, B, C, D, cX, E, cY, cZ, F, c0, c1 int64
	var G, H, c2, c3, c4, c5, c6, c7, I, J, c8, c9, K, da, db, L int64
	var N, dc, dd, de, df, dg, dh, O, P, di, dj, Q, dk, dl, R, S int64
	var dm, dn, do, dp, dq, dr, T, U, ds, dt, V, du, dv, W, X, dw int64
	var dx, dy, dz, dA, dB, Y, dC, dD, dE, dF, Z, aa, ab, ac, dG, dH int64
	var dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX int64
	var ad, ae, af, ag, dY, dZ, d0, d1, d2, d3, d4, d5, e, ah, ai, aj int64
	var ak, d6, q, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, k, eh, ei int64
	var ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, al, ev, ew, ex int64
	var ey, am, an, ez, eA, eB, eC, l, eD, eE, eF, eG, eH, eI, eJ, ao int64
	var ap, aq, ar, eK, eL, eM, eN, eO, eP, as, at, au, eQ, eR, eS, eT int64
	var av, aw, ax, ay, eU, eV, az, eW, eX, aA, eY, eZ, aB, aC, e0, e1 int64
	var e2, e3, e4, e5, aD, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg int64
	var fh, aE, fi, fj, fk, fl, aF, aG, aH, aI, fm, fn, aJ int64
	var fo, fp, fq, fr, fs, aK, aL, aM, aN, aO, aP, ft, aQ, aR, fu, h float64
	var aS, aT, fv, fw, aU, aV, fx, aW, aX, aY, aZ float64
	a0 = m.G0
	a = a0 - 4208
	m.G0 = a
	if 33030144 <= uint32(a+2144) {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(a1-(a+2144)) < 131073 {
		goto h
	}
	Fn8678(m, a+2144)
	b = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
h:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = c
	cF = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = cG
	r = 0
	f = *(*int32)(unsafe.Add(b, _consts[0]))
	fo = *(*float64)(unsafe.Add(b, uint32(l2)))
	cH = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if cH == 7 {
		goto q
	}
	i = r
r:
	if i == 0 {
		j = r
		goto s
	}
	a3 = int32(*(*uint16)(unsafe.Add(b, uint32(f+i)+6)))
	j = a3
s:
	if j == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(b, uint32(f+j<<2&28)+uint32(_consts[32])))
	if int32(uint32(n)>>16) != j {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(b, uint32(f+i)+12))
	s = f + a4
	t = n & 65535
	u = t << 3
	cI = int64(*(*uint8)(unsafe.Add(b, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = cI
	fp = *(*float64)(unsafe.Add(b, uint32(s+u+n&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = fp
t:
	o = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = p
	cL = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = cQ
	Fn9876(m, a+4192, a+1656, a+1640, a+1624, a+1608)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if A == 0 {
		goto j
	}
	if A != 7 {
		goto u
	}
	fq = *(*float64)(unsafe.Add(b, uint32(l3)))
	if base.I32_trunc_sat_f64_u(fq) == 0 {
		goto j
	}
u:
	cR = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = cS
	Fn10157(m, a+2128, a+1592, 594632, 6090576)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = cW
	Fn10157(m, a+2112, a+1576, 3152, 6090648)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = B
	Fn10157(m, a+4192, a+1560, 139696, 6090720)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = D
	cX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = cX
	g = base.I32_wrap_i64(D)
	if g|128 != 195 {
		goto b
	}
	fr = *(*float64)(unsafe.Add(b, uint32(a)+2128))
	d = f + base.I32_trunc_sat_f64_u(fr)
	ba = *(*int32)(unsafe.Add(b, uint32(d)))
	switch ba + -9 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	default:
	}
b:
	aJ = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aJ
	*(*int64)(unsafe.Add(b, uint32(l0))) = aJ
	m.G0 = a + 4208
	return
a:
	return
q:
	i = base.I32_trunc_sat_f64_u(fo)
	goto r
i:
	cJ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = cK
	Fn9162(m, a+4192, a+1672, 872088, 6090504)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto t
j:
	Fn10017(m, 42, 96968)
	b = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	az = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = az
	eW = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = eX
	aA = 4693393338827538432
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = az
	cp = Fn10130(m, a+1544, a+1528)
	b = m.M
	if cp == 0 {
		goto b
	}
	cq = *(*int32)(unsafe.Add(b, uint32(a)+2088))
	if cq != 7 {
		goto A
	}
	fx = *(*float64)(unsafe.Add(b, uint32(a)+2080))
	if base.I32_trunc_sat_f64_u(fx) == 0 {
		goto b
	}
A:
	eY = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = eZ
	Fn10157(m, a+4192, a+1512, 111656, 6093816)
	b = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = aB
	Fn10157(m, a+2096, a+1496, 183536, 6093888)
	b = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = e1
	Fn10157(m, a+2048, a+1480, 111736, 6093960)
	b = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	e2 = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = e5
	Fn9886(m, a+1704, a+1464, a+1448)
	b = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	if 1 < uint64(aD+-1) {
		goto B
	}
	aW = *(*float64)(unsafe.Add(b, uint32(a)+1704))
	aX = float64(0)
	if base.F64_gt(aW, aX)|base.F64_lt(aW, aX) != 1 {
		goto d
	}
c:
	fk = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = fk
	fl = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = fl
	Fn10157(m, a+4192, a+1320, 183536, 6094248)
	b = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = aF
	Fn10157(m, a+4192, a+1304, 111736, 6094320)
	b = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = aI
	fm = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = fn
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = aH
	Fn9887(m, a+4192, a+1288, a+1272)
	b = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto b
k:
	eO = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = eP
	Fn10157(m, a+4192, a+1128, 183536, 6093600)
	b = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = as
	Fn5798(m, a+4192, a, a+1112)
	b = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	if 1 < uint64(au+-1) {
		goto C
	}
	aU = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	aV = float64(0)
	if base.F64_gt(aU, aV)|base.F64_lt(aU, aV) != 1 {
		goto e
	}
	goto b
D:
	if Y == 0 {
		goto b
	}
	eM = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = eM
	eN = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = eN
	ci = Fn10003(m, a+1144)
	b = m.M
	if ci == 0 {
		goto b
	}
	goto k
l:
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = d3
	Fn10157(m, a+2032, a+888, 594632, 6092016)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = d5
	Fn10157(m, a+2016, a+872, 137896, 6092088)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = e
	bW = *(*int32)(unsafe.Add(b, _consts[35]))
	h = *(*float64)(unsafe.Add(b, uint32(a)+2016))
	ah = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	ai = ah + -1
	if 3 < uint64(ai) {
		goto f
	}
	switch base.I32_wrap_i64(ai) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto E
	}
	aj = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(aj) {
		goto F
	}
	ak = aj
G:
	q = ak
m:
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = q
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = ec
	Fn9927(m, a+2000, 2, bW+7355, a+856, l1, a+840, a+824, 1, a+1752)
	b = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = ee
	Fn9115(m, a+1984, a+808)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = eg
	Fn10116(m, a+792)
	b = m.M
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = k
	eh = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = ei
	bZ = Fn9956(m, a+776, a+760, 0)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ != 0 {
		goto H
	}
I:
	ej = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = ek
	Fn9957(m, a+1968, a+744)
	b = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	el = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = em
	b2 = Fn9958(m, a+728)
	b = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 == 0 {
		goto J
	}
	en = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = eo
	Fn9477(m, a+4192, a+712)
	b = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = eq
J:
	er = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = es
	Fn10157(m, a+1952, a+696, 183536, 6093024)
	b = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	et = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = eu
	Fn5798(m, a+4192, a, a+680)
	b = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	if 1 < uint64(al+-1) {
		goto K
	}
	aS = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	aT = float64(0)
	if base.F64_gt(aS, aT)|base.F64_lt(aS, aT) != 1 {
		goto g
	}
n:
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = l
	eD = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = eE
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = l
	cb = Fn9956(m, a+584, a+568, 0)
	b = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb == 0 {
		goto I
	}
H:
	eF = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	if eF != 0 {
		goto L
	}
	fv = *(*float64)(unsafe.Add(b, uint32(a)+1984))
	if base.I32_trunc_sat_f64_u(fv) == 0 {
		goto M
	}
L:
	Fn10117(m)
	b = m.M
	eG = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = eH
	Fn9116(m, a+4192, a+552)
	b = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
M:
	ce = *(*int32)(unsafe.Add(b, uint32(a)+2088))
	if ce != 7 {
		goto N
	}
	fw = *(*float64)(unsafe.Add(b, uint32(a)+2080))
	if base.I32_trunc_sat_f64_u(fw) == 0 {
		goto b
	}
N:
	eI = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = eJ
	Fn10157(m, a+4192, a+536, 183536, 6093240)
	b = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = ao
	Fn10157(m, a+4192, a+520, 111736, 6093312)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = ar
	eK = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = eL
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aq
	Fn9887(m, a+4192, a+504, a+488)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto b
O:
	if T == 0 {
		goto b
	}
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = d1
	bT = Fn10003(m, a+904)
	b = m.M
	if bT == 0 {
		goto b
	}
	goto l
o:
	dK = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = dL
	Fn10157(m, a+2032, a+344, 594632, 6091368)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = dN
	Fn10157(m, a+2016, a+328, 594416, 6091440)
	b = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = dP
	Fn10157(m, a+2000, a+312, 183536, 6091512)
	b = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = dR
	Fn10157(m, a+1984, a+296, 111736, 6091584)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = dV
	Fn9887(m, a+4192, a+280, a+264)
	b = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(b, uint32(a)+2088))
	if bP != 7 {
		goto P
	}
	fu = *(*float64)(unsafe.Add(b, uint32(a)+2080))
	if base.I32_trunc_sat_f64_u(fu) == 0 {
		goto b
	}
P:
	dW = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = dX
	Fn10157(m, a+4192, a+248, 183536, 6091656)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = ad
	Fn10157(m, a+4192, a+232, 111736, 6091728)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = ag
	dY = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = dZ
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = af
	Fn9887(m, a+4192, a+216, a+200)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto b
Q:
	if O == 0 {
		goto b
	}
	dI = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = dJ
	bJ = Fn10003(m, a+360)
	b = m.M
	if bJ == 0 {
		goto b
	}
	goto o
p:
	dE = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = dF
	Fn10157(m, a+4192, a+56, 183536, 6091008)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = Z
	Fn10157(m, a+4192, a+40, 111736, 6091080)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = ac
	dG = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = dH
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ab
	Fn9887(m, a+4192, a+24, a+8)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto b
R:
	if I == 0 {
		goto b
	}
	dC = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = dD
	bF = Fn10003(m, a+72)
	b = m.M
	if bF == 0 {
		goto b
	}
	goto p
y:
	if g != 195 {
		goto S
	}
	bx = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	y = bx
T:
	z = y & 65535
	if z == 67 {
		goto z
	}
	if z != 80 {
		goto b
	}
	U = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = U
	ds = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = dt
	V = 4693390796206899200
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = U
	bz = Fn10130(m, a+1256, a+1240)
	b = m.M
	if bz == 0 {
		goto b
	}
	bA = *(*int32)(unsafe.Add(b, uint32(a)+2088))
	if bA != 7 {
		goto U
	}
	ft = *(*float64)(unsafe.Add(b, uint32(a)+2080))
	if base.I32_trunc_sat_f64_u(ft) == 0 {
		goto b
	}
U:
	du = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = dv
	Fn10157(m, a+4192, a+1224, 111656, 6093384)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = W
	Fn10157(m, a+2096, a+1208, 183536, 6093456)
	b = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	dw = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = dx
	Fn10157(m, a+2048, a+1192, 111736, 6093528)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = dB
	Fn9886(m, a+1720, a+1176, a+1160)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	if 1 < uint64(Y+-1) {
		goto D
	}
	aQ = *(*float64)(unsafe.Add(b, uint32(a)+1720))
	aR = float64(0)
	if base.F64_gt(aQ, aR)|base.F64_lt(aQ, aR) == 1 {
		goto k
	}
	goto b
x:
	if g != 195 {
		goto V
	}
	bq = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	x = bq
W:
	if x != 68 {
		goto b
	}
	P = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = P
	di = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = dj
	Q = 4693421032776663040
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = P
	bs = Fn10130(m, a+1016, a+1000)
	b = m.M
	if bs == 0 {
		goto b
	}
	dk = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = dl
	Fn10157(m, a+4192, a+984, 3152, 6091800)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = R
	Fn10157(m, a+2096, a+968, 183536, 6091872)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = dn
	Fn10157(m, a+2048, a+952, 111736, 6091944)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = dr
	Fn9886(m, a+1808, a+936, a+920)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	if 1 < uint64(T+-1) {
		goto O
	}
	aO = *(*float64)(unsafe.Add(b, uint32(a)+1808))
	aP = float64(0)
	if base.F64_gt(aO, aP)|base.F64_lt(aO, aP) == 1 {
		goto l
	}
	goto b
w:
	if g != 195 {
		goto X
	}
	bj = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	w = bj
Y:
	if w != 83 {
		goto b
	}
	J = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = J
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = c9
	K = 4693360284759228416
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = J
	bl = Fn10130(m, a+472, a+456)
	b = m.M
	if bl == 0 {
		goto b
	}
	da = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = db
	Fn10157(m, a+4192, a+440, 3152, 6091152)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = L
	Fn10157(m, a+2096, a+424, 183536, 6091224)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = dd
	Fn10157(m, a+2048, a+408, 111736, 6091296)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = de
	df = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = dh
	Fn9886(m, a+1824, a+392, a+376)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	if 1 < uint64(O+-1) {
		goto Q
	}
	aM = *(*float64)(unsafe.Add(b, uint32(a)+1824))
	aN = float64(0)
	if base.F64_gt(aM, aN)|base.F64_lt(aM, aN) == 1 {
		goto o
	}
	goto b
v:
	if g != 195 {
		goto Z
	}
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	v = bb
aa:
	if v != 76 {
		goto b
	}
	E = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = E
	cY = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = cZ
	F = 4693353069214171136
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = E
	bd = Fn10130(m, a+184, a+168)
	b = m.M
	if bd == 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(b, uint32(a)+2088))
	if be != 7 {
		goto ab
	}
	fs = *(*float64)(unsafe.Add(b, uint32(a)+2080))
	if base.I32_trunc_sat_f64_u(fs) == 0 {
		goto b
	}
ab:
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = c1
	Fn10157(m, a+4192, a+152, 594416, 6090792)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = G
	Fn10157(m, a+2096, a+136, 183536, 6090864)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c3
	Fn10157(m, a+2048, a+120, 111736, 6090936)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c7
	Fn9886(m, a+1840, a+104, a+88)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	if 1 < uint64(I+-1) {
		goto R
	}
	aK = *(*float64)(unsafe.Add(b, uint32(a)+1840))
	aL = float64(0)
	if base.F64_gt(aK, aL)|base.F64_lt(aK, aL) == 1 {
		goto p
	}
	goto b
Z:
	bc = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	v = bc
	goto aa
X:
	bk = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	w = bk
	goto Y
V:
	br = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	x = br
	goto W
S:
	by = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	y = by
	goto T
f:
	q = ah<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto m
E:
	if base.F64_ge(h, float64(0)) == 0 {
		goto ac
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto f
	}
ac:
	d6 = Fn9997(m, h)
	b = m.M
	q = d6
	goto m
F:
	ak = 9221120237041090560
	goto G
g:
	ex = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = ey
	Fn10157(m, a+4192, a+648, 183536, 6093096)
	b = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = am
	Fn10157(m, a+1936, a+632, 111736, 6093168)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ez = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = eC
	Fn9887(m, a+4192, a+616, a+600)
	b = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto n
K:
	if al == 0 {
		goto g
	}
	ev = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = ew
	b7 = Fn10003(m, a+664)
	b = m.M
	if b7 != 0 {
		goto n
	}
	goto g
e:
	eS = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = eS
	eT = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = eT
	Fn10157(m, a+4192, a+1080, 183536, 6093672)
	b = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = av
	Fn10157(m, a+4192, a+1064, 111736, 6093744)
	b = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = ay
	eU = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = eU
	eV = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = eV
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = ax
	Fn9887(m, a+4192, a+1048, a+1032)
	b = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto b
C:
	if au == 0 {
		goto e
	}
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = eR
	cl = Fn10003(m, a+1096)
	b = m.M
	if cl != 0 {
		goto b
	}
	goto e
d:
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = e9
	Fn10157(m, a+2032, a+1416, 111688, 6094032)
	b = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	fa = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = fb
	Fn10157(m, a+2016, a+1400, 183536, 6094104)
	b = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	fc = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = fc
	fd = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = fd
	Fn10157(m, a+2000, a+1384, 111736, 6094176)
	b = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	fe = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = ff
	fg = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = fh
	Fn9886(m, a+1688, a+1368, a+1352)
	b = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	if 1 < uint64(aE+-1) {
		goto ad
	}
	aY = *(*float64)(unsafe.Add(b, uint32(a)+1688))
	aZ = float64(0)
	if base.F64_gt(aY, aZ)|base.F64_lt(aY, aZ) == 1 {
		goto c
	}
	goto b
B:
	if aD == 0 {
		goto d
	}
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = e6
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = e7
	cv = Fn10003(m, a+1432)
	b = m.M
	if cv != 0 {
		goto c
	}
	goto d
ad:
	if aE == 0 {
		goto b
	}
	fi = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = fj
	cA = Fn10003(m, a+1336)
	b = m.M
	if cA == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn7393(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var bW, b, bX, bY, bZ, b0, R, l, n, b1, o, A, b2, S, T, U int32
	var b3, b4, b5, b6, b7, b8, b9, V, ca, cb, W, cc, e, X, p, cd int32
	var q, B, ce, Y, Z, aa, cf, cg, ch, ci, c, r, cj, ck, cl, cm int32
	var cn, co, cp, cq, cr, cs, ct, cu, ab, s, cv, t, C, cw, ac, ad int32
	var ae, cx, cy, cz, cA, af, u, cB, v, D, cC, ag, ah, ai, cD, aj int32
	var ak, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS int32
	var al, w, cT, x, E, cU, am, an, ao, cV, cW, cX, cY, ap, y, cZ int32
	var z, F, c0, aq, ar, as, c1, at, au, c2, c3 int32
	var d, c4, c5, av, c6, c7, c8, c9, da, db, dc, dd, aw, ax, de, df int64
	var dg, dh, di, dj, dk, dl, dm, dn, do, dp, ay, az, dq, dr, aA, aB int64
	var ds, dt, aC, du, dv, dw, dx, dy, dz, dA, dB, aD, aE, dC, dD, dE int64
	var dF, dG, dH, aF, dI, aG, aH, aI, aJ, dJ, dK, dL, dM, dN, dO, aK int64
	var aL, aM, aN, aO, dP, G, aP, aQ, aR, aS, dQ, H, aT, aU, aV, aW int64
	var dR, I, aX, aY, aZ, a0, dS, J, a1, a2, a3, a4, dT, K, a5, a6 int64
	var a7, a8, dU, L, dV, dW, dX, dY, dZ, d0, d1, d2, N, d3, d4, d5 int64
	var a9, d6, d7, d8, d9, ba, ea, eb, ec, ed, ee, bb, ef, eg, eh, ei int64
	var ej, ek, el, em, en, eo, ep, bc, bd, be, bf, eq, er, bg, bh, es int64
	var et, eu, ev, bi, ew, ex, ey, ez, eA, eB, eC, eD, bj, bk, bl, bm int64
	var eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, bn, eR, eS int64
	var eT, eU, bo, bp, O, eV, eW, eX, eY, eZ, bq, br, P, bs, e0, e1 int64
	var e2, e3, bt, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, bu, bv int64
	var bw, bx, ff, fg, by, bz, fh, fi, fj, fk, bA, fl, fm, fn, fo, fp int64
	var fq, fr, fs, bB, bC, bD, bE, ft, fu, fv, fw, fx, fy, fz, fA, fB int64
	var bF int64
	var bG, bH, fC, fD, bI, bJ, fE, fF, Q, fG, f, g, h, i, j, k float64
	var bK, bL, bM, bN, fH, fI, fJ, fK, bO, bP, fL, fM, fN, bQ, bR, bS float64
	var bT, fO, fP, fQ, fR, bU, bV, fS, fT, fU float64
	bW = m.G0
	b = bW - 3600
	m.G0 = b
	if 33030144 <= uint32(b+1536) {
		goto l
	}
	bX = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bX-(b+1536)) < 131073 {
		goto l
	}
	Fn8678(m, b+1536)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
l:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = d
	c4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = c5
	Fn10157(m, b+1520, b+1120, 153424, 3202728)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	if 1 < uint64(av+-1) {
		goto I
	}
	bG = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	bH = float64(0)
	if base.F64_gt(bG, bH)|base.F64_lt(bG, bH) == 1 {
		goto m
	}
d:
	ay = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ay
	az = 4684511621337317376
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = az
	dq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ay
	Fn8736(m, b+3584, b+976, b+960)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aA
	aB = 4631811479262199808
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aB
	ds = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aB
	Fn9906(m, b+1312, b+944, b+928)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	if 1 < uint64(aC+-1) {
		goto J
	}
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	bI = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	bJ = float64(0)
	if base.F64_gt(bI, bJ)|base.F64_lt(bI, bJ) == 1 {
		e = V
		goto n
	}
	c = V
e:
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = 37
	Q = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = Q
	r = c + l1
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	fG = *(*float64)(unsafe.Add(a, uint32(r)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aF
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dI
	Fn10157(m, b+3584, b+816, 376, 3203232)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aG
	Fn8763(m, b+1280, b+800)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	aI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aI
	aJ = 4688561534979276800
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dM
	Fn9218(m, b+3584, b+784, b+768, b+752)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dO
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aK
	f = *(*float64)(unsafe.Add(a, uint32(l3)))
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aM = aL + -1
	if 3 < uint64(aM) {
		goto f
	}
	switch base.I32_wrap_i64(aM) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto K
	}
	aN = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(aN) {
		goto L
	}
	aO = aN
M:
	G = aO
o:
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = G
	g = *(*float64)(unsafe.Add(a, uint32(l4)))
	aP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aQ = aP + -1
	if 3 < uint64(aQ) {
		goto g
	}
	switch base.I32_wrap_i64(aQ) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto N
	}
	aR = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(aR) {
		goto O
	}
	aS = aR
P:
	H = aS
p:
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = H
	h = *(*float64)(unsafe.Add(a, uint32(l5)))
	aT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aU = aT + -1
	if 3 < uint64(aU) {
		goto h
	}
	switch base.I32_wrap_i64(aU) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto Q
	}
	aV = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(aV) {
		goto R
	}
	aW = aV
S:
	I = aW
q:
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = I
	i = *(*float64)(unsafe.Add(a, uint32(l6)))
	aX = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	aY = aX + -1
	if 3 < uint64(aY) {
		goto i
	}
	switch base.I32_wrap_i64(aY) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto T
	}
	aZ = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(aZ) {
		goto U
	}
	a0 = aZ
V:
	J = a0
r:
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = J
	j = *(*float64)(unsafe.Add(a, uint32(l7)))
	a1 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	a2 = a1 + -1
	if 3 < uint64(a2) {
		goto j
	}
	switch base.I32_wrap_i64(a2) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto W
	}
	a3 = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(a3) {
		goto X
	}
	a4 = a3
Y:
	K = a4
s:
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = K
	k = *(*float64)(unsafe.Add(a, uint32(l8)))
	a5 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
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
	a7 = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(a7) {
		goto aa
	}
	a8 = a7
ab:
	L = a8
t:
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = L
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dY = *(*int64)(unsafe.Add(a, uint32(l2)))
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dX
	Fn9895(m, b+3584, b+736, b+720, b+704, 6, b+1200)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d2
	Fn10157(m, b+3584, b+688, 135176, 3203304)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = N
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = d3
	if 1 < uint64(N+-1) {
		goto ac
	}
	bK = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	bL = float64(0)
	if base.F64_gt(bK, bL)|base.F64_lt(bK, bL) == 1 {
		goto u
	}
c:
	eN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eO
	Fn10157(m, b+1504, b+368, 97528, 3203664)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eQ
	cI = Fn10129(m, b+352, 245024, 16)
	a = m.M
	if cI == 0 {
		goto b
	}
	bn = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 1 < uint64(bn+-1) {
		goto ad
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(l7)))
	bR = float64(0)
	if base.F64_gt(bQ, bR)|base.F64_lt(bQ, bR) == 1 {
		goto v
	}
b:
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bF
	*(*int64)(unsafe.Add(a, uint32(l0))) = bF
	m.G0 = b + 3600
	return
a:
	return
m:
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = c9
	R = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	fC = *(*float64)(unsafe.Add(a, uint32(l2)))
	da = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if da == 7 {
		goto ae
	}
	n = R
af:
	if n == 0 {
		o = R
		goto ag
	}
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(l+n)+6)))
	o = b1
ag:
	if o == 0 {
		goto w
	}
	A = *(*int32)(unsafe.Add(a, uint32(l+o<<2&28)+uint32(_consts[36])))
	if int32(uint32(A)>>16) != o {
		goto w
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l+n)+12))
	S = l + b2
	T = A & 65535
	U = T << 3
	db = int64(*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = db
	fD = *(*float64)(unsafe.Add(a, uint32(S+U+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3584)) = fD
ah:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aw
	de = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = df
	Fn10157(m, b+1456, b+1072, 153424, 3202872)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dh
	Fn10157(m, b+1440, b+1056, 128032, 3202944)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dj
	Fn10157(m, b+1424, b+1040, 128016, 3203016)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dn = *(*int64)(unsafe.Add(a, uint32(l2)))
	do = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dm
	Fn9870(m, b+3584, b+1024, b+1008, b+992)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto d
I:
	if av == 0 {
		goto d
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c7
	b0 = Fn10003(m, b+1104)
	a = m.M
	if b0 == 0 {
		goto d
	}
	goto m
ae:
	n = base.I32_trunc_sat_f64_u(fC)
	goto af
w:
	dc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dd
	Fn9162(m, b+3584, b+1088, 227976, 3202800)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto ah
ai:
	Fn10017(m, 42, 96824)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dx
	X = 0
	fE = *(*float64)(unsafe.Add(a, uint32(l2)))
	dy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dy == 7 {
		goto aj
	}
	p = X
ak:
	if p == 0 {
		q = X
		goto al
	}
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(e+p)+6)))
	q = cd
al:
	if q == 0 {
		goto x
	}
	B = *(*int32)(unsafe.Add(a, uint32(e+q<<2&28)+uint32(_consts[37])))
	if int32(uint32(B)>>16) != q {
		goto x
	}
	ce = *(*int32)(unsafe.Add(a, uint32(e+p)+12))
	Y = e + ce
	Z = B & 65535
	aa = Z << 3
	dz = int64(*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = dz
	fF = *(*float64)(unsafe.Add(a, uint32(Y+aa+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3584)) = fF
am:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aD
	dC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dD
	Fn9881(m, b+1488, b+880, b+864)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+1528))
	if ch == 0 {
		goto ai
	}
	dE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dH
	Fn9166(m, b+1472, b+848, 127936, b+832, 3203160, 1)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	c = e
	goto e
J:
	if aC == 0 {
		ca = *(*int32)(unsafe.Add(a, _consts[0]))
		c = ca
		goto e
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dv
	cb = 0
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	cc = Fn10003(m, b+912)
	a = m.M
	if cc == cb {
		c = W
		goto e
	}
	e = W
	goto n
aj:
	p = base.I32_trunc_sat_f64_u(fE)
	goto ak
x:
	dA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dB
	Fn9162(m, b+3584, b+896, 277256, 3203088)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto am
f:
	G = aL<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto o
K:
	if base.F64_ge(f, float64(0)) == 0 {
		goto an
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto f
	}
an:
	dP = Fn9997(m, f)
	a = m.M
	G = dP
	goto o
L:
	aO = 9221120237041090560
	goto M
g:
	H = aP<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto p
N:
	if base.F64_ge(g, float64(0)) == 0 {
		goto ao
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto g
	}
ao:
	dQ = Fn9997(m, g)
	a = m.M
	H = dQ
	goto p
O:
	aS = 9221120237041090560
	goto P
h:
	I = aT<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto q
Q:
	if base.F64_ge(h, float64(0)) == 0 {
		goto ap
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto h
	}
ap:
	dR = Fn9997(m, h)
	a = m.M
	I = dR
	goto q
R:
	aW = 9221120237041090560
	goto S
i:
	J = aX<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto r
T:
	if base.F64_ge(i, float64(0)) == 0 {
		goto aq
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto i
	}
aq:
	dS = Fn9997(m, i)
	a = m.M
	J = dS
	goto r
U:
	a0 = 9221120237041090560
	goto V
j:
	K = a1<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto s
W:
	if base.F64_ge(j, float64(0)) == 0 {
		goto ar
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto j
	}
ar:
	dT = Fn9997(m, j)
	a = m.M
	K = dT
	goto s
X:
	a4 = 9221120237041090560
	goto Y
k:
	L = a5<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto t
Z:
	if base.F64_ge(k, float64(0)) == 0 {
		goto as
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto k
	}
as:
	dU = Fn9997(m, k)
	a = m.M
	L = dU
	goto t
aa:
	a8 = 9221120237041090560
	goto ab
u:
	a9 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 1 < uint64(a9+-1) {
		goto at
	}
	bM = *(*float64)(unsafe.Add(a, uint32(l7)))
	bN = float64(0)
	if base.F64_gt(bM, bN)|base.F64_lt(bM, bN) != 1 {
		goto c
	}
au:
	d8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d9
	Fn10157(m, b+1504, b+640, 135176, 3203376)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ba
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ea
	if base.I32_wrap_i64(ba) != 72 {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = 1
	fH = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	cr = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(fH))))
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = base.F64_convert_i32_u(cr)
aw:
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = 0
	bb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = bb
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	if ef != bb {
		goto ax
	}
	fI = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	if base.F64_gt(fI, float64(0)) != 0 {
		goto y
	}
	goto b
ac:
	if N == 0 {
		goto c
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d5
	co = Fn10003(m, b+672)
	a = m.M
	if co == 0 {
		goto c
	}
	goto u
at:
	if a9 == 0 {
		goto c
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d7
	cp = Fn10003(m, b+656)
	a = m.M
	if cp == 0 {
		goto c
	}
	goto au
av:
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ec
	Fn9872(m, b+3584, b+624)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ee
	goto aw
y:
	ek = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = el
	ab = 0
	fJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	em = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if em == 7 {
		goto ay
	}
	s = ab
az:
	if s == 0 {
		t = ab
		goto aA
	}
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = cv
aA:
	if t == 0 {
		goto z
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[38])))
	if int32(uint32(C)>>16) != t {
		goto z
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	ac = c + cw
	ad = C & 65535
	ae = ad << 3
	en = int64(*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = en
	fK = *(*float64)(unsafe.Add(a, uint32(ac+ae+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3584)) = fK
aB:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bc
	be = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = be
	bf = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bf
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bf
	Fn9878(m, b+3584, b+560, b+544)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bh
	es = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ev = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eu
	Fn9870(m, b+1168, b+528, b+512, b+496)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if 1 < uint64(bi+-1) {
		goto aC
	}
	bO = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	bP = float64(0)
	if base.F64_gt(bO, bP)|base.F64_lt(bO, bP) == 1 {
		goto A
	}
	goto b
ax:
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ej
	ct = Fn10149(m, b+608, b+592)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if ct != 1 {
		goto b
	}
	goto y
ay:
	s = base.I32_trunc_sat_f64_u(fJ)
	goto az
z:
	eo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ep
	Fn9162(m, b+3584, b+576, 280464, 3203448)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto aB
A:
	ey = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ez
	af = 0
	fL = *(*float64)(unsafe.Add(a, uint32(l2)))
	eA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eA == 7 {
		goto aD
	}
	u = af
aE:
	if u == 0 {
		v = af
		goto aF
	}
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = cB
aF:
	if v == 0 {
		goto B
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[39])))
	if int32(uint32(D)>>16) != v {
		goto B
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	ag = c + cC
	ah = D & 65535
	ai = ah << 3
	eB = int64(*(*uint8)(unsafe.Add(a, uint32(ag+ah+ai&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = eB
	fM = *(*float64)(unsafe.Add(a, uint32(ag+ai+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3584)) = fM
aG:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = bk
	bl = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bl
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bl
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_u(aj)
	ak = c + aj
	bm = int64(*(*uint8)(unsafe.Add(a, uint32(ak)+944)))
	fN = *(*float64)(unsafe.Add(a, uint32(ak)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = fN
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bm
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eE
	Fn10157(m, b+1376, b+448, 275808, 3203592)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eI = *(*int64)(unsafe.Add(a, uint32(l2)))
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eH
	eL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eM
	Fn9876(m, b+3584, b+432, b+416, b+400, b+384)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto b
aC:
	if bi == 0 {
		goto b
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ex
	cA = Fn10003(m, b+480)
	a = m.M
	if cA == 0 {
		goto b
	}
	goto A
aD:
	u = base.I32_trunc_sat_f64_u(fL)
	goto aE
B:
	eC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eD
	Fn9162(m, b+3584, b+464, 245448, 3203520)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto aG
v:
	eT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eU
	Fn10157(m, b+3584, b+320, 3152, 3203736)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bo
	Fn10157(m, b+3584, b+304, 135176, 3203808)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = O
	eV = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = eV
	if 1 < uint64(O+-1) {
		goto aH
	}
	bS = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	bT = float64(0)
	if base.F64_gt(bS, bT)|base.F64_lt(bS, bT) == 1 {
		goto C
	}
	goto b
ad:
	if bn == 0 {
		goto b
	}
	eR = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eS
	cJ = Fn10003(m, b+336)
	a = m.M
	if cJ == 0 {
		goto b
	}
	goto v
C:
	eY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eZ
	Fn10157(m, b+3584, b+272, 3152, 3203880)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bq
	Fn10157(m, b+3584, b+256, 135176, 3203952)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = P
	bs = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bs
	if base.I32_wrap_i64(P) != 72 {
		goto aI
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = 1
	fO = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	cP = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(fO))))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = base.F64_convert_i32_u(cP)
aJ:
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = 0
	bt = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = bt
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	if e4 != bt {
		goto aK
	}
	fP = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	if base.F64_gt(fP, float64(0)) != 0 {
		goto D
	}
	goto b
aH:
	if O == 0 {
		goto b
	}
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eX
	cM = Fn10003(m, b+288)
	a = m.M
	if cM == 0 {
		goto b
	}
	goto C
aI:
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e1
	Fn9872(m, b+3584, b+240)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = e3
	goto aJ
D:
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fa
	al = 0
	fQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	fb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fb == 7 {
		goto aL
	}
	w = al
aM:
	if w == 0 {
		x = al
		goto aN
	}
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = cT
aN:
	if x == 0 {
		goto E
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[40])))
	if int32(uint32(E)>>16) != x {
		goto E
	}
	cU = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	am = c + cU
	an = E & 65535
	ao = an << 3
	fc = int64(*(*uint8)(unsafe.Add(a, uint32(am+an+ao&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = fc
	fR = *(*float64)(unsafe.Add(a, uint32(am+ao+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3584)) = fR
aO:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bu
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bw
	bx = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bx
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bx
	Fn9878(m, b+3584, b+176, b+160)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = bz
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fj
	Fn9870(m, b+1136, b+144, b+128, b+112)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	if 1 < uint64(bA+-1) {
		goto aP
	}
	bU = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	bV = float64(0)
	if base.F64_gt(bU, bV)|base.F64_lt(bU, bV) == 1 {
		goto F
	}
	goto b
aK:
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e8
	cR = Fn10149(m, b+224, b+208)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if cR != 1 {
		goto b
	}
	goto D
aL:
	w = base.I32_trunc_sat_f64_u(fQ)
	goto aM
E:
	fd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fe
	Fn9162(m, b+3584, b+192, 280464, 3204024)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto aO
F:
	fn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fo
	ap = 0
	fS = *(*float64)(unsafe.Add(a, uint32(l2)))
	fp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fp == 7 {
		goto aQ
	}
	y = ap
aR:
	if y == 0 {
		z = ap
		goto aS
	}
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = cZ
aS:
	if z == 0 {
		goto G
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[41])))
	if int32(uint32(F)>>16) != z {
		goto G
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	aq = c + c0
	ar = F & 65535
	as = ar << 3
	fq = int64(*(*uint8)(unsafe.Add(a, uint32(aq+ar+as&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = fq
	fT = *(*float64)(unsafe.Add(a, uint32(aq+as+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3584)) = fT
H:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bC
	bD = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bD
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bD
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(at)
	au = c + at
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(au)+944)))
	fU = *(*float64)(unsafe.Add(a, uint32(au)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = fU
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bE
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ft
	Fn10157(m, b+1344, b+64, 275808, 3204168)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fx = *(*int64)(unsafe.Add(a, uint32(l2)))
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fz
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fx
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fw
	fA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fB
	Fn9876(m, b+3584, b+48, b+32, b+16, b)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto b
aP:
	if bA == 0 {
		goto b
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fm
	cY = Fn10003(m, b+96)
	a = m.M
	if cY == 0 {
		goto b
	}
	goto F
aQ:
	y = base.I32_trunc_sat_f64_u(fS)
	goto aR
G:
	fr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fs
	Fn9162(m, b+3584, b+80, 245448, 3204096)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto H
	goto H
}
func Fn9648(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var a0, b, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, N, d, O int32
	var P, f, Q, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE int32
	var g, bF, bG, bH, bI, bJ, bK, bL, R, n, S, x, bM, bN, bO, T int32
	var bP, bQ, bR, bS, bT, bU, bV, U, o, V, y, bW, bX, bY, W, bZ int32
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, X, p, Y, z, ca, cb int32
	var cc, Z, cd, ce, cf, cg, ch, ci int32
	var k, v, w, cj, ck, cl, A, cm, cn, co, cp, cq, cr, cs, ct, cu int64
	var cv, aa, cw, cx, cy, cz, cA, cB, cC, cD, cE, B, ab, cF, cG, cH int64
	var cI, cJ, cK, cL, cM, cN, cO, ac, ad, ae, cP, cQ, cR, cS, af, cT int64
	var ag, h, cU, cV, cW, C, cX, cY, cZ, c0, c1, c2, c3, c4, ah, ai int64
	var aj, c5, c6, c7, c8, c9, da, db, dc, dd, ak, de, df, al, am, dg int64
	var dh, di, dj, dk, dl, dm, dn, do, an, dp, dq, ao, dr, ds, dt, du int64
	var dv, dw, dx, dy, i, dz, dA, dB, D, dC, dD, dE, dF, dG, dH, dI int64
	var dJ, ap, aq, ar, dK, dL, dM, dN, dO, dP, dQ, dR, dS, as, dT, dU int64
	var at, au, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8 int64
	var av, aw, d9, ea, j, eb, ec, ed, E, ee, ef, eg, eh, q, ei, ej int64
	var ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez int64
	var ax, ay, eA, az, eB, eC, eD, eE, eF, aA, eG, eH, eI, eJ, eK, eL int64
	var r, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0 int64
	var e1, e2, e3, aB, aC, e4, aD, e5, e6, e7, e8, e9, fa, fb, fc, fd int64
	var fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, aE, fo, fp, aF, aG, fq int64
	var fr, fs, ft, fu, fv, fw, fx, fy, fz, aH, s, fA, F, aI, fB, fC int64
	var G, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR int64
	var fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4 int64
	var aJ, f5, f6, H, aK, aL, f7, f8, f9, ga, aM, l, gb, gc, I, aN float64
	var aO, gd, ge, aP, aQ, e, gf, gg, J, aR, aS, gh, gi, aT, aU, t float64
	var c, gj, gk, K, gl, aV, aW, gm, gn, gp, gq, aX, aY, u, gr, gs float64
	var aZ, gt, L float64
	_, _, _ = bF, bG, bJ
	a0 = m.G0
	b = a0 - 5744
	m.G0 = b
	if 33030144 <= uint32(b+1632) {
		goto q
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(a1-(b+1632)) < 131073 {
		goto q
	}
	Fn8678(m, b+1632)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
q:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = k
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	w = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if w != 72 {
		goto L
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
	f5 = *(*float64)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+base.I32_trunc_sat_f64_u(f5))))
	H = base.F64_convert_i32_u(a4)
	A = 1
M:
	*(*float64)(unsafe.Add(a, uint32(b)+3680)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+3696)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = v
	if v != 1 {
		goto r
	}
	if A != 1 {
		goto r
	}
	if base.F64_ge(aJ, H) == 0 {
		goto s
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
t:
	m.G0 = b + 5744
	return
a:
	return
L:
	cj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ck
	Fn9872(m, b+3696, b+1312)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	f6 = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	H = f6
	A = cl
	goto M
u:
	cy = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cB
	Fn9878(m, b+3696, b+1200, b+1184)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	f7 = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	cC = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	N = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	O = Fn10106(m, N, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+O))) = N
	P = 5
	Fn9120(m, b+3696, P)
	a = m.M
	cD = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = cE
	f8 = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	f = d + base.I32_trunc_sat_f64_u(f8)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(cC)
	*(*int32)(unsafe.Add(a, uint32(f)+17)) = 21545923
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = f7
	B = 0
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = B
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = base.F64_convert_i32_u(O)
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = B
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(P)
	Q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42])))
	if Q != 0 {
		goto N
	}
	bc = Fn10115(m, 1110544)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(bc)
	ab = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ab
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cH
	Fn9394(m, b+3696, b+1168, 6329040, b+1152)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
O:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = cJ
	if base.I32_wrap_i64(v) == 1 {
		ac = v
		goto P
	}
	cK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cL
	Fn9067(m, b+3696, b+1136)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(l2))) = cN
	cO = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	ac = cO
P:
	if base.I32_wrap_i64(ac) != 4 {
		goto Q
	}
	ad = 4697520802398994432
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ad
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ae
	Fn9085(m, b+1520, b+1120)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cS
	Fn9070(m, b+3696, 0, b+1104, b+1088)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = af
	cT = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(l2))) = cT
	f9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = af
	l = f9
R:
	if w != 72 {
		goto S
	}
	gb = *(*float64)(unsafe.Add(a, uint32(l1)))
	bh = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(gb))))
	I = base.F64_convert_i32_u(bh)
	C = 1
T:
	*(*float64)(unsafe.Add(a, uint32(b)+3680)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+3696)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = h
	if h != 1 {
		goto v
	}
	if C != 1 {
		goto v
	}
	if base.F64_lt(l, I) != 0 {
		goto w
	}
	i = 1
	e = l
b:
	if w != 72 {
		goto U
	}
	gf = *(*float64)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(gf))))
	J = base.F64_convert_i32_u(bt)
	D = 1
V:
	*(*float64)(unsafe.Add(a, uint32(b)+3680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+3696)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = i
	if i != 1 {
		goto x
	}
	if D != 1 {
		goto x
	}
	if base.F64_lt(e, J) != 0 {
		goto y
	}
	t = e
c:
	g = base.I32_wrap_i64(w)
	bF = base.B2i32(g != 72)
	bG = base.B2i32(g&-129 != 67)
	c = t
W:
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if g != 72 {
		goto X
	}
	gj = *(*float64)(unsafe.Add(a, uint32(l1)))
	bH = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(gj))))
	K = base.F64_convert_i32_u(bH)
	E = 1
Y:
	*(*float64)(unsafe.Add(a, uint32(b)+3680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+3696)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = j
	bJ = base.B2i32(j != 1)
	if j != 1 {
		goto z
	}
	if E != 1 {
		goto z
	}
	if base.F64_lt(c, K) != 0 {
		goto A
	}
e:
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f2
	Fn9166(m, b+3696, b+16, 1110536, b, 6329400, 1)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(l0))) = f4
	goto t
s:
	cq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ct
	Fn9878(m, b+1616, b+1264, b+1248)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cv
	Fn9688(m, b+1552, b+1232)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	if 1 < uint64(aa+-1) {
		goto Z
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	aL = float64(0)
	if base.F64_gt(aK, aL)|base.F64_lt(aK, aL) != 1 {
		goto d
	}
	goto u
r:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cp
	a6 = Fn10149(m, b+1296, b+1280)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if uint32(a6) < 2 {
		goto d
	}
	goto s
Z:
	if aa == 0 {
		goto d
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cx
	ba = Fn10003(m, b+1216)
	a = m.M
	if ba != 0 {
		goto u
	}
	goto d
N:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(Q)
	goto O
Q:
	ag = 1
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ag
	ga = *(*float64)(unsafe.Add(a, uint32(l2)))
	aM = base.F64_add(ga, float64(1))
	*(*float64)(unsafe.Add(a, uint32(l2))) = aM
	h = ag
	l = aM
	goto R
S:
	cU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cV
	Fn9872(m, b+3696, b+1072)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	gc = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	I = gc
	C = cW
	goto T
w:
	c1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = c4
	Fn9878(m, b+3696, b+1024, b+1008)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ah
	Fn9647(m, b+3696, b+992)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	if 1 < uint64(aj+-1) {
		goto aa
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	aO = float64(0)
	if base.F64_gt(aN, aO)|base.F64_lt(aN, aO) == 1 {
		goto B
	}
	i = h
	e = l
	goto b
v:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c0
	bj = Fn10149(m, b+1056, b+1040)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj != -1 {
		i = h
		e = l
		goto b
	}
	goto w
B:
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = c8
	if base.I32_wrap_i64(h) == 1 {
		ak = h
		goto ab
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = da
	Fn9067(m, b+3696, b+960)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(l2))) = dc
	dd = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	ak = dd
ab:
	de = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = df
	if base.I32_wrap_i64(ak) != 4 {
		goto ac
	}
	al = 4697520802398994432
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = al
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = am
	Fn9085(m, b+1488, b+944)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dj
	Fn9070(m, b+3696, 0, b+928, b+912)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(l2))) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gd = *(*float64)(unsafe.Add(a, uint32(l2)))
	ao = do
	aQ = gd
ad:
	dr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = du
	Fn9878(m, b+1568, b+896, b+880)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dy
	Fn9166(m, b+3696, b+864, 1110384, b+848, 6329112, 1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	i = ao
	e = aQ
	goto b
aa:
	if aj == 0 {
		i = h
		e = l
		goto b
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c6
	bn = Fn10003(m, b+976)
	a = m.M
	if bn == 0 {
		i = h
		e = l
		goto b
	}
	goto B
ac:
	an = 1
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = an
	ge = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	aP = base.F64_add(ge, float64(1))
	*(*float64)(unsafe.Add(a, uint32(l2))) = aP
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = dq
	ao = an
	aQ = aP
	goto ad
U:
	dz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dA
	Fn9872(m, b+3696, b+832)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	gg = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	J = gg
	D = dB
	goto V
y:
	dG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dJ
	Fn9878(m, b+3696, b+784, b+768)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ap
	Fn9689(m, b+1456, b+752)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	if 1 < uint64(ar+-1) {
		goto ae
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	aS = float64(0)
	if base.F64_gt(aR, aS)|base.F64_lt(aR, aS) == 1 {
		goto C
	}
	t = e
	goto c
x:
	dC = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dF
	bv = Fn10149(m, b+816, b+800)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv != -1 {
		t = e
		goto c
	}
	goto y
C:
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = dN
	if base.I32_wrap_i64(i) == 1 {
		as = i
		goto af
	}
	dO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dP
	Fn9067(m, b+3696, b+720)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(l2))) = dR
	dS = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	as = dS
af:
	dT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = dU
	if base.I32_wrap_i64(as) != 4 {
		goto ag
	}
	at = 4697520802398994432
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = at
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = au
	Fn9085(m, b+1440, b+704)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dY
	Fn9070(m, b+3696, 0, b+688, b+672)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(l2))) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = d2
	gh = *(*float64)(unsafe.Add(a, uint32(l2)))
	aU = gh
ah:
	d5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d8
	Fn9878(m, b+3696, b+656, b+640)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = aw
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = av
	Fn9166(m, b+3696, b+624, 1110304, b+608, 6329184, 1)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	t = aU
	goto c
ae:
	if ar == 0 {
		t = e
		goto c
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dL
	bz = Fn10003(m, b+736)
	a = m.M
	if bz == 0 {
		t = e
		goto c
	}
	goto C
ag:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 1
	gi = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	aT = base.F64_add(gi, float64(1))
	*(*float64)(unsafe.Add(a, uint32(l2))) = aT
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = d4
	aU = aT
	goto ah
X:
	eb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ec
	Fn9872(m, b+3696, b+592)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	gk = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	K = gk
	E = ed
	goto Y
A:
	if g != 72 {
		goto ai
	}
	if j != 1 {
		goto g
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto D
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto D
	}
	n = base.I32_trunc_sat_f64_u(c)
aj:
	if 2147483646 < uint32(n) {
		goto E
	}
	if base.F64_ne(c, base.F64_convert_i32_u(n)) != 0 {
		goto E
	}
	gl = *(*float64)(unsafe.Add(a, uint32(l1)))
	S = base.I32_trunc_sat_f64_u(gl)
	x = d + S
	bM = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(bM) <= uint32(n) {
		goto h
	}
	bN = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if uint32(bN) <= uint32(n) {
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(x)+4))
	q = *(*int64)(unsafe.Add(a, uint32(d+bO+n<<3)))
	if q == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(q) {
		goto ak
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = q
i:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ay
	eA = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = eA
	if base.I32_wrap_i64(ay) != 0 {
		goto al
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(S)
	az = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = az
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eB
	Fn9424(m, b+1584, b+448, n)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
al:
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = eD
j:
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eF
	Fn9690(m, b+1392, b+432)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	if 1 < uint64(aA+-1) {
		goto am
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	aW = float64(0)
	if base.F64_gt(aV, aW)|base.F64_lt(aV, aW) != 1 {
		goto e
	}
an:
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eJ
	Fn10157(m, b+3696, b+400, 1110520, 6329256)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = eL
	if g != 72 {
		goto ao
	}
	if j != 1 {
		goto k
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto F
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto F
	}
	o = base.I32_trunc_sat_f64_u(c)
ap:
	if 2147483646 < uint32(o) {
		goto G
	}
	if base.F64_ne(c, base.F64_convert_i32_u(o)) != 0 {
		goto G
	}
	gm = *(*float64)(unsafe.Add(a, uint32(l1)))
	V = base.I32_trunc_sat_f64_u(gm)
	y = d + V
	bW = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(bW) <= uint32(o) {
		goto l
	}
	bX = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(bX) <= uint32(o) {
		goto l
	}
	bY = *(*int32)(unsafe.Add(a, uint32(y)+4))
	r = *(*int64)(unsafe.Add(a, uint32(d+bY+o<<3)))
	if r == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(r) {
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = r
m:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aC
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = e4
	if base.I32_wrap_i64(aC) != 0 {
		goto ar
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = base.F64_convert_i32_u(V)
	aD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aD
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e5
	Fn9424(m, b+3696, b+288, o)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = e7
ar:
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = e9
n:
	if 33030144 <= uint32(b+3696) {
		goto H
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(b3-(b+3696)) < 131073 {
		goto H
	}
	Fn8678(m, b+3696)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
H:
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fd
	Fn9674(m, b+3680, b+272, b+256)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	fe = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	if fe != 1 {
		goto as
	}
	gn = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	if base.F64_eq(gn, float64(-1)) != 0 {
		goto at
	}
as:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto t
z:
	ee = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = eh
	bK = Fn10149(m, b+576, b+560)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK != -1 {
		goto e
	}
	goto A
h:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = ax
	goto i
g:
	eu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ex
	Fn9878(m, b+3696, b+512, b+496)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ez
	goto j
ai:
	if j != 1 {
		goto g
	}
	if g&-129 != 67 {
		goto g
	}
	eo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = er
	Fn9060(m, b+3696, b+544, b+528)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = et
	goto j
D:
	if base.F64_gt(c, float64(0)) != 0 {
		goto au
	}
	R = 0
av:
	n = R
	goto aj
au:
	R = -1
	goto av
E:
	ei = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = el
	Fn9878(m, b+3696, b+480, b+464)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = en
	goto j
ak:
	if q&4398046511104 != 0 {
		T = b + 3696
		*(*int64)(unsafe.Add(a, uint32(T)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(T))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3696)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto i
am:
	if aA == 0 {
		goto e
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eH
	bU = Fn10003(m, b+416)
	a = m.M
	if bU == 0 {
		goto e
	}
	goto an
l:
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = aB
	goto m
k:
	eY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e1
	Fn9878(m, b+3696, b+352, b+336)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = e3
	goto n
ao:
	if j != 1 {
		goto k
	}
	if g&-129 != 67 {
		goto k
	}
	eS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eV
	Fn9060(m, b+3696, b+384, b+368)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	eW = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = eX
	goto n
F:
	if base.F64_gt(c, float64(0)) != 0 {
		goto aw
	}
	U = 0
ax:
	o = U
	goto ap
aw:
	U = -1
	goto ax
G:
	eM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eP
	Fn9878(m, b+3696, b+320, b+304)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = eR
	goto n
aq:
	if r&4398046511104 != 0 {
		W = b + 3696
		*(*int64)(unsafe.Add(a, uint32(W)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(W))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3696)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto m
at:
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fg
	Fn10157(m, b+3696, b+240, 1110520, 6329328)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	fh = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = fi
	if base.I32_wrap_i64(j) == 1 {
		aE = j
		goto ay
	}
	fj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fk
	Fn9067(m, b+3696, b+224)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(l2))) = fm
	fn = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	aE = fn
ay:
	fo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = fp
	if base.I32_wrap_i64(aE) != 4 {
		goto az
	}
	aF = 4697520802398994432
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aF
	aG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aG
	Fn9085(m, b+1360, b+208)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	fq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ft
	Fn9070(m, b+3696, 0, b+192, b+176)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	fu = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(l2))) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = fx
	gp = *(*float64)(unsafe.Add(a, uint32(l2)))
	aY = gp
aA:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	if g != 72 {
		goto aB
	}
	if aH != 1 {
		goto o
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	if base.F64_gt(u, float64(-1)) == 0 {
		goto I
	}
	if base.F64_lt(u, float64(4.294967296e+09)) == 0 {
		goto I
	}
	p = base.I32_trunc_sat_f64_u(u)
aC:
	if 2147483646 < uint32(p) {
		goto J
	}
	if base.F64_ne(u, base.F64_convert_i32_u(p)) != 0 {
		goto J
	}
	gr = *(*float64)(unsafe.Add(a, uint32(l1)))
	Y = base.I32_trunc_sat_f64_u(gr)
	z = d + Y
	ca = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(ca) <= uint32(p) {
		goto f
	}
	cb = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(cb) <= uint32(p) {
		goto f
	}
	cc = *(*int32)(unsafe.Add(a, uint32(z)+4))
	s = *(*int64)(unsafe.Add(a, uint32(d+cc+p<<3)))
	if s == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(s) {
		goto aD
	}
	G = 1
	L = base.F64_reinterpret_i64(s)
K:
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = L
p:
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fY
	Fn9643(m, b+3696, b+48, b+32)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	c = aY
	goto W
az:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 1
	gq = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	aX = base.F64_add(gq, float64(1))
	*(*float64)(unsafe.Add(a, uint32(l2))) = aX
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = fz
	aY = aX
	goto aA
o:
	fP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fS
	Fn9878(m, b+3696, b+128, b+112)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = fU
	goto p
aB:
	if g&-129 != 67 {
		goto o
	}
	if aH != 1 {
		goto o
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fM
	Fn9060(m, b+3696, b+160, b+144)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = fO
	goto p
I:
	if base.F64_gt(u, float64(0)) != 0 {
		goto aE
	}
	X = 0
aF:
	p = X
	goto aC
aE:
	X = -1
	goto aF
J:
	fD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fG
	Fn9878(m, b+3696, b+96, b+80)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	fH = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = fI
	goto p
f:
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(Y)
	aI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aI
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fB
	Fn9424(m, b+3696, b+64, p)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	gt = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	G = fC
	L = gt
	goto K
aD:
	if s&4398046511104 == 0 {
		goto aG
	}
	Z = b + 3696
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(Z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
	fA = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	gs = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	F = fA
	aZ = gs
aH:
	if base.I32_wrap_i64(F) != 0 {
		G = F
		L = aZ
		goto K
	}
	goto f
aG:
	F = int64(uint64(s)>>43) & 255
	aZ = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto aH
}
