package p47

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/enginedev/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/enginedev/p46"
	"math"
	"unsafe"
)

func Fn463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var bd, b, be, bf, bg, bh, f, B, bi, bj, bk, bl, bm, bn, bo, bp int32
	var C, bq, br, D, bs, bt, E, bu, j, bv, bw, bx, by, bz, bA, k int32
	var bB, bC, F, G, H, bD, I, bE, l, bF, bG, bH, bI, J, bJ, bK int32
	var bL, bM, bN, bO, K, bP, bQ, L, bR, bS, bT, bU, bV, bW, bX, N int32
	var bY, bZ, O, b0, b1, n, b2, b3, P, b4, Q, b5, R, b6, b7, b8 int32
	var g, b9, S, ca, cb, cc, cd, ce, cf, cg, ch, o, ci, cj, ck, cl int32
	var cm int32
	var c, T, U, cn, co, p, cp, cq, cr, cs, ct, cu, cv, cw, V, W int64
	var X, Y, cx, cy, cz, cA, Z, aa, cB, cC, cD, cE, cF, cG, cH, cI int64
	var d, cJ, cK, cL, cM, ab, ac, cN, cO, ad, ae, cP, cQ, cR, cS, cT int64
	var cU, cV, cW, cX, cY, af, ag, cZ, c0, c1, c2, c3, c4, ah, ai, c5 int64
	var c6, c7, c8, c9, da, db, dc, aj, ak, dd, de, al, am, df, dg, dh int64
	var di, dj, dk, an, ao, dl, dm, ap, aq, dn, do, dp, dq, dr, ds, dt int64
	var du, ar, dv, dw, as, dx, dy, at, au, dz, dA, dB, dC, dD, dE, dF int64
	var dG, dH, dI, q, dJ, dK, dL, dM, dN, dO, dP, r, s, av, aw, dQ int64
	var dR, dS, dT, dU, dV, ax, ay, dW, dX, dY, dZ, d0, d1, d2, d3, d4 int64
	var d5, az, aA, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, aB int64
	var ei, ej, ek, el, em, en, eo, ep, aC, eq, er, es, et, t, u, aD int64
	var aE, eu, ev, ew, ex, ey, ez, eA, eB, e, aF, v, eC, eD, eE, eF int64
	var eG, aG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, w, eS, eT int64
	var eU, eV, eW, eX, aH, eY, x, eZ, e0, e1, e2, e3, e4, e5, e6, e7 int64
	var y, e8, e9, fa, fb, fc, fd, fe, ff, z, A, aI, aJ, fg, fh, aK int64
	var aL, fi, fj, fk, fl, fm, fn, aM, aN, fo, fp, fq, fr, fs, ft, aO int64
	var aP, fu, fv, fw, fx, fy, fz, fA, fB, aQ int64
	var fC, aR, aS, aT, fD, fE, h, i, aU, aV, fF, aW, aX, aY, aZ, fG float64
	var fH, fI, a0, fJ, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, fK, bb float64
	var bc, fL float64
	_, _ = bn, bD
	bd = m.G0
	b = bd - 4016
	m.G0 = b
	if 33030144 <= uint32(b+1968) {
		goto o
	}
	be = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(be-(b+1968)) < 131073 {
		goto o
	}
	Fn1427(m, b+1968)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
o:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = c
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
	bg = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bg == 0 {
		goto B
	}
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = T
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = U
	cn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = T
	Fn1559(m, b+1952, b+1488, 368, b+1472, 1195712, 1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	if p == 0 {
		goto c
	}
	if p != 7 {
		goto C
	}
	fC = *(*float64)(unsafe.Add(a, uint32(l8)))
	if base.I32_trunc_sat_f64_u(fC) == 0 {
		goto c
	}
C:
	f = base.I32_wrap_i64(p)
	if f != 33 {
		goto D
	}
	cp = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = cq
	Fn1896(m, b+1792, b+1456)
	a = m.M
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cs
	B = Fn3786(m, b+1440, 26696, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 2
	if B != 0 {
		goto E
	}
	aR = float64(1)
F:
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = aR
	if B != 0 {
		goto c
	}
G:
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = Z
	aa = 4680685320872656896
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = aa
	cB = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = Z
	Fn449(m, b+1760, b, b+1424, b+1408)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cG
	Fn1559(m, b+1936, b+1392, 86568, b+1376, 1195784, 1)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = cI
H:
	d = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bn = base.B2i32(d == 0)
	if d == 0 {
		goto p
	}
	aT = *(*float64)(unsafe.Add(a, uint32(l3)))
	if d != 7 {
		goto I
	}
	if base.I32_trunc_sat_f64_u(aT) == 0 {
		goto p
	}
I:
	cJ = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cK
	bo = Fn3786(m, b+1296, 216, 6)
	a = m.M
	if bo == 0 {
		goto J
	}
	if d != 1 {
		goto q
	}
	if base.F64_ne(aT, float64(0)) != 0 {
		goto q
	}
	cL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cM
	Fn3806(m, b+1760, b+1280, 3152, 1195928)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ab
	C = 0
	bq = Fn3786(m, b+1264, C, C)
	a = m.M
	if bq != 0 {
		goto K
	}
q:
	cN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cO
	Fn3806(m, b+1760, b+1248, 3152, 1196000)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ad
	cP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cQ
	D = Fn3801(m, b+1232, b+1216)
	a = m.M
	if D != 2 {
		E = D
		goto L
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cU
	bs = Fn1551(m, b+1200, b+1184)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	E = bs
L:
	if E != 0 {
		goto b
	}
K:
	cV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cY
	Fn457(m, b+1936, b, b+1168)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+1944))
	if j < 6 {
		goto f
	}
	fD = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	if base.B2i32(j == 7)&base.B2i32(base.I32_trunc_sat_f64_u(fD) == 0) != 0 {
		goto f
	}
	if j|128 == 195 {
		goto f
	}
	af = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = af
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ag
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ag
	Fn1765(m, b+1760, b+1152, b+1136)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = c2
M:
	ah = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ah
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ah
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c6
	Fn1710(m, b+1904, b+1120, b+1104)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+1960))
	if bx == 0 {
		goto N
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = da
	Fn1559(m, b+1888, b+1088, 3152, b+1072, 1196216, 1)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
b:
	if d != 7 {
		goto O
	}
	fG = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(fG) == 0 {
		goto r
	}
O:
	dS = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dT
	bN = Fn3786(m, b+704, 216, 6)
	a = m.M
	if bN == 0 {
		goto s
	}
	dU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dV
	Fn3806(m, b+1760, b+688, 3152, 1196504)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ax
	dW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dX
	K = Fn3801(m, b+672, b+656)
	a = m.M
	if K != 2 {
		L = K
		goto P
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d1
	bP = Fn1551(m, b+640, b+624)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	L = bP
P:
	if L == 0 {
		goto s
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d5
	Fn3806(m, b+1760, b+608, 3152, 1196720)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = az
	Fn457(m, b+1888, b, b+592)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d9
	Fn464(m, b+1936, b+576, b+560)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
g:
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = eB
	a0 = *(*float64)(unsafe.Add(a, uint32(l6)))
	e = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if e == 0 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 2
	O = base.B2i32(e == 7) & base.B2i32(base.I32_trunc_sat_f64_u(a0) == 0)
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(O)
	if O != 1 {
		goto R
	}
Q:
	aF = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if base.B2i32(aF == 0) == 0 {
		goto S
	}
	a1 = float64(0)
T:
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = a1
R:
	v = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = v
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = eC
	if 1 < uint64(v+-1) {
		goto U
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	a3 = float64(0)
	if base.F64_gt(a2, a3)|base.F64_lt(a2, a3) == 1 {
		goto t
	}
h:
	if e != 0 {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = 0
u:
	y = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	if y == 0 {
		goto d
	}
	if y != 7 {
		goto W
	}
	fK = *(*float64)(unsafe.Add(a, uint32(l9)))
	if base.I32_trunc_sat_f64_u(fK) == 0 {
		goto d
	}
W:
	g = base.I32_wrap_i64(y)
	if g == 33 {
		goto X
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 2
	b9 = base.B2i32(g != 6)
	if g != 6 {
		goto Y
	}
	bb = float64(0)
Z:
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = bb
	if b9 == 0 {
		goto d
	}
	switch g + -2 {
	case 0, 3:
		goto d
	default:
	}
aa:
	aK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aK
	aL = 4645181540655955968
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = aL
	fi = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aK
	Fn449(m, b+1760, b, b+192, b+176)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	fk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fn
	Fn457(m, b+1920, b, b+160)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+1928))
	if o < 6 {
		goto i
	}
	fL = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	if base.B2i32(o == 7)&base.B2i32(base.I32_trunc_sat_f64_u(fL) == 0) != 0 {
		goto i
	}
	if o|128 == 195 {
		goto i
	}
	aM = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = aM
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aN
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fp
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aN
	Fn1765(m, b+1760, b+144, b+128)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = fr
ab:
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aO
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aP
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fv
	Fn1710(m, b+1760, b+112, b+96)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = fx
	ck = *(*int32)(unsafe.Add(a, uint32(b)+1944))
	if ck == 0 {
		goto ac
	}
	fy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fB
	Fn1559(m, b+1872, b+80, 368, b+64, 1197008, 1)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
ad:
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aQ
	*(*int64)(unsafe.Add(a, uint32(l0))) = aQ
	m.G0 = b + 4016
	return
a:
	return
B:
	Fn3694(m, 42, 85048)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ct = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = cw
	Fn3806(m, b+1920, b+1360, 150856, 1195856)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = W
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = X
	Y = 4680685320872656896
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = V
	cx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cx
	Fn2464(m, b+1760, b+1344, b+1328, b+1312)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = cA
	goto H
D:
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 2
	if f != 6 {
		goto ae
	}
	aS = float64(0)
af:
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = aS
	if f == 6 {
		goto c
	}
	switch f + -2 {
	case 0, 3:
		goto c
	default:
		goto G
	}
E:
	aR = float64(0)
	goto F
ae:
	aS = float64(1)
	goto af
ac:
	Fn3694(m, 42, 85048)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn3694(m, 42, 85048)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	Fn3694(m, 42, 85048)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Fn3694(m, 42, 85048)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn3694(m, 42, 85048)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if aB == 0 {
		goto v
	}
	if aB != 7 {
		goto aj
	}
	fH = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(fH) == 0 {
		goto v
	}
aj:
	ei = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = el
	Fn457(m, b+1904, b, b+496)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	em = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ep
	Fn464(m, b+1936, b+480, b+464)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto g
p:
	dF = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dG
	J = Fn3786(m, b+816, 101800, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 2
	if J != 0 {
		goto ak
	}
	aW = float64(1)
al:
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = aW
	if J != 0 {
		goto am
	}
	dH = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dI
	bJ = Fn3786(m, b+800, 101784, 5)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 2
	if bJ != 0 {
		goto an
	}
	aX = float64(1)
ao:
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = aX
am:
	q = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = q
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = dJ
	if 1 < uint64(q+-1) {
		goto ap
	}
	aY = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	aZ = float64(0)
	if base.F64_gt(aY, aZ)|base.F64_lt(aY, aZ) != 1 {
		goto j
	}
w:
	if d == 0 {
		goto r
	}
	goto b
J:
	db = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dc
	Fn3806(m, b+1760, b+1056, 3152, 1196288)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aj
	dd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = de
	Fn457(m, b+1920, b, b+1040)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+1928))
	if k < 6 {
		goto k
	}
	fE = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	if base.B2i32(k == 7)&base.B2i32(base.I32_trunc_sat_f64_u(fE) == 0) != 0 {
		goto k
	}
	if k|128 == 195 {
		goto k
	}
	al = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = al
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = am
	df = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = am
	Fn1765(m, b+1760, b+1024, b+1008)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = di
aq:
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = an
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = an
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dm
	Fn1710(m, b+1680, b+992, b+976)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	i = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	if aq != 1 {
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 2
	F = base.B2i32(ap != 1) | base.F64_ne(h, i)
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = base.F64_convert_i32_u(F)
	if F != 0 {
		goto e
	}
	goto b
f:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = c4
	goto M
k:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = dk
	goto aq
e:
	dr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = du
	Fn457(m, b+1856, b, b+928)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+1864))
	if l < 6 {
		goto l
	}
	fF = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	if base.B2i32(l == 7)&base.B2i32(base.I32_trunc_sat_f64_u(fF) == 0) != 0 {
		goto l
	}
	if l|128 == 195 {
		goto l
	}
	ar = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ar
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dw
	as = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ar
	Fn1765(m, b+1840, b+912, b+896)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
as:
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = at
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = at
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dA
	Fn1710(m, b+1824, b+880, b+864)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+1880))
	if bH == 0 {
		goto ai
	}
	dB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dE
	Fn1559(m, b+1760, b+848, 3152, b+832, 1196360, 1)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto b
ar:
	G = base.I32_wrap_i64(ap)
	H = base.I32_wrap_i64(aq)
	if H&-129 != 67 {
		goto at
	}
	if G&-129 == 67 {
		goto au
	}
at:
	if H == G {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = 4607182418800017408
	goto e
au:
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dq
	I = Fn3787(m, b+960, b+944)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 2
	if I != 0 {
		goto aw
	}
	aV = float64(1)
ax:
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = aV
	if I != 0 {
		goto b
	}
	goto e
av:
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 2
	bD = base.B2i32(base.I32_trunc_sat_f64_u(h) != base.I32_trunc_sat_f64_u(i))
	if base.I32_trunc_sat_f64_u(h) != base.I32_trunc_sat_f64_u(i) {
		goto ay
	}
	aU = float64(0)
az:
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = aU
	if base.I32_trunc_sat_f64_u(h) != base.I32_trunc_sat_f64_u(i) {
		goto e
	}
	goto b
ay:
	aU = float64(1)
	goto az
aw:
	aV = float64(0)
	goto ax
l:
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = dy
	goto as
ak:
	aW = float64(0)
	goto al
an:
	aX = float64(0)
	goto ao
j:
	dM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dP
	Fn3806(m, b+1760, b+768, 150856, 1196432)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = s
	av = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = r
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = r
	dQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dQ
	Fn2464(m, b+1760, b+752, b+736, b+720)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto w
ap:
	if q == 0 {
		goto j
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dL
	bK = Fn3680(m, b+784)
	a = m.M
	if bK != 0 {
		goto w
	}
	goto j
s:
	ea = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ed
	Fn457(m, b+1904, b, b+544)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eh
	Fn464(m, b+1936, b+528, b+512)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto g
v:
	aC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if aC != 0 {
		goto aA
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = 0
x:
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ez
	goto g
aA:
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 2
	fI = *(*float64)(unsafe.Add(a, uint32(l5)))
	N = base.B2i32(aC != 7) | base.B2i32(base.I32_trunc_sat_f64_u(fI) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(N)
	if N != 1 {
		goto x
	}
	eq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = et
	Fn3806(m, b+1760, b+448, 150856, 1196792)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = t
	aD = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = aD
	aE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = t
	eu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ev = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eu
	Fn2464(m, b+1760, b+432, b+416, b+400)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ex
	goto x
S:
	fJ = *(*float64)(unsafe.Add(a, uint32(l7)))
	a1 = base.F64_convert_i32_u(base.B2i32(aF != 7) | base.B2i32(base.I32_trunc_sat_f64_u(fJ) != 0))
	goto T
t:
	eF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = eG
	aG = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 1 < uint64(aG+-1) {
		goto aB
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(l7)))
	a5 = float64(0)
	n = base.F64_gt(a4, a5) | base.F64_lt(a4, a5)
y:
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_s(n)
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+1928))
	if b2 == 0 {
		goto ah
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eM
	Fn1559(m, b+1760, b+352, 120736, b+336, 1196864, 1)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = eO
	goto h
U:
	if v == 0 {
		goto h
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eE
	b0 = Fn3680(m, b+384)
	a = m.M
	if b0 == 0 {
		goto h
	}
	goto t
aB:
	if base.B2i32(aG == 0) != 0 {
		n = 0
		goto y
	}
	eH = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eI
	b1 = Fn3680(m, b+368)
	a = m.M
	n = b1
	goto y
V:
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 2
	P = base.B2i32(e != 7) | base.B2i32(base.I32_trunc_sat_f64_u(a0) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(P)
	if P != 1 {
		goto u
	}
	eP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = eR
	w = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = w
	if 1 < uint64(w+-1) {
		goto aC
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(l6)))
	a7 = float64(0)
	if base.F64_gt(a6, a7)|base.F64_lt(a6, a7) == 1 {
		goto z
	}
m:
	x = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = x
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = eZ
	if 1 < uint64(x+-1) {
		goto aD
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	a9 = float64(0)
	if base.F64_gt(a8, a9)|base.F64_lt(a8, a9) == 1 {
		goto A
	}
n:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+1944))
	if b7 == 0 {
		goto ag
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e5
	Fn1559(m, b+1760, b+256, 120480, b+240, 1196936, 1)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = e7
	goto u
z:
	Q = base.I32_wrap_i64(e)
	if Q != 33 {
		goto aE
	}
	eU = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eV
	Fn1896(m, b+1584, b+304)
	a = m.M
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eX
	b5 = Fn3786(m, b+288, 26696, 8)
	a = m.M
	R = base.B2i32(b5 == 0)
aF:
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_u(R)
	aH = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aH
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = eY
	goto m
aC:
	if w == 0 {
		goto m
	}
	eS = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eT
	b4 = Fn3680(m, b+320)
	a = m.M
	if b4 == 0 {
		goto m
	}
	goto z
aE:
	R = base.B2i32(Q != 6)
	goto aF
A:
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = 2
	if base.I32_wrap_i64(e) != 5 {
		goto aG
	}
	ba = float64(0)
aH:
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = ba
	goto n
aD:
	if x == 0 {
		goto n
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e1
	b6 = Fn3680(m, b+272)
	a = m.M
	if b6 == 0 {
		goto n
	}
	goto A
aG:
	ba = float64(1)
	goto aH
d:
	fc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ff
	Fn3806(m, b+1760, b+48, 150856, 1197080)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = z
	aI = 4645181540655955968
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = aI
	aJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	fg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b))) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fg
	Fn2464(m, b+1760, b+32, b+16, b)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto ad
X:
	e8 = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e9
	Fn1896(m, b+1568, b+224)
	a = m.M
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fb
	S = Fn3786(m, b+208, 26696, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 2
	if S != 0 {
		goto aI
	}
	bc = float64(1)
aJ:
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = bc
	if S == 0 {
		goto aa
	}
	goto d
Y:
	bb = float64(1)
	goto Z
aI:
	bc = float64(0)
	goto aJ
i:
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ft
	goto ab
}
func Fn474(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var H, a, I, J, k, K, l, n, h, o, L, N, O, P, Q, R int32
	var p, e, S, T, U, q, V, W, r, X, Y, Z, aa, ab, s, ac int32
	var t, i, ad, ae, af, ag int32
	var d, ah, ai, aj, u, ak, al, v, w, am, an, ao, ap, aq, ar, as int64
	var at, au, av, aw, ax, ay, az, aA, aB, f, aC, aD, aE, aF, x, y int64
	var aG, z, aH, aI, aJ, A, B, aK, aL, j, aM, aN, aO, aP, aQ, aR int64
	var aS, aT, aU, aV, aW, aX, aY, C, aZ, a0, a1, a2, a3, a4, a5, a6 int64
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi int64
	var bj, D, c, E, F, G, g, bk float64
	H = m.G0
	a = H - 2656
	m.G0 = a
	if 33030144 <= uint32(a+576) {
		goto g
	}
	I = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(I-(a+576)) < 131073 {
		goto g
	}
	Fn1427(m, a+576)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
g:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = d
	k = a + 2640
	Fn1511(m, k, 2)
	b = m.M
	bj = *(*float64)(unsafe.Add(b, uint32(a)+2640))
	ah = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ah
	*(*float64)(unsafe.Add(b, uint32(l0))) = bj
	ai = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aj
	Fn3806(m, k, a+432, 99032, 1540016)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = u
	D = *(*float64)(unsafe.Add(b, uint32(a)+2640))
	*(*float64)(unsafe.Add(b, uint32(a)+560)) = D
	l = *(*int32)(unsafe.Add(b, _consts[1]))
	n = base.I32_trunc_sat_f64_u(D)
	h = l + n
	o = base.I32_wrap_i64(u)
	c = float64(0)
b:
	if o == 72 {
		goto o
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = al
	Fn2465(m, a+2640, a+416)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	E = *(*float64)(unsafe.Add(b, uint32(a)+2640))
	v = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*float64)(unsafe.Add(b, uint32(a)+2624)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = v
	*(*float64)(unsafe.Add(b, uint32(a)+2640)) = E
	w = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = w
	if v != w {
		goto p
	}
	if base.F64_lt(c, E) != 0 {
		goto h
	}
i:
	m.G0 = a + 2656
	return
a:
	return
q:
	Fn3694(m, 42, 85048)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	A = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = A
	r = Fn3786(m, a+256, 177360, 20)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+528)) = base.F64_convert_i32_s(r)
	if r == 0 {
		goto r
	}
	aK = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aL
	Fn478(m, a+528, a, a+240)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
r:
	j = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = j
	aM = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aM
	if 1 < uint64(j+-1) {
		goto s
	}
	F = *(*float64)(unsafe.Add(b, uint32(a)+528))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) != 1 {
		goto d
	}
j:
	c = base.F64_add(c, float64(1))
	goto b
t:
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+528)) = c
	if base.F64_gt(c, float64(-1)) == 0 {
		goto k
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto k
	}
	e = base.I32_trunc_sat_f64_u(c)
u:
	if 2147483646 < uint32(e) {
		goto l
	}
	if base.F64_ne(c, base.F64_convert_i32_u(e)) != 0 {
		goto l
	}
	S = *(*int32)(unsafe.Add(b, uint32(h)))
	if uint32(S) <= uint32(e) {
		goto e
	}
	T = *(*int32)(unsafe.Add(b, uint32(h)+8))
	if uint32(T) <= uint32(e) {
		goto e
	}
	U = *(*int32)(unsafe.Add(b, uint32(h)+4))
	f = *(*int64)(unsafe.Add(b, uint32(l+U+e<<3)))
	if f == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(f) {
		goto v
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = f
f:
	y = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = y
	aG = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aG
	if base.I32_wrap_i64(y) != 0 {
		goto w
	}
	*(*float64)(unsafe.Add(b, uint32(a)+448)) = base.F64_convert_i32_u(n)
	z = 72
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = z
	aH = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aH
	Fn2157(m, a+496, a+272, e)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
w:
	aI = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aJ
	goto c
o:
	R = *(*int32)(unsafe.Add(b, uint32(h)))
	if base.F64_lt(c, base.F64_convert_i32_u(R)) != 0 {
		goto t
	}
	goto i
h:
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+528)) = c
	if o&-129 != 67 {
		goto x
	}
	aq = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = at
	Fn1679(m, a+2640, a+336, a+320)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = av
	goto c
p:
	am = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = ap
	N = Fn3800(m, a+400, a+384)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != -1 {
		goto i
	}
	goto h
x:
	aw = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = az
	Fn2471(m, a+2640, a+368, a+352)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aB
	goto c
k:
	if base.F64_gt(c, float64(0)) != 0 {
		goto y
	}
	p = 0
z:
	e = p
	goto u
y:
	p = -1
	goto z
e:
	x = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = x
	goto f
l:
	aC = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aF
	Fn2471(m, a+512, a+304, a+288)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto c
v:
	if f&4398046511104 != 0 {
		q = a + 2640
		*(*int64)(unsafe.Add(b, uint32(q)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2640)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto f
d:
	aP = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aS
	g = *(*float64)(unsafe.Add(b, uint32(a)+544))
	Z = *(*int32)(unsafe.Add(b, uint32(a)+552))
	Fn3806(m, a+480, a+208, 212024, 1540592)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aY
	Fn2464(m, a+464, a+192, a+176, a+160)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	C = int64(*(*uint32)(unsafe.Add(b, uint32(a)+504)))
	if Z != 1 {
		goto A
	}
	s = base.I32_wrap_i64(C)
	if s == 72 {
		goto B
	}
	if s != 0 {
		goto C
	}
	Fn3694(m, 42, 85048)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if j == 0 {
		goto d
	}
	aN = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aO
	Y = Fn3680(m, a+224)
	b = m.M
	if Y != 0 {
		goto j
	}
	goto d
A:
	if C == 0 {
		goto q
	}
	bd = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bi
	Fn1764(m, a+2640, a+144, a+128, a+112)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto j
C:
	a7 = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a))) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bc
	Fn1764(m, a+2640, a+32, a+16, a)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	c = base.F64_add(c, float64(1))
	goto b
B:
	bk = *(*float64)(unsafe.Add(b, uint32(a)+496))
	if base.F64_gt(g, float64(-1)) == 0 {
		goto m
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto m
	}
	i = base.I32_trunc_sat_f64_u(g)
D:
	if 2147483646 < uint32(i) {
		goto n
	}
	if base.F64_ne(g, base.F64_convert_i32_u(i)) != 0 {
		goto n
	}
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = a0
	Fn3771(m, base.I32_trunc_sat_f64_u(bk), i, a+48)
	b = m.M
	c = base.F64_add(c, float64(1))
	goto b
m:
	if base.F64_gt(g, float64(0)) != 0 {
		goto E
	}
	t = 0
F:
	i = t
	goto D
E:
	t = -1
	goto F
n:
	a1 = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = a6
	Fn1764(m, a+2640, a+96, a+80, a+64)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	c = base.F64_add(c, float64(1))
	goto b
}
func Fn556(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var cp, b, cq, cr, cs, ct, cu, cv, ag, ah, cw, ai, aj, ak, cx, J int32
	var cy, cz, al, am, cA, cB, an, ao, cC, cD, cE, cF, cG, ap, aq, cH int32
	var ar, as, at, cI, cJ, au, av, cK, t, cL, aw, ax, cM, u, cN, cO int32
	var ay, az, cP, v, cQ, cR, cS, cT, cU, aA, aB, cV, cW, aC, aD, cX int32
	var cY, cZ, c0, c1, aE, aF, c2, aG, aH, aI, c3, K, aJ, aK, c4, w int32
	var c5, c6, g, c7, c8, c9, da, db, dc, aL, dd, de, aM, df, dg, dh int32
	var aN, aO, aP, di, aQ, aR, aS, dj, L, aT, aU, dk, x, dl, f, dm int32
	var dn, do, dp, dq, dr, aV, ds, aW, dt int32
	var c, du, dv, aX, aY, dw, dx, dy, dz, dA, dB, dC, dD, aZ, dE, dF int64
	var dG, y, dH, dI, dJ, a0, dK, dL, dM, dN, dO, dP, a1, a2, dQ, dR int64
	var dS, dT, dU, dV, z, dW, dX, a3, a4, dY, a5, a6, dZ, d0, d1, d2 int64
	var d3, d4, d5, d6, d7, N, a7, d8, d9, ea, eb, ec, ed, ee, ef, a8 int64
	var a9, eg, eh, ei, ej, O, ek, el, em, en, eo, ep, eq, ba, bb, er int64
	var es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, A, eE, eF, eG int64
	var eH, eI, eJ, eK, eL, bc, eM, bd, eN, eO, eP, eQ, eR, eS, P, eT int64
	var be, eU, eV, eW, eX, eY, eZ, B, bf, e0, bg, bh, e1, bi, bj, e2 int64
	var e3, e4, e5, e6, e7, e8, bk, e9, fa, bl, fb, bm, bn, fc, fd, fe int64
	var ff, bo, Q, fg, bp, fh, fi, bq, fj, fk, fl, fm, fn, fo, d, R int64
	var br, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, bs, bt, fz, fA, fB int64
	var fC, fD, fE, fF, fG, fH, fI, bu, fJ, fK, bv, bw, fL, fM, fN, fO int64
	var bx, fP, fQ, fR, fS, fT, fU, e, by, bz, fV, fW, fX, fY, fZ, f0 int64
	var f1, f2, f3, f4, f5, C, bA, f6, f7, f8, bB, l int64
	var f9, ga, i, bC, S, bD, n, bE, T, bF, bG, bH, gb, gc, D, gd float64
	var bI, bJ, bK, E, ge, gf, j, bL, U, bM, o, bN, V, bO, gg, W float64
	var bP, X, bQ, bR, bS, bT, bU, bV, bW, bX, gh, gi, F, gj, gk, gl float64
	var bY, bZ, b0, G, h, gm, gn, k, b1, Y, b2, p, b3, Z, b4, b5 float64
	var b6, b7, gp, b8, b9, H, aa, ca, I, cb, cc, gq, gr, gs, gt, q float64
	var cd, ab, ce, r, cf, ac, cg, ch, ci, cj, ck, cl, ad, ae, cm, af float64
	var cn, gu, gv, gw, gx, co, gy, s float64
	cp = m.G0
	b = cp - 3712
	m.G0 = b
	if 33030144 <= uint32(b+1664) {
		goto r
	}
	cq = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cq-(b+1664)) < 131073 {
		goto r
	}
	Fn1427(m, b+1664)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
r:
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
	du = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dv
	Fn534(m, b+1648, l1, b+1232)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	aX = 4686025923726671872
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = aX
	aY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aY
	f9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	dw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aY
	Fn1978(m, b+1632, b+1216, -1202919206)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dy
	Fn3806(m, b+1616, b+1200, 197576, 1441592)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if dw == 1 {
		i = f9
		goto C
	}
	dz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dA
	Fn1523(m, b+1456, b+1184)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	ga = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	i = ga
C:
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto D
	}
	ah = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
E:
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	if dB == 1 {
		ai = b + 1616
		goto F
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dD
	Fn1523(m, b+1440, b+1168)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	ai = b + 1440
F:
	n = *(*float64)(unsafe.Add(a, uint32(ai)))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto G
	}
	ak = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
H:
	if ak&ah == 0 {
		goto I
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	if 1 < uint64(aZ+-1) {
		goto J
	}
	bG = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	bH = float64(0)
	J = base.F64_gt(bG, bH) | base.F64_lt(bG, bH)
K:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l4))) = base.F64_convert_i32_s(J)
	if J == 0 {
		goto i
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)+1656))
	if cy != 7 {
		goto L
	}
	gb = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	if base.I32_trunc_sat_f64_u(gb) == 0 {
		goto s
	}
L:
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	gc = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	D = gc
	y = dG
t:
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dI
	Fn3806(m, b+1456, b+1136, 86328, 1441664)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	if dJ != 1 {
		goto b
	}
	gd = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	if base.F64_ne(gd, float64(7)) != 0 {
		goto b
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bI = *(*float64)(unsafe.Add(a, uint32(l3)))
	if y != 1 {
		goto M
	}
	if a0 != 1 {
		goto e
	}
	if base.F64_ne(D, bI) != 0 {
		goto e
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l4))) = 4607182418800017408
i:
	dW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dX
j:
	m.G0 = b + 3712
	return
a:
	return
D:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		ag = 0
		goto N
	}
	bC = float64(4.294967296e+09)
	S = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), bC)), i)
	if base.F64_lt(S, float64(0)) != 0 {
		goto O
	}
	bD = S
P:
	ag = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bD))
N:
	ah = ag
	goto E
O:
	bD = base.F64_add(S, bC)
	goto P
G:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		aj = 0
		goto Q
	}
	bE = float64(4.294967296e+09)
	T = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), bE)), n)
	if base.F64_lt(T, float64(0)) != 0 {
		goto R
	}
	bF = T
S:
	aj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bF))
Q:
	ak = aj
	goto H
R:
	bF = base.F64_add(T, bE)
	goto S
I:
	a3 = 4686025923726671872
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = a3
	a4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = a4
	ge = *(*float64)(unsafe.Add(a, uint32(l2)))
	dY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = a4
	Fn1978(m, b+1456, b+1024, -1202919206)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = a5
	Fn3806(m, b+1456, b+1008, 197544, 1441880)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = d0
	if dY == 1 {
		j = ge
		goto T
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = d2
	Fn1523(m, b+1456, b+992)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	gf = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	j = gf
T:
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto U
	}
	aq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
V:
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	if d3 == 1 {
		ar = b + 1616
		goto W
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = d5
	Fn1523(m, b+1440, b+976)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	ar = b + 1440
W:
	o = *(*float64)(unsafe.Add(a, uint32(ar)))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto X
	}
	at = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
Y:
	if at&aq == 0 {
		goto Z
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)+1656))
	if cI != 7 {
		goto u
	}
	gg = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	if base.I32_trunc_sat_f64_u(gg) != 0 {
		goto u
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = d7
	Fn3806(m, b+1456, b+800, 156784, 1441952)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = N
	W = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = W
	bP = *(*float64)(unsafe.Add(a, uint32(l6)))
	a7 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if a7 != 1 {
		goto aa
	}
	t = base.B2i32(N == 1) & base.F64_eq(bP, W)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = 2
	X = base.F64_convert_i32_s(t)
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = X
	bQ = float64(0)
	if base.F64_gt(X, bQ)|base.F64_lt(X, bQ) != 0 {
		goto ab
	}
	ec = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ef
	Fn3806(m, b+1568, b+752, 162056, 1442024)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	bR = *(*float64)(unsafe.Add(a, uint32(l6)))
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	bS = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	a9 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if a9 != 1 {
		goto ac
	}
	u = base.B2i32(a8 == 1) & base.F64_eq(bR, bS)
l:
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_s(u)
ab:
	O = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = O
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ek
	if 1 < uint64(O+-1) {
		goto ad
	}
	bT = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	bU = float64(0)
	if base.F64_gt(bT, bU)|base.F64_lt(bT, bU) != 1 {
		goto m
	}
v:
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ew
	goto j
J:
	if aZ == 0 {
		*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 2
		*(*int64)(unsafe.Add(a, uint32(l4))) = 0
		goto i
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dF
	cx = Fn3680(m, b+1152)
	a = m.M
	J = cx
	goto K
s:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
	goto i
b:
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dV
	Fn3806(m, b+1456, b+1040, 5712, 1441808)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = z
	E = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = E
	if base.I32_wrap_i64(z) != 7 {
		D = E
		y = z
		goto t
	}
	if base.I32_trunc_sat_f64_u(E) != 0 {
		D = E
		y = z
		goto t
	}
	goto s
e:
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dP
	Fn3806(m, b+1600, b+1088, 147936, 1441736)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bJ = *(*float64)(unsafe.Add(a, uint32(l3)))
	bK = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	if a2 != 1 {
		goto ae
	}
	if a1 != 1 {
		goto b
	}
	if base.F64_ne(bK, bJ) != 0 {
		goto b
	}
	goto f
M:
	al = base.I32_wrap_i64(a0)
	am = base.I32_wrap_i64(y)
	if am&-129 != 67 {
		goto af
	}
	if al&-129 == 67 {
		goto ag
	}
af:
	if am != al {
		goto e
	}
	if base.I32_trunc_sat_f64_u(D) != base.I32_trunc_sat_f64_u(bI) {
		goto e
	}
	goto f
ag:
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dN
	cA = Fn3787(m, b+1120, b+1104)
	a = m.M
	if cA != 0 {
		goto f
	}
	goto e
ae:
	an = base.I32_wrap_i64(a1)
	ao = base.I32_wrap_i64(a2)
	if ao&-129 != 67 {
		goto ah
	}
	if an&-129 == 67 {
		goto ai
	}
ah:
	if ao != an {
		goto b
	}
	if base.I32_trunc_sat_f64_u(bK) == base.I32_trunc_sat_f64_u(bJ) {
		goto f
	}
	goto b
ai:
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dT
	cC = Fn3787(m, b+1072, b+1056)
	a = m.M
	if cC == 0 {
		goto b
	}
	goto f
U:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		ap = 0
		goto aj
	}
	bL = float64(4.294967296e+09)
	U = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), bL)), j)
	if base.F64_lt(U, float64(0)) != 0 {
		goto ak
	}
	bM = U
al:
	ap = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bM))
aj:
	aq = ap
	goto V
ak:
	bM = base.F64_add(U, bL)
	goto al
X:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		as = 0
		goto am
	}
	bN = float64(4.294967296e+09)
	V = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), bN)), o)
	if base.F64_lt(V, float64(0)) != 0 {
		goto an
	}
	bO = V
ao:
	as = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bO))
am:
	at = as
	goto Y
an:
	bO = base.F64_add(V, bN)
	goto ao
Z:
	bg = 4686025923726671872
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bg
	bh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bh
	gm = *(*float64)(unsafe.Add(a, uint32(l2)))
	e1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bh
	Fn1978(m, b+1456, b+640, -1202919206)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bi
	Fn3806(m, b+1456, b+624, 197688, 1442528)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = e3
	if e1 == 1 {
		k = gm
		goto ap
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e5
	Fn1523(m, b+1456, b+608)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	gn = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	k = gn
ap:
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto aq
	}
	aF = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
ar:
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	if e6 == 1 {
		aG = b + 1616
		goto as
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e8
	Fn1523(m, b+1440, b+592)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	aG = b + 1440
as:
	p = *(*float64)(unsafe.Add(a, uint32(aG)))
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) == 0 {
		goto at
	}
	aI = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
au:
	if aI&aF == 0 {
		goto av
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	if 1 < uint64(bk+-1) {
		goto aw
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	b6 = float64(0)
	K = base.F64_gt(b5, b6) | base.F64_lt(b5, b6)
w:
	b7 = base.F64_convert_i32_s(K)
	*(*float64)(unsafe.Add(a, uint32(l3))) = b7
	bl = 2
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = bl
	fb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bl
	gp = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	if base.F64_eq(gp, float64(0)) != 0 {
		I = b7
		goto ax
	}
	bm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	b8 = *(*float64)(unsafe.Add(a, uint32(l4)))
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	if bn != 1 {
		goto ay
	}
	w = base.B2i32(bm == 1) & base.F64_eq(b9, b8)
n:
	bo = 2
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = bo
	H = base.F64_convert_i32_s(w)
	*(*float64)(unsafe.Add(a, uint32(l3))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bo
	aa = float64(0)
	if base.F64_gt(H, aa)|base.F64_lt(H, aa) != 0 {
		goto az
	}
	ca = float64(1)
aA:
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = ca
	I = H
ax:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = Q
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = fg
	if 1 < uint64(Q+-1) {
		goto aB
	}
	cb = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	cc = float64(0)
	if base.F64_gt(cb, cc)|base.F64_lt(cb, cc) == 1 {
		goto x
	}
	s = I
	l = 2
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*float64)(unsafe.Add(a, uint32(l0))) = s
	goto j
u:
	ex = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = eA
	Fn530(m, b+1456, b+960)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(l3))) = eC
	bX = float64(0)
	cR = *(*int32)(unsafe.Add(a, uint32(b)+1656))
	if cR != 7 {
		goto aC
	}
	gh = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	if base.I32_trunc_sat_f64_u(gh) == 0 {
		h = bX
		goto c
	}
aC:
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	gi = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	F = gi
	A = eD
y:
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = eF
	Fn3806(m, b+1456, b+944, 86328, 1442168)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	if eG != 1 {
		goto aD
	}
	gj = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	if base.F64_eq(gj, float64(5)) != 0 {
		goto z
	}
aD:
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = eI
	Fn3806(m, b+1600, b+928, 86328, 1442240)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	if eJ != 1 {
		goto aE
	}
	gk = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	if base.F64_eq(gk, float64(3)) != 0 {
		goto z
	}
aE:
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = eL
	Fn3806(m, b+1456, b+912, 86328, 1442312)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bc
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = eM
	if bc != 1 {
		goto d
	}
	gl = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	if base.F64_ne(gl, float64(27)) != 0 {
		goto d
	}
z:
	bd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bY = *(*float64)(unsafe.Add(a, uint32(l3)))
	if A != 1 {
		goto aF
	}
	if bd != 1 {
		goto h
	}
	if base.F64_ne(F, bY) != 0 {
		goto h
	}
	h = float64(1)
c:
	bf = 2
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bf
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = h
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bf
	goto j
aa:
	au = base.I32_wrap_i64(N)
	av = base.I32_wrap_i64(a7)
	if av&-129 != 67 {
		goto aG
	}
	if au&-129 == 67 {
		d8 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+792)) = d8
		d9 = *(*int64)(unsafe.Add(a, uint32(l6)))
		*(*int64)(unsafe.Add(a, uint32(b)+784)) = d9
		ea = *(*int64)(unsafe.Add(a, uint32(b)+1648))
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = ea
		eb = *(*int64)(unsafe.Add(a, uint32(b)+1656))
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = eb
		cK = Fn3787(m, b+784, b+768)
		a = m.M
		t = cK
		goto k
	}
aG:
	if av != au {
		t = 0
		goto k
	}
	t = base.B2i32(base.I32_trunc_sat_f64_u(bP) == base.I32_trunc_sat_f64_u(W))
	goto k
ac:
	aw = base.I32_wrap_i64(a8)
	ax = base.I32_wrap_i64(a9)
	if ax&-129 != 67 {
		goto aH
	}
	if aw&-129 == 67 {
		eg = *(*int64)(unsafe.Add(a, uint32(l6)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+744)) = eg
		eh = *(*int64)(unsafe.Add(a, uint32(l6)))
		*(*int64)(unsafe.Add(a, uint32(b)+736)) = eh
		ei = *(*int64)(unsafe.Add(a, uint32(b)+1568))
		*(*int64)(unsafe.Add(a, uint32(b)+720)) = ei
		ej = *(*int64)(unsafe.Add(a, uint32(b)+1576))
		*(*int64)(unsafe.Add(a, uint32(b)+728)) = ej
		cM = Fn3787(m, b+736, b+720)
		a = m.M
		u = cM
		goto l
	}
aH:
	if ax != aw {
		u = 0
		goto l
	}
	u = base.B2i32(base.I32_trunc_sat_f64_u(bR) == base.I32_trunc_sat_f64_u(bS))
	goto l
m:
	en = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eq
	Fn3806(m, b+1552, b+688, 149896, 1442096)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	bV = *(*float64)(unsafe.Add(a, uint32(l6)))
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	bW = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	bb = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if bb != 1 {
		goto aI
	}
	v = base.B2i32(ba == 1) & base.F64_eq(bV, bW)
o:
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_s(v)
	goto v
ad:
	if O == 0 {
		goto m
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = em
	cN = Fn3680(m, b+704)
	a = m.M
	if cN != 0 {
		goto v
	}
	goto m
aI:
	ay = base.I32_wrap_i64(ba)
	az = base.I32_wrap_i64(bb)
	if az&-129 != 67 {
		goto aJ
	}
	if ay&-129 == 67 {
		er = *(*int64)(unsafe.Add(a, uint32(l6)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+680)) = er
		es = *(*int64)(unsafe.Add(a, uint32(l6)))
		*(*int64)(unsafe.Add(a, uint32(b)+672)) = es
		et = *(*int64)(unsafe.Add(a, uint32(b)+1552))
		*(*int64)(unsafe.Add(a, uint32(b)+656)) = et
		eu = *(*int64)(unsafe.Add(a, uint32(b)+1560))
		*(*int64)(unsafe.Add(a, uint32(b)+664)) = eu
		cP = Fn3787(m, b+672, b+656)
		a = m.M
		v = cP
		goto o
	}
aJ:
	if az != ay {
		v = 0
		goto o
	}
	v = base.B2i32(base.I32_trunc_sat_f64_u(bV) == base.I32_trunc_sat_f64_u(bW))
	goto o
aK:
	h = bX
	goto c
d:
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = eZ
	Fn3806(m, b+1456, b+816, 5712, 1442456)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = B
	G = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = G
	if base.I32_wrap_i64(B) != 7 {
		F = G
		A = B
		goto y
	}
	if base.I32_trunc_sat_f64_u(G) != 0 {
		F = G
		A = B
		goto y
	}
	goto aK
h:
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = eS
	Fn3806(m, b+1456, b+864, 147936, 1442384)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = P
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = eT
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bZ = *(*float64)(unsafe.Add(a, uint32(l3)))
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	if P != 1 {
		goto aL
	}
	if be != 1 {
		goto d
	}
	if base.F64_ne(b0, bZ) != 0 {
		goto d
	}
	h = float64(1)
	goto c
aF:
	aA = base.I32_wrap_i64(bd)
	aB = base.I32_wrap_i64(A)
	if aB&-129 != 67 {
		goto aM
	}
	if aA&-129 == 67 {
		goto aN
	}
aM:
	if aB != aA {
		goto h
	}
	if base.I32_trunc_sat_f64_u(F) != base.I32_trunc_sat_f64_u(bY) {
		goto h
	}
	h = float64(1)
	goto c
aN:
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = eQ
	cV = Fn3787(m, b+896, b+880)
	a = m.M
	if cV == 0 {
		goto h
	}
	h = float64(1)
	goto c
aL:
	aC = base.I32_wrap_i64(be)
	aD = base.I32_wrap_i64(P)
	if aD&-129 != 67 {
		goto aO
	}
	if aC&-129 == 67 {
		goto aP
	}
aO:
	if aD != aC {
		goto d
	}
	if base.I32_trunc_sat_f64_u(b0) != base.I32_trunc_sat_f64_u(bZ) {
		goto d
	}
	h = float64(1)
	goto c
aP:
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = eX
	cX = Fn3787(m, b+848, b+832)
	a = m.M
	if cX == 0 {
		goto d
	}
	h = float64(1)
	goto c
aq:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		aE = 0
		goto aQ
	}
	b1 = float64(4.294967296e+09)
	Y = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), b1)), k)
	if base.F64_lt(Y, float64(0)) != 0 {
		goto aR
	}
	b2 = Y
aS:
	aE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b2))
aQ:
	aF = aE
	goto ar
aR:
	b2 = base.F64_add(Y, b1)
	goto aS
at:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		aH = 0
		goto aT
	}
	b3 = float64(4.294967296e+09)
	Z = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), b3)), p)
	if base.F64_lt(Z, float64(0)) != 0 {
		goto aU
	}
	b4 = Z
aV:
	aH = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b4))
aT:
	aI = aH
	goto au
aU:
	b4 = base.F64_add(Z, b3)
	goto aV
A:
	s = float64(0)
	l = 2
	goto g
av:
	bs = 4686025923726671872
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bs
	bt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bt
	fz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fA
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bt
	Fn1978(m, b+1584, b+320, -1202919206)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fC
	Fn3806(m, b+1568, b+304, 197720, 1442888)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	if fD == 1 {
		aN = b + 1600
		goto aW
	}
	fE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fF
	Fn1523(m, b+1456, b+288)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	aN = b + 1456
aW:
	q = *(*float64)(unsafe.Add(a, uint32(aN)))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto aX
	}
	aP = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
aY:
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	if fG == 1 {
		aQ = b + 1568
		goto aZ
	}
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fI
	Fn1523(m, b+1440, b+272)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	aQ = b + 1440
aZ:
	r = *(*float64)(unsafe.Add(a, uint32(aQ)))
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) == 0 {
		goto a0
	}
	aS = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
a1:
	if aS&aP == 0 {
		goto A
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	if 1 < uint64(bu+-1) {
		goto a2
	}
	ch = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	ci = float64(0)
	L = base.F64_gt(ch, ci) | base.F64_lt(ch, ci)
a3:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 2
	cj = base.F64_convert_i32_s(L)
	*(*float64)(unsafe.Add(a, uint32(l3))) = cj
	if L == 0 {
		af = cj
		goto a4
	}
	bv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	ck = *(*float64)(unsafe.Add(a, uint32(l5)))
	cl = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	if bw != 1 {
		goto a5
	}
	x = base.B2i32(bv == 1) & base.F64_eq(cl, ck)
p:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 2
	ad = base.F64_convert_i32_s(x)
	*(*float64)(unsafe.Add(a, uint32(l3))) = ad
	ae = float64(0)
	if base.F64_gt(ad, ae)|base.F64_lt(ad, ae) != 0 {
		goto a6
	}
	cm = float64(1)
a7:
	af = cm
a4:
	cn = float64(0)
	if base.F64_gt(af, cn)|base.F64_lt(af, cn) != 1 {
		goto q
	}
	dl = *(*int32)(unsafe.Add(a, _consts[1]))
	f = dl + l1
	gu = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = gu
	bx = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[3]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bx
	fP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	fQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fT
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fQ
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fP
	Fn369(m, l3, b+208, b+192, b+176)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dn != 7 {
		goto B
	}
	gv = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(gv) != 0 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
q:
	f8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = f8
	bB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bB
	gy = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	s = gy
	l = bB
	goto g
aw:
	if base.B2i32(bk == 0) != 0 {
		K = 0
		goto w
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fa
	c3 = Fn3680(m, b+576)
	a = m.M
	K = c3
	goto w
ay:
	aJ = base.I32_wrap_i64(bm)
	aK = base.I32_wrap_i64(bn)
	if aK&-129 != 67 {
		goto a8
	}
	if aJ&-129 == 67 {
		fc = *(*int64)(unsafe.Add(a, uint32(b)+1656))
		*(*int64)(unsafe.Add(a, uint32(b)+568)) = fc
		fd = *(*int64)(unsafe.Add(a, uint32(b)+1648))
		*(*int64)(unsafe.Add(a, uint32(b)+560)) = fd
		fe = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+544)) = fe
		ff = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+552)) = ff
		c4 = Fn3787(m, b+560, b+544)
		a = m.M
		w = c4
		goto n
	}
a8:
	if aK != aJ {
		w = 0
		goto n
	}
	w = base.B2i32(base.I32_trunc_sat_f64_u(b9) == base.I32_trunc_sat_f64_u(b8))
	goto n
az:
	ca = aa
	goto aA
x:
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_u(l1)
	c6 = *(*int32)(unsafe.Add(a, _consts[1]))
	g = c6 + l1
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[3]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bq
	gq = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = gq
	fj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bq
	Fn369(m, l3, b+512, b+496, b+480)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if c8 != 7 {
		goto a9
	}
	gr = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(gr) == 0 {
		goto A
	}
a9:
	fo = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[4]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fo
	gs = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = gs
	c9 = 0
	da = *(*int32)(unsafe.Add(a, _consts[6]))
	db = Fn3674(m, c9, 6)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, _consts[1]))
	aL = db + dc
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(aL))) = da + 220
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = d
	R = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = R
	br = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = br
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fy
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	Fn529(m, b+1456, b+464, l1, b+448, b+432, b+416, b+400, b+384, b+368, b+352, b+336)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(g)+208)))
	aM = 7
	*(*uint8)(unsafe.Add(a, uint32(g)+208)) = uint8(aM)
	gt = *(*float64)(unsafe.Add(a, uint32(g)+200))
	*(*int64)(unsafe.Add(a, uint32(g)+200)) = 0
	Fn3723(m, l1)
	a = m.M
	s = base.F64_convert_i32_u(base.B2i32(de != aM) | base.B2i32(base.I32_trunc_sat_f64_u(gt) != 0))
	l = R
	goto g
aB:
	bp = 2
	if Q == 0 {
		s = I
		l = bp
		goto g
	}
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fi
	c5 = Fn3680(m, b+528)
	a = m.M
	if c5 == 0 {
		s = I
		l = bp
		goto g
	}
	goto x
aX:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		aO = 0
		goto ba
	}
	cd = float64(4.294967296e+09)
	ab = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), cd)), q)
	if base.F64_lt(ab, float64(0)) != 0 {
		goto bb
	}
	ce = ab
bc:
	aO = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ce))
ba:
	aP = aO
	goto aY
bb:
	ce = base.F64_add(ab, cd)
	goto bc
a0:
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		aR = 0
		goto bd
	}
	cf = float64(4.294967296e+09)
	ac = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), cf)), r)
	if base.F64_lt(ac, float64(0)) != 0 {
		goto be
	}
	cg = ac
bf:
	aR = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cg))
bd:
	aS = aR
	goto a1
be:
	cg = base.F64_add(ac, cf)
	goto bf
a2:
	if bu == 0 {
		*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 2
		*(*int64)(unsafe.Add(a, uint32(l3))) = 0
		goto q
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fK
	dj = Fn3680(m, b+256)
	a = m.M
	L = dj
	goto a3
a5:
	aT = base.I32_wrap_i64(bv)
	aU = base.I32_wrap_i64(bw)
	if aU&-129 != 67 {
		goto bg
	}
	if aT&-129 == 67 {
		fL = *(*int64)(unsafe.Add(a, uint32(b)+1656))
		*(*int64)(unsafe.Add(a, uint32(b)+248)) = fL
		fM = *(*int64)(unsafe.Add(a, uint32(b)+1648))
		*(*int64)(unsafe.Add(a, uint32(b)+240)) = fM
		fN = *(*int64)(unsafe.Add(a, uint32(l5)))
		*(*int64)(unsafe.Add(a, uint32(b)+224)) = fN
		fO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+232)) = fO
		dk = Fn3787(m, b+240, b+224)
		a = m.M
		x = dk
		goto p
	}
bg:
	if aU != aT {
		x = 0
		goto p
	}
	x = base.B2i32(base.I32_trunc_sat_f64_u(cl) == base.I32_trunc_sat_f64_u(ck))
	goto p
a6:
	cm = ae
	goto a7
B:
	fU = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[7]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fU
	gw = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[8])))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = gw
	do = 0
	dp = *(*int32)(unsafe.Add(a, _consts[6]))
	dq = Fn3674(m, do, 6)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, _consts[1]))
	aV = dq + dr
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dp + 220
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = e
	by = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = by
	bz = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fY
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bz
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f4
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	Fn529(m, b+1456, b+160, l1, b+144, b+128, b+112, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	f5 = int64(*(*uint8)(unsafe.Add(a, uint32(f)+208)))
	aW = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+208)) = uint8(aW)
	gx = *(*float64)(unsafe.Add(a, uint32(f)+200))
	C = 0
	*(*int64)(unsafe.Add(a, uint32(f)+200)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = f5
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = gx
	Fn3723(m, l1)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(f)+224)) = uint8(aW)
	*(*int64)(unsafe.Add(a, uint32(f)+216)) = C
	Fn3723(m, l1)
	a = m.M
	bA = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bA
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b))) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f7
	dt = Fn3804(m, b+16, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 2
	if dt != 0 {
		goto bh
	}
	co = float64(1)
bi:
	*(*float64)(unsafe.Add(a, uint32(l3))) = co
	goto q
bh:
	co = float64(0)
	goto bi
}
func Fn810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var br, b, bs, bt, bu, bv, bw, A, bx, by, B, bz, bA, bB, C, bC int32
	var bD, D, bE, bF, E, bG, bH, bI, g, bJ, bK, bL, bM, bN, bO, bP int32
	var bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, F, b4 int32
	var b5, G, b6, b7, b8, h, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci int32
	var cj, ck, cl, cm, cn, co, i, cp, cq, cr, cs, ct, cu, cv, cw, cx int32
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, j, cI, cJ, cK, cL, cM int32
	var cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, p, cZ, c0, c1 int32
	var k, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg int32
	var dh, di, dj, dk, dl, R, dm, H, S, dn, do, l, dp, dq, dr, ds int32
	var dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, T int32
	var dI, U, dJ, dK, V, dL, dM, dN, W, dO, X, dP, dQ, Y, dR, dS int32
	var dT, Z, dU, aa, dV, dW, ab, dX, dY, dZ, ac, d0, d1, d2, ad, ae int32
	var c, af, d3, d4, d5, d6 int32
	var d, ag, n, q, d7, d8, d9, ea, ah, eb, ec, ai, ed, ee, aj, ak int64
	var ef, eg, al, eh, ei, am, ej, ek, an, el, em, ao, en, eo, ep, eq int64
	var er, es, et, eu, ev, ew, ex, ey, ez, r, eA, eB, eC, eD, eE, eF int64
	var ap, eG, eH, aq, eI, eJ, ar, as, eK, eL, at, eM, au, av, eN, eO int64
	var eP, eQ, eR, eS, aw, ax, eT, eU, I, eV, ay, eW, eX, eY, eZ, e0 int64
	var e1, e2, e3, e4, e5, e6, e7, e8, s, e9, fa, fb, az, fc, fd, aA int64
	var aB, J, fe, ff, fg, fh, fi, fj, aC, aD, aE, aF, fk, fl, fm, fn int64
	var fo, fp, aG, aH, fq, fr, aI, fs, aJ, ft, fu, aK, fv, fw, aL, fx int64
	var fy, aM, aN, aO, fz, fA, fB, fC, aP, fD, fE, fF, fG, t, u, e int64
	var aQ, fH, fI, fJ, fK, K, L, aR, aS, aT, aU, fL, fM, fN, fO, fP int64
	var fQ, fR, fS, fT, fU, fV, fW, fX, fY, v, aV, fZ, f0, N, f1, f2 int64
	var f3, f4, f5, aW, w, aX, f6, O, P, aY, aZ, f7, f8, f9, ga, a0 int64
	var gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr int64
	var gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH int64
	var gI, gJ, gK, gL, gM, gN, a1, gO, gP, gQ, gR, gS, gT, gU, gV, gW int64
	var gX, gY, gZ, g0, g1, g2, a2 int64
	var g3, a3, a4, a5, a6, g4, g5, g6, g7, g8, g9, ha, Q, a7, a8, a9 float64
	var hb, hc, hd, he, hf, ba, x, y, f, bb, bc, hg, o, hh, bd, be float64
	var z, hi, bf, hj, bg, hk, bh, bi, hl, bj, hm, bk, bl, hn, bm, ho float64
	var bn, bo, hp, bp, hq, bq, hr float64
	_ = bu
	br = m.G0
	b = br - 5904
	m.G0 = b
	if 33030144 <= uint32(b+1792) {
		goto o
	}
	bs = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bs-(b+1792)) < 131073 {
		goto o
	}
	Fn1427(m, b+1792)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
o:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = d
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
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = d
	g3 = *(*float64)(unsafe.Add(a, uint32(l4)))
	ag = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	n = ag & 4294967167
	bu = base.B2i32(n == 67)
	if n == 67 {
		goto z
	}
	q = 2
A:
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = q
	if n == 67 {
		goto B
	}
	a3 = float64(0)
C:
	if n == 67 {
		goto D
	}
	a4 = a3
E:
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = a4
	if 1 < uint64(q+-1) {
		goto F
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	a6 = float64(0)
	if base.F64_gt(a5, a6)|base.F64_lt(a5, a6) != 1 {
		goto d
	}
p:
	r = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if r == 0 {
		goto b
	}
	if r != 7 {
		goto G
	}
	g6 = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(g6) == 0 {
		goto b
	}
G:
	C = base.I32_wrap_i64(r)
	if C != 33 {
		goto H
	}
	eA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = eB
	Fn1896(m, b+1536, b+1120)
	a = m.M
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = eD
	bC = Fn3786(m, b+1104, 26712, 6)
	a = m.M
	if bC == 0 {
		goto b
	}
I:
	e9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = fa
	Fn3806(m, b+1760, b+1088, 99024, 1135304)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = 2
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	az = fb & 4294967167
	if az == 67 {
		goto J
	}
	a7 = float64(0)
K:
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = a7
	if az != 67 {
		goto L
	}
	fc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = fd
	Fn3806(m, b+3856, b+1072, 99024, 1135376)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aA
L:
	J = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = J
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = fe
	if 1 < uint64(J+-1) {
		goto M
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	a9 = float64(0)
	if base.F64_gt(a8, a9)|base.F64_lt(a8, a9) == 1 {
		goto q
	}
r:
	fi = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fj
	Fn3806(m, b+3856, b+1040, 99024, 1135448)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aC
	Fn804(m, b+1696, b+1024)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+1704))
	if F < 6 {
		goto e
	}
	hc = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	if base.B2i32(F == 7)&base.B2i32(base.I32_trunc_sat_f64_u(hc) == 0) != 0 {
		goto e
	}
	if F|128 == 195 {
		goto e
	}
	aE = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = aE
	aF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aF
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aF
	Fn1765(m, b+3856, b+1008, b+992)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = fn
N:
	aG = 4681588569674874880
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = aG
	aH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aH
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = fr
	Fn1710(m, b+3856, b+976, b+960)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = aI
	fs = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = fs
	G = base.I32_wrap_i64(aI)
	if G < 6 {
		goto f
	}
	hd = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	if base.B2i32(G == 7)&base.B2i32(base.I32_trunc_sat_f64_u(hd) == 0) != 0 {
		goto f
	}
	if G|128 == 195 {
		goto f
	}
	aJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aJ
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = fu
	aK = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aJ
	Fn1765(m, b+1648, b+944, b+928)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
O:
	aL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aL
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fy
	aM = 4680546782407557120
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aL
	Fn1710(m, b+1632, b+912, b+896)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	if aO&4294967167 != 67 {
		goto P
	}
	if aN&4294967167 != 67 {
		goto g
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fC
	Fn3780(m, b+3856, b+848, b+832)
	a = m.M
Q:
	t = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	x = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = t
	if t&-129 != 67 {
		y = x
		u = t
		goto s
	}
	h = base.I32_trunc_sat_f64_u(x)
	b9 = *(*int32)(unsafe.Add(a, _consts[9]))
	if b9 != h {
		goto R
	}
	ca = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = ca
R:
	cb = *(*int32)(unsafe.Add(a, _consts[11]))
	if cb != h {
		goto S
	}
	cc = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = cc
S:
	cd = *(*int32)(unsafe.Add(a, _consts[13]))
	if cd != h {
		goto T
	}
	ce = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = ce
T:
	cf = *(*int32)(unsafe.Add(a, _consts[15]))
	if cf != h {
		goto U
	}
	cg = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = cg
U:
	ch = *(*int32)(unsafe.Add(a, _consts[17]))
	if ch != h {
		goto V
	}
	ci = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = ci
V:
	cj = *(*int32)(unsafe.Add(a, _consts[19]))
	if cj != h {
		goto W
	}
	ck = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = ck
W:
	cl = *(*int32)(unsafe.Add(a, _consts[21]))
	if cl != h {
		goto X
	}
	cm = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = cm
X:
	cn = *(*int32)(unsafe.Add(a, _consts[23]))
	if cn != h {
		goto Y
	}
	co = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = co
Y:
	y = x
	u = t
s:
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = y
	f = y
	e = u
h:
	aQ = e & -129
	if aQ != 67 {
		goto Z
	}
	i = base.I32_trunc_sat_f64_u(f)
	cp = *(*int32)(unsafe.Add(a, _consts[9]))
	if cp != i {
		goto aa
	}
	cq = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = cq
aa:
	cr = *(*int32)(unsafe.Add(a, _consts[11]))
	if cr != i {
		goto ab
	}
	cs = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = cs
ab:
	ct = *(*int32)(unsafe.Add(a, _consts[13]))
	if ct != i {
		goto ac
	}
	cu = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = cu
ac:
	cv = *(*int32)(unsafe.Add(a, _consts[15]))
	if cv != i {
		goto ad
	}
	cw = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = cw
ad:
	cx = *(*int32)(unsafe.Add(a, _consts[17]))
	if cx != i {
		goto ae
	}
	cy = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = cy
ae:
	cz = *(*int32)(unsafe.Add(a, _consts[19]))
	if cz != i {
		goto af
	}
	cA = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = cA
af:
	cB = *(*int32)(unsafe.Add(a, _consts[21]))
	if cB != i {
		goto ag
	}
	cC = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = cC
ag:
	cD = *(*int32)(unsafe.Add(a, _consts[23]))
	if cD != i {
		goto ah
	}
	cE = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = cE
ah:
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = f
ai:
	fH = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fI
	cF = Fn3680(m, b+608)
	a = m.M
	if cF == 0 {
		goto i
	}
aj:
	fJ = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fJ
	fK = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fK
	Fn3806(m, b+3856, b+592, 84560, 1135520)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = K
	Fn3806(m, b+3856, b+576, 84576, 1135592)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = aR
	if aQ != 67 {
		goto t
	}
	j = base.I32_trunc_sat_f64_u(f)
	cI = *(*int32)(unsafe.Add(a, _consts[9]))
	if cI != j {
		goto ak
	}
	cJ = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = cJ
ak:
	cK = *(*int32)(unsafe.Add(a, _consts[11]))
	if cK != j {
		goto al
	}
	cL = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = cL
al:
	cM = *(*int32)(unsafe.Add(a, _consts[13]))
	if cM != j {
		goto am
	}
	cN = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = cN
am:
	cO = *(*int32)(unsafe.Add(a, _consts[15]))
	if cO != j {
		goto an
	}
	cP = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = cP
an:
	cQ = *(*int32)(unsafe.Add(a, _consts[17]))
	if cQ != j {
		goto ao
	}
	cR = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = cR
ao:
	cS = *(*int32)(unsafe.Add(a, _consts[19]))
	if cS != j {
		goto ap
	}
	cT = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = cT
ap:
	cU = *(*int32)(unsafe.Add(a, _consts[21]))
	if cU != j {
		goto aq
	}
	cV = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = cV
aq:
	cW = *(*int32)(unsafe.Add(a, _consts[23]))
	if cW != j {
		goto t
	}
	cX = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = cX
t:
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = e
	aT = 4681629801360916480
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aT
	aU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aU
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fO
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fP
	Fn2469(m, b+3856, b+560, b+544, b+528, b+512)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
i:
	if n != 67 {
		goto c
	}
	p = base.I32_wrap_i64(r)
	if p != 33 {
		goto ar
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fR
	Fn1896(m, b+1376, b+496)
	a = m.M
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fT
	cZ = Fn3786(m, b+480, 26712, 6)
	a = m.M
	bc = base.F64_convert_i32_s(cZ)
as:
	if base.F64_eq(bc, float64(0)) != 0 {
		goto c
	}
	if p != 7 {
		goto at
	}
	hg = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(hg) == 0 {
		goto c
	}
at:
	fU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fV
	Fn3806(m, b+3856, b+464, 99024, 1135664)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	fW = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	if fW&4294967167 != 67 {
		goto c
	}
	fX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fY
	Fn3806(m, b+3856, b+448, 99024, 1135736)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = v
	o = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = o
	aV = v & -129
	if aV != 67 {
		goto u
	}
	k = base.I32_trunc_sat_f64_u(o)
	c2 = *(*int32)(unsafe.Add(a, _consts[9]))
	if c2 != k {
		goto au
	}
	c3 = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = c3
au:
	c4 = *(*int32)(unsafe.Add(a, _consts[11]))
	if c4 != k {
		goto av
	}
	c5 = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = c5
av:
	c6 = *(*int32)(unsafe.Add(a, _consts[13]))
	if c6 != k {
		goto aw
	}
	c7 = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = c7
aw:
	c8 = *(*int32)(unsafe.Add(a, _consts[15]))
	if c8 != k {
		goto ax
	}
	c9 = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = c9
ax:
	da = *(*int32)(unsafe.Add(a, _consts[17]))
	if da != k {
		goto ay
	}
	db = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = db
ay:
	dc = *(*int32)(unsafe.Add(a, _consts[19]))
	if dc != k {
		goto az
	}
	dd = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = dd
az:
	de = *(*int32)(unsafe.Add(a, _consts[21]))
	if de != k {
		goto aA
	}
	df = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = df
aA:
	dg = *(*int32)(unsafe.Add(a, _consts[23]))
	if dg != k {
		goto u
	}
	dh = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = dh
u:
	fZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f0
	Fn3806(m, b+3856, b+432, 97600, 1135808)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = N
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = f1
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+3840)) = o
	hh = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	if 33030144 <= uint32(b+3856) {
		goto v
	}
	dj = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dj-(b+3856)) < 131073 {
		goto v
	}
	Fn1427(m, b+3856)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
v:
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f3
	bd = float64(0)
	dl = Fn3786(m, b+416, 99424, 4)
	a = m.M
	if dl == 0 {
		goto aB
	}
	w = 195
	z = bd
w:
	dm = 0
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	S = H + l1
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(S)+96)))
	hi = *(*float64)(unsafe.Add(a, uint32(S)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = hi
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aX
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f6
	Fn3806(m, b+3856, b+384, 96520, 1135880)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = O
	Fn3806(m, b+3856, b+368, 96400, 1135952)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aY
	f7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = f8
	if aV != 67 {
		goto x
	}
	l = base.I32_trunc_sat_f64_u(o)
	dp = *(*int32)(unsafe.Add(a, _consts[9]))
	if dp != l {
		goto aC
	}
	dq = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = dq
aC:
	dr = *(*int32)(unsafe.Add(a, _consts[11]))
	if dr != l {
		goto aD
	}
	ds = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = ds
aD:
	dt = *(*int32)(unsafe.Add(a, _consts[13]))
	if dt != l {
		goto aE
	}
	du = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = du
aE:
	dv = *(*int32)(unsafe.Add(a, _consts[15]))
	if dv != l {
		goto aF
	}
	dw = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = dw
aF:
	dx = *(*int32)(unsafe.Add(a, _consts[17]))
	if dx != l {
		goto aG
	}
	dy = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = dy
aG:
	dz = *(*int32)(unsafe.Add(a, _consts[19]))
	if dz != l {
		goto aH
	}
	dA = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = dA
aH:
	dB = *(*int32)(unsafe.Add(a, _consts[21]))
	if dB != l {
		goto aI
	}
	dC = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = dC
aI:
	dD = *(*int32)(unsafe.Add(a, _consts[23]))
	if dD != l {
		goto x
	}
	dE = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = dE
x:
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = z
	f9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ga
	Fn3806(m, b+3856, b+352, 99432, 1136024)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = a0
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = gb
	bf = float64(0)
	if a0&4294967167 != 67 {
		bg = bf
		T = dm
		goto aJ
	}
	gc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gd
	Fn3806(m, b+3856, b+336, 99432, 1136096)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3864)))
	hj = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	bg = hj
	T = dH
aJ:
	ge = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gf
	Fn3806(m, b+3856, b+320, 99528, 1136168)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	U = 0
	gg = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	if gg&4294967167 != 67 {
		V = U
		bh = bf
		goto aK
	}
	gh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gi
	Fn3806(m, b+3856, b+304, 99528, 1136240)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3864)))
	hk = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	V = dK
	bh = hk
aK:
	gj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gk
	Fn3806(m, b+3856, b+288, 86568, 1136312)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	bi = float64(0)
	gl = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	if gl&4294967167 != 67 {
		W = U
		bj = bi
		goto aL
	}
	gm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gn
	Fn3806(m, b+3856, b+272, 86568, 1136384)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3864)))
	hl = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	W = dN
	bj = hl
aL:
	gp = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gq
	Fn3806(m, b+3856, b+256, 99448, 1136456)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	X = 0
	gr = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	if gr&4294967167 != 67 {
		bk = bi
		Y = X
		goto aM
	}
	gs = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gt
	Fn3806(m, b+3856, b+240, 99448, 1136528)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3864)))
	hm = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	bk = hm
	Y = dQ
aM:
	gu = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gv
	Fn3806(m, b+3856, b+224, 100488, 1136600)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	bl = float64(0)
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	if gw&4294967167 != 67 {
		Z = X
		bm = bl
		goto aN
	}
	gx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gy
	Fn3806(m, b+3856, b+208, 100488, 1136672)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3864)))
	hn = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	Z = dT
	bm = hn
aN:
	gz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gA
	Fn3806(m, b+3856, b+192, 100512, 1136744)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	aa = 0
	gB = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	if gB&4294967167 != 67 {
		bn = bl
		ab = aa
		goto aO
	}
	gC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gD
	Fn3806(m, b+3856, b+176, 100512, 1136816)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3864)))
	ho = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	bn = ho
	ab = dW
aO:
	gE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gF
	Fn3806(m, b+3856, b+160, 100528, 1136888)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	bo = float64(0)
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	if gG&4294967167 != 67 {
		ac = aa
		bp = bo
		goto aP
	}
	gH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gI
	Fn3806(m, b+3856, b+144, 100528, 1136960)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3864)))
	hp = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	ac = dZ
	bp = hp
aP:
	gJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gK
	Fn3806(m, b+3856, b+128, 100544, 1137032)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	gL = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	if gL&4294967167 != 67 {
		bq = bo
		ad = 0
		goto aQ
	}
	gM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gN
	Fn3806(m, b+3856, b+112, 100544, 1137104)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3864)))
	hq = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	bq = hq
	ad = d2
aQ:
	ae = 9
	Fn1511(m, b+1616, ae)
	a = m.M
	hr = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	c = H + base.I32_trunc_sat_f64_u(hr)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = bg
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = z
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = bh
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(T)
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = bj
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(V)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = bk
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(W)
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = bm
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(Y)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = bn
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(c)+22)) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(c)+80)) = bp
	*(*float64)(unsafe.Add(a, uint32(c)+96)) = bq
	*(*uint8)(unsafe.Add(a, uint32(c)+23)) = uint8(ac)
	*(*uint8)(unsafe.Add(a, uint32(c)+88)) = uint8(ad)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(ae)
	af = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[27])))
	if af != 0 {
		goto aR
	}
	d3 = Fn3774(m, 100560)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_u(d3)
	a1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a1
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gQ
	Fn2020(m, b+3856, b+96, 1058912, b+80)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
aS:
	gR = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b))) = g0
	Fn3633(m, b+3856, b+64, b+48, b+32, b+16, b)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
c:
	d6 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d6 == 0 {
		goto aT
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = g2
aU:
	m.G0 = b + 5904
	return
a:
	return
z:
	q = ag
	goto A
B:
	a3 = float64(1)
	goto C
D:
	a4 = g3
	goto E
d:
	d9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ea
	Fn804(m, b+1744, b+1328)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+1752))
	if A < 6 {
		goto j
	}
	g4 = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	if base.B2i32(A == 7)&base.B2i32(base.I32_trunc_sat_f64_u(g4) == 0) != 0 {
		goto j
	}
	if A|128 == 195 {
		goto j
	}
	ah = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ah
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ec
	ai = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ah
	Fn1765(m, b+1728, b+1312, b+1296)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
aV:
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aj
	ak = 4681581972605108224
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aj
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = eg
	Fn1710(m, b+1712, b+1280, b+1264)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+1720))
	if B < 6 {
		goto k
	}
	g5 = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	if base.B2i32(B == 7)&base.B2i32(base.I32_trunc_sat_f64_u(g5) == 0) != 0 {
		goto k
	}
	if B|128 == 195 {
		goto k
	}
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = al
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ei
	am = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = al
	Fn1765(m, b+1696, b+1248, b+1232)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
aW:
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = an
	el = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = em
	ao = 4680546782407557120
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = an
	Fn1710(m, b+1680, b+1216, b+1200)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	if en&4294967167 != 67 {
		goto aX
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = er
	Fn3780(m, b+1664, b+1152, b+1136)
	a = m.M
aY:
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ez
	goto p
F:
	if q == 0 {
		goto d
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = d8
	bv = Fn3680(m, b+1344)
	a = m.M
	if bv != 0 {
		goto p
	}
	goto d
j:
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ee
	goto aV
k:
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ek
	goto aW
aX:
	es = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ev
	Fn1593(m, b+3856, b+1184, b+1168)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ex
	goto aY
b:
	eE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = eF
	Fn804(m, b+1760, b+816)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+1768))
	if D < 6 {
		goto l
	}
	g7 = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	if base.B2i32(D == 7)&base.B2i32(base.I32_trunc_sat_f64_u(g7) == 0) != 0 {
		goto l
	}
	if D|128 == 195 {
		goto l
	}
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ap
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = eH
	aq = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ap
	Fn1765(m, b+1744, b+800, b+784)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
aZ:
	ar = 4681585271139991552
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ar
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = as
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = eL
	Fn1710(m, b+3856, b+768, b+752)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = at
	eM = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = eM
	E = base.I32_wrap_i64(at)
	if E < 6 {
		goto m
	}
	g8 = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	if base.B2i32(E == 7)&base.B2i32(base.I32_trunc_sat_f64_u(g8) == 0) != 0 {
		goto m
	}
	if E|128 == 195 {
		goto m
	}
	au = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = au
	av = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = av
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = av
	Fn1765(m, b+3856, b+736, b+720)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = eQ
a0:
	aw = 4680546782407557120
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = aw
	ax = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ax
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ax
	Fn1710(m, b+3856, b+704, b+688)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = I
	eV = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = eV
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	if ay&4294967167 != 67 {
		goto a1
	}
	if I&4294967167 != 67 {
		goto n
	}
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = eZ
	Fn3780(m, b+3856, b+640, b+624)
	a = m.M
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = e1
y:
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = e8
	s = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = s
	Q = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	if s&-129 != 67 {
		f = Q
		e = s
		goto h
	}
	g = base.I32_trunc_sat_f64_u(Q)
	bJ = *(*int32)(unsafe.Add(a, _consts[9]))
	if bJ != g {
		goto a2
	}
	bK = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = bK
a2:
	bL = *(*int32)(unsafe.Add(a, _consts[11]))
	if bL != g {
		goto a3
	}
	bM = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = bM
a3:
	bN = *(*int32)(unsafe.Add(a, _consts[13]))
	if bN != g {
		goto a4
	}
	bO = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = bO
a4:
	bP = *(*int32)(unsafe.Add(a, _consts[15]))
	if bP != g {
		goto a5
	}
	bQ = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = bQ
a5:
	bR = *(*int32)(unsafe.Add(a, _consts[17]))
	if bR != g {
		goto a6
	}
	bS = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = bS
a6:
	bT = *(*int32)(unsafe.Add(a, _consts[19]))
	if bT != g {
		goto a7
	}
	bU = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = bU
a7:
	bV = *(*int32)(unsafe.Add(a, _consts[21]))
	if bV != g {
		goto a8
	}
	bW = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = bW
a8:
	bX = *(*int32)(unsafe.Add(a, _consts[23]))
	if bX != g {
		goto a9
	}
	bY = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = bY
a9:
	f = Q
	e = s
	goto h
H:
	if uint32(C&-5) < 3 {
		goto b
	}
	if C&-129 != 67 {
		goto I
	}
	goto b
l:
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = eJ
	goto aZ
m:
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = eS
	goto a0
n:
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = e5
	Fn1593(m, b+3856, b+672, b+656)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = e7
	goto y
a1:
	if ay != 1 {
		goto n
	}
	if I != 1 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 1
	g9 = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	ha = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_add(g9, ha)
	goto y
J:
	a7 = float64(1)
	goto K
q:
	hb = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	f = hb
	e = fh
	goto h
M:
	if J == 0 {
		goto r
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fg
	b1 = Fn3680(m, b+1056)
	a = m.M
	if b1 == 0 {
		goto r
	}
	goto q
e:
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = fp
	goto N
f:
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = fw
	goto O
g:
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fG
	Fn1593(m, b+3856, b+880, b+864)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto Q
P:
	if aO != 1 {
		goto g
	}
	if aN != 1 {
		goto g
	}
	aP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = aP
	he = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	hf = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	ba = base.F64_add(he, hf)
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = ba
	y = ba
	u = aP
	goto s
Z:
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = e
	if 1 < uint64(e+-1) {
		goto ba
	}
	bb = float64(0)
	if base.F64_gt(f, bb)|base.F64_lt(f, bb) == 1 {
		goto aj
	}
	goto i
ba:
	if e == 0 {
		goto i
	}
	goto ai
ar:
	bc = base.F64_convert_i32_u(base.B2i32(2 < uint32(p&-5)) & base.B2i32(p&-129 != 67))
	goto as
aB:
	if N&4294967167 != 67 {
		w = 0
		z = bd
		goto w
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f5
	R = Fn3786(m, b+400, 97920, 15)
	a = m.M
	if R != 0 {
		goto bb
	}
	be = float64(0)
bc:
	if R != 0 {
		goto bd
	}
	aW = 195
be:
	w = aW
	z = be
	goto w
bb:
	be = hh
	goto bc
bd:
	aW = N
	goto be
aR:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(af)
	goto aS
aT:
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a2
	*(*int64)(unsafe.Add(a, uint32(l0))) = a2
	goto aU
}
func Fn1259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bj, b, bk, bl, d, e, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA, T, v, bB, bC, bD, bE, bF, U, f, V, B int32
	var bG, bH, bI, bJ, bK, bL, bM, C, t, bN, W, g, X, D, bO, bP int32
	var bQ, bR, bS, bT, bU, bV, E, Y, h, Z, F, bW, bX, bY, bZ, b0 int32
	var b1, b2, b3, b4, b5, b6, b7, b8, w, aa, b9, ca, cb, cc, cd, ce int32
	var cf, cg, ch, ci, cj, ab, ac, G, x, ck, cl, cm, u, y, ad, cn int32
	var co, cp, ae, af, H, z, cq, cr, cs, ct, l, cu, ag, A, ah, cv int32
	var c, I, ai, n, aj, ak, al, o, am, an, ao, ap, aq, ar, cw, cx int64
	var as, cy, cz, at, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL int64
	var au, J, cM, cN, av, aw, p, ax, cO, cP, cQ, cR, cS, cT, cU, cV int64
	var cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, ay, c8, c9, az int64
	var aA, da, db, dc, dd, de, df, aB, dg, dh, di, dj, dk, dl, dm, dn int64
	var do, dp, K, dq, dr, ds, dt, du, i, dv, dw, dx, dy, dz, dA, dB int64
	var dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, aC, aD, dN, aE, dO int64
	var dP, dQ, dR, dS, aF, dT, j, dU, dV, dW, dX, dY, dZ, d0, d1, d2 int64
	var d3, d4, d5, d6, d7, d8, d9, aG, aH, ea, aI, eb, ec, ed, aJ, ee int64
	var ef, k, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et int64
	var eu, ev, aK, aL, ew, aM, ex, ey, ez, aN, eA, eB, eC, eD, aO, aP int64
	var aQ, aR, aS, aT, eE, eF, eG, eH, eI, eJ, L, eK, eL, eM, eN, eO int64
	var aU, aV, N, O, eP, eQ, eR, eS, P, eT, eU, eV, aW, eW, eX, eY int64
	var eZ, e0, e1, e2, e3, e4, e5, aX, e6, e7, aY, aZ, e8, e9, fa, fb int64
	var fc, fd, fe, ff, fg, fh, a0, fi, fj, fk, fl, fm, fn, fo, fp, fq int64
	var fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, a1, fD, fE, fF int64
	var fG, fH, fI, fJ, fK, fL int64
	var a2, fM, a3, a4, a5, a6, a7, a8, Q, fN, q, fO, fP, R, fQ, fR float64
	var r, fS, a9, ba, s, fT, bb, bc, S, bd, be, bf, fU, fV, bg, bh float64
	var fW, fX, bi float64
	_, _ = bB, bN
	bj = m.G0
	b = bj - 4112
	m.G0 = b
	if 33030144 <= uint32(b+2048) {
		goto v
	}
	bk = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bk-(b+2048)) < 131073 {
		goto v
	}
	Fn1427(m, b+2048)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
v:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = c
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	e = d + l1
	a2 = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[28])))
	I = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[29]))))
	if I != 7 {
		goto w
	}
	if base.I32_trunc_sat_f64_u(a2) != 0 {
		goto w
	}
	ai = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ai
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = n
	aj = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = n
	ak = 4679804062302994432
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = n
	Fn1512(m, l0, b+1376, b+1360, b+1344)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	al = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = al
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = o
	am = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = o
	an = 4679804062302994432
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = o
	Fn1512(m, b+2016, b+1328, b+1312, b+1296)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	fM = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	*(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[28]))) = fM
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[29]))) = uint8(ao)
	if uint32(base.I32_wrap_i64(ao)) < 3 {
		goto K
	}
	Fn3723(m, l1)
	a = m.M
K:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ap
	Fn1927(m, b+1728, b+1280)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	if 1 < uint64(ar+-1) {
		goto L
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	a4 = float64(0)
	if base.F64_gt(a3, a4)|base.F64_lt(a3, a4) == 1 {
		goto x
	}
y:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = c3
	Fn2127(m, b+4096, b+1152, b+1136, b+1120)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
d:
	c4 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c7
	Fn2483(m, b+1648, b+1104, b+1088)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	if 1 < uint64(ay+-1) {
		goto M
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	a8 = float64(0)
	if base.F64_gt(a7, a8)|base.F64_lt(a7, a8) != 1 {
		goto e
	}
f:
	m.G0 = b + 4112
	return
a:
	return
w:
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = I
	cI = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = cK
	Fn2481(m, b+4096, b+1520, b+1504)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cL
	au = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = au
	J = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = J
	if 1 < uint64(J+-1) {
		goto N
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(l0)))
	a6 = float64(0)
	if base.F64_gt(a5, a6)|base.F64_lt(a5, a6) != 1 {
		goto g
	}
	goto d
x:
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = as
	cy = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cz
	at = 4659096959817089024
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = as
	Fn1777(m, b+2000, b+1248, b+1232, 1512546099)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cH
	Fn2469(m, b+4096, b+1216, b+1200, b+1184, b+1168)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto d
L:
	if ar == 0 {
		goto y
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cx
	bo = Fn3680(m, b+1264)
	a = m.M
	if bo == 0 {
		goto y
	}
	goto x
g:
	av = 4679804062302994432
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = av
	aw = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aw
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = p
	ax = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = p
	Fn1512(m, b+4096, b+1472, b+1456, b+1440)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cV
	Fn2484(m, b+4096, b+1424, b+1408, b+1392)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = cX
	goto d
N:
	if J == 0 {
		goto g
	}
	cM = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = cN
	bs = Fn3680(m, b+1488)
	a = m.M
	if bs != 0 {
		goto d
	}
	goto g
e:
	Q = base.F64_convert_i32_u(l1)
	az = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = az
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = aA
	da = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = az
	Fn2484(m, b+4096, b+1056, b+1040, b+1024)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = df
	Fn3806(m, b+4096, b+1008, 170720, 1269584)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	fN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = fN
	aB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aB
	dg = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dk
	Fn2464(m, b+4096, b+992, b+976, b+960)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(l4))) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = 0
	T = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	v = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	bB = base.B2i32(v != 72)
	q = float64(0)
O:
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 1
	if v != 72 {
		goto P
	}
	fO = *(*float64)(unsafe.Add(a, uint32(l4)))
	bC = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(fO))))
	K = 1
	R = base.F64_convert_i32_u(bC)
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = R
	dq = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	if dq != 1 {
		goto z
	}
	if K != 1 {
		goto z
	}
	fQ = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	if base.F64_lt(fQ, R) == 0 {
		goto f
	}
R:
	if v != 72 {
		goto S
	}
	if base.F64_gt(q, float64(-1)) == 0 {
		goto A
	}
	if base.F64_lt(q, float64(4.294967296e+09)) == 0 {
		goto A
	}
	f = base.I32_trunc_sat_f64_u(q)
T:
	if 2147483646 < uint32(f) {
		goto B
	}
	if base.F64_ne(q, base.F64_convert_i32_u(f)) != 0 {
		goto B
	}
	fR = *(*float64)(unsafe.Add(a, uint32(l4)))
	V = base.I32_trunc_sat_f64_u(fR)
	B = d + V
	bG = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(bG) <= uint32(f) {
		goto h
	}
	bH = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(bH) <= uint32(f) {
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, uint32(B)+4))
	i = *(*int64)(unsafe.Add(a, uint32(d+bI+f<<3)))
	if i == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(i) {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
i:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aD
	dN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = dN
	if base.I32_wrap_i64(aD) != 0 {
		goto V
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(V)
	aE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aE
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dO
	Fn2157(m, b+4096, b+800, f)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = dQ
V:
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = dS
j:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 37
	dT = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = dT
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1312)))
	r = *(*float64)(unsafe.Add(a, uint32(e)+1304))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = base.I64_extend_i32_u(C) & 255
	t = base.I32_wrap_i64(aF)
	bN = base.B2i32(t != 72)
	if t != 72 {
		goto W
	}
	if C&255 != 1 {
		goto k
	}
	if base.F64_gt(r, float64(-1)) == 0 {
		goto C
	}
	if base.F64_lt(r, float64(4.294967296e+09)) == 0 {
		goto C
	}
	g = base.I32_trunc_sat_f64_u(r)
X:
	if 2147483646 < uint32(g) {
		goto D
	}
	if base.F64_ne(r, base.F64_convert_i32_u(g)) != 0 {
		goto D
	}
	fS = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	X = base.I32_trunc_sat_f64_u(fS)
	D = d + X
	bO = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(bO) <= uint32(g) {
		goto l
	}
	bP = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(bP) <= uint32(g) {
		goto l
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	j = *(*int64)(unsafe.Add(a, uint32(d+bQ+g<<3)))
	if j == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(j) {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = j
m:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aH
	ea = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ea
	if base.I32_wrap_i64(aH) != 0 {
		goto Z
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_u(X)
	aI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aI
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eb
	Fn2157(m, b+1952, b+688, g)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
Z:
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ed
n:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	if 1 < uint64(aJ+-1) {
		goto aa
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	ba = float64(0)
	if base.F64_gt(a9, ba)|base.F64_lt(a9, ba) != 1 {
		goto o
	}
b:
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = fL
	fX = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	bi = base.F64_add(fX, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = bi
	q = bi
	goto O
M:
	if ay == 0 {
		goto e
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c9
	bx = Fn3680(m, b+1072)
	a = m.M
	if bx != 0 {
		goto f
	}
	goto e
P:
	dn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = do
	Fn2465(m, b+4096, b+944)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	fP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	K = dp
	R = fP
	goto Q
z:
	dr = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = du
	bE = Fn3800(m, b+928, b+912)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE != -1 {
		goto f
	}
	goto R
h:
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = aC
	goto i
S:
	if v&-129 != 67 {
		goto ab
	}
	dB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dE
	Fn1679(m, b+4096, b+864, b+848)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = dG
	goto j
A:
	if base.F64_gt(q, float64(0)) != 0 {
		goto ac
	}
	U = 0
ad:
	f = U
	goto T
ac:
	U = -1
	goto ad
B:
	dv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dy
	Fn2471(m, b+4096, b+832, b+816)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = dA
	goto j
U:
	if i&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto i
ab:
	dH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dK
	Fn2471(m, b+4096, b+896, b+880)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = dM
	goto j
l:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = aG
	goto m
k:
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d7
	Fn2471(m, b+4096, b+752, b+736)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = d9
	goto n
W:
	if t&-129 != 67 {
		goto k
	}
	if C&255 != 1 {
		goto k
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d1
	Fn1679(m, b+4096, b+784, b+768)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = d3
	goto n
C:
	if base.F64_gt(r, float64(0)) != 0 {
		goto ae
	}
	W = 0
af:
	g = W
	goto X
ae:
	W = -1
	goto af
D:
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dX
	Fn2471(m, b+1968, b+720, b+704)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto n
Y:
	if j&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto m
o:
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = Q
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1216)))
	s = *(*float64)(unsafe.Add(a, uint32(e)+1208))
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = base.I64_extend_i32_u(E) & 255
	if t != 72 {
		goto ag
	}
	if E&255 != 1 {
		goto p
	}
	if base.F64_gt(s, float64(-1)) == 0 {
		goto E
	}
	if base.F64_lt(s, float64(4.294967296e+09)) == 0 {
		goto E
	}
	h = base.I32_trunc_sat_f64_u(s)
ah:
	if 2147483646 < uint32(h) {
		goto F
	}
	if base.F64_ne(s, base.F64_convert_i32_u(h)) != 0 {
		goto F
	}
	fT = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	Z = base.I32_trunc_sat_f64_u(fT)
	F = d + Z
	bW = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(bW) <= uint32(h) {
		goto q
	}
	bX = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(bX) <= uint32(h) {
		goto q
	}
	bY = *(*int32)(unsafe.Add(a, uint32(F)+4))
	k = *(*int64)(unsafe.Add(a, uint32(d+bY+h<<3)))
	if k == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(k) {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = k
r:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aL
	ew = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ew
	if base.I32_wrap_i64(aL) != 0 {
		goto aj
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_u(Z)
	aM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aM
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ex
	Fn2157(m, b+1904, b+560, h)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
aj:
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ez
s:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	if 1 < uint64(aN+-1) {
		goto ak
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	bc = float64(0)
	if base.F64_gt(bb, bc)|base.F64_lt(bb, bc) != 1 {
		goto t
	}
	goto b
aa:
	if aJ == 0 {
		goto o
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ef
	bV = Fn3680(m, b+672)
	a = m.M
	if bV != 0 {
		goto b
	}
	goto o
q:
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = aK
	goto r
p:
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = et
	Fn2471(m, b+4096, b+624, b+608)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ev
	goto s
ag:
	if t&-129 != 67 {
		goto p
	}
	if E&255 != 1 {
		goto p
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = en
	Fn1679(m, b+4096, b+656, b+640)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ep
	goto s
E:
	if base.F64_gt(s, float64(0)) != 0 {
		goto al
	}
	Y = 0
am:
	h = Y
	goto ah
al:
	Y = -1
	goto am
F:
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ej
	Fn2471(m, b+1920, b+592, b+576)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto s
ai:
	if k&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto r
t:
	eC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eD
	b4 = Fn3786(m, b+528, 149848, 4)
	a = m.M
	if b4 == 0 {
		goto an
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aO
	Fn3806(m, b+1936, b+512, 157944, 1269656)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	aQ = 4683094900604928000
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = aQ
	aR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aS
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eF
	Fn2464(m, b+1568, b+496, b+480, b+464)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eH
	b7 = Fn3786(m, b+448, 162120, 10)
	a = m.M
	if b7 != 0 {
		goto b
	}
an:
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eJ
	Fn3806(m, b+4096, b+432, 170744, 1269728)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = L
	eK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = eK
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 37
	S = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[33])))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[34]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = base.I64_extend_i32_u(w)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = S
	bd = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	if L != 1 {
		goto ao
	}
	if w != 1 {
		goto c
	}
	if base.F64_ne(bd, S) != 0 {
		goto c
	}
	goto b
ak:
	if aN == 0 {
		goto t
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eB
	b3 = Fn3680(m, b+544)
	a = m.M
	if b3 != 0 {
		goto b
	}
	goto t
c:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aU
	Fn3806(m, b+4096, b+384, 157944, 1269800)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = N
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = N
	eR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eS
	Fn2464(m, b+4096, b+368, b+352, b+336)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = P
	eT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = eT
	if 1 < uint64(P+-1) {
		goto ap
	}
	be = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	bf = float64(0)
	if base.F64_gt(be, bf)|base.F64_lt(be, bf) != 1 {
		goto u
	}
G:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = aW
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eX != 1 {
		goto H
	}
	if aW != 1 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 1
	fU = *(*float64)(unsafe.Add(a, uint32(l2)))
	fV = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = base.F64_add(fU, fV)
aq:
	e2 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e5
	Fn2481(m, b+1872, b+272, b+256)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	if 1 < uint64(aX+-1) {
		goto ar
	}
	bg = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	bh = float64(0)
	if base.F64_gt(bg, bh)|base.F64_lt(bg, bh) == 1 {
		goto I
	}
J:
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<1)+uint32(_consts[36]))))
	H = ae * 12
	z = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[37])))
	cq = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[38])))
	if uint32(cq) <= uint32(z) {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[37]))) = z + af
	cr = *(*int32)(unsafe.Add(a, _consts[39]))
	cs = 72
	*(*uint8)(unsafe.Add(a, uint32(cr+int32(uint32(z)>>4)))) = uint8(cs)
	l = z
at:
	cu = 0
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	A = ag + l
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = cu
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 4
	ah = l + 16
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	base.MemoryFill(m, ag+ah, int32(0), int32(32))
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fC
	Fn3768(m, l, 0, b+48)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+l))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_u(l)
	a1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = a1
	fD = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b))) = fH
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	Fn2484(m, b+4096, b+32, b+16, b)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	fI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = fJ
	goto b
ao:
	aa = base.I32_wrap_i64(L)
	if aa&-129 != 67 {
		goto au
	}
	if w&127 == 67 {
		goto av
	}
au:
	if aa != w {
		goto c
	}
	if base.I32_trunc_sat_f64_u(bd) != base.I32_trunc_sat_f64_u(S) {
		goto c
	}
	goto b
av:
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eO
	b9 = Fn3787(m, b+416, b+400)
	a = m.M
	if b9 != 0 {
		goto b
	}
	goto c
u:
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = 0
	goto G
ap:
	if P == 0 {
		goto u
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eV
	cc = Fn3680(m, b+320)
	a = m.M
	if cc != 0 {
		goto G
	}
	goto u
H:
	eY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e1
	Fn1974(m, b+1888, b+304, b+288)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto aq
I:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+1880))
	if cg != 72 {
		goto aw
	}
	fW = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	ch = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(fW))+12))
	if ch == 0 {
		goto ax
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aY
	Fn3806(m, b+1856, b+160, 88560, 1269872)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fd
	Fn2464(m, b+4096, b+144, b+128, b+112)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	fe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ff
ay:
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = fo
az:
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = fA
	goto b
ar:
	if aX == 0 {
		goto J
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e7
	cf = Fn3680(m, b+240)
	a = m.M
	if cf == 0 {
		goto J
	}
	goto I
aw:
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fq
	Fn3806(m, b+1840, b+224, 88560, 1682432)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fw
	Fn2464(m, b+4096, b+208, b+192, b+176)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	fx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = fy
	goto az
ax:
	ab = 72
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(T<<1)+uint32(_consts[36]))))
	G = T * 12
	x = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[37])))
	ck = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[38])))
	if uint32(ck) <= uint32(x) {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[37]))) = x + ac
	cl = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*uint8)(unsafe.Add(a, uint32(cl+int32(uint32(x)>>4)))) = uint8(ab)
	u = x
aB:
	y = d + u
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = u + 16
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = ad
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fh
	Fn3768(m, u, ad, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(u)
	a0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a0
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fk
	Fn1774(m, b+4096, b+80, b+64)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = fm
	goto ay
aA:
	cm = Fn3696(m, ac, ab)
	a = m.M
	u = cm
	goto aB
as:
	ct = Fn3696(m, af, 72)
	a = m.M
	l = ct
	goto at
}
func Fn1389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var bm, b, bn, bo, bp, bq, f, Z, aa, br, bs, bt, g, d, p, ab int32
	var k, ac, bu, ad, q, ae, l, af, bv, ag, ah, ai, bw, bx, by, bz int32
	var bA, bB, bC, bD, bE, bF, aj, bG, ak, al, bH, r, s, t, am, an int32
	var bI, bJ, bK, bL, bM, bN, bO, u, v, w, bP, bQ, bR, bS, x, ao int32
	var bT, y, z, A, bU, ap, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var aq, b5, ar, as, b6, B, C, D, b7, at, au, b8, b9, ca, cb, cc int32
	var cd, ce, av, cf, cg, E, F, G, ch, ci, cj, ck, cl, cm, cn, co int32
	var cp, cq, H, I, J, cr, cs, ct, cu, K, L, N, cv, aw, ax, cw int32
	var cx, cy, cz, cA, ay, az, cB, O, P, Q, cC, cD, cE, cF, cG, R int32
	var S, T int32
	var c, cH, cI, cJ, cK, cL, cM, aA, cN, cO, cP, cQ, cR, cS, cT, cU int64
	var n, aB, aC, cV, cW, cX, cY, aD, aE, cZ, c0, c1, c2, aF, c3, c4 int64
	var c5, c6, c7, c8, c9, da, db, dc, dd, h, de, df, dg, dh, di, dj int64
	var dk, dl, dm, dn, do, dp, aG, dq, dr, ds, dt, du, dv, dw, dx, aH int64
	var aI, o, dy, dz, dA, aJ, dB, dC, dD, dE, aK, dF, dG, aL, aM, dH int64
	var dI, aN, aO, dJ, dK, dL, dM, dN, dO, dP, dQ, aP, aQ, dR, dS, dT int64
	var dU, dV, dW, dX, dY, dZ, d0, aR, aS, d1, d2, d3, d4, d5, d6, d7 int64
	var d8, d9, ea, aT, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em int64
	var en, i, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, aU, eA int64
	var eB, eC, eD, eE, eF, eG, eH, eI, eJ, aV, aW, aX, aY, eK, eL, eM int64
	var eN, eO, eP, eQ, eR, eS, j, eT, eU, eV, eW, eX, eY, eZ, e0, e1 int64
	var e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh int64
	var fi, fj, aZ, fk, fl, fm, fn, fo, fp, fq, fr, a0, a1, fs, ft, fu int64
	var fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK int64
	var fL, fM, fN, fO, fP, fQ, fR, fS, fT, a2, a3, fU, fV, fW, fX, fY int64
	var fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, a4, gc, gd int64
	var ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, a5, a6, gr, gs int64
	var gt, gu, a7, a8, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG int64
	var gH, gI, gJ, gK, gL, gM int64
	var gN, U, gO, e, a9, V, ba, W, X, bb, bc, gP, gQ, gR, gS, bd float64
	var be, bf, bg, gT, gU, gV, bh, Y, gW, gX, gY, gZ, bi, bj, g0, g1 float64
	var g2, bk, bl, g3, g4, g5, g6, g7 float64
	bm = m.G0
	b = bm - 4336
	m.G0 = b
	if 33030144 <= uint32(b+2272) {
		goto n
	}
	bn = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bn-(b+2272)) < 131073 {
		goto n
	}
	Fn1427(m, b+2272)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
n:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = c
	bp = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if bp != 7 {
		goto z
	}
	gN = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(gN) == 0 {
		goto A
	}
z:
	cH = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = cI
	Fn3806(m, b+2224, b+1760, 87736, 1376576)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = cK
B:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = cM
	aA = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	f = base.I32_wrap_i64(aA)
	Z = f & -129
	if Z != 67 {
		goto C
	}
	cN = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = cO
	aa = 0
	br = Fn3786(m, b+1712, aa, aa)
	a = m.M
	if br != 0 {
		goto d
	}
D:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+2264))
	if cC != 7 {
		goto E
	}
	g5 = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	if base.I32_trunc_sat_f64_u(g5) == 0 {
		goto F
	}
E:
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = 0
G:
	cG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cG == 0 {
		goto H
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gI
	R = b + 16
	S = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if S < 6 {
		goto o
	}
	if S&2147483519 == 67 {
		goto o
	}
	g7 = *(*float64)(unsafe.Add(a, uint32(R)))
	if base.B2i32(S != 7)|base.B2i32(base.I32_trunc_sat_f64_u(g7) != 0) != 0 {
		T = R
		goto I
	}
o:
	T = b
I:
	gJ = *(*int64)(unsafe.Add(a, uint32(T)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gK
b:
	m.G0 = b + 4336
	return
a:
	return
A:
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = 0
	goto B
p:
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = U
	if base.F64_eq(U, float64(0)) != 0 {
		goto e
	}
	if aA&4294967295 != 7 {
		goto J
	}
	gO = *(*float64)(unsafe.Add(a, uint32(l7)))
	if base.I32_trunc_sat_f64_u(gO) == 0 {
		goto e
	}
J:
	cT = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cU
	Fn3806(m, b+4320, b+1696, 86176, 1377368)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = n
	aB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = aB
	e = base.F64_convert_i32_u(l2)
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = e
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	d = g + l2
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	a9 = base.F64_convert_i32_u(p)
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = a9
	aC = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = n
	ab = g + p
	V = *(*float64)(unsafe.Add(a, uint32(ab)+1672))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+1680)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = base.I64_extend_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = V
	ba = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	if n != 1 {
		goto K
	}
	if k != 1 {
		goto f
	}
	if base.F64_eq(ba, V) != 0 {
		goto g
	}
f:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	q = ad
	W = base.F64_convert_i32_u(ad)
L:
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = W
	aD = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aD
	ae = g + q
	X = *(*float64)(unsafe.Add(a, uint32(ae)+376))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+384)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = base.I64_extend_i32_u(l)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = X
	bb = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	if aE != 1 {
		goto M
	}
	if l != 1 {
		goto h
	}
	if base.F64_eq(bb, X) != 0 {
		goto i
	}
h:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	ah = ag
	bc = base.F64_convert_i32_u(ag)
N:
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 37
	ai = g + ah
	gP = *(*float64)(unsafe.Add(a, uint32(ai)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = gP
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(ai)+480)))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = aF
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aF
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = c5
	bw = Fn3804(m, b+1296, b+1280)
	a = m.M
	if bw == 0 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = e
	c6 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = c7
	Fn3806(m, b+2192, b+1264, 88368, 1380320)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = c9
	Fn1382(m, b+2256, by, b+1248)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = e
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	da = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = db
	Fn1286(m, b+4320, bA, b+1232)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(l7))) = dd
	bC = 0
	bD = *(*int32)(unsafe.Add(a, _consts[6]))
	bE = Fn3674(m, bC, 6)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, _consts[1]))
	aj = bE + bF
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(aj))) = bD + 554
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = h
	de = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dn
	Fn1389(m, b+4320, b+1216, l2, b+1200, b+1184, b+1168, b+1152, b+1136, b+1120)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(l5))) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = e
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	al = g + ak
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[42]))) = uint8(aG)
	gQ = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	*(*float64)(unsafe.Add(a, uint32(al)+uint32(_consts[43]))) = gQ
	if uint32(base.I32_wrap_i64(aG)) < 3 {
		goto P
	}
	Fn3723(m, ak)
	a = m.M
P:
	bH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bH == 0 {
		goto Q
	}
	dq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dt
	r = b + 1104
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if s < 6 {
		goto q
	}
	if s&2147483519 == 67 {
		goto q
	}
	gR = *(*float64)(unsafe.Add(a, uint32(r)))
	if base.B2i32(s != 7)|base.B2i32(base.I32_trunc_sat_f64_u(gR) != 0) != 0 {
		t = r
		goto R
	}
q:
	t = b + 1088
R:
	du = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dv
	goto b
S:
	cP = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = cQ
	Fn1896(m, b+2048, b+1744)
	a = m.M
	cR = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = cS
	bs = Fn3786(m, b+1728, 26712, 6)
	a = m.M
	U = base.F64_convert_i32_s(bs)
	goto p
d:
	U = base.F64_convert_i32_u(base.B2i32(2 < uint32(f&-5)) & base.B2i32(Z != 67))
	goto p
C:
	switch f + -1 {
	case 0, 3:
		goto D
	case 1, 2:
		goto d
	default:
	}
	if f == 33 {
		goto S
	}
	goto d
g:
	fS = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = fT
	Fn3806(m, b+2208, b+1648, 87736, 1377440)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	bk = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	bl = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	if a3 != 1 {
		goto T
	}
	if a2 != 1 {
		goto c
	}
	if base.F64_ne(bk, bl) != 0 {
		goto c
	}
r:
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = e
	fY = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fZ
	Fn3806(m, b+2144, b+1600, 88368, 1377512)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(d)))
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = f1
	Fn1382(m, b+2256, cy, b+1584)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = f9
	Fn1288(m, b+4320, l2, b+1568, b+1552, b+1536, b+1520)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	ga = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(l5))) = gb
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	az = g + ay
	g3 = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	*(*float64)(unsafe.Add(a, uint32(az)+uint32(_consts[43]))) = g3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[42]))) = uint8(a4)
	if uint32(base.I32_wrap_i64(a4)) < 3 {
		goto U
	}
	Fn3723(m, ay)
	a = m.M
U:
	gc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = gd
V:
	cB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cB == 0 {
		goto W
	}
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = gh
	O = b + 1504
	P = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if P < 6 {
		goto s
	}
	if P&2147483519 == 67 {
		goto s
	}
	g4 = *(*float64)(unsafe.Add(a, uint32(O)))
	if base.B2i32(P != 7)|base.B2i32(base.I32_trunc_sat_f64_u(g4) != 0) != 0 {
		Q = O
		goto X
	}
s:
	Q = b + 1488
X:
	gi = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gj
	goto b
i:
	fw = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fx
	Fn3806(m, b+2208, b+1440, 87736, 1379312)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fB
	cs = Fn3804(m, b+1424, b+1408)
	a = m.M
	if cs == 0 {
		goto Y
	}
	fC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fJ
	Fn886(m, b+2192, l2, b+1392, b+1376, b+1360, b+1344)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
Z:
	cu = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cu == 0 {
		goto aa
	}
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fN
	K = b + 1328
	L = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if L < 6 {
		goto t
	}
	if L&2147483519 == 67 {
		goto t
	}
	g2 = *(*float64)(unsafe.Add(a, uint32(K)))
	if base.B2i32(L != 7)|base.B2i32(base.I32_trunc_sat_f64_u(g2) != 0) != 0 {
		N = K
		goto ab
	}
t:
	N = b + 1312
ab:
	fO = *(*int64)(unsafe.Add(a, uint32(N)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fP
	goto b
e:
	if f != 33 {
		goto ac
	}
	ff = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fg
	Fn1896(m, b+1792, b+272)
	a = m.M
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fi
	cj = Fn3786(m, b+256, 26696, 8)
	a = m.M
	bj = base.F64_convert_i32_s(cj)
ad:
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = bj
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = fj
	aZ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = aZ
	g0 = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	if base.F64_eq(g0, float64(0)) != 0 {
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = base.F64_convert_i32_u(l2)
	ck = *(*int32)(unsafe.Add(a, _consts[1]))
	cl = *(*int32)(unsafe.Add(a, uint32(ck+l2)))
	fk = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fn
	Fn821(m, b+4320, cl, b+240, b+224)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
ae:
	if f != 5 {
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = base.F64_convert_i32_u(l2)
	cn = *(*int32)(unsafe.Add(a, _consts[1]))
	co = *(*int32)(unsafe.Add(a, uint32(cn+l2)))
	fo = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fr
	Fn822(m, b+4320, co, b+208, b+192)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
af:
	cq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cq == 0 {
		goto ag
	}
	a0 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = a0
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a0
	fs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ft
	H = b + 176
	I = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if I < 6 {
		goto u
	}
	if I&2147483519 == 67 {
		goto u
	}
	g1 = *(*float64)(unsafe.Add(a, uint32(H)))
	if base.B2i32(I != 7)|base.B2i32(base.I32_trunc_sat_f64_u(g1) != 0) != 0 {
		J = H
		goto ah
	}
u:
	J = b + 160
ah:
	fu = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fv
	goto b
K:
	ac = base.I32_wrap_i64(n)
	if ac&-129 != 67 {
		goto ai
	}
	if k&127 == 67 {
		goto aj
	}
ai:
	if ac != k {
		q = p
		W = a9
		goto L
	}
	if base.I32_trunc_sat_f64_u(ba) != base.I32_trunc_sat_f64_u(V) {
		goto f
	}
	goto g
aj:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = cY
	bu = Fn3787(m, b+1680, b+1664)
	a = m.M
	if bu != 0 {
		goto g
	}
	goto f
M:
	af = base.I32_wrap_i64(aE)
	if af&-129 != 67 {
		goto ak
	}
	if l&127 == 67 {
		goto al
	}
ak:
	if af != l {
		ah = q
		bc = W
		goto N
	}
	if base.I32_trunc_sat_f64_u(bb) != base.I32_trunc_sat_f64_u(X) {
		goto h
	}
	goto i
al:
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = c2
	bv = Fn3787(m, b+1472, b+1456)
	a = m.M
	if bv != 0 {
		goto i
	}
	goto h
O:
	aH = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = aH
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aH
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = base.F64_convert_i32_u(am)
	an = g + am
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(an)+16)))
	gS = *(*float64)(unsafe.Add(a, uint32(an)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = gS
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = o
	dy = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dA
	Fn2464(m, b+1984, b+1072, b+1056, b+1040)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	if 1 < uint64(aJ+-1) {
		goto am
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	be = float64(0)
	if base.F64_gt(bd, be)|base.F64_lt(bd, be) != 1 {
		goto j
	}
k:
	aL = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aL
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aL
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dI
	bN = Fn3804(m, b+976, b+960)
	a = m.M
	if bN != 0 {
		goto an
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bO == 0 {
		goto ao
	}
	aN = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aN
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aN
	dJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dK
	u = b + 800
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if v < 6 {
		goto v
	}
	if v&2147483519 == 67 {
		goto v
	}
	gT = *(*float64)(unsafe.Add(a, uint32(u)))
	if base.B2i32(v != 7)|base.B2i32(base.I32_trunc_sat_f64_u(gT) != 0) != 0 {
		w = u
		goto ap
	}
v:
	w = b + 784
ap:
	dL = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dM
	goto b
Q:
	dw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dx
	goto b
l:
	d9 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ea
	Fn3806(m, b+4320, b+768, 47120, 1380536)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = aT
	eb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = eb
	ap = base.I32_wrap_i64(aT)
	if ap != 33 {
		goto aq
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ed
	Fn1896(m, b+1888, b+752)
	a = m.M
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ef
	bV = Fn3786(m, b+736, 26696, 8)
	a = m.M
	Y = base.F64_convert_i32_s(bV)
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = Y
	if base.F64_eq(Y, float64(0)) != 0 {
		goto as
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = e
	eg = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eh
	Fn3806(m, b+2176, b+464, 88368, 1380608)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ej
	Fn1382(m, b+2256, bX, b+448)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	ek = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = el
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	em = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = en
	Fn1064(m, b+2096, bZ, b+432)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[6]))
	b3 = Fn3674(m, b1, 6)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, _consts[1]))
	aq = b3 + b4
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(aq))) = b2 + 554
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = i
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ex
	Fn1389(m, b+4320, b+416, l2, b+400, b+384, b+368, b+352, b+336, b+320)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(l5))) = ez
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	as = g + ar
	gW = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	*(*float64)(unsafe.Add(a, uint32(as)+uint32(_consts[43]))) = gW
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[42]))) = uint8(aU)
	if uint32(base.I32_wrap_i64(aU)) < 3 {
		goto at
	}
	Fn3723(m, ar)
	a = m.M
at:
	b6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b6 == 0 {
		goto au
	}
	eA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eD
	B = b + 304
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if C < 6 {
		goto w
	}
	if C&2147483519 == 67 {
		goto w
	}
	gX = *(*float64)(unsafe.Add(a, uint32(B)))
	if base.B2i32(C != 7)|base.B2i32(base.I32_trunc_sat_f64_u(gX) != 0) != 0 {
		D = B
		goto av
	}
w:
	D = b + 288
av:
	eE = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eF
	goto b
j:
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = e
	bK = *(*int32)(unsafe.Add(a, uint32(d)))
	dD = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dE
	Fn399(m, b+1952, bK, b+1008)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	if 1 < uint64(aK+-1) {
		goto aw
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	bg = float64(0)
	if base.F64_gt(bf, bg)|base.F64_lt(bf, bg) == 1 {
		goto k
	}
	goto l
am:
	if aJ == 0 {
		goto j
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dC
	bJ = Fn3680(m, b+1024)
	a = m.M
	if bJ != 0 {
		goto k
	}
	goto j
aw:
	if aK == 0 {
		goto l
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dG
	bM = Fn3680(m, b+992)
	a = m.M
	if bM == 0 {
		goto l
	}
	goto k
an:
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = e
	dN = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dO
	Fn3806(m, b+2144, b+944, 88368, 1380464)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dQ
	Fn1382(m, b+2256, bQ, b+928)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aP = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aP
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = aQ
	dR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aP
	Fn1387(m, b+4320, l2, b+912, b+896, b+880, b+864, b+848)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(l5))) = d0
	aR = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aR
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = aR
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_u(x)
	ao = g + x
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[42]))) = uint8(aS)
	gU = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	*(*float64)(unsafe.Add(a, uint32(ao)+uint32(_consts[43]))) = gU
	if uint32(base.I32_wrap_i64(aS)) < 3 {
		goto ax
	}
	Fn3723(m, x)
	a = m.M
ax:
	bT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bT == 0 {
		goto ay
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d4
	y = b + 832
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z < 6 {
		goto x
	}
	if z&2147483519 == 67 {
		goto x
	}
	gV = *(*float64)(unsafe.Add(a, uint32(y)))
	if base.B2i32(z != 7)|base.B2i32(base.I32_trunc_sat_f64_u(gV) != 0) != 0 {
		A = y
		goto az
	}
x:
	A = b + 816
az:
	d5 = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d6
	goto b
ao:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
ay:
	d7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d8
	goto b
aq:
	if ap == 6 {
		goto aA
	}
	bh = float64(0)
aB:
	Y = bh
	goto ar
aA:
	bh = float64(1)
	goto aB
as:
	eI = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = eJ
	Fn3806(m, b+4320, b+720, 86176, 1383128)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = aW
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = e
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = base.F64_convert_i32_u(at)
	aX = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = aX
	au = g + at
	gY = *(*float64)(unsafe.Add(a, uint32(au)+392))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = gY
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(au)+400)))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aY
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eK
	b8 = Fn3804(m, b+704, b+688)
	a = m.M
	if b8 == 0 {
		goto aC
	}
	eL = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = eO
	b9 = *(*int32)(unsafe.Add(a, uint32(d)))
	eP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eS
	Fn1381(m, b+2128, b9, b+672, b+656)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = 0
	cc = *(*int32)(unsafe.Add(a, _consts[6]))
	cd = Fn3674(m, cb, 6)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, _consts[1]))
	av = cd + ce
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(av))) = cc + 554
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = j
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e2
	Fn1389(m, b+2096, b+640, l2, b+624, b+608, b+592, b+576, b+560, b+544)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cg == 0 {
		goto aD
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e6
	E = b + 528
	F = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if F < 6 {
		goto y
	}
	if F&2147483519 == 67 {
		goto y
	}
	gZ = *(*float64)(unsafe.Add(a, uint32(E)))
	if base.B2i32(F != 7)|base.B2i32(base.I32_trunc_sat_f64_u(gZ) != 0) != 0 {
		G = E
		goto aE
	}
y:
	G = b + 512
aE:
	e7 = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e8
	goto b
au:
	eG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eH
	goto b
aC:
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = e
	ch = *(*int32)(unsafe.Add(a, uint32(d)))
	fb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fe
	Fn820(m, b+4320, ch, b+496, b+480)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto e
aD:
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fa
	goto b
ac:
	if f == 6 {
		goto aF
	}
	bi = float64(0)
aG:
	bj = bi
	goto ad
aF:
	bi = float64(1)
	goto aG
ag:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = 0
	goto Z
aa:
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fR
	goto b
c:
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = 0
	goto V
T:
	aw = base.I32_wrap_i64(a2)
	ax = base.I32_wrap_i64(a3)
	if ax&-129 != 67 {
		goto aH
	}
	if aw&-129 == 67 {
		goto aI
	}
aH:
	if ax != aw {
		goto c
	}
	if base.I32_trunc_sat_f64_u(bk) == base.I32_trunc_sat_f64_u(bl) {
		goto r
	}
	goto c
aI:
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = fX
	cw = Fn3787(m, b+1632, b+1616)
	a = m.M
	if cw == 0 {
		goto c
	}
	goto r
W:
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gl
	goto b
F:
	gm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = gq
	if uint32(f) < 6 {
		goto m
	}
	g6 = *(*float64)(unsafe.Add(a, uint32(l7)))
	if base.B2i32(f == 7)&base.B2i32(base.I32_trunc_sat_f64_u(g6) == 0) != 0 {
		goto m
	}
	if f|128 == 195 {
		goto m
	}
	a5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = a5
	a6 = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = a6
	gr = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gs
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a5
	Fn1765(m, b+2192, b+144, b+128)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
aJ:
	a7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = a7
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a7
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gw
	Fn1710(m, b+2176, b+112, b+96)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	gx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gE
	Fn1386(m, b+2240, l2, b+80, b+64, b+48, b+32)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto G
m:
	gt = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = gu
	goto aJ
H:
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gM
	goto b
}
func Fn1491(m *base.Module) {
	a := m.M
	var mg, mh, b, a2, er, es, et, mi, eu, ev, ew, cL, ag, cM, ex, ey int32
	var ez, eA, eB, cN, eC, eD, a3, mj, bq, eE, mk, eF, eG, eH, ah, cO int32
	var cP, eI, eJ, eK, eL, cQ, eM, eN, ai, ml, br, cR, eO, a4, bs, bt int32
	var a5, mm, eP, eQ, mn, eR, mo, cS, eS, mp, cT, bu, a6, eT, eU, a7 int32
	var eV, bv, cU, eW, eX, mq, eY, eZ, e0, mr, ms, mt, e1, bw, cV, e2 int32
	var mu, mv, e3, e4, e5, e6, e7, mw, mx, e8, my, aj, e9, mz, fa, fb int32
	var fc, fd, fe, mA, mB, ff, mC, ak, fg, fh, mD, mE, mF, fi, fj, cW int32
	var mG, fk, fl, fm, fn, fo, mH, mI, fp, mJ, al, fq, fr, mK, mL, mM int32
	var mN, fs, cX, ft, mO, fu, fv, fw, fx, fy, mP, mQ, fz, mR, am, fA int32
	var fB, mS, mT, cY, cZ, c0, mU, mV, mW, mX, mY, mZ, fC, fD, fE, fF int32
	var fG, m0, m1, fH, m2, an, fI, fJ, m3, fK, m4, fL, m5, fM, m6, m7 int32
	var m8, fN, m9, fO, fP, na, nb, nc, nd, fQ, ne, fR, nf, fS, ng, nh int32
	var ni, fT, nj, fU, fV, nk, nl, nm, nn, O, ao, c1, no, ap, fW, fX int32
	var c2, np, fY, fZ, f0, c3, f1, f, nq, nr, c4, c5, ns, nt, f2, f3 int32
	var f4, f5, nu, nv, f6, nw, aq, f7, f8, nx, f9, ny, ga, nz, gb, nA int32
	var nB, nC, gc, nD, gd, ge, nE, nF, nG, nH, gf, nI, gg, nJ, gh, nK int32
	var nL, nM, gi, nN, gj, gk, nO, nP, nQ, nR, nS, gl, bx, c6, gm, gn int32
	var nT, gp, gq, gr, nU, nV, c7, gs, by, c8, gt, gu, nW, gv, gw, gx int32
	var nX, nY, gy, c9, nZ, g, gz, n0, gA, gB, gC, gD, bz, bA, da, gE int32
	var gF, n1, gG, gH, n2, gI, gJ, db, bB, n3, gK, gL, gM, bC, ar, gN int32
	var gO, gP, n4, gQ, gR, n5, dc, gS, gT, gU, gV, n6, n7, gW, dd, de int32
	var gX, as, n8, gY, n9, oa, ob, gZ, oc, od, g0, oe, of, g1, bD, g2 int32
	var og, oh, df, g3, oi, bE, g4, dg, g5, at, dh, oj, au, g6, g7, di int32
	var ok, g8, g9, ha, dj, hb, i, av, dk, ol, aw, hc, hd, dl, om, he int32
	var hf, hg, dm, hh, s, hi, on, bF, hj, dn, bG, hk, oo, op, hl, hm int32
	var hn, ho, hp, oq, or, hq, hr, os, ax, hs, ht, bH, bI, a8, ay, hu int32
	var ot, hv, ou, ov, hw, hx, hy, hz, hA, ow, ox, hB, oy, oz, oA, oB int32
	var oC, do, oD, bJ, oE, hC, hD, hE, hF, hG, oF, oG, hH, oH, az, hI int32
	var w, hJ, oI, bK, oJ, hK, dp, dq, bL, hL, dr, a9, oK, oL, hM, oM int32
	var hN, hO, hP, hQ, hR, oN, oO, hS, oP, aA, hT, hU, oQ, ba, bb, hV int32
	var hW, hX, oR, hY, oS, hZ, oT, oU, oV, h0, oW, h1, h2, oX, oY, oZ int32
	var o0, h3, o1, h4, o2, h5, o3, o4, o5, h6, o6, h7, h8, o7, o8, o9 int32
	var pa, pb, pc, aB, ds, pd, aC, h9, ia, dt, pe, ib, ic, id, du, ie int32
	var bM, aD, dv, pf, aE, ig, ih, dw, pg, ii, ij, ik, dx, il, bN, bO int32
	var aF, dy, ph, aG, im, in, dz, pi, io, ip, iq, dA, ir, D, is, bP int32
	var P, bc, bQ, dB, aH, Q, R, S, aI, aJ, T, U, dC, dD, pj, pk int32
	var pl, pm, pn, po, pp, it, pq, iu, pr, iv, ps, pt, pu, iw, pv, ix int32
	var iy, pw, px, iz, iA, py, iB, pz, iC, pA, pB, pC, iD, pD, iE, iF int32
	var pE, bR, iG, dE, iH, iI, pF, dF, iJ, iK, pG, dG, iL, pH, pI, c int32
	var pJ, pK, pL, bS, iM, pM, pN, pO, pP, dH, pQ, V, aK, aL, aM, aN int32
	var aO, bd, be, iN, pR, bT, dI, bU, bV, bf, aP, aQ, bg, bh, aR, aS int32
	var pS, pT, iO, pU, iP, pV, iQ, pW, pX, pY, iR, pZ, iS, iT, p0, iU int32
	var iV, p1, dJ, iW, p2, iX, p3, dK, iY, p4, p5, d, p6, p7, p8, bW int32
	var iZ, p9, qa, qb, qc, dL, qd, qe, qf, bX, dM, bY, bZ, b0, b1, b2 int32
	var dN, dO, i0, dP, dQ, dR, aT, aU, qg, dS, x, bi, y, z, dT, bj int32
	var A, E, F, B, C, qh, qi, i1, i2, i3, i4, i5, i6, qj, qk, i7 int32
	var ql, i8, b3, qm, qn, qo, qp, qq, qr, qs, i9, qt, ja, qu, jb, qv int32
	var qw, qx, jc, qy, jd, je, qz, jf, qA, qB, qC, jg, dU, jh, qD, dV int32
	var ji, jj, qE, dW, jk, qF, qG, e, qH, qI, qJ, b4, jl, qK, qL, qM int32
	var qN, dX, W, X, aV, Y, Z, aW, aX, jm, qO, b5, bk, bl, jn, qP int32
	var jo, qQ, jp, qR, qS, qT, jq, qU, jr, js, qV, qW, jt, qX, ju, qY int32
	var jv, qZ, q0, q1, jw, q2, jx, jy, q3, q4, q5, q6, jz, q7, jA, q8 int32
	var jB, q9, ra, rb, jC, rc, jD, jE, rd, re, rf, rg, rh, ri, rj, rk int32
	var aY, dY, G, b6, b7, H, aa, ab, I, J, rl, rm, rn, jF, jG, jH int32
	var jI, jJ, ro, rp, jK, jL, rq, dZ, jM, rr, jN, b8, jO, rs, rt, ru int32
	var rv, d0, jP, rw, d1, jQ, jR, K, aZ, L, N, bm, bn, jS, rx, ry int32
	var rz, rA, rB, bo, bp, rC, d2, jT, b9, d3, jU, jV, rD, jW, jX, jY int32
	var rE, jZ, d4, j0, ca, d5, j1, j2, rF, j3, j4, j5, rG, cb, j6, cc int32
	var d6, j7, j8, rH, j9, ka, kb, rI, kc, cd, d7, kd, ke, rJ, kf, kg int32
	var kh, rK, ki, ce, d8, kj, kk, rL, kl, km, kn, rM, ko, cf, d9, kp int32
	var kq, rN, kr, ks, kt, rO, ku, cg, ea, kv, kw, rP, kx, ky, kz, rQ int32
	var kA, ch, eb, kB, kC, rR, kD, kE, kF, rS, kG, ci, ec, kH, kI, rT int32
	var kJ, kK, kL, rU, rV, ed, kM, cj, ee, kN, kO, rW, kP, kQ, kR, rX int32
	var kS, kT, ck, ef, kU, kV, rY, kW, kX, kY, rZ, kZ, cl, eg, k0, k1 int32
	var r0, k2, k3, k4, r1, k5, cm, eh, k6, k7, r2, k8, k9, la, r3, lb int32
	var cn, ei, lc, ld, r4, le, lf, lg, r5 int32
	var r6, co, r7, r8, r9, sa, sb, cp, sc, sd, se, sf, lh, li, j, sg int64
	var sh, si, lj, k, sj, sk, sl, lk, l, sm, sn, so, ll, n, sp, sq int64
	var sr, lm, o, ss, st, su, ln, lo, p, sv, sw, sx, lp, lq, lr, sy int64
	var sz, sA, ls, lt, lu, a0, sB, sC, a1, sD, sE, q, sF, sG, sH, lv int64
	var r, sI, sJ, sK, lw, lx, ly, lz, t, cq, sL, lA, sM, sN, sO, lB int64
	var sP, u, cr, sQ, lC, sR, sS, sT, lD, ac, sU, sV, ad, sW, lE, lF int64
	var v, cs, sX, lG, sY, sZ, s0, lH, ae, s1, s2, af, s3, lI, lJ, h int64
	var lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX int64
	var s4, ct, lY, s5, cu, lZ, s6, cv, l0, s7, cw, l1, s8, cx, l2, s9 float64
	var ta, tb, cy, l3, tc, td, te, cz, l4, l5, l6, cA, l7, cB, l8, cC float64
	var l9, tf, cD, ma, tg, th, ti, tj, tk, ej, tl, cE, ek, tm, el, tn float64
	var cF, em, cG, mb, to, mc, cH, en, tp, eo, tq, cI, ep, md, tr, ts float64
	var tt, cJ, me, tu, mf, cK, eq float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = mL, m4, m9, ne, nj, ny, nD, nI, nN, n0, n7, oR, oW, o1, o6, pq
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = pv, py, pD, pU, pZ, qd, qt, qy, qP, qU, qX, q2, q7, rc, rz
	mg = 0
	mh = m.G0
	b = mh - 752
	m.G0 = b
	a2 = *(*int32)(unsafe.Add(a, _consts[44]))
	if uint32(a2) < 2 {
		a3 = mg
		goto K
	}
	er = a2 + -1
	es = 3
	et = er & es
	mi = 0
	eu = *(*int32)(unsafe.Add(a, _consts[45]))
	if uint32(a2+-2) < uint32(es) {
		ey = mi
		ez = 1
		goto bc
	}
	ev = 0
	ew = ev
	cL = ev
	ag = eu + 32
bd:
	r6 = *(*int64)(unsafe.Add(a, uint32(ag+-24)))
	co = 0
	r7 = *(*int64)(unsafe.Add(a, uint32(ag+-16)))
	r8 = *(*int64)(unsafe.Add(a, uint32(ag+-8)))
	r9 = *(*int64)(unsafe.Add(a, uint32(ag)))
	cM = ew + base.B2i32(r6 != co) + base.B2i32(r7 != co) + base.B2i32(r8 != co) + base.B2i32(r9 != co)
	ex = cL + 4
	if er&-4 != ex {
		ew = cM
		cL = ex
		ag = ag + 32
		goto bd
	}
	if et == 0 {
		a3 = cM
		goto K
	}
	ey = cM
	ez = cL + 5
bc:
	eA = ey
	eB = et
	cN = eu + ez<<3
be:
	sa = *(*int64)(unsafe.Add(a, uint32(cN)))
	eC = eA + base.B2i32(sa != 0)
	eD = eB + -1
	if eD != 0 {
		eA = eC
		eB = eD
		cN = cN + 8
		goto be
	}
	a3 = eC
K:
	mj = 0
	bq = *(*int32)(unsafe.Add(a, _consts[46]))
	if bq == mj {
		ai = a3
		goto L
	}
	eE = bq & 3
	mk = 0
	eF = *(*int32)(unsafe.Add(a, _consts[47]))
	if uint32(bq) < 4 {
		eI = a3
		eJ = mk
		goto bf
	}
	eG = a3
	eH = 0
	ah = eF
bg:
	sb = *(*int64)(unsafe.Add(a, uint32(ah)))
	cp = 0
	sc = *(*int64)(unsafe.Add(a, uint32(ah+8)))
	sd = *(*int64)(unsafe.Add(a, uint32(ah+16)))
	se = *(*int64)(unsafe.Add(a, uint32(ah+24)))
	cO = eG + base.B2i32(sb != cp) + base.B2i32(sc != cp) + base.B2i32(sd != cp) + base.B2i32(se != cp)
	cP = eH + 4
	if bq&-4 != cP {
		eG = cO
		eH = cP
		ah = ah + 32
		goto bg
	}
	if eE == 0 {
		ai = cO
		goto L
	}
	eI = cO
	eJ = cP
bf:
	eK = eI
	eL = eE
	cQ = eF + eJ<<3
bh:
	sf = *(*int64)(unsafe.Add(a, uint32(cQ)))
	eM = eK + base.B2i32(sf != 0)
	eN = eL + -1
	if eN != 0 {
		eK = eM
		eL = eN
		cQ = cQ + 8
		goto bh
	}
	ai = eM
L:
	ml = 0
	br = *(*int32)(unsafe.Add(a, _consts[48]))
	base.MemoryCopy(m, b+224, int32(34237504), int32(512))
	if uint32(a2) < 2 {
		a7 = ml
		goto M
	}
	cR = 0
	eO = a2
	a4 = cR
	bs = cR
	bt = 1
	a5 = cR
bi:
	mm = *(*int32)(unsafe.Add(a, _consts[49]))
	eP = mm + bt
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(eP))))
	if eQ&6 != 2 {
		cT = eO
		bu = a4
		a6 = bs
		eT = a5
		goto bj
	}
	mn = eQ | 4
	*(*uint8)(unsafe.Add(a, uint32(eP))) = uint8(mn)
	if a4 != a5 {
		cS = bs
		eS = a5
		goto bk
	}
	eR = a5<<1 + 64
	mo = Fn1423(m, bs, eR<<2)
	a = m.M
	cS = mo
	eS = eR
bk:
	*(*int32)(unsafe.Add(a, uint32(cS+a4<<2))) = bt
	mp = *(*int32)(unsafe.Add(a, _consts[44]))
	cT = mp
	bu = a4 + 1
	a6 = cS
	eT = eS
bj:
	eU = bt + 1
	if uint32(eU) < uint32(cT) {
		eO = cT
		a4 = bu
		bs = a6
		bt = eU
		a5 = eT
		goto bi
	}
	if bu == 0 {
		a7 = a6
		goto M
	}
	lh = 3
	*(*int64)(unsafe.Add(a, _consts[50])) = lh
	*(*int64)(unsafe.Add(a, _consts[51])) = lh
	*(*float64)(unsafe.Add(a, _consts[52])) = base.F64_convert_i32_u(bu)
	*(*float64)(unsafe.Add(a, _consts[53])) = base.F64_convert_i32_u(a6)
	m.Host.Op(m, int32(13), int32(2))
	a = m.M
	a7 = a6
M:
	if a7 == 0 {
		goto N
	}
	li = *(*int64)(unsafe.Add(a, uint32(a7+-8)))
	eV = int32(1) << (uint(base.I32_wrap_i64(li)) % 32)
	bv = a7 - eV
	cU = int32(int64(base.I32_wrap_i64(int64(uint64(li)>>5))) + int64(eV))
	if 32768 < uint32(cU+4) {
		goto bl
	}
	eW = 32 - base.I32_clz(cU+3)
	eX = eW & 65535 << 2
	mq = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(bv+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(eW)&65535)%64))+-4))) = mq
	*(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[54]))) = bv
bm:
	ms = 0
	mt = *(*int32)(unsafe.Add(a, _consts[55]))
	if mt == ms {
		goto bn
	}
	e1 = 0
	bw = b + 224
bo:
	s4 = *(*float64)(unsafe.Add(a, uint32(bw+8)))
	cV = base.I32_trunc_sat_f64_u(s4)
	e2 = *(*int32)(unsafe.Add(a, uint32(bw)))
	switch e2 + -6 {
	case 0, 1, 4:
		goto bp
	case 2:
		goto O
	default:
	}
d:
	fh = e1 + 1
	mD = *(*int32)(unsafe.Add(a, _consts[55]))
	if uint32(fh) < uint32(mD) {
		e1 = fh
		bw = bw + 16
		goto bo
	}
bn:
	mE = 0
	mF = *(*int32)(unsafe.Add(a, _consts[56]))
	if mF == mE {
		goto bq
	}
	fi = 0
	fj = fi
	cW = fi
br:
	mG = *(*int32)(unsafe.Add(a, _consts[57]))
	l = *(*int64)(unsafe.Add(a, uint32(mG+cW)))
	if l == 0 {
		goto P
	}
	if 18444492273895866367 < uint64(l) {
		goto bs
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = l
Q:
	sm = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = sm
	sn = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = sn
	fl = b + 144
	cv = *(*float64)(unsafe.Add(a, uint32(fl)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+8))
	if fm != 4 {
		l0 = cv
		goto bt
	}
	if base.F64_lt(cv, float64(2.251799813685248e+15)) != 0 {
		goto R
	}
	l0 = base.F64_add(cv, float64(-2.251799813685248e+15))
bt:
	fn = 1
	fo = base.I32_trunc_sat_f64_s(l0)
	if fo < fn {
		goto R
	}
	mH = *(*int32)(unsafe.Add(a, _consts[58]))
	if uint32(fo) < uint32(mH) {
		fp = fn
		goto bu
	}
R:
	mI = Fn3733(m, cv, fm)
	a = m.M
	fp = mI
bu:
	if fp != 0 {
		goto P
	}
	mJ = m.G0
	al = mJ - 16
	m.G0 = al
	if uint64(l) < 18444492273895866368 {
		goto S
	}
	if l&4398046511104 == 0 {
		goto bv
	}
	Fn3675(m, al, l)
	a = m.M
	so = *(*int64)(unsafe.Add(a, uint32(al)+8))
	ll = so
bw:
	fq = base.I32_wrap_i64(ll)
	if uint32(fq) < 3 {
		goto S
	}
	s7 = *(*float64)(unsafe.Add(a, uint32(al)))
	Fn3706(m, s7, fq)
	a = m.M
S:
	m.G0 = al + 16
P:
	fr = fj + 1
	mK = *(*int32)(unsafe.Add(a, _consts[56]))
	if uint32(fr) < uint32(mK) {
		fj = fr
		cW = cW + 8
		goto br
	}
bq:
	mL = base.B2i32(uint32(br) <= uint32(ai))
	if uint32(br) <= uint32(ai) {
		goto T
	}
	mM = 0
	mN = *(*int32)(unsafe.Add(a, _consts[46]))
	if mN == mM {
		goto T
	}
	fs = 0
	cX = fs
	ft = fs
bx:
	mO = *(*int32)(unsafe.Add(a, _consts[47]))
	n = *(*int64)(unsafe.Add(a, uint32(mO+cX)))
	if n == 0 {
		goto U
	}
	if 18444492273895866367 < uint64(n) {
		goto by
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = n
V:
	sp = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = sp
	sq = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = sq
	fv = b + 128
	cw = *(*float64)(unsafe.Add(a, uint32(fv)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+8))
	if fw != 4 {
		l1 = cw
		goto bz
	}
	if base.F64_lt(cw, float64(2.251799813685248e+15)) != 0 {
		goto W
	}
	l1 = base.F64_add(cw, float64(-2.251799813685248e+15))
bz:
	fx = 1
	fy = base.I32_trunc_sat_f64_s(l1)
	if fy < fx {
		goto W
	}
	mP = *(*int32)(unsafe.Add(a, _consts[58]))
	if uint32(fy) < uint32(mP) {
		fz = fx
		goto bA
	}
W:
	mQ = Fn3733(m, cw, fw)
	a = m.M
	fz = mQ
bA:
	if fz != 0 {
		goto U
	}
	mR = m.G0
	am = mR - 16
	m.G0 = am
	if uint64(n) < 18444492273895866368 {
		goto X
	}
	if n&4398046511104 == 0 {
		goto bB
	}
	Fn3675(m, am, n)
	a = m.M
	sr = *(*int64)(unsafe.Add(a, uint32(am)+8))
	lm = sr
bC:
	fA = base.I32_wrap_i64(lm)
	if uint32(fA) < 3 {
		goto X
	}
	s8 = *(*float64)(unsafe.Add(a, uint32(am)))
	Fn3706(m, s8, fA)
	a = m.M
X:
	m.G0 = am + 16
U:
	fB = ft + 1
	mS = *(*int32)(unsafe.Add(a, _consts[46]))
	if uint32(fB) < uint32(mS) {
		cX = cX + 8
		ft = fB
		goto bx
	}
T:
	mT = *(*int32)(unsafe.Add(a, _consts[44]))
	if uint32(mT) < 2 {
		goto l
	}
	cY = 1
	cZ = 4
	c0 = 8
bD:
	if uint32(br) <= uint32(ai) {
		goto e
	}
	mU = *(*int32)(unsafe.Add(a, _consts[49]))
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(mU+cY))))
	if mV != 0 {
		goto bE
	}
	mW = 0
	mX = *(*int32)(unsafe.Add(a, _consts[59]))
	mY = *(*int32)(unsafe.Add(a, uint32(mX+cZ)))
	if mY == mW {
		goto e
	}
bE:
	mZ = *(*int32)(unsafe.Add(a, _consts[45]))
	o = *(*int64)(unsafe.Add(a, uint32(mZ+c0)))
	if o == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(o) {
		goto bF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = o
Y:
	ss = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ss
	st = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = st
	fD = b + 112
	cx = *(*float64)(unsafe.Add(a, uint32(fD)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+8))
	if fE != 4 {
		l2 = cx
		goto bG
	}
	if base.F64_lt(cx, float64(2.251799813685248e+15)) != 0 {
		goto Z
	}
	l2 = base.F64_add(cx, float64(-2.251799813685248e+15))
bG:
	fF = 1
	fG = base.I32_trunc_sat_f64_s(l2)
	if fG < fF {
		goto Z
	}
	m0 = *(*int32)(unsafe.Add(a, _consts[58]))
	if uint32(fG) < uint32(m0) {
		fH = fF
		goto bH
	}
Z:
	m1 = Fn3733(m, cx, fE)
	a = m.M
	fH = m1
bH:
	if fH != 0 {
		goto e
	}
	m2 = m.G0
	an = m2 - 16
	m.G0 = an
	if uint64(o) < 18444492273895866368 {
		goto aa
	}
	if o&4398046511104 == 0 {
		goto bI
	}
	Fn3675(m, an, o)
	a = m.M
	su = *(*int64)(unsafe.Add(a, uint32(an)+8))
	ln = su
bJ:
	fI = base.I32_wrap_i64(ln)
	if uint32(fI) < 3 {
		goto aa
	}
	s9 = *(*float64)(unsafe.Add(a, uint32(an)))
	Fn3706(m, s9, fI)
	a = m.M
aa:
	m.G0 = an + 16
e:
	fJ = cY + 1
	m3 = *(*int32)(unsafe.Add(a, _consts[44]))
	if uint32(fJ) < uint32(m3) {
		cY = fJ
		cZ = cZ + 4
		c0 = c0 + 8
		goto bD
	}
l:
	fK = *(*int32)(unsafe.Add(a, _consts[60]))
	if fK < 1 {
		goto bK
	}
	m4 = 0
	fL = fK + -1
	*(*int32)(unsafe.Add(a, _consts[60])) = fL
	m5 = *(*int32)(unsafe.Add(a, _consts[61]))
	fM = m5 + fL<<3
	m6 = *(*int32)(unsafe.Add(a, uint32(fM)))
	m7 = *(*int32)(unsafe.Add(a, uint32(fM)+4))
	Fn3708(m, m6, m7)
	a = m.M
	goto l
N:
	goto bm
bl:
	eY = 16
	eZ = 32 - base.I32_clz(int32(uint32(cU+65543)>>(uint(eY)%32))+-1)
	e0 = eZ & 65535 << 2
	mr = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(bv+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(eZ)&65535)%64))<<(uint(eY)%32)+-4))) = mr
	*(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[62]))) = bv
	goto N
O:
	mz = *(*int32)(unsafe.Add(a, _consts[47]))
	k = *(*int64)(unsafe.Add(a, uint32(mz+cV<<3)))
	if k == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(k) {
		goto bL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = k
ab:
	sj = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = sj
	sk = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = sk
	fb = b + 160
	cu = *(*float64)(unsafe.Add(a, uint32(fb)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+8))
	if fc != 4 {
		lZ = cu
		goto bM
	}
	if base.F64_lt(cu, float64(2.251799813685248e+15)) != 0 {
		goto ac
	}
	lZ = base.F64_add(cu, float64(-2.251799813685248e+15))
bM:
	fd = 1
	fe = base.I32_trunc_sat_f64_s(lZ)
	if fe < fd {
		goto ac
	}
	mA = *(*int32)(unsafe.Add(a, _consts[58]))
	if uint32(fe) < uint32(mA) {
		ff = fd
		goto bN
	}
ac:
	mB = Fn3733(m, cu, fc)
	a = m.M
	ff = mB
bN:
	if ff != 0 {
		goto d
	}
	mC = m.G0
	ak = mC - 16
	m.G0 = ak
	if uint64(k) < 18444492273895866368 {
		goto ad
	}
	if k&4398046511104 == 0 {
		goto bO
	}
	Fn3675(m, ak, k)
	a = m.M
	sl = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	lk = sl
bP:
	fg = base.I32_wrap_i64(lk)
	if uint32(fg) < 3 {
		goto ad
	}
	s6 = *(*float64)(unsafe.Add(a, uint32(ak)))
	Fn3706(m, s6, fg)
	a = m.M
ad:
	m.G0 = ak + 16
	goto d
bp:
	mu = *(*int32)(unsafe.Add(a, _consts[44]))
	if uint32(mu) <= uint32(cV) {
		goto m
	}
	mv = *(*int32)(unsafe.Add(a, _consts[45]))
	j = *(*int64)(unsafe.Add(a, uint32(mv+cV<<3)))
	if j == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(j) {
		goto bQ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = j
ae:
	sg = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = sg
	sh = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = sh
	e4 = b + 176
	ct = *(*float64)(unsafe.Add(a, uint32(e4)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+8))
	if e5 != 4 {
		lY = ct
		goto bR
	}
	if base.F64_lt(ct, float64(2.251799813685248e+15)) != 0 {
		goto af
	}
	lY = base.F64_add(ct, float64(-2.251799813685248e+15))
bR:
	e6 = 1
	e7 = base.I32_trunc_sat_f64_s(lY)
	if e7 < e6 {
		goto af
	}
	mw = *(*int32)(unsafe.Add(a, _consts[58]))
	if uint32(e7) < uint32(mw) {
		e8 = e6
		goto bS
	}
af:
	mx = Fn3733(m, ct, e5)
	a = m.M
	e8 = mx
bS:
	if e8 != 0 {
		goto m
	}
	my = m.G0
	aj = my - 16
	m.G0 = aj
	if uint64(j) < 18444492273895866368 {
		goto ag
	}
	if j&4398046511104 == 0 {
		goto bT
	}
	Fn3675(m, aj, j)
	a = m.M
	si = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	lj = si
bU:
	e9 = base.I32_wrap_i64(lj)
	if uint32(e9) < 3 {
		goto ag
	}
	s5 = *(*float64)(unsafe.Add(a, uint32(aj)))
	Fn3706(m, s5, e9)
	a = m.M
ag:
	m.G0 = aj + 16
m:
	if e2 != 8 {
		goto d
	}
	goto O
bQ:
	if j&4398046511104 != 0 {
		e3 = b + 736
		*(*int64)(unsafe.Add(a, uint32(e3)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(e3))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto ae
bT:
	*(*float64)(unsafe.Add(a, uint32(aj))) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	lj = int64(uint64(j)>>43) & 255
	goto bU
bL:
	if k&4398046511104 != 0 {
		fa = b + 736
		*(*int64)(unsafe.Add(a, uint32(fa)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(fa))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto ab
bO:
	*(*float64)(unsafe.Add(a, uint32(ak))) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	lk = int64(uint64(k)>>43) & 255
	goto bP
bs:
	if l&4398046511104 != 0 {
		fk = b + 736
		*(*int64)(unsafe.Add(a, uint32(fk)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(fk))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto Q
bv:
	*(*float64)(unsafe.Add(a, uint32(al))) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	ll = int64(uint64(l)>>43) & 255
	goto bw
by:
	if n&4398046511104 != 0 {
		fu = b + 736
		*(*int64)(unsafe.Add(a, uint32(fu)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(fu))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto V
bB:
	*(*float64)(unsafe.Add(a, uint32(am))) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	lm = int64(uint64(n)>>43) & 255
	goto bC
bF:
	if o&4398046511104 != 0 {
		fC = b + 736
		*(*int64)(unsafe.Add(a, uint32(fC)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(fC))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto Y
bI:
	*(*float64)(unsafe.Add(a, uint32(an))) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	ln = int64(uint64(o)>>43) & 255
	goto bJ
bV:
	nb = Fn3754(m)
	a = m.M
	nc = *(*int32)(unsafe.Add(a, _consts[63]))
	nd = Fn3747(m, nc)
	a = m.M
	if nb|nd == 0 {
		goto ah
	}
n:
	fQ = *(*int32)(unsafe.Add(a, _consts[60]))
	if fQ < 1 {
		goto bW
	}
	ne = 0
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, _consts[60])) = fR
	nf = *(*int32)(unsafe.Add(a, _consts[61]))
	fS = nf + fR<<3
	ng = *(*int32)(unsafe.Add(a, uint32(fS)))
	nh = *(*int32)(unsafe.Add(a, uint32(fS)+4))
	Fn3708(m, ng, nh)
	a = m.M
	goto n
bK:
	m8 = 0
	fN = *(*int32)(unsafe.Add(a, _consts[64]))
	if fN == m8 {
		goto bV
	}
	m9 = 0
	*(*int32)(unsafe.Add(a, _consts[64])) = fN + -1
	fO = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = (fO + 1) & 15
	fP = fO << 4
	ta = *(*float64)(unsafe.Add(a, uint32(fP)+uint32(_consts[66])))
	na = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[67])))
	Fn3709(m, ta, na)
	a = m.M
	goto l
ah:
	O = *(*int32)(unsafe.Add(a, _consts[44]))
	lo = base.I64_extend_i32_u(O) * base.I64_extend_i32_u(int32(1))
	if base.I32_wrap_i64(int64(uint64(lo)>>32)) != 0 {
		goto bX
	}
	ao = base.I32_wrap_i64(lo)
	c1 = Fn1421(m, ao+16, 4)
	a = m.M
	if c1 != 0 {
		goto bY
	}
bX:
	no = 0
	*(*int32)(unsafe.Add(a, _consts[68])) = 48
	f = no
o:
	if uint32(br) <= uint32(ai) {
		goto bZ
	}
	nq = Fn1492(m, f)
	a = m.M
	if nq == 0 {
		goto ai
	}
b0:
	nr = *(*int32)(unsafe.Add(a, _consts[44]))
	if uint32(nr) < 2 {
		goto p
	}
	c4 = 1
	c5 = 8
b1:
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(f+c4))))
	if ns == 0 {
		goto q
	}
	nt = *(*int32)(unsafe.Add(a, _consts[45]))
	p = *(*int64)(unsafe.Add(a, uint32(nt+c5)))
	if p == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(p) {
		goto b2
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = p
aj:
	sv = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = sv
	sw = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b))) = sw
	cy = *(*float64)(unsafe.Add(a, uint32(b)))
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f3 != 4 {
		l3 = cy
		goto b3
	}
	if base.F64_lt(cy, float64(2.251799813685248e+15)) != 0 {
		goto ak
	}
	l3 = base.F64_add(cy, float64(-2.251799813685248e+15))
b3:
	f4 = 1
	f5 = base.I32_trunc_sat_f64_s(l3)
	if f5 < f4 {
		goto ak
	}
	nu = *(*int32)(unsafe.Add(a, _consts[58]))
	if uint32(f5) < uint32(nu) {
		f6 = f4
		goto b4
	}
ak:
	nv = Fn3733(m, cy, f3)
	a = m.M
	f6 = nv
b4:
	if f6 != 0 {
		goto q
	}
	nw = m.G0
	aq = nw - 16
	m.G0 = aq
	if uint64(p) < 18444492273895866368 {
		goto al
	}
	if p&4398046511104 == 0 {
		goto b5
	}
	Fn3675(m, aq, p)
	a = m.M
	sx = *(*int64)(unsafe.Add(a, uint32(aq)+8))
	lp = sx
b6:
	f7 = base.I32_wrap_i64(lp)
	if uint32(f7) < 3 {
		goto al
	}
	tc = *(*float64)(unsafe.Add(a, uint32(aq)))
	Fn3706(m, tc, f7)
	a = m.M
al:
	m.G0 = aq + 16
q:
	f8 = c4 + 1
	nx = *(*int32)(unsafe.Add(a, _consts[44]))
	if uint32(f8) < uint32(nx) {
		c4 = f8
		c5 = c5 + 8
		goto b1
	}
p:
	f9 = *(*int32)(unsafe.Add(a, _consts[60]))
	if f9 < 1 {
		goto b7
	}
	ny = 0
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, _consts[60])) = ga
	nz = *(*int32)(unsafe.Add(a, _consts[61]))
	gb = nz + ga<<3
	nA = *(*int32)(unsafe.Add(a, uint32(gb)))
	nB = *(*int32)(unsafe.Add(a, uint32(gb)+4))
	Fn3708(m, nA, nB)
	a = m.M
	goto p
b8:
	nl = Fn3754(m)
	a = m.M
	nm = *(*int32)(unsafe.Add(a, _consts[63]))
	nn = Fn3747(m, nm)
	a = m.M
	if nl|nn != 0 {
		goto n
	}
	goto ah
bW:
	ni = 0
	fT = *(*int32)(unsafe.Add(a, _consts[64]))
	if fT == ni {
		goto b8
	}
	nj = 0
	*(*int32)(unsafe.Add(a, _consts[64])) = fT + -1
	fU = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = (fU + 1) & 15
	fV = fU << 4
	tb = *(*float64)(unsafe.Add(a, uint32(fV)+uint32(_consts[66])))
	nk = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[67])))
	Fn3709(m, tb, nk)
	a = m.M
	goto n
bY:
	*(*int64)(unsafe.Add(a, uint32(c1)+8)) = base.I64_extend_i32_u(ao)<<5 | 4
	ap = c1 + 16
	if ao == 0 {
		f = ap
		goto o
	}
	fW = ao & 7
	if fW == 0 {
		f0 = ap
		goto b9
	}
	fX = fW
	c2 = ap
ca:
	np = 0
	*(*uint8)(unsafe.Add(a, uint32(c2))) = uint8(np)
	fY = c2 + 1
	fZ = fX + -1
	if fZ != 0 {
		fX = fZ
		c2 = fY
		goto ca
	}
	f0 = fY
b9:
	if uint32(ao) < 8 {
		f = ap
		goto o
	}
	c3 = f0
cb:
	*(*int64)(unsafe.Add(a, uint32(c3))) = 0
	f1 = c3 + 8
	if f1 != ap+ao {
		c3 = f1
		goto cb
	}
	f = ap
	goto o
am:
	m.G0 = b + 752
	return
bZ:
	gy = O << 2
	c9 = Fn1421(m, gy+16, 4)
	a = m.M
	if c9 == 0 {
		goto cc
	}
	*(*int64)(unsafe.Add(a, uint32(c9)+8)) = base.I64_extend_i32_u(gy)<<5 | 4
	g = c9 + 16
cd:
	if O == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = -4
	gz = 1
	if O == gz {
		goto r
	}
	n0 = 0
	gA = *(*int32)(unsafe.Add(a, _consts[45]))
	gB = *(*int32)(unsafe.Add(a, _consts[49]))
	if O == 2 {
		bB = gz
		goto ce
	}
	gC = O + -1
	gD = 1
	bz = g + 8
	bA = gA + 16
	da = gD
cf:
	gE = -4
	gF = gB + da
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(gF))))
	if n1&2 != 0 {
		gH = gE
		goto cg
	}
	sy = *(*int64)(unsafe.Add(a, uint32(bA+-8)))
	if sy == 0 {
		goto ch
	}
	gG = 0
ci:
	gH = gG
cg:
	*(*int32)(unsafe.Add(a, uint32(bz+-4))) = gH
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(gF+1))))
	if n2&2 != 0 {
		gJ = gE
		goto cj
	}
	sz = *(*int64)(unsafe.Add(a, uint32(bA)))
	if sz == 0 {
		goto ck
	}
	gI = 0
cl:
	gJ = gI
cj:
	*(*int32)(unsafe.Add(a, uint32(bz))) = gJ
	db = da + 2
	if 0-gC&-2+db != 1 {
		bz = bz + 8
		bA = bA + 16
		da = db
		goto cf
	}
	if gC&gD == 0 {
		goto r
	}
	bB = db
ce:
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(gB+bB))))
	if n3&2 != 0 {
		gL = -4
		goto cm
	}
	sA = *(*int64)(unsafe.Add(a, uint32(gA+bB<<3)))
	if sA == 0 {
		goto cn
	}
	gK = 0
co:
	gL = gK
cm:
	*(*int32)(unsafe.Add(a, uint32(g+bB<<2))) = gL
r:
	cz = base.F64_convert_i32_u(O)
	gM = 0
	bC = *(*int32)(unsafe.Add(a, _consts[55]))
	if bC == gM {
		goto b
	}
	if bC == 1 {
		gS = gM
		goto cp
	}
	ar = b + 224
	gN = 0
cq:
	gO = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 10 < uint32(gO) {
		goto f
	}
	if int32(1)<<(uint(gO)%32)&1216 == 0 {
		goto f
	}
	l4 = *(*float64)(unsafe.Add(a, uint32(ar+8)))
	if base.F64_lt(l4, cz) == 0 {
		goto f
	}
	gP = g + base.I32_trunc_sat_f64_u(l4)<<2
	n4 = *(*int32)(unsafe.Add(a, uint32(gP)))
	if n4 != -2 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(gP))) = -4
f:
	gQ = *(*int32)(unsafe.Add(a, uint32(ar+16)))
	if 10 < uint32(gQ) {
		goto g
	}
	if int32(1)<<(uint(gQ)%32)&1216 == 0 {
		goto g
	}
	l5 = *(*float64)(unsafe.Add(a, uint32(ar+24)))
	if base.F64_lt(l5, cz) == 0 {
		goto g
	}
	gR = g + base.I32_trunc_sat_f64_u(l5)<<2
	n5 = *(*int32)(unsafe.Add(a, uint32(gR)))
	if n5 != -2 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(gR))) = -4
g:
	dc = gN + 2
	if bC&-2 != dc {
		ar = ar + 32
		gN = dc
		goto cq
	}
	if bC&1 == 0 {
		goto b
	}
	gS = dc
cp:
	gT = b + 224 + gS<<4
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 10 < uint32(gU) {
		goto b
	}
	if int32(1)<<(uint(gU)%32)&1216 == 0 {
		goto b
	}
	l6 = *(*float64)(unsafe.Add(a, uint32(gT)+8))
	if base.F64_lt(l6, cz) == 0 {
		goto b
	}
	gV = g + base.I32_trunc_sat_f64_u(l6)<<2
	n6 = *(*int32)(unsafe.Add(a, uint32(gV)))
	if n6 != -2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(gV))) = -4
b:
	*(*float64)(unsafe.Add(a, _consts[52])) = cz
	ls = 3
	*(*int64)(unsafe.Add(a, _consts[50])) = ls
	n7 = 0
	*(*int64)(unsafe.Add(a, _consts[51])) = ls
	*(*float64)(unsafe.Add(a, _consts[53])) = base.F64_convert_i32_u(g)
	gW = 2
	m.Host.Op(m, int32(14), gW)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, _consts[44]))
	if uint32(dd) < uint32(gW) {
		dg = dd
		goto cr
	}
	de = g + 4
	gX = dd
	as = 1
cs:
	n8 = *(*int32)(unsafe.Add(a, uint32(de)))
	if n8 != -3 {
		bE = gX
		goto ct
	}
	gY = 0
	n9 = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(n9+as<<3))) = 0
	oa = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*uint8)(unsafe.Add(a, uint32(oa+as))) = uint8(gY)
	ob = *(*int32)(unsafe.Add(a, _consts[59]))
	gZ = ob + as<<2
	oc = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if oc == gY {
		goto cu
	}
	od = 0
	g0 = *(*int32)(unsafe.Add(a, _consts[46]))
	if g0 == od {
		goto cv
	}
	oe = 0
	of = *(*int32)(unsafe.Add(a, _consts[69]))
	g1 = g0
	bD = of
	g2 = oe
cw:
	og = *(*int32)(unsafe.Add(a, uint32(bD)))
	if og != as {
		df = g1
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = -1
	oh = *(*int32)(unsafe.Add(a, _consts[46]))
	df = oh
cx:
	g3 = g2 + 1
	if uint32(g3) < uint32(df) {
		g1 = df
		bD = bD + 4
		g2 = g3
		goto cw
	}
cv:
	*(*int32)(unsafe.Add(a, uint32(gZ))) = 0
cu:
	oi = *(*int32)(unsafe.Add(a, _consts[44]))
	bE = oi
ct:
	g4 = as + 1
	if uint32(g4) < uint32(bE) {
		de = de + 4
		gX = bE
		as = g4
		goto cs
	}
	dg = bE
cr:
	g5 = 4
	lt = base.I64_extend_i32_u(dg+1) * base.I64_extend_i32_u(g5)
	if base.I32_wrap_i64(int64(uint64(lt)>>32)) != 0 {
		goto cy
	}
	at = base.I32_wrap_i64(lt)
	dh = Fn1421(m, at+16, 4)
	a = m.M
	if dh != 0 {
		goto cz
	}
cy:
	oj = 0
	*(*int32)(unsafe.Add(a, _consts[68])) = 48
	i = oj
s:
	lu = base.I64_extend_i32_u(dg) * base.I64_extend_i32_u(int32(1))
	if base.I32_wrap_i64(int64(uint64(lu)>>32)) != 0 {
		goto cA
	}
	av = base.I32_wrap_i64(lu)
	dk = Fn1421(m, av+16, 4)
	a = m.M
	if dk != 0 {
		goto cB
	}
cA:
	ol = 0
	*(*int32)(unsafe.Add(a, _consts[68])) = 48
	s = ol
h:
	hi = Fn1492(m, f)
	a = m.M
	on = *(*int32)(unsafe.Add(a, _consts[44]))
	if uint32(on) < 2 {
		bK = hi
		goto an
	}
	bF = g + g5
	hj = 1
	dn = 8
	bG = hi
cC:
	hk = *(*int32)(unsafe.Add(a, uint32(bF)))
	if hk < 1 {
		ax = bG
		goto t
	}
	oo = *(*int32)(unsafe.Add(a, uint32(i+hk<<2)))
	if oo != 0 {
		ax = bG
		goto t
	}
	op = *(*int32)(unsafe.Add(a, _consts[45]))
	a0 = *(*int64)(unsafe.Add(a, uint32(op+dn)))
	if 18444492273895866367 < uint64(a0) {
		goto cD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a0
ao:
	sB = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = sB
	sC = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = sC
	hm = b + 96
	cA = *(*float64)(unsafe.Add(a, uint32(hm)))
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+8))
	if hn != 4 {
		l7 = cA
		goto cE
	}
	if base.F64_lt(cA, float64(2.251799813685248e+15)) != 0 {
		goto ap
	}
	l7 = base.F64_add(cA, float64(-2.251799813685248e+15))
cE:
	ho = 1
	hp = base.I32_trunc_sat_f64_s(l7)
	if hp < ho {
		goto ap
	}
	oq = *(*int32)(unsafe.Add(a, _consts[58]))
	if uint32(hp) < uint32(oq) {
		hq = ho
		goto cF
	}
ap:
	or = Fn3733(m, cA, hn)
	a = m.M
	hq = or
cF:
	if hq == 0 {
		ax = bG
		goto t
	}
	hr = 1
	os = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(i+os<<2))) = hr
	ax = hr
t:
	hs = hj + 1
	ht = *(*int32)(unsafe.Add(a, _consts[44]))
	if uint32(hs) < uint32(ht) {
		bF = bF + 4
		hj = hs
		dn = dn + 8
		bG = ax
		goto cC
	}
	if uint32(ht) < 2 {
		bK = ax
		goto an
	}
	bH = 4
	bI = 8
	a8 = 1
	ay = ax
cG:
	hu = g + bH
	ot = *(*int32)(unsafe.Add(a, uint32(hu)))
	if ot < -1 {
		w = ay
		goto a
	}
	hv = s + a8
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(hv))))
	if ou != 0 {
		w = ay
		goto a
	}
	ov = *(*int32)(unsafe.Add(a, _consts[45]))
	a1 = *(*int64)(unsafe.Add(a, uint32(ov+bI)))
	if 18444492273895866367 < uint64(a1) {
		goto cH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a1
aq:
	sD = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = sD
	sE = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = sE
	hx = b + 80
	cB = *(*float64)(unsafe.Add(a, uint32(hx)))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+8))
	if hy != 4 {
		l8 = cB
		goto cI
	}
	if base.F64_lt(cB, float64(2.251799813685248e+15)) != 0 {
		goto ar
	}
	l8 = base.F64_add(cB, float64(-2.251799813685248e+15))
cI:
	hz = 1
	hA = base.I32_trunc_sat_f64_s(l8)
	if hA < hz {
		goto ar
	}
	ow = *(*int32)(unsafe.Add(a, _consts[58]))
	if uint32(hA) < uint32(ow) {
		hB = hz
		goto cJ
	}
ar:
	ox = Fn3733(m, cB, hy)
	a = m.M
	hB = ox
cJ:
	if hB != 0 {
		goto as
	}
	oy = *(*int32)(unsafe.Add(a, _consts[49]))
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(oy+a8))))
	if oz&1 != 0 {
		goto at
	}
	oA = *(*int32)(unsafe.Add(a, _consts[59]))
	oB = *(*int32)(unsafe.Add(a, uint32(oA+bH)))
	if oB != 0 {
		goto at
	}
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(f+a8))))
	if oC == 0 {
		w = ay
		goto a
	}
at:
	do = *(*int32)(unsafe.Add(a, uint32(hu)))
	if do == 0 {
		goto as
	}
	if do < 1 {
		w = ay
		goto a
	}
	oD = *(*int32)(unsafe.Add(a, uint32(i+do<<2)))
	if oD == 0 {
		w = ay
		goto a
	}
as:
	bJ = 1
	*(*uint8)(unsafe.Add(a, uint32(hv))) = uint8(bJ)
	oE = *(*int32)(unsafe.Add(a, _consts[45]))
	q = *(*int64)(unsafe.Add(a, uint32(oE+bI)))
	if q == 0 {
		w = bJ
		goto a
	}
	if 18444492273895866367 < uint64(q) {
		goto cK
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = q
au:
	sF = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = sF
	sG = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = sG
	hD = b + 64
	cC = *(*float64)(unsafe.Add(a, uint32(hD)))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+8))
	if hE != 4 {
		l9 = cC
		goto cL
	}
	if base.F64_lt(cC, float64(2.251799813685248e+15)) != 0 {
		goto av
	}
	l9 = base.F64_add(cC, float64(-2.251799813685248e+15))
cL:
	hF = 1
	hG = base.I32_trunc_sat_f64_s(l9)
	if hG < hF {
		goto av
	}
	oF = *(*int32)(unsafe.Add(a, _consts[58]))
	if uint32(hG) < uint32(oF) {
		hH = hF
		goto cM
	}
av:
	oG = Fn3733(m, cC, hE)
	a = m.M
	hH = oG
cM:
	if hH != 0 {
		w = bJ
		goto a
	}
	oH = m.G0
	az = oH - 16
	m.G0 = az
	if uint64(q) < 18444492273895866368 {
		goto aw
	}
	if q&4398046511104 == 0 {
		goto cN
	}
	Fn3675(m, az, q)
	a = m.M
	sH = *(*int64)(unsafe.Add(a, uint32(az)+8))
	lv = sH
cO:
	hI = base.I32_wrap_i64(lv)
	if uint32(hI) < 3 {
		goto aw
	}
	tf = *(*float64)(unsafe.Add(a, uint32(az)))
	Fn3706(m, tf, hI)
	a = m.M
aw:
	m.G0 = az + 16
	w = bJ
a:
	hJ = a8 + 1
	oI = *(*int32)(unsafe.Add(a, _consts[44]))
	if uint32(hJ) < uint32(oI) {
		bH = bH + 4
		bI = bI + 8
		a8 = hJ
		ay = w
		goto cG
	}
	bK = w
an:
	oJ = 0
	hK = *(*int32)(unsafe.Add(a, _consts[46]))
	if hK == oJ {
		hW = bK
		goto u
	}
	dp = 0
	dq = dp
	bL = hK
	hL = dp
	dr = dp
	a9 = bK
cP:
	oK = *(*int32)(unsafe.Add(a, _consts[47]))
	r = *(*int64)(unsafe.Add(a, uint32(oK+dq)))
	if r == 0 {
		ba = bL
		bb = a9
		goto v
	}
	oL = *(*int32)(unsafe.Add(a, _consts[69]))
	hM = *(*int32)(unsafe.Add(a, uint32(oL+dr)))
	if hM < 1 {
		ba = bL
		bb = a9
		goto v
	}
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(s+hM))))
	if oM == 0 {
		ba = bL
		bb = a9
		goto v
	}
	if 18444492273895866367 < uint64(r) {
		goto cQ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = r
ax:
	sI = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = sI
	sJ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = sJ
	hO = b + 48
	cD = *(*float64)(unsafe.Add(a, uint32(hO)))
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+8))
	if hP != 4 {
		ma = cD
		goto cR
	}
	if base.F64_lt(cD, float64(2.251799813685248e+15)) != 0 {
		goto ay
	}
	ma = base.F64_add(cD, float64(-2.251799813685248e+15))
cR:
	hQ = 1
	hR = base.I32_trunc_sat_f64_s(ma)
	if hR < hQ {
		goto ay
	}
	oN = *(*int32)(unsafe.Add(a, _consts[58]))
	if uint32(hR) < uint32(oN) {
		hS = hQ
		goto cS
	}
ay:
	oO = Fn3733(m, cD, hP)
	a = m.M
	hS = oO
cS:
	if hS != 0 {
		hU = a9
		goto cT
	}
	oP = m.G0
	aA = oP - 16
	m.G0 = aA
	if uint64(r) < 18444492273895866368 {
		goto az
	}
	if r&4398046511104 == 0 {
		goto cU
	}
	Fn3675(m, aA, r)
	a = m.M
	sK = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	lw = sK
cV:
	hT = base.I32_wrap_i64(lw)
	if uint32(hT) < 3 {
		goto az
	}
	tg = *(*float64)(unsafe.Add(a, uint32(aA)))
	Fn3706(m, tg, hT)
	a = m.M
az:
	m.G0 = aA + 16
	hU = 1
cT:
	oQ = *(*int32)(unsafe.Add(a, _consts[46]))
	ba = oQ
	bb = hU
v:
	hV = hL + 1
	if uint32(hV) < uint32(ba) {
		dq = dq + 8
		bL = ba
		hL = hV
		dr = dr + 4
		a9 = bb
		goto cP
	}
	hW = bb
u:
	hX = *(*int32)(unsafe.Add(a, _consts[60]))
	if hX < 1 {
		goto cW
	}
	oR = 0
	hY = hX + -1
	*(*int32)(unsafe.Add(a, _consts[60])) = hY
	oS = *(*int32)(unsafe.Add(a, _consts[61]))
	hZ = oS + hY<<3
	oT = *(*int32)(unsafe.Add(a, uint32(hZ)))
	oU = *(*int32)(unsafe.Add(a, uint32(hZ)+4))
	Fn3708(m, oT, oU)
	a = m.M
	goto u
ai:
	if f == 0 {
		goto aA
	}
	lq = *(*int64)(unsafe.Add(a, uint32(f+-8)))
	gl = int32(1) << (uint(base.I32_wrap_i64(lq)) % 32)
	bx = f - gl
	c6 = int32(int64(base.I32_wrap_i64(int64(uint64(lq)>>5))) + int64(gl))
	if 32768 < uint32(c6+4) {
		goto cX
	}
	gm = 32 - base.I32_clz(c6+3)
	gn = gm & 65535 << 2
	nT = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(bx+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(gm)&65535)%64))+-4))) = nT
	*(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[54]))) = bx
cY:
	nV = 0
	c7 = *(*int32)(unsafe.Add(a, _consts[70]))
	if c7 == nV {
		goto aB
	}
	lr = *(*int64)(unsafe.Add(a, uint32(c7+-8)))
	gs = int32(1) << (uint(base.I32_wrap_i64(lr)) % 32)
	by = c7 - gs
	c8 = int32(int64(base.I32_wrap_i64(int64(uint64(lr)>>5))) + int64(gs))
	if 32768 < uint32(c8+4) {
		goto cZ
	}
	gt = 32 - base.I32_clz(c8+3)
	gu = gt & 65535 << 2
	nW = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(by+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(gt)&65535)%64))+-4))) = nW
	*(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[54]))) = by
c0:
	nY = 0
	*(*int32)(unsafe.Add(a, _consts[70])) = nY
	goto am
b2:
	if p&4398046511104 != 0 {
		f2 = b + 736
		*(*int64)(unsafe.Add(a, uint32(f2)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(f2))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto aj
b5:
	*(*float64)(unsafe.Add(a, uint32(aq))) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	lp = int64(uint64(p)>>43) & 255
	goto b6
c1:
	nF = Fn3754(m)
	a = m.M
	nG = *(*int32)(unsafe.Add(a, _consts[63]))
	nH = Fn3747(m, nG)
	a = m.M
	if nF|nH == 0 {
		goto aC
	}
w:
	gf = *(*int32)(unsafe.Add(a, _consts[60]))
	if gf < 1 {
		goto c2
	}
	nI = 0
	gg = gf + -1
	*(*int32)(unsafe.Add(a, _consts[60])) = gg
	nJ = *(*int32)(unsafe.Add(a, _consts[61]))
	gh = nJ + gg<<3
	nK = *(*int32)(unsafe.Add(a, uint32(gh)))
	nL = *(*int32)(unsafe.Add(a, uint32(gh)+4))
	Fn3708(m, nK, nL)
	a = m.M
	goto w
b7:
	nC = 0
	gc = *(*int32)(unsafe.Add(a, _consts[64]))
	if gc == nC {
		goto c1
	}
	nD = 0
	*(*int32)(unsafe.Add(a, _consts[64])) = gc + -1
	gd = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = (gd + 1) & 15
	ge = gd << 4
	td = *(*float64)(unsafe.Add(a, uint32(ge)+uint32(_consts[66])))
	nE = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[67])))
	Fn3709(m, td, nE)
	a = m.M
	goto p
aC:
	nS = Fn1492(m, f)
	a = m.M
	if nS != 0 {
		goto b0
	}
	goto ai
c3:
	nP = Fn3754(m)
	a = m.M
	nQ = *(*int32)(unsafe.Add(a, _consts[63]))
	nR = Fn3747(m, nQ)
	a = m.M
	if nP|nR != 0 {
		goto w
	}
	goto aC
c2:
	nM = 0
	gi = *(*int32)(unsafe.Add(a, _consts[64]))
	if gi == nM {
		goto c3
	}
	nN = 0
	*(*int32)(unsafe.Add(a, _consts[64])) = gi + -1
	gj = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = (gj + 1) & 15
	gk = gj << 4
	te = *(*float64)(unsafe.Add(a, uint32(gk)+uint32(_consts[66])))
	nO = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[67])))
	Fn3709(m, te, nO)
	a = m.M
	goto w
aA:
	goto cY
cX:
	gp = 16
	gq = 32 - base.I32_clz(int32(uint32(c6+65543)>>(uint(gp)%32))+-1)
	gr = gq & 65535 << 2
	nU = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(bx+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(gq)&65535)%64))<<(uint(gp)%32)+-4))) = nU
	*(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[62]))) = bx
	goto aA
aB:
	goto c0
cZ:
	gv = 16
	gw = 32 - base.I32_clz(int32(uint32(c8+65543)>>(uint(gv)%32))+-1)
	gx = gw & 65535 << 2
	nX = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(by+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(gw)&65535)%64))<<(uint(gv)%32)+-4))) = nX
	*(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[62]))) = by
	goto aB
cc:
	nZ = 0
	*(*int32)(unsafe.Add(a, _consts[68])) = 48
	g = nZ
	goto cd
ch:
	gG = -2
	goto ci
ck:
	gI = -2
	goto cl
cn:
	gK = -2
	goto co
cz:
	*(*int64)(unsafe.Add(a, uint32(dh)+8)) = base.I64_extend_i32_u(at)<<5 | 4
	au = dh + 16
	if at == 0 {
		i = au
		goto s
	}
	g6 = at & 7
	if g6 == 0 {
		ha = au
		goto c4
	}
	g7 = g6
	di = au
c5:
	ok = 0
	*(*uint8)(unsafe.Add(a, uint32(di))) = uint8(ok)
	g8 = di + 1
	g9 = g7 + -1
	if g9 != 0 {
		g7 = g9
		di = g8
		goto c5
	}
	ha = g8
c4:
	if uint32(at) < 8 {
		i = au
		goto s
	}
	dj = ha
c6:
	*(*int64)(unsafe.Add(a, uint32(dj))) = 0
	hb = dj + 8
	if hb != au+at {
		dj = hb
		goto c6
	}
	i = au
	goto s
cB:
	*(*int64)(unsafe.Add(a, uint32(dk)+8)) = base.I64_extend_i32_u(av)<<5 | 4
	aw = dk + 16
	if av == 0 {
		s = aw
		goto h
	}
	hc = av & 7
	if hc == 0 {
		hg = aw
		goto c7
	}
	hd = hc
	dl = aw
c8:
	om = 0
	*(*uint8)(unsafe.Add(a, uint32(dl))) = uint8(om)
	he = dl + 1
	hf = hd + -1
	if hf != 0 {
		hd = hf
		dl = he
		goto c8
	}
	hg = he
c7:
	if uint32(av) < 8 {
		s = aw
		goto h
	}
	dm = hg
c9:
	*(*int64)(unsafe.Add(a, uint32(dm))) = 0
	hh = dm + 8
	if hh != aw+av {
		dm = hh
		goto c9
	}
	s = aw
	goto h
da:
	pb = 0
	pc = *(*int32)(unsafe.Add(a, _consts[71]))
	lx = base.I64_extend_i32_u(int32(uint32(pc)>>4)+1) * base.I64_extend_i32_u(int32(2))
	if base.I32_wrap_i64(int64(uint64(lx)>>32)) != 0 {
		goto db
	}
	aB = base.I32_wrap_i64(lx)
	ds = Fn1421(m, aB+16, 4)
	a = m.M
	if ds != 0 {
		goto dc
	}
db:
	pd = 0
	*(*int32)(unsafe.Add(a, _consts[68])) = 48
	bM = pd
x:
	*(*int32)(unsafe.Add(a, _consts[72])) = bM
	ly = base.I64_extend_i32_u(int32(65001)) * base.I64_extend_i32_u(int32(4))
	if base.I32_wrap_i64(int64(uint64(ly)>>32)) != 0 {
		goto dd
	}
	aD = base.I32_wrap_i64(ly)
	dv = Fn1421(m, aD+16, 4)
	a = m.M
	if dv != 0 {
		goto de
	}
dd:
	pf = 0
	*(*int32)(unsafe.Add(a, _consts[68])) = 48
	bN = pf
y:
	*(*int32)(unsafe.Add(a, _consts[73])) = bN
	bO = *(*int32)(unsafe.Add(a, _consts[44]))
	lz = base.I64_extend_i32_u(bO) * base.I64_extend_i32_u(int32(4))
	if base.I32_wrap_i64(int64(uint64(lz)>>32)) != 0 {
		goto df
	}
	aF = base.I32_wrap_i64(lz)
	dy = Fn1421(m, aF+16, 4)
	a = m.M
	if dy != 0 {
		goto dg
	}
df:
	ph = 0
	*(*int32)(unsafe.Add(a, _consts[68])) = 48
	D = ph
z:
	is = bO<<2 + 4
	if is == 0 {
		goto dh
	}
	base.MemoryFill(m, i, int32(0), is)
dh:
	bP = 0
	if uint32(bO) < 2 {
		dP = bP
		dQ = bP
		dR = bP
		aT = pb
		aU = bP
		goto A
	}
	P = 0
	bc = 4
	bQ = bO
	dB = 8
	aH = 1
	Q = P
	R = P
	S = P
	aI = P
	aJ = P
	T = P
	U = P
di:
	dC = g + bc
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	if dD < -1 {
		V = bQ
		aK = Q
		aL = R
		aM = S
		aN = aI
		aO = aJ
		bd = T
		be = U
		goto i
	}
	pj = int32(*(*uint8)(unsafe.Add(a, uint32(s+aH))))
	if pj != 0 {
		V = bQ
		aK = Q
		aL = R
		aM = S
		aN = aI
		aO = aJ
		bd = T
		be = U
		goto i
	}
	pk = *(*int32)(unsafe.Add(a, _consts[49]))
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(pk+aH))))
	if pl&1 != 0 {
		goto aD
	}
	pm = *(*int32)(unsafe.Add(a, _consts[59]))
	pn = *(*int32)(unsafe.Add(a, uint32(pm+bc)))
	if pn != 0 {
		goto aD
	}
	po = int32(*(*uint8)(unsafe.Add(a, uint32(f+aH))))
	if po == 0 {
		V = bQ
		aK = Q
		aL = R
		aM = S
		aN = aI
		aO = aJ
		bd = T
		be = U
		goto i
	}
aD:
	if dD < 1 {
		goto j
	}
	pp = *(*int32)(unsafe.Add(a, uint32(i+dD<<2)))
	if pp == 0 {
		goto j
	}
aE:
	it = *(*int32)(unsafe.Add(a, _consts[60]))
	if it < 1 {
		goto dj
	}
	pq = 0
	iu = it + -1
	*(*int32)(unsafe.Add(a, _consts[60])) = iu
	pr = *(*int32)(unsafe.Add(a, _consts[61]))
	iv = pr + iu<<3
	ps = *(*int32)(unsafe.Add(a, uint32(iv)))
	pt = *(*int32)(unsafe.Add(a, uint32(iv)+4))
	Fn3708(m, ps, pt)
	a = m.M
	goto aE
cD:
	if a0&4398046511104 != 0 {
		hl = b + 736
		*(*int64)(unsafe.Add(a, uint32(hl)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(hl))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a0)), float64(2.251799813685248e+15))
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = int64(uint64(a0)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_wrap_i64(a0))
	goto ao
cH:
	if a1&4398046511104 != 0 {
		hw = b + 736
		*(*int64)(unsafe.Add(a, uint32(hw)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(hw))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a1)), float64(2.251799813685248e+15))
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = int64(uint64(a1)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_wrap_i64(a1))
	goto aq
cK:
	if q&4398046511104 != 0 {
		hC = b + 736
		*(*int64)(unsafe.Add(a, uint32(hC)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(hC))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto au
cN:
	*(*float64)(unsafe.Add(a, uint32(az))) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	lv = int64(uint64(q)>>43) & 255
	goto cO
cQ:
	if r&4398046511104 != 0 {
		hN = b + 736
		*(*int64)(unsafe.Add(a, uint32(hN)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(hN))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto ax
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto ax
cU:
	*(*float64)(unsafe.Add(a, uint32(aA))) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	lw = int64(uint64(r)>>43) & 255
	goto cV
dk:
	oY = Fn3754(m)
	a = m.M
	oZ = *(*int32)(unsafe.Add(a, _consts[63]))
	o0 = Fn3747(m, oZ)
	a = m.M
	if oY|o0 == 0 {
		goto aF
	}
B:
	h3 = *(*int32)(unsafe.Add(a, _consts[60]))
	if h3 < 1 {
		goto dl
	}
	o1 = 0
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, _consts[60])) = h4
	o2 = *(*int32)(unsafe.Add(a, _consts[61]))
	h5 = o2 + h4<<3
	o3 = *(*int32)(unsafe.Add(a, uint32(h5)))
	o4 = *(*int32)(unsafe.Add(a, uint32(h5)+4))
	Fn3708(m, o3, o4)
	a = m.M
	goto B
cW:
	oV = 0
	h0 = *(*int32)(unsafe.Add(a, _consts[64]))
	if h0 == oV {
		goto dk
	}
	oW = 0
	*(*int32)(unsafe.Add(a, _consts[64])) = h0 + -1
	h1 = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = (h1 + 1) & 15
	h2 = h1 << 4
	th = *(*float64)(unsafe.Add(a, uint32(h2)+uint32(_consts[66])))
	oX = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[67])))
	Fn3709(m, th, oX)
	a = m.M
	goto u
aF:
	if hW != 0 {
		goto h
	}
	goto da
dm:
	o8 = Fn3754(m)
	a = m.M
	o9 = *(*int32)(unsafe.Add(a, _consts[63]))
	pa = Fn3747(m, o9)
	a = m.M
	if o8|pa != 0 {
		goto B
	}
	goto aF
dl:
	o5 = 0
	h6 = *(*int32)(unsafe.Add(a, _consts[64]))
	if h6 == o5 {
		goto dm
	}
	o6 = 0
	*(*int32)(unsafe.Add(a, _consts[64])) = h6 + -1
	h7 = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = (h7 + 1) & 15
	h8 = h7 << 4
	ti = *(*float64)(unsafe.Add(a, uint32(h8)+uint32(_consts[66])))
	o7 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[67])))
	Fn3709(m, ti, o7)
	a = m.M
	goto B
dc:
	*(*int64)(unsafe.Add(a, uint32(ds)+8)) = base.I64_extend_i32_u(aB)<<5 | 4
	aC = ds + 16
	if aB == 0 {
		bM = aC
		goto x
	}
	h9 = aB & 7
	if h9 == 0 {
		id = aC
		goto dn
	}
	ia = h9
	dt = aC
do:
	pe = 0
	*(*uint8)(unsafe.Add(a, uint32(dt))) = uint8(pe)
	ib = dt + 1
	ic = ia + -1
	if ic != 0 {
		ia = ic
		dt = ib
		goto do
	}
	id = ib
dn:
	if uint32(aB) < 8 {
		bM = aC
		goto x
	}
	du = id
dp:
	*(*int64)(unsafe.Add(a, uint32(du))) = 0
	ie = du + 8
	if ie != aC+aB {
		du = ie
		goto dp
	}
	bM = aC
	goto x
de:
	*(*int64)(unsafe.Add(a, uint32(dv)+8)) = base.I64_extend_i32_u(aD)<<5 | 4
	aE = dv + 16
	if aD == 0 {
		bN = aE
		goto y
	}
	ig = aD & 7
	if ig == 0 {
		ik = aE
		goto dq
	}
	ih = ig
	dw = aE
dr:
	pg = 0
	*(*uint8)(unsafe.Add(a, uint32(dw))) = uint8(pg)
	ii = dw + 1
	ij = ih + -1
	if ij != 0 {
		ih = ij
		dw = ii
		goto dr
	}
	ik = ii
dq:
	if uint32(aD) < 8 {
		bN = aE
		goto y
	}
	dx = ik
ds:
	*(*int64)(unsafe.Add(a, uint32(dx))) = 0
	il = dx + 8
	if il != aE+aD {
		dx = il
		goto ds
	}
	bN = aE
	goto y
dg:
	*(*int64)(unsafe.Add(a, uint32(dy)+8)) = base.I64_extend_i32_u(aF)<<5 | 4
	aG = dy + 16
	if aF == 0 {
		D = aG
		goto z
	}
	im = aF & 7
	if im == 0 {
		iq = aG
		goto dt
	}
	in = im
	dz = aG
du:
	pi = 0
	*(*uint8)(unsafe.Add(a, uint32(dz))) = uint8(pi)
	io = dz + 1
	ip = in + -1
	if ip != 0 {
		in = ip
		dz = io
		goto du
	}
	iq = io
dt:
	if uint32(aF) < 8 {
		D = aG
		goto z
	}
	dA = iq
dv:
	*(*int64)(unsafe.Add(a, uint32(dA))) = 0
	ir = dA + 8
	if ir != aG+aF {
		dA = ir
		goto dv
	}
	D = aG
	goto z
A:
	qg = *(*int32)(unsafe.Add(a, _consts[46]))
	if qg != 0 {
		goto dw
	}
	dS = 0
	b5 = dS
	md = float64(0)
	bk = dS
	bl = dS
C:
	jn = *(*int32)(unsafe.Add(a, _consts[60]))
	if jn < 1 {
		goto dx
	}
	qP = 0
	jo = jn + -1
	*(*int32)(unsafe.Add(a, _consts[60])) = jo
	qQ = *(*int32)(unsafe.Add(a, _consts[61]))
	jp = qQ + jo<<3
	qR = *(*int32)(unsafe.Add(a, uint32(jp)))
	qS = *(*int32)(unsafe.Add(a, uint32(jp)+4))
	Fn3708(m, qR, qS)
	a = m.M
	goto C
dy:
	if uint32(V) < 2 {
		dP = aK
		dQ = aL
		dR = aM
		aT = aN
		aU = aO
		goto A
	}
	pR = *(*int32)(unsafe.Add(a, _consts[49]))
	bT = 1
	dI = V
	bU = pR
	bV = 8
	bf = aK
	aP = aL
	aQ = aM
	bg = aN
	bh = aO
	aR = bd
	aS = be
dz:
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(bU+bT))))
	if pS&2 == 0 {
		bX = dI
		dM = bU
		bY = bf
		bZ = aP
		b0 = aQ
		b1 = bg
		b2 = bh
		dN = aR
		dO = aS
		goto D
	}
	pT = *(*int32)(unsafe.Add(a, _consts[45]))
	sP = *(*int64)(unsafe.Add(a, uint32(pT+bV)))
	if sP == 0 {
		bX = dI
		dM = bU
		bY = bf
		bZ = aP
		b0 = aQ
		b1 = bg
		b2 = bh
		dN = aR
		dO = aS
		goto D
	}
aG:
	iO = *(*int32)(unsafe.Add(a, _consts[60]))
	if iO < 1 {
		goto dA
	}
	pU = 0
	iP = iO + -1
	*(*int32)(unsafe.Add(a, _consts[60])) = iP
	pV = *(*int32)(unsafe.Add(a, _consts[61]))
	iQ = pV + iP<<3
	pW = *(*int32)(unsafe.Add(a, uint32(iQ)))
	pX = *(*int32)(unsafe.Add(a, uint32(iQ)+4))
	Fn3708(m, pW, pX)
	a = m.M
	goto aG
i:
	iN = aH + 1
	if uint32(iN) < uint32(V) {
		bc = bc + 4
		bQ = V
		dB = dB + 8
		aH = iN
		Q = aK
		R = aL
		S = aM
		aI = aN
		aJ = aO
		T = bd
		U = be
		goto di
	}
	goto dy
aH:
	*(*int32)(unsafe.Add(a, uint32(D+bc))) = dE
	if R != U {
		dF = aI
		iJ = U
		goto dB
	}
	iI = U<<1 + 64
	pF = Fn1423(m, aI, iI<<2)
	a = m.M
	dF = pF
	iJ = iI
dB:
	*(*int32)(unsafe.Add(a, uint32(dF+R<<2))) = aH
	if S != T {
		dG = aJ
		iL = T
		goto dC
	}
	iK = T<<1 + 64
	pG = Fn1423(m, aJ, iK<<2)
	a = m.M
	dG = pG
	iL = iK
dC:
	*(*int32)(unsafe.Add(a, uint32(dG+S<<2))) = dE
	pH = *(*int32)(unsafe.Add(a, _consts[45]))
	t = *(*int64)(unsafe.Add(a, uint32(pH+dB)))
	pI = m.G0
	c = pI - 80
	m.G0 = c
	if uint64(t) < 18444492273895866368 {
		goto dD
	}
	if t&4398046511104 != 0 {
		goto dE
	}
	ej = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = ej
	cq = int64(uint64(t)>>43) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = cq
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cq
	sL = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c))) = sL
	pJ = Fn3753(m, c)
	a = m.M
	if pJ == 0 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cq
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = ej
	cE = ej
	lB = cq
dF:
	if lB != 4 {
		ek = cE
		goto aI
	}
	if base.F64_lt(cE, float64(2.251799813685248e+15)) != 0 {
		bS = 0
		goto dG
	}
	ek = base.F64_add(cE, float64(-2.251799813685248e+15))
aI:
	bS = base.I32_trunc_sat_f64_s(ek)
dG:
	iM = 0
	pM = *(*int32)(unsafe.Add(a, _consts[58]))
	if uint32(bS) < uint32(pM) {
		dH = iM
		goto aJ
	}
	pN = *(*int32)(unsafe.Add(a, _consts[71]))
	if uint32(pN) <= uint32(bS) {
		dH = iM
		goto aJ
	}
	pO = *(*int32)(unsafe.Add(a, _consts[72]))
	pP = int32(*(*uint16)(unsafe.Add(a, uint32(pO+int32(uint32(bS)>>3)&536870910))))
	dH = pP
aJ:
	Fn1488(m, dH)
	a = m.M
dH:
	m.G0 = c + 80
	pQ = *(*int32)(unsafe.Add(a, _consts[44]))
	V = pQ
	aK = iH
	aL = R + 1
	aM = S + 1
	aN = dF
	aO = dG
	bd = iL
	be = iJ
	goto i
j:
	iA = *(*int32)(unsafe.Add(a, _consts[60]))
	if iA < 1 {
		goto dI
	}
	py = 0
	iB = iA + -1
	*(*int32)(unsafe.Add(a, _consts[60])) = iB
	pz = *(*int32)(unsafe.Add(a, _consts[61]))
	iC = pz + iB<<3
	pA = *(*int32)(unsafe.Add(a, uint32(iC)))
	pB = *(*int32)(unsafe.Add(a, uint32(iC)+4))
	Fn3708(m, pA, pB)
	a = m.M
	goto j
dJ:
	px = *(*int32)(unsafe.Add(a, uint32(dC)))
	iz = *(*int32)(unsafe.Add(a, uint32(i+px<<2)))
	*(*int32)(unsafe.Add(a, _consts[74])) = iz
	dE = iz
	iH = Q
	goto aH
dj:
	pu = 0
	iw = *(*int32)(unsafe.Add(a, _consts[64]))
	if iw == pu {
		goto dJ
	}
	pv = 0
	*(*int32)(unsafe.Add(a, _consts[64])) = iw + -1
	ix = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = (ix + 1) & 15
	iy = ix << 4
	tj = *(*float64)(unsafe.Add(a, uint32(iy)+uint32(_consts[66])))
	pw = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[67])))
	Fn3709(m, tj, pw)
	a = m.M
	goto aE
dK:
	bR = Q + base.B2i32(uint32(Q) < 65000)
	*(*int32)(unsafe.Add(a, _consts[74])) = bR
	iG = *(*int32)(unsafe.Add(a, uint32(dC)))
	if iG < 1 {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(i+iG<<2))) = bR
dL:
	dE = bR
	iH = bR
	goto aH
dI:
	pC = 0
	iD = *(*int32)(unsafe.Add(a, _consts[64]))
	if iD == pC {
		goto dK
	}
	pD = 0
	*(*int32)(unsafe.Add(a, _consts[64])) = iD + -1
	iE = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = (iE + 1) & 15
	iF = iE << 4
	tk = *(*float64)(unsafe.Add(a, uint32(iF)+uint32(_consts[66])))
	pE = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[67])))
	Fn3709(m, tk, pE)
	a = m.M
	goto j
dM:
	Fn3675(m, c+48, t)
	a = m.M
	sO = int64(*(*uint32)(unsafe.Add(a, uint32(c)+56)))
	tl = *(*float64)(unsafe.Add(a, uint32(c)+48))
	cE = tl
	lB = sO
	goto dF
E:
	Fn3735(m, t)
	a = m.M
	goto dH
dE:
	Fn3675(m, c+64, t)
	a = m.M
	sM = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = sM
	sN = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = sN
	pL = Fn3753(m, c+16)
	a = m.M
	if pL != 0 {
		goto dM
	}
	goto E
dD:
	lA = 1
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = lA
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = lA
	pK = Fn3753(m, c+32)
	a = m.M
	if pK == 0 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = t
	ek = base.F64_reinterpret_i64(t)
	goto aI
dN:
	dP = bY
	dQ = bZ
	dR = b0
	aT = b1
	aU = b2
	goto A
D:
	i0 = bT + 1
	if uint32(i0) < uint32(bX) {
		bT = i0
		dI = bX
		bU = dM
		bV = bV + 8
		bf = bY
		aP = bZ
		aQ = b0
		bg = b1
		bh = b2
		aR = dN
		aS = dO
		goto dz
	}
	goto dN
dO:
	iU = bf + base.B2i32(uint32(bf) < 65000)
	*(*int32)(unsafe.Add(a, _consts[74])) = iU
	if aP != aS {
		dJ = bg
		iW = aS
		goto dP
	}
	iV = aS<<1 + 64
	p1 = Fn1423(m, bg, iV<<2)
	a = m.M
	dJ = p1
	iW = iV
dP:
	*(*int32)(unsafe.Add(a, uint32(dJ+aP<<2))) = bT
	p2 = *(*int32)(unsafe.Add(a, _consts[74]))
	if aQ != aR {
		dK = bh
		iY = aR
		goto dQ
	}
	iX = aR<<1 + 64
	p3 = Fn1423(m, bh, iX<<2)
	a = m.M
	dK = p3
	iY = iX
dQ:
	*(*int32)(unsafe.Add(a, uint32(dK+aQ<<2))) = p2
	p4 = *(*int32)(unsafe.Add(a, _consts[45]))
	u = *(*int64)(unsafe.Add(a, uint32(p4+bV)))
	p5 = m.G0
	d = p5 - 80
	m.G0 = d
	if uint64(u) < 18444492273895866368 {
		goto dR
	}
	if u&4398046511104 != 0 {
		goto dS
	}
	el = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	*(*float64)(unsafe.Add(a, uint32(d)+64)) = el
	cr = int64(uint64(u)>>43) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = cr
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cr
	sQ = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d))) = sQ
	p6 = Fn3753(m, d)
	a = m.M
	if p6 == 0 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = cr
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = el
	cF = el
	lD = cr
dT:
	if lD != 4 {
		em = cF
		goto aK
	}
	if base.F64_lt(cF, float64(2.251799813685248e+15)) != 0 {
		bW = 0
		goto dU
	}
	em = base.F64_add(cF, float64(-2.251799813685248e+15))
aK:
	bW = base.I32_trunc_sat_f64_s(em)
dU:
	iZ = 0
	p9 = *(*int32)(unsafe.Add(a, _consts[58]))
	if uint32(bW) < uint32(p9) {
		dL = iZ
		goto aL
	}
	qa = *(*int32)(unsafe.Add(a, _consts[71]))
	if uint32(qa) <= uint32(bW) {
		dL = iZ
		goto aL
	}
	qb = *(*int32)(unsafe.Add(a, _consts[72]))
	qc = int32(*(*uint16)(unsafe.Add(a, uint32(qb+int32(uint32(bW)>>3)&536870910))))
	dL = qc
aL:
	Fn1488(m, dL)
	a = m.M
dV:
	m.G0 = d + 80
	qd = 0
	qe = *(*int32)(unsafe.Add(a, _consts[44]))
	qf = *(*int32)(unsafe.Add(a, _consts[49]))
	bX = qe
	dM = qf
	bY = iU
	bZ = aP + 1
	b0 = aQ + 1
	b1 = dJ
	b2 = dK
	dN = iY
	dO = iW
	goto D
dA:
	pY = 0
	iR = *(*int32)(unsafe.Add(a, _consts[64]))
	if iR == pY {
		goto dO
	}
	pZ = 0
	*(*int32)(unsafe.Add(a, _consts[64])) = iR + -1
	iS = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = (iS + 1) & 15
	iT = iS << 4
	tm = *(*float64)(unsafe.Add(a, uint32(iT)+uint32(_consts[66])))
	p0 = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[67])))
	Fn3709(m, tm, p0)
	a = m.M
	goto aG
dW:
	Fn3675(m, d+48, u)
	a = m.M
	sT = int64(*(*uint32)(unsafe.Add(a, uint32(d)+56)))
	tn = *(*float64)(unsafe.Add(a, uint32(d)+48))
	cF = tn
	lD = sT
	goto dT
F:
	Fn3735(m, u)
	a = m.M
	goto dV
dS:
	Fn3675(m, d+64, u)
	a = m.M
	sR = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = sR
	sS = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = sS
	p8 = Fn3753(m, d+16)
	a = m.M
	if p8 != 0 {
		goto dW
	}
	goto F
dR:
	lC = 1
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = lC
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = lC
	p7 = Fn3753(m, d+32)
	a = m.M
	if p7 == 0 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = u
	em = base.F64_reinterpret_i64(u)
	goto aK
dw:
	x = 0
	bi = x
	y = x
	z = x
	dT = x
	bj = x
	A = dP
	E = x
	F = x
	B = x
	C = x
dX:
	qh = *(*int32)(unsafe.Add(a, _consts[47]))
	ac = *(*int64)(unsafe.Add(a, uint32(qh+bi)))
	if ac == 0 {
		W = y
		X = z
		aV = A
		Y = E
		Z = F
		aW = B
		aX = C
		goto c
	}
	qi = *(*int32)(unsafe.Add(a, _consts[69]))
	i1 = *(*int32)(unsafe.Add(a, uint32(qi+bj)))
	if -1 < i1 {
		goto dY
	}
	if 18444492273895866367 < uint64(ac) {
		goto dZ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ac
aM:
	sU = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = sU
	sV = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = sV
	i3 = b + 32
	cG = *(*float64)(unsafe.Add(a, uint32(i3)))
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)+8))
	if i4 != 4 {
		mb = cG
		goto d0
	}
	if base.F64_lt(cG, float64(2.251799813685248e+15)) != 0 {
		goto aN
	}
	mb = base.F64_add(cG, float64(-2.251799813685248e+15))
d0:
	i5 = 1
	i6 = base.I32_trunc_sat_f64_s(mb)
	if i6 < i5 {
		goto aN
	}
	qj = *(*int32)(unsafe.Add(a, _consts[58]))
	if uint32(i6) < uint32(qj) {
		i7 = i5
		goto d1
	}
aN:
	qk = Fn3733(m, cG, i4)
	a = m.M
	i7 = qk
d1:
	if i7 == 0 {
		goto G
	}
	ql = *(*int32)(unsafe.Add(a, _consts[47]))
	ad = *(*int64)(unsafe.Add(a, uint32(ql+bi)))
	if 18444492273895866367 < uint64(ad) {
		goto d2
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ad
	en = base.F64_reinterpret_i64(ad)
aO:
	b3 = base.I32_trunc_sat_f64_s(en)
d3:
	qm = *(*int32)(unsafe.Add(a, _consts[58]))
	if uint32(b3) < uint32(qm) {
		W = y
		X = z
		aV = A
		Y = E
		Z = F
		aW = B
		aX = C
		goto c
	}
	qn = *(*int32)(unsafe.Add(a, _consts[71]))
	if uint32(qn) <= uint32(b3) {
		W = y
		X = z
		aV = A
		Y = E
		Z = F
		aW = B
		aX = C
		goto c
	}
	qo = *(*int32)(unsafe.Add(a, _consts[72]))
	qp = int32(*(*uint16)(unsafe.Add(a, uint32(qo+int32(uint32(b3)>>3)&536870910))))
	if qp != 0 {
		goto G
	}
	W = y
	X = z
	aV = A
	Y = E
	Z = F
	aW = B
	aX = C
c:
	jm = dT + 1
	qO = *(*int32)(unsafe.Add(a, _consts[46]))
	if uint32(jm) < uint32(qO) {
		bi = bi + 8
		y = W
		z = X
		dT = jm
		bj = bj + 4
		A = aV
		E = Y
		F = Z
		B = aW
		C = aX
		goto dX
	}
	b5 = W
	md = base.F64_convert_i32_u(X)
	bk = Y
	bl = Z
	goto C
G:
	qr = *(*int32)(unsafe.Add(a, _consts[69]))
	qs = *(*int32)(unsafe.Add(a, uint32(qr+bj)))
aP:
	i9 = *(*int32)(unsafe.Add(a, _consts[60]))
	if i9 < 1 {
		goto d4
	}
	qt = 0
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, _consts[60])) = ja
	qu = *(*int32)(unsafe.Add(a, _consts[61]))
	jb = qu + ja<<3
	qv = *(*int32)(unsafe.Add(a, uint32(jb)))
	qw = *(*int32)(unsafe.Add(a, uint32(jb)+4))
	Fn3708(m, qv, qw)
	a = m.M
	goto aP
dY:
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(s+i1))))
	if qq != 0 {
		W = y
		X = z
		aV = A
		Y = E
		Z = F
		aW = B
		aX = C
		goto c
	}
	goto G
dZ:
	if ac&4398046511104 != 0 {
		i2 = b + 736
		*(*int64)(unsafe.Add(a, uint32(i2)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(i2))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ac)), float64(2.251799813685248e+15))
		goto aM
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = int64(uint64(ac)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_wrap_i64(ac))
	goto aM
d2:
	if ad&4398046511104 == 0 {
		goto d5
	}
	i8 = b + 208
	*(*int64)(unsafe.Add(a, uint32(i8)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(i8))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ad)), float64(2.251799813685248e+15))
	sW = int64(*(*uint32)(unsafe.Add(a, uint32(b)+216)))
	to = *(*float64)(unsafe.Add(a, uint32(b)+208))
	cH = to
	lF = sW
d6:
	if lF != 4 {
		en = cH
		goto aO
	}
	if base.F64_lt(cH, float64(2.251799813685248e+15)) != 0 {
		b3 = 0
		goto d3
	}
	en = base.F64_add(cH, float64(-2.251799813685248e+15))
	goto aO
d5:
	lE = int64(uint64(ad)>>43) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = lE
	mc = base.F64_convert_i32_u(base.I32_wrap_i64(ad))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = mc
	cH = mc
	lF = lE
	goto d6
d7:
	if -1 < qs {
		goto d8
	}
	jf = A + base.B2i32(uint32(A) < 65000)
	jg = jf
	dU = jf
d9:
	*(*int32)(unsafe.Add(a, _consts[74])) = dU
	if y != C {
		dV = E
		ji = C
		goto ea
	}
	jh = C<<1 + 64
	qD = Fn1423(m, E, jh<<2)
	a = m.M
	dV = qD
	ji = jh
ea:
	*(*int32)(unsafe.Add(a, uint32(dV+y<<2))) = dT
	if z != B {
		dW = F
		jk = B
		goto eb
	}
	jj = B<<1 + 64
	qE = Fn1423(m, F, jj<<2)
	a = m.M
	dW = qE
	jk = jj
eb:
	*(*int32)(unsafe.Add(a, uint32(dW+z<<2))) = dU
	qF = *(*int32)(unsafe.Add(a, _consts[47]))
	v = *(*int64)(unsafe.Add(a, uint32(qF+bi)))
	qG = m.G0
	e = qG - 80
	m.G0 = e
	if uint64(v) < 18444492273895866368 {
		goto ec
	}
	if v&4398046511104 != 0 {
		goto ed
	}
	eo = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	*(*float64)(unsafe.Add(a, uint32(e)+64)) = eo
	cs = int64(uint64(v)>>43) & 255
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = cs
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cs
	sX = *(*int64)(unsafe.Add(a, uint32(e)+64))
	*(*int64)(unsafe.Add(a, uint32(e))) = sX
	qH = Fn3753(m, e)
	a = m.M
	if qH == 0 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = cs
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = eo
	cI = eo
	lH = cs
ee:
	if lH != 4 {
		ep = cI
		goto aQ
	}
	if base.F64_lt(cI, float64(2.251799813685248e+15)) != 0 {
		b4 = 0
		goto ef
	}
	ep = base.F64_add(cI, float64(-2.251799813685248e+15))
aQ:
	b4 = base.I32_trunc_sat_f64_s(ep)
ef:
	jl = 0
	qK = *(*int32)(unsafe.Add(a, _consts[58]))
	if uint32(b4) < uint32(qK) {
		dX = jl
		goto aR
	}
	qL = *(*int32)(unsafe.Add(a, _consts[71]))
	if uint32(qL) <= uint32(b4) {
		dX = jl
		goto aR
	}
	qM = *(*int32)(unsafe.Add(a, _consts[72]))
	qN = int32(*(*uint16)(unsafe.Add(a, uint32(qM+int32(uint32(b4)>>3)&536870910))))
	dX = qN
aR:
	Fn1488(m, dX)
	a = m.M
eg:
	m.G0 = e + 80
	W = y + 1
	X = z + 1
	aV = jg
	Y = dV
	Z = dW
	aW = jk
	aX = ji
	goto c
d4:
	qx = 0
	jc = *(*int32)(unsafe.Add(a, _consts[64]))
	if jc == qx {
		goto d7
	}
	qy = 0
	*(*int32)(unsafe.Add(a, _consts[64])) = jc + -1
	jd = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = (jd + 1) & 15
	je = jd << 4
	tp = *(*float64)(unsafe.Add(a, uint32(je)+uint32(_consts[66])))
	qz = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[67])))
	Fn3709(m, tp, qz)
	a = m.M
	goto aP
d8:
	qA = *(*int32)(unsafe.Add(a, _consts[69]))
	qB = *(*int32)(unsafe.Add(a, uint32(qA+bj)))
	qC = *(*int32)(unsafe.Add(a, uint32(D+qB<<2)))
	jg = A
	dU = qC
	goto d9
eh:
	Fn3675(m, e+48, v)
	a = m.M
	s0 = int64(*(*uint32)(unsafe.Add(a, uint32(e)+56)))
	tq = *(*float64)(unsafe.Add(a, uint32(e)+48))
	cI = tq
	lH = s0
	goto ee
H:
	Fn3735(m, v)
	a = m.M
	goto eg
ed:
	Fn3675(m, e+64, v)
	a = m.M
	sY = *(*int64)(unsafe.Add(a, uint32(e)+72))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = sY
	sZ = *(*int64)(unsafe.Add(a, uint32(e)+64))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = sZ
	qJ = Fn3753(m, e+16)
	a = m.M
	if qJ != 0 {
		goto eh
	}
	goto H
ec:
	lG = 1
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = lG
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = lG
	qI = Fn3753(m, e+32)
	a = m.M
	if qI == 0 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = v
	ep = base.F64_reinterpret_i64(v)
	goto aQ
ei:
	qW = 0
	*(*int32)(unsafe.Add(a, _consts[74])) = qW
I:
	jt = *(*int32)(unsafe.Add(a, _consts[60]))
	if jt < 1 {
		goto ej
	}
	qX = 0
	ju = jt + -1
	*(*int32)(unsafe.Add(a, _consts[60])) = ju
	qY = *(*int32)(unsafe.Add(a, _consts[61]))
	jv = qY + ju<<3
	qZ = *(*int32)(unsafe.Add(a, uint32(jv)))
	q0 = *(*int32)(unsafe.Add(a, uint32(jv)+4))
	Fn3708(m, qZ, q0)
	a = m.M
	goto I
dx:
	qT = 0
	jq = *(*int32)(unsafe.Add(a, _consts[64]))
	if jq == qT {
		goto ei
	}
	qU = 0
	*(*int32)(unsafe.Add(a, _consts[64])) = jq + -1
	jr = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = (jr + 1) & 15
	js = jr << 4
	tr = *(*float64)(unsafe.Add(a, uint32(js)+uint32(_consts[66])))
	qV = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[67])))
	Fn3709(m, tr, qV)
	a = m.M
	goto C
ek:
	ri = 0
	rj = *(*int32)(unsafe.Add(a, _consts[44]))
	if 1 < uint32(rj) {
		goto el
	}
	rk = 0
	*(*int32)(unsafe.Add(a, _consts[75])) = b5
	bo = ri
	bp = rk
aS:
	rC = 0
	d2 = *(*int32)(unsafe.Add(a, _consts[72]))
	if d2 == rC {
		goto aT
	}
	lK = *(*int64)(unsafe.Add(a, uint32(d2+-8)))
	jT = int32(1) << (uint(base.I32_wrap_i64(lK)) % 32)
	b9 = d2 - jT
	d3 = int32(int64(base.I32_wrap_i64(int64(uint64(lK)>>5))) + int64(jT))
	if 32768 < uint32(d3+4) {
		goto em
	}
	jU = 32 - base.I32_clz(d3+3)
	jV = jU & 65535 << 2
	rD = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b9+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(jU)&65535)%64))+-4))) = rD
	*(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[54]))) = b9
en:
	jZ = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = jZ
	d4 = *(*int32)(unsafe.Add(a, _consts[73]))
	if d4 == jZ {
		goto aU
	}
	lL = *(*int64)(unsafe.Add(a, uint32(d4+-8)))
	j0 = int32(1) << (uint(base.I32_wrap_i64(lL)) % 32)
	ca = d4 - j0
	d5 = int32(int64(base.I32_wrap_i64(int64(uint64(lL)>>5))) + int64(j0))
	if 32768 < uint32(d5+4) {
		goto eo
	}
	j1 = 32 - base.I32_clz(d5+3)
	j2 = j1 & 65535 << 2
	rF = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(ca+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(j1)&65535)%64))+-4))) = rF
	*(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[54]))) = ca
ep:
	cb = 0
	*(*int32)(unsafe.Add(a, _consts[76])) = cb
	*(*int32)(unsafe.Add(a, _consts[77])) = cb
	*(*int32)(unsafe.Add(a, _consts[74])) = cb
	if bp == cb {
		goto aV
	}
	lM = *(*int64)(unsafe.Add(a, uint32(bp+-8)))
	j6 = int32(1) << (uint(base.I32_wrap_i64(lM)) % 32)
	cc = bp - j6
	d6 = int32(int64(base.I32_wrap_i64(int64(uint64(lM)>>5))) + int64(j6))
	if 32768 < uint32(d6+4) {
		goto eq
	}
	j7 = 32 - base.I32_clz(d6+3)
	j8 = j7 & 65535 << 2
	rH = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(cc+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(j7)&65535)%64))+-4))) = rH
	*(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[54]))) = cc
er:
	if bo == 0 {
		goto aW
	}
	lN = *(*int64)(unsafe.Add(a, uint32(bo+-8)))
	kc = int32(1) << (uint(base.I32_wrap_i64(lN)) % 32)
	cd = bo - kc
	d7 = int32(int64(base.I32_wrap_i64(int64(uint64(lN)>>5))) + int64(kc))
	if 32768 < uint32(d7+4) {
		goto es
	}
	kd = 32 - base.I32_clz(d7+3)
	ke = kd & 65535 << 2
	rJ = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(cd+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(kd)&65535)%64))+-4))) = rJ
	*(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[54]))) = cd
et:
	if aT == 0 {
		goto aX
	}
	lO = *(*int64)(unsafe.Add(a, uint32(aT+-8)))
	ki = int32(1) << (uint(base.I32_wrap_i64(lO)) % 32)
	ce = aT - ki
	d8 = int32(int64(base.I32_wrap_i64(int64(uint64(lO)>>5))) + int64(ki))
	if 32768 < uint32(d8+4) {
		goto eu
	}
	kj = 32 - base.I32_clz(d8+3)
	kk = kj & 65535 << 2
	rL = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(ce+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(kj)&65535)%64))+-4))) = rL
	*(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[54]))) = ce
ev:
	if aU == 0 {
		goto aY
	}
	lP = *(*int64)(unsafe.Add(a, uint32(aU+-8)))
	ko = int32(1) << (uint(base.I32_wrap_i64(lP)) % 32)
	cf = aU - ko
	d9 = int32(int64(base.I32_wrap_i64(int64(uint64(lP)>>5))) + int64(ko))
	if 32768 < uint32(d9+4) {
		goto ew
	}
	kp = 32 - base.I32_clz(d9+3)
	kq = kp & 65535 << 2
	rN = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(cf+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(kp)&65535)%64))+-4))) = rN
	*(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[54]))) = cf
ex:
	if bk == 0 {
		goto aZ
	}
	lQ = *(*int64)(unsafe.Add(a, uint32(bk+-8)))
	ku = int32(1) << (uint(base.I32_wrap_i64(lQ)) % 32)
	cg = bk - ku
	ea = int32(int64(base.I32_wrap_i64(int64(uint64(lQ)>>5))) + int64(ku))
	if 32768 < uint32(ea+4) {
		goto ey
	}
	kv = 32 - base.I32_clz(ea+3)
	kw = kv & 65535 << 2
	rP = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(cg+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(kv)&65535)%64))+-4))) = rP
	*(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[54]))) = cg
ez:
	if bl == 0 {
		goto a0
	}
	lR = *(*int64)(unsafe.Add(a, uint32(bl+-8)))
	kA = int32(1) << (uint(base.I32_wrap_i64(lR)) % 32)
	ch = bl - kA
	eb = int32(int64(base.I32_wrap_i64(int64(uint64(lR)>>5))) + int64(kA))
	if 32768 < uint32(eb+4) {
		goto eA
	}
	kB = 32 - base.I32_clz(eb+3)
	kC = kB & 65535 << 2
	rR = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(ch+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(kB)&65535)%64))+-4))) = rR
	*(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[54]))) = ch
eB:
	if f == 0 {
		goto a1
	}
	lS = *(*int64)(unsafe.Add(a, uint32(f+-8)))
	kG = int32(1) << (uint(base.I32_wrap_i64(lS)) % 32)
	ci = f - kG
	ec = int32(int64(base.I32_wrap_i64(int64(uint64(lS)>>5))) + int64(kG))
	if 32768 < uint32(ec+4) {
		goto eC
	}
	kH = 32 - base.I32_clz(ec+3)
	kI = kH & 65535 << 2
	rT = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(ci+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(kH)&65535)%64))+-4))) = rT
	*(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[54]))) = ci
eD:
	rV = 0
	ed = *(*int32)(unsafe.Add(a, _consts[70]))
	if ed == rV {
		goto a2
	}
	lT = *(*int64)(unsafe.Add(a, uint32(ed+-8)))
	kM = int32(1) << (uint(base.I32_wrap_i64(lT)) % 32)
	cj = ed - kM
	ee = int32(int64(base.I32_wrap_i64(int64(uint64(lT)>>5))) + int64(kM))
	if 32768 < uint32(ee+4) {
		goto eE
	}
	kN = 32 - base.I32_clz(ee+3)
	kO = kN & 65535 << 2
	rW = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(cj+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(kN)&65535)%64))+-4))) = rW
	*(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[54]))) = cj
eF:
	kS = 0
	*(*int32)(unsafe.Add(a, _consts[70])) = kS
	if g == kS {
		goto a3
	}
	lU = *(*int64)(unsafe.Add(a, uint32(g+-8)))
	kT = int32(1) << (uint(base.I32_wrap_i64(lU)) % 32)
	ck = g - kT
	ef = int32(int64(base.I32_wrap_i64(int64(uint64(lU)>>5))) + int64(kT))
	if 32768 < uint32(ef+4) {
		goto eG
	}
	kU = 32 - base.I32_clz(ef+3)
	kV = kU & 65535 << 2
	rY = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(ck+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(kU)&65535)%64))+-4))) = rY
	*(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[54]))) = ck
eH:
	if i == 0 {
		goto a4
	}
	lV = *(*int64)(unsafe.Add(a, uint32(i+-8)))
	kZ = int32(1) << (uint(base.I32_wrap_i64(lV)) % 32)
	cl = i - kZ
	eg = int32(int64(base.I32_wrap_i64(int64(uint64(lV)>>5))) + int64(kZ))
	if 32768 < uint32(eg+4) {
		goto eI
	}
	k0 = 32 - base.I32_clz(eg+3)
	k1 = k0 & 65535 << 2
	r0 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(cl+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(k0)&65535)%64))+-4))) = r0
	*(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[54]))) = cl
eJ:
	if s == 0 {
		goto a5
	}
	lW = *(*int64)(unsafe.Add(a, uint32(s+-8)))
	k5 = int32(1) << (uint(base.I32_wrap_i64(lW)) % 32)
	cm = s - k5
	eh = int32(int64(base.I32_wrap_i64(int64(uint64(lW)>>5))) + int64(k5))
	if 32768 < uint32(eh+4) {
		goto eK
	}
	k6 = 32 - base.I32_clz(eh+3)
	k7 = k6 & 65535 << 2
	r2 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(cm+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(k6)&65535)%64))+-4))) = r2
	*(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[54]))) = cm
eL:
	if D == 0 {
		goto a6
	}
	lX = *(*int64)(unsafe.Add(a, uint32(D+-8)))
	lb = int32(1) << (uint(base.I32_wrap_i64(lX)) % 32)
	cn = D - lb
	ei = int32(int64(base.I32_wrap_i64(int64(uint64(lX)>>5))) + int64(lb))
	if 32768 < uint32(ei+4) {
		goto eM
	}
	lc = 32 - base.I32_clz(ei+3)
	ld = lc & 65535 << 2
	r4 = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(cn+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(lc)&65535)%64))+-4))) = r4
	*(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[54]))) = cn
eN:
	base.MemoryCopy(m, int32(34237504), b+224, int32(512))
	*(*int32)(unsafe.Add(a, _consts[78])) = 1
	goto am
eO:
	q4 = Fn3754(m)
	a = m.M
	q5 = *(*int32)(unsafe.Add(a, _consts[63]))
	q6 = Fn3747(m, q5)
	a = m.M
	if q4|q6 == 0 {
		goto a7
	}
J:
	jz = *(*int32)(unsafe.Add(a, _consts[60]))
	if jz < 1 {
		goto eP
	}
	q7 = 0
	jA = jz + -1
	*(*int32)(unsafe.Add(a, _consts[60])) = jA
	q8 = *(*int32)(unsafe.Add(a, _consts[61]))
	jB = q8 + jA<<3
	q9 = *(*int32)(unsafe.Add(a, uint32(jB)))
	ra = *(*int32)(unsafe.Add(a, uint32(jB)+4))
	Fn3708(m, q9, ra)
	a = m.M
	goto J
ej:
	q1 = 0
	jw = *(*int32)(unsafe.Add(a, _consts[64]))
	if jw == q1 {
		goto eO
	}
	q2 = 0
	*(*int32)(unsafe.Add(a, _consts[64])) = jw + -1
	jx = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = (jx + 1) & 15
	jy = jx << 4
	ts = *(*float64)(unsafe.Add(a, uint32(jy)+uint32(_consts[66])))
	q3 = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[67])))
	Fn3709(m, ts, q3)
	a = m.M
	goto I
a7:
	rh = Fn1492(m, f)
	a = m.M
	if rh != 0 {
		goto I
	}
	goto ek
eQ:
	re = Fn3754(m)
	a = m.M
	rf = *(*int32)(unsafe.Add(a, _consts[63]))
	rg = Fn3747(m, rf)
	a = m.M
	if re|rg != 0 {
		goto J
	}
	goto a7
eP:
	rb = 0
	jC = *(*int32)(unsafe.Add(a, _consts[64]))
	if jC == rb {
		goto eQ
	}
	rc = 0
	*(*int32)(unsafe.Add(a, _consts[64])) = jC + -1
	jD = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = (jD + 1) & 15
	jE = jD << 4
	tt = *(*float64)(unsafe.Add(a, uint32(jE)+uint32(_consts[66])))
	rd = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[67])))
	Fn3709(m, tt, rd)
	a = m.M
	goto J
el:
	aY = 0
	dY = g + 4
	G = aY
	b6 = 8
	b7 = 1
	H = aY
	aa = aY
	ab = aY
	I = aY
	J = aY
eR:
	rl = *(*int32)(unsafe.Add(a, uint32(dY)))
	if rl < -1 {
		K = G
		aZ = H
		L = aa
		N = ab
		bm = I
		bn = J
		goto k
	}
	rm = int32(*(*uint8)(unsafe.Add(a, uint32(s+b7))))
	if rm != 0 {
		K = G
		aZ = H
		L = aa
		N = ab
		bm = I
		bn = J
		goto k
	}
	rn = *(*int32)(unsafe.Add(a, _consts[45]))
	ae = *(*int64)(unsafe.Add(a, uint32(rn+b6)))
	if ae == 0 {
		K = G
		aZ = H
		L = aa
		N = ab
		bm = I
		bn = J
		goto k
	}
	if 18444492273895866367 < uint64(ae) {
		goto eS
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ae
a8:
	s1 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s1
	s2 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s2
	jG = b + 16
	cJ = *(*float64)(unsafe.Add(a, uint32(jG)))
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+8))
	if jH != 4 {
		me = cJ
		goto eT
	}
	if base.F64_lt(cJ, float64(2.251799813685248e+15)) != 0 {
		goto a9
	}
	me = base.F64_add(cJ, float64(-2.251799813685248e+15))
eT:
	jI = 1
	jJ = base.I32_trunc_sat_f64_s(me)
	if jJ < jI {
		goto a9
	}
	ro = *(*int32)(unsafe.Add(a, _consts[58]))
	if uint32(jJ) < uint32(ro) {
		jK = jI
		goto eU
	}
a9:
	rp = Fn3733(m, cJ, jH)
	a = m.M
	jK = rp
eU:
	if jK == 0 {
		K = G
		aZ = H
		L = aa
		N = ab
		bm = I
		bn = J
		goto k
	}
	if G != J {
		dZ = ab
		jM = J
		goto eV
	}
	jL = J<<1 + 64
	rq = Fn1423(m, ab, jL<<2)
	a = m.M
	dZ = rq
	jM = jL
eV:
	*(*int32)(unsafe.Add(a, uint32(dZ+G<<2))) = b7
	rr = *(*int32)(unsafe.Add(a, _consts[45]))
	af = *(*int64)(unsafe.Add(a, uint32(rr+b6)))
	if 18444492273895866367 < uint64(af) {
		goto eW
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = af
	eq = base.F64_reinterpret_i64(af)
ba:
	b8 = base.I32_trunc_sat_f64_s(eq)
eX:
	jO = 0
	rs = *(*int32)(unsafe.Add(a, _consts[58]))
	if uint32(b8) < uint32(rs) {
		d0 = jO
		goto bb
	}
	rt = *(*int32)(unsafe.Add(a, _consts[71]))
	if uint32(rt) <= uint32(b8) {
		d0 = jO
		goto bb
	}
	ru = *(*int32)(unsafe.Add(a, _consts[72]))
	rv = int32(*(*uint16)(unsafe.Add(a, uint32(ru+int32(uint32(b8)>>3)&536870910))))
	d0 = rv
bb:
	if H != I {
		d1 = aa
		jQ = I
		goto eY
	}
	jP = I<<1 + 64
	rw = Fn1423(m, aa, jP<<2)
	a = m.M
	d1 = rw
	jQ = jP
eY:
	jR = 1
	*(*int32)(unsafe.Add(a, uint32(d1+H<<2))) = d0
	K = G + jR
	aZ = H + jR
	L = d1
	N = dZ
	bm = jQ
	bn = jM
k:
	jS = b7 + 1
	rx = *(*int32)(unsafe.Add(a, _consts[44]))
	if uint32(jS) < uint32(rx) {
		dY = dY + 4
		G = K
		b6 = b6 + 8
		b7 = jS
		H = aZ
		aa = L
		ab = N
		I = bm
		J = bn
		goto eR
	}
	ry = 0
	*(*int32)(unsafe.Add(a, _consts[75])) = K + b5
	if K == ry {
		bo = L
		bp = N
		goto aS
	}
	h = 3
	*(*int64)(unsafe.Add(a, _consts[79])) = h
	*(*int64)(unsafe.Add(a, _consts[80])) = h
	*(*float64)(unsafe.Add(a, _consts[81])) = md
	*(*int64)(unsafe.Add(a, _consts[82])) = h
	*(*int64)(unsafe.Add(a, _consts[83])) = h
	*(*int64)(unsafe.Add(a, _consts[84])) = h
	*(*int64)(unsafe.Add(a, _consts[85])) = h
	*(*int64)(unsafe.Add(a, _consts[86])) = h
	*(*int64)(unsafe.Add(a, _consts[87])) = h
	*(*int64)(unsafe.Add(a, _consts[88])) = h
	*(*int64)(unsafe.Add(a, _consts[89])) = h
	*(*int64)(unsafe.Add(a, _consts[90])) = h
	*(*int64)(unsafe.Add(a, _consts[91])) = h
	*(*int64)(unsafe.Add(a, _consts[50])) = h
	rz = 0
	*(*int64)(unsafe.Add(a, _consts[51])) = h
	*(*float64)(unsafe.Add(a, _consts[92])) = base.F64_convert_i32_u(bl)
	*(*float64)(unsafe.Add(a, _consts[93])) = base.F64_convert_i32_u(b5)
	*(*float64)(unsafe.Add(a, _consts[94])) = base.F64_convert_i32_u(bk)
	*(*float64)(unsafe.Add(a, _consts[95])) = base.F64_convert_i32_u(dR)
	*(*float64)(unsafe.Add(a, _consts[96])) = base.F64_convert_i32_u(aU)
	*(*float64)(unsafe.Add(a, _consts[97])) = base.F64_convert_i32_u(dQ)
	*(*float64)(unsafe.Add(a, _consts[98])) = base.F64_convert_i32_u(aT)
	*(*float64)(unsafe.Add(a, _consts[99])) = base.F64_convert_i32_u(aZ)
	*(*float64)(unsafe.Add(a, _consts[100])) = base.F64_convert_i32_u(L)
	*(*float64)(unsafe.Add(a, _consts[52])) = base.F64_convert_i32_u(K)
	*(*float64)(unsafe.Add(a, _consts[53])) = base.F64_convert_i32_u(N)
	rA = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*float64)(unsafe.Add(a, _consts[101])) = base.F64_convert_i32_u(rA)
	rB = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*float64)(unsafe.Add(a, _consts[103])) = base.F64_convert_i32_u(rB)
	m.Host.Op(m, int32(15), int32(14))
	a = m.M
	bo = L
	bp = N
	goto aS
eS:
	if ae&4398046511104 != 0 {
		jF = b + 736
		*(*int64)(unsafe.Add(a, uint32(jF)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(jF))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ae)), float64(2.251799813685248e+15))
		goto a8
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = int64(uint64(ae)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_wrap_i64(ae))
	goto a8
eW:
	if af&4398046511104 == 0 {
		goto eZ
	}
	jN = b + 192
	*(*int64)(unsafe.Add(a, uint32(jN)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(jN))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(af)), float64(2.251799813685248e+15))
	s3 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+200)))
	tu = *(*float64)(unsafe.Add(a, uint32(b)+192))
	cK = tu
	lJ = s3
e0:
	if lJ != 4 {
		eq = cK
		goto ba
	}
	if base.F64_lt(cK, float64(2.251799813685248e+15)) != 0 {
		b8 = 0
		goto eX
	}
	eq = base.F64_add(cK, float64(-2.251799813685248e+15))
	goto ba
eZ:
	lI = int64(uint64(af)>>43) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = lI
	mf = base.F64_convert_i32_u(base.I32_wrap_i64(af))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = mf
	cK = mf
	lJ = lI
	goto e0
aT:
	goto en
em:
	jW = 16
	jX = 32 - base.I32_clz(int32(uint32(d3+65543)>>(uint(jW)%32))+-1)
	jY = jX & 65535 << 2
	rE = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b9+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(jX)&65535)%64))<<(uint(jW)%32)+-4))) = rE
	*(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[62]))) = b9
	goto aT
aU:
	goto ep
eo:
	j3 = 16
	j4 = 32 - base.I32_clz(int32(uint32(d5+65543)>>(uint(j3)%32))+-1)
	j5 = j4 & 65535 << 2
	rG = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(ca+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(j4)&65535)%64))<<(uint(j3)%32)+-4))) = rG
	*(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[62]))) = ca
	goto aU
aV:
	goto er
eq:
	j9 = 16
	ka = 32 - base.I32_clz(int32(uint32(d6+65543)>>(uint(j9)%32))+-1)
	kb = ka & 65535 << 2
	rI = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(cc+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(ka)&65535)%64))<<(uint(j9)%32)+-4))) = rI
	*(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[62]))) = cc
	goto aV
aW:
	goto et
es:
	kf = 16
	kg = 32 - base.I32_clz(int32(uint32(d7+65543)>>(uint(kf)%32))+-1)
	kh = kg & 65535 << 2
	rK = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(cd+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(kg)&65535)%64))<<(uint(kf)%32)+-4))) = rK
	*(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[62]))) = cd
	goto aW
aX:
	goto ev
eu:
	kl = 16
	km = 32 - base.I32_clz(int32(uint32(d8+65543)>>(uint(kl)%32))+-1)
	kn = km & 65535 << 2
	rM = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(ce+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(km)&65535)%64))<<(uint(kl)%32)+-4))) = rM
	*(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[62]))) = ce
	goto aX
aY:
	goto ex
ew:
	kr = 16
	ks = 32 - base.I32_clz(int32(uint32(d9+65543)>>(uint(kr)%32))+-1)
	kt = ks & 65535 << 2
	rO = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(cf+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(ks)&65535)%64))<<(uint(kr)%32)+-4))) = rO
	*(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[62]))) = cf
	goto aY
aZ:
	goto ez
ey:
	kx = 16
	ky = 32 - base.I32_clz(int32(uint32(ea+65543)>>(uint(kx)%32))+-1)
	kz = ky & 65535 << 2
	rQ = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(cg+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(ky)&65535)%64))<<(uint(kx)%32)+-4))) = rQ
	*(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[62]))) = cg
	goto aZ
a0:
	goto eB
eA:
	kD = 16
	kE = 32 - base.I32_clz(int32(uint32(eb+65543)>>(uint(kD)%32))+-1)
	kF = kE & 65535 << 2
	rS = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(ch+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(kE)&65535)%64))<<(uint(kD)%32)+-4))) = rS
	*(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[62]))) = ch
	goto a0
a1:
	goto eD
eC:
	kJ = 16
	kK = 32 - base.I32_clz(int32(uint32(ec+65543)>>(uint(kJ)%32))+-1)
	kL = kK & 65535 << 2
	rU = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(ci+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(kK)&65535)%64))<<(uint(kJ)%32)+-4))) = rU
	*(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[62]))) = ci
	goto a1
a2:
	goto eF
eE:
	kP = 16
	kQ = 32 - base.I32_clz(int32(uint32(ee+65543)>>(uint(kP)%32))+-1)
	kR = kQ & 65535 << 2
	rX = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(cj+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(kQ)&65535)%64))<<(uint(kP)%32)+-4))) = rX
	*(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[62]))) = cj
	goto a2
a3:
	goto eH
eG:
	kW = 16
	kX = 32 - base.I32_clz(int32(uint32(ef+65543)>>(uint(kW)%32))+-1)
	kY = kX & 65535 << 2
	rZ = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(ck+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(kX)&65535)%64))<<(uint(kW)%32)+-4))) = rZ
	*(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[62]))) = ck
	goto a3
a4:
	goto eJ
eI:
	k2 = 16
	k3 = 32 - base.I32_clz(int32(uint32(eg+65543)>>(uint(k2)%32))+-1)
	k4 = k3 & 65535 << 2
	r1 = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(cl+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(k3)&65535)%64))<<(uint(k2)%32)+-4))) = r1
	*(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[62]))) = cl
	goto a4
a5:
	goto eL
eK:
	k8 = 16
	k9 = 32 - base.I32_clz(int32(uint32(eh+65543)>>(uint(k8)%32))+-1)
	la = k9 & 65535 << 2
	r3 = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(cm+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(k9)&65535)%64))<<(uint(k8)%32)+-4))) = r3
	*(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[62]))) = cm
	goto a5
a6:
	goto eN
eM:
	le = 16
	lf = 32 - base.I32_clz(int32(uint32(ei+65543)>>(uint(le)%32))+-1)
	lg = lf & 65535 << 2
	r5 = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(cn+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(lf)&65535)%64))<<(uint(le)%32)+-4))) = r5
	*(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[62]))) = cn
	goto a6
}
func Fn1547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var c, aD, dO, dP, dQ, dR, dS, dT, bz, bA, dU, dV, bB, aE, dW, dX int64
	var bC, bD, aF, bE, aG, bF, bG, Z, bH, bI, bJ, dY, dZ, d0, bK, aH int64
	var d1, d2, bL, bM, aI, bN, aJ, bO, bP, aa, bQ, bR, bS, d3, bT, bU int64
	var d4, d5, d6, d7, bV, bW, bX, bY, bZ, b0, b1, b2, d8, d9, b3, b4 int64
	var ea, eb, ec, ed, b5, l, b6, aK, ee, ef, eg, eh, ei, ej, ek, el int64
	var em, b7, en, eo, ep, eq, er, es, et, eu, ev, ew, b8, ex, ey, ez int64
	var eA, eB, b9, eC, eD, eE, eF, eG, eH, eI, aL, eJ, eK, ca, cb, eL int64
	var eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, cc, aM, eY, eZ int64
	var cd, ce, aN, cf, aO, cg, ch, ab, ci, cj, ck, e0, e1, e2, cl, aP int64
	var e3, e4, cm, cn, aQ, co, aR, cp, cq, ac, cr, cs, ct, e5, e6, e7 int64
	var ad, e8, e9, n, cu, aS, cv, cw, o, cx, fa, fb, fc, fd, fe, ff int64
	var fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv int64
	var fw, fx, cy, cz, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ int64
	var fK, fL, fM, fN, fO, fP, cA, fQ, fR, fS, fT, fU, cB, cC, p, cD int64
	var cE, fV, fW, fX, fY, K, cF, fZ, f0, f1, f2, f3, cG, q, cH, f4 int64
	var f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk int64
	var gl, gm, gn, gp, gq, gr, gs, cI, cJ, cK, cL, gt, gu, gv, gw, gx int64
	var gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK int64
	var gL, b, j, gM, gN, gO, gP, gQ, gR, ae, af, ag, L, cM, gS, cN int32
	var cO, cP, gT, t, N, gU, gV, gW, aT, gX, ah, aU, u, gY, gZ, g0 int32
	var g1, g2, aV, g3, g4, g5, g6, cQ, ai, aW, v, g7, g8, g9, ha, hb int32
	var w, O, hc, hd, he, aX, hf, aj, aY, x, hg, hh, hi, hj, hk, aZ int32
	var hl, hm, hn, ho, P, cR, ak, al, cS, cT, Q, hp, hq, hr, cU, hs int32
	var ht, hu, cV, hv, hw, hx, hy, hz, hA, cW, hB, hC, hD, hE, hF, hG int32
	var hH, cX, a0, cY, am, a1, hI, hJ, hK, cZ, c0, hL, c1, c2, an, hM int32
	var hN, hO, y, c3, ao, R, a2, hP, hQ, hR, c4, a3, a4, hS, hT, hU int32
	var hV, a5, hW, hX, hY, hZ, a6, ap, aq, r, h0, c5, c6, c7, h1, z int32
	var S, h2, h3, h4, a7, h5, ar, a8, A, h6, h7, h8, h9, ia, a9, ib int32
	var ic, id, ie, c8, as, ba, B, ig, ih, ii, ij, ik, C, T, il, im int32
	var in, bb, io, at, bc, D, ip, iq, ir, is, it, bd, iu, iv, iw, ix int32
	var U, c9, au, av, da, db, V, be, iy, iz, dc, dd, bf, de, iA, iB int32
	var df, iC, iD, E, W, bg, iE, iF, e, iG, iH, dg, aw, dh, bh, ax int32
	var di, dj, iI, iJ, dk, dl, F, g, dm, bi, iK, iL, iM, iN, iO, iP int32
	var iQ, dn, iR, do, dp, iS, iT, X, dq, bj, iU, iV, dr, iW, ds, iX int32
	var ay, iY, dt, iZ, i0, i1, du, bk, bl, dv, bm, bn, az, dw, dx, bo int32
	var aA, s, bp, G, bq, h, dy, br, i2, i3, i4, bs, i5, i6, bt, i7 int32
	var i8, bu, i9, ja, jb, bv, jc, aB, jd, d, je, dz, dA, H, i, dB int32
	var bw, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, I, dC, dD, aC, jp int32
	var jq, f, jr int32
	var k, js, jt, dE, dF, dG, ju, dH, dI, dJ, bx, jv, dK, jw, by, dL float64
	var dM, jx, Y, jy, jz, jA, J, jB, dN, jC float64
	_, _, _, _, _, _, _, _, _, _, _, _ = gV, g3, g6, hd, hl, ho, h3, ib, ie, im, iu, ix
	c = 0
	gL = m.G0
	b = gL - 1536
	m.G0 = b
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
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	j = base.I32_wrap_i64(aD)
	if j&-129 != 67 {
		goto Q
	}
	dO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dP
	gM = Fn1684(m, l0, b)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	f = gM
b:
	m.G0 = b + 1536
	return f
m:
	Fn3694(m, 42, 50208)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	k = *(*float64)(unsafe.Add(a, uint32(l1)))
	if j != 1 {
		goto R
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aD
	if aD != 1 {
		goto S
	}
	dE = k
	dF = k
T:
	dG = base.F64_sub(dF, dE)
	if base.F64_eq(dG, dG) != 0 {
		goto U
	}
	bz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bz
	bA = 4648066659167240192
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bz
	gQ = Fn1683(m, l0, b+16)
	a = m.M
	gR = m.ExcPending
	if gR == 0 {
		f = gQ
		goto b
	}
a:
	return 0
R:
	switch j + -2 {
	case 0:
		goto V
	default:
	case 5:
		goto W
	}
A:
	b1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = b1
	b2 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = b2
	ju = *(*float64)(unsafe.Add(a, uint32(l1)))
	hz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	d9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = d8
	hA = Fn3804(m, b+1136, b+1120)
	a = m.M
	if hz != 7 {
		goto g
	}
	if hA != 0 {
		goto g
	}
	cW = base.I32_trunc_sat_f64_u(ju)
	if cW == 0 {
		goto g
	}
	hB = 0
	hC = *(*int32)(unsafe.Add(a, _consts[1]))
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(hC+cW)+4)))
	if hD&4 == hB {
		goto g
	}
	b3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = b3
	b4 = 4677131149535870976
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = b4
	ea = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = b3
	Fn1777(m, b+1472, b+1104, b+1088, -1663660735)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ed
	hF = Fn1683(m, l0, b+1072)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	f = hF
	goto b
S:
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dR
	Fn1523(m, b+1520, b+96)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dT
	js = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	Fn1523(m, b+1504, b+80)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	jt = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	dE = jt
	dF = js
	goto T
U:
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	af = ae + l0
	ag = *(*int32)(unsafe.Add(a, uint32(af)+8))
	L = *(*int32)(unsafe.Add(a, uint32(af)))
	cM = L + 25
	gS = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if cM <= gS {
		Q = l0
		goto n
	}
	cN = cM << 1
	cO = cN << (uint(ag) % 32)
	cP = int32(int64(cO) + int64(int32(12)))
	if uint32(cP) < 8193 {
		goto X
	}
	gT = m.G0
	t = gT - 32
	m.G0 = t
	N = cP
B:
	gU = *(*int32)(unsafe.Add(a, _consts[58]))
	if gU != 0 {
		goto Y
	}
	Fn3698(m)
	a = m.M
	goto B
n:
	if ag == 0 {
		goto Z
	}
	bT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bT
	bU = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bU
	d4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bT
	Fn1867(m, b+1472, b+64, b+48)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d7
	hq = Fn1683(m, Q, b+32)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	f = hq
	goto b
h:
	cR = 2147483647
	if uint32(P) < uint32(cR) {
		goto aa
	}
	ak = cR
ab:
	al = ae + ak
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = cN
	*(*int32)(unsafe.Add(a, uint32(al))) = L
	cS = L << (uint(ag&31) % 32)
	if cS == 0 {
		Q = ak
		goto n
	}
	cT = 12
	base.MemoryCopy(m, al+cT, af+cT, cS)
	Q = ak
	goto n
X:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(cO)+int64(int32(19))))>>3))+uint32(_consts[104]))))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(cQ<<1)+uint32(_consts[36]))))
	aW = cQ * 12
	v = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[37])))
	g7 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[38])))
	if uint32(g7) <= uint32(v) {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[37]))) = v + ai
	g8 = 0
	g9 = *(*int32)(unsafe.Add(a, _consts[39]))
	ha = 254
	*(*uint8)(unsafe.Add(a, uint32(g9+int32(uint32(v)>>4)))) = uint8(ha)
	if ai == g8 {
		P = v
		goto h
	}
	base.MemoryFill(m, ae+v, int32(0), ai)
	P = v
	goto h
ad:
	P = aV
	goto h
ae:
	g3 = 0
	g4 = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(t+16))) = g4
	*(*int32)(unsafe.Add(a, uint32(t))) = N
	dY = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = int64(uint64(dY) >> 20)
	g5 = *(*int32)(unsafe.Add(a, _consts[106]))
	g6 = Fn3668(m, g5, 33562026, t)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = t + 32
	goto ad
af:
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[37]))) = u + ah
	gZ = *(*int32)(unsafe.Add(a, _consts[39]))
	g0 = -2
	*(*uint8)(unsafe.Add(a, uint32(gZ+int32(uint32(u)>>4)))) = uint8(g0)
	if ah == 0 {
		aV = u
		goto o
	}
	g1 = 0
	g2 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, g2+u, g1, ah)
	aV = u
	goto o
Y:
	gV = 0
	dU = *(*int64)(unsafe.Add(a, _consts[107]))
	dV = *(*int64)(unsafe.Add(a, _consts[108]))
	bB = dU + dV
	aE = int64(*(*uint32)(unsafe.Add(a, _consts[109])))
	dW = *(*int64)(unsafe.Add(a, _consts[110]))
	if dW < 51 {
		aG = aE
		goto ag
	}
	dX = *(*int64)(unsafe.Add(a, _consts[111]))
	bC = dX << 1
	bD = 134217728
	if bC < bD {
		goto ah
	}
	aF = bD
ai:
	if aE < aF {
		goto aj
	}
	bE = aE
ak:
	aG = bE
ag:
	bF = 134217728
	bG = int64(*(*uint32)(unsafe.Add(a, _consts[71])))
	if uint64(bG) < uint64(bF) {
		goto al
	}
	Z = 0
am:
	bH = 1048576
	if uint64(bH) < uint64(Z) {
		goto an
	}
	bI = bH
ao:
	if uint64(Z) < uint64(aG) {
		goto ap
	}
	bJ = aG
aq:
	if bB < bJ {
		goto ar
	}
	*(*int64)(unsafe.Add(a, _consts[107])) = 0
	Fn3717(m, bB)
	a = m.M
ar:
	if uint32(N) < 8193 {
		goto as
	}
	gW = Fn3718(m, N, 0)
	a = m.M
	aV = gW
	goto o
ah:
	aF = bC
	goto ai
aj:
	bE = aF
	goto ak
al:
	Z = int64(uint64(bF-bG) >> 2)
	goto am
an:
	bI = Z
	goto ao
ap:
	bJ = bI
	goto aq
as:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(N+7)>>3))+uint32(_consts[104]))))
	gX = Fn3716(m, aT)
	a = m.M
	if gX == 0 {
		goto ae
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(aT<<1)+uint32(_consts[36]))))
	aU = aT * 12
	u = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[37])))
	gY = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[38])))
	if uint32(gY) <= uint32(u) {
		N = ah
		goto B
	}
	goto af
ac:
	hb = m.G0
	w = hb - 32
	m.G0 = w
	O = ai
C:
	hc = *(*int32)(unsafe.Add(a, _consts[58]))
	if hc != 0 {
		goto at
	}
	Fn3698(m)
	a = m.M
	goto C
au:
	P = aZ
	goto h
av:
	hl = 0
	hm = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(w+16))) = hm
	*(*int32)(unsafe.Add(a, uint32(w))) = O
	d3 = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = int64(uint64(d3) >> 20)
	hn = *(*int32)(unsafe.Add(a, _consts[106]))
	ho = Fn3668(m, hn, 33562026, w)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = w + 32
	goto au
aw:
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[37]))) = x + aj
	hh = *(*int32)(unsafe.Add(a, _consts[39]))
	hi = -2
	*(*uint8)(unsafe.Add(a, uint32(hh+int32(uint32(x)>>4)))) = uint8(hi)
	if aj == 0 {
		aZ = x
		goto p
	}
	hj = 0
	hk = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, hk+x, hj, aj)
	aZ = x
	goto p
at:
	hd = 0
	dZ = *(*int64)(unsafe.Add(a, _consts[107]))
	d0 = *(*int64)(unsafe.Add(a, _consts[108]))
	bK = dZ + d0
	aH = int64(*(*uint32)(unsafe.Add(a, _consts[109])))
	d1 = *(*int64)(unsafe.Add(a, _consts[110]))
	if d1 < 51 {
		aJ = aH
		goto ax
	}
	d2 = *(*int64)(unsafe.Add(a, _consts[111]))
	bL = d2 << 1
	bM = 134217728
	if bL < bM {
		goto ay
	}
	aI = bM
az:
	if aH < aI {
		goto aA
	}
	bN = aH
aB:
	aJ = bN
ax:
	bO = 134217728
	bP = int64(*(*uint32)(unsafe.Add(a, _consts[71])))
	if uint64(bP) < uint64(bO) {
		goto aC
	}
	aa = 0
aD:
	bQ = 1048576
	if uint64(bQ) < uint64(aa) {
		goto aE
	}
	bR = bQ
aF:
	if uint64(aa) < uint64(aJ) {
		goto aG
	}
	bS = aJ
aH:
	if bK < bS {
		goto aI
	}
	*(*int64)(unsafe.Add(a, _consts[107])) = 0
	Fn3717(m, bK)
	a = m.M
aI:
	if uint32(O) < 8193 {
		goto aJ
	}
	he = Fn3718(m, O, 0)
	a = m.M
	aZ = he
	goto p
ay:
	aI = bL
	goto az
aA:
	bN = aI
	goto aB
aC:
	aa = int64(uint64(bO-bP) >> 2)
	goto aD
aE:
	bR = aa
	goto aF
aG:
	bS = bR
	goto aH
aJ:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(O+7)>>3))+uint32(_consts[104]))))
	hf = Fn3716(m, aX)
	a = m.M
	if hf == 0 {
		goto av
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(aX<<1)+uint32(_consts[36]))))
	aY = aX * 12
	x = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[37])))
	hg = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[38])))
	if uint32(hg) <= uint32(x) {
		O = aj
		goto C
	}
	goto aw
aa:
	ak = P
	goto ab
Z:
	cU = ae + Q
	hs = Fn3791(m, cU+L+12, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cU))) = hs + L
	f = Q
	goto b
V:
	cV = base.I32_trunc_sat_f64_u(k)
	if cV != 1 {
		goto aK
	}
	bX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bX
	bY = 4648137027911417856
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bX
	hv = Fn1683(m, l0, b+1168)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	f = hv
	goto b
W:
	if base.I32_trunc_sat_f64_u(k) != 0 {
		goto A
	}
	bV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bV
	bW = 4648066659167240192
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bV
	ht = Fn1683(m, l0, b+1152)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	f = ht
	goto b
aK:
	if cV != 0 {
		goto A
	}
	bZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bZ
	b0 = 4648207396655595520
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bZ
	hx = Fn1683(m, l0, b+1184)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	f = hx
	goto b
g:
	dH = *(*float64)(unsafe.Add(a, uint32(l6)))
	if l4&(l4+-1) != 0 {
		goto D
	}
	if l4 < 1 {
		goto D
	}
	hH = 0
	cX = *(*int32)(unsafe.Add(a, _consts[1]))
	a0 = cX + base.I32_trunc_sat_f64_u(dH)
	dI = *(*float64)(unsafe.Add(a, uint32(l1)))
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cY = base.I32_wrap_i64(b5)
	am = hH
	a1 = cX
aL:
	hI = *(*int32)(unsafe.Add(a, uint32(a0)))
	if uint32(hI) <= uint32(am) {
		goto q
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	if uint32(hJ) <= uint32(am) {
		goto q
	}
	hK = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	l = *(*int64)(unsafe.Add(a, uint32(a1+hK)))
	if l == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(l) {
		goto aM
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = l
r:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aK
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ee
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	if aK != 1 {
		goto aN
	}
	if b5 != 1 {
		goto i
	}
	if base.F64_eq(dJ, dI) != 0 {
		goto m
	}
i:
	c1 = am + 1
	if l4 != c1 {
		am = c1
		a1 = a1 + 8
		goto aL
	}
D:
	bx = base.F64_convert_i32_s(l4)
	if -1 < l4 {
		an = l4
		goto aO
	}
	if base.F64_gt(bx, float64(0)) != 0 {
		goto aP
	}
	c2 = 0
aQ:
	an = c2
aO:
	if 2147483646 < uint32(an) {
		goto E
	}
	if base.F64_ne(bx, base.F64_convert_i32_u(an)) != 0 {
		goto E
	}
	ej = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ek
	Fn3771(m, base.I32_trunc_sat_f64_u(dH), an, b+976)
	a = m.M
	el = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = em
aR:
	es = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = et
	Fn1707(m, b+1520, b+960)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	jv = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	if base.F64_eq(jv, float64(0)) != 0 {
		goto aS
	}
	hO = 0
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	c3 = 91
	ao = Fn2043(m, l0, 1)
	a = m.M
	R = y + ao
	a2 = *(*int32)(unsafe.Add(a, uint32(R)))
	hP = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if hP == hO {
		goto aT
	}
	*(*uint16)(unsafe.Add(a, uint32(R+a2<<1)+12)) = uint16(c3)
aU:
	*(*int32)(unsafe.Add(a, uint32(R))) = a2 + 1
	hQ = *(*int32)(unsafe.Add(a, uint32(y+ao)))
	eu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ev
	Fn1760(m, b+1520, b+336)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	dK = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	if base.F64_gt(dK, float64(0)) == 0 {
		de = ao
		goto F
	}
	c4 = l4 + 1
	ew = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	jw = *(*float64)(unsafe.Add(a, uint32(l5)))
	a3 = 0
	by = float64(0)
	a4 = ao
aV:
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = by
	b8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = b8
	ex = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b8
	Fn1762(m, b+1456, b+320, b+304)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	b9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = b9
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = by
	eC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b9
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eI
	Fn1546(m, b+1520, b+288, b+272, b+256, b+240)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	dL = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	if ew != 0 {
		goto aW
	}
	if base.I32_trunc_sat_f64_u(jw) == 0 {
		a5 = a4
		goto aX
	}
aW:
	eJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eK
	hU = Fn2048(m, a4, c4, b+224)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	a5 = hU
aX:
	if base.I32_wrap_i64(aL) != 0 {
		goto G
	}
	if base.I32_trunc_sat_f64_u(dL) != 0 {
		goto G
	}
	ca = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ca
	cb = 4648066659167240192
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ca
	hW = Fn1683(m, a5, b+128)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	a6 = hW
aY:
	ap = y + a6
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	r = *(*int32)(unsafe.Add(a, uint32(ap)))
	h0 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if r < h0 {
		V = a6
		goto s
	}
	c5 = r<<1 + 2
	c6 = c5 << (uint(aq) % 32)
	c7 = int32(int64(c6) + int64(int32(12)))
	if uint32(c7) < 8193 {
		goto aZ
	}
	h1 = m.G0
	z = h1 - 32
	m.G0 = z
	S = c7
H:
	h2 = *(*int32)(unsafe.Add(a, _consts[58]))
	if h2 != 0 {
		goto a0
	}
	Fn3698(m)
	a = m.M
	goto H
q:
	b6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = b6
	goto r
aM:
	if l&4398046511104 != 0 {
		cZ = b + 1520
		*(*int64)(unsafe.Add(a, uint32(cZ)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cZ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto r
aN:
	c0 = base.I32_wrap_i64(aK)
	if c0&-129 != 67 {
		goto a1
	}
	if cY&-129 == 67 {
		goto a2
	}
a1:
	if c0 != cY {
		goto i
	}
	if base.I32_trunc_sat_f64_u(dJ) != base.I32_trunc_sat_f64_u(dI) {
		goto i
	}
	goto m
a2:
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ei
	hL = Fn3787(m, b+1056, b+1040)
	a = m.M
	if hL != 0 {
		goto m
	}
	goto i
aP:
	c2 = -1
	goto aQ
E:
	b7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = b7
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = bx
	en = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = b7
	eq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = er
	Fn1764(m, b+1472, b+1024, b+1008, b+992)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	goto aR
aS:
	df = 123
	iC = 0
	iD = *(*int32)(unsafe.Add(a, _consts[1]))
	E = Fn2043(m, l0, 1)
	a = m.M
	W = iD + E
	bg = *(*int32)(unsafe.Add(a, uint32(W)))
	iE = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if iE == iC {
		goto a3
	}
	*(*uint16)(unsafe.Add(a, uint32(W+bg<<1)+12)) = uint16(df)
a4:
	*(*int32)(unsafe.Add(a, uint32(W))) = bg + 1
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ad
	iF = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	iG = *(*int32)(unsafe.Add(a, uint32(E+e)))
	e8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	e9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ad
	iH = Fn3804(m, b+944, b+928)
	a = m.M
	if iH != 0 {
		goto a5
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 72
	jx = *(*float64)(unsafe.Add(a, uint32(l3)))
	dg = base.I32_trunc_sat_f64_u(jx)
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(dg)
	aw = e + dg
	dh = *(*int32)(unsafe.Add(a, uint32(aw)))
	if dh < 1 {
		aC = E
		goto t
	}
	bh = e
	ax = 0
	di = dh
	dj = E
a6:
	if uint32(di) <= uint32(ax) {
		goto u
	}
	iI = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if uint32(iI) <= uint32(ax) {
		goto u
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	n = *(*int64)(unsafe.Add(a, uint32(bh+iJ)))
	if n == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(n) {
		goto a7
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = n
v:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aS
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aS
	if base.I32_wrap_i64(aS) != 1 {
		goto a8
	}
	switch j + -67 {
	case 0:
		goto I
	case 1, 2, 3, 4:
		goto a9
	case 5:
		goto ba
	default:
	}
	if j == 195 {
		goto I
	}
a9:
	fi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fl
	Fn1759(m, b+1520, b+496, b+480)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fn
w:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cz
	fy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cz
	fG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fN
	dn = Fn2044(m, dj, b+464, b+448, b+432, b+416, b+400, l4+1, b+384, b+368)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	do = ax + 1
	dp = *(*int32)(unsafe.Add(a, uint32(aw)))
	if do < dp {
		bh = bh + 8
		ax = do
		di = dp
		dj = dn
		goto a6
	}
	aC = dn
t:
	gJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gK
	jp = Fn2046(m, aC, iG, 125, l4, b+352)
	a = m.M
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	f = jp
	goto b
aT:
	*(*uint8)(unsafe.Add(a, uint32(R+a2)+12)) = uint8(c3)
	goto aU
F:
	e6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e7
	iA = Fn2046(m, de, hQ, 93, l4, b+112)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	f = iA
	goto b
bb:
	de = V
	goto F
G:
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aL
	eL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aL
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = eL
	eO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eV
	hY = Fn1547(m, a5, b+208, b+192, b+176, c4, b+160, b+144)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	a6 = hY
	goto aY
s:
	be = y + V
	if aq == 0 {
		goto bc
	}
	iy = 44
	*(*uint16)(unsafe.Add(a, uint32(be+r<<1)+12)) = uint16(iy)
bd:
	dc = 1
	*(*int32)(unsafe.Add(a, uint32(be))) = r + dc
	dd = a3 + dc
	if dd < a3 {
		goto be
	}
	bf = dd
bf:
	dM = base.F64_convert_i32_s(bf)
	if base.F64_gt(dK, dM) != 0 {
		a3 = bf
		by = dM
		a4 = V
		goto aV
	}
	goto bb
j:
	c9 = 2147483647
	if uint32(U) < uint32(c9) {
		goto bg
	}
	au = c9
bh:
	av = y + au
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = c5
	*(*int32)(unsafe.Add(a, uint32(av))) = r
	da = r << (uint(aq&31) % 32)
	if da == 0 {
		V = au
		goto s
	}
	db = 12
	base.MemoryCopy(m, av+db, ap+db, da)
	V = au
	goto s
aZ:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(c6)+int64(int32(19))))>>3))+uint32(_consts[104]))))
	as = int32(*(*uint16)(unsafe.Add(a, uint32(c8<<1)+uint32(_consts[36]))))
	ba = c8 * 12
	B = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[37])))
	ig = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[38])))
	if uint32(ig) <= uint32(B) {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[37]))) = B + as
	ih = 0
	ii = *(*int32)(unsafe.Add(a, _consts[39]))
	ij = 254
	*(*uint8)(unsafe.Add(a, uint32(ii+int32(uint32(B)>>4)))) = uint8(ij)
	if as == ih {
		U = B
		goto j
	}
	base.MemoryFill(m, y+B, int32(0), as)
	U = B
	goto j
bj:
	U = a9
	goto j
bk:
	ib = 0
	ic = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(z+16))) = ic
	*(*int32)(unsafe.Add(a, uint32(z))) = S
	e0 = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = int64(uint64(e0) >> 20)
	id = *(*int32)(unsafe.Add(a, _consts[106]))
	ie = Fn3668(m, id, 33562026, z)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.G0 = z + 32
	goto bj
bl:
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[37]))) = A + ar
	h7 = *(*int32)(unsafe.Add(a, _consts[39]))
	h8 = -2
	*(*uint8)(unsafe.Add(a, uint32(h7+int32(uint32(A)>>4)))) = uint8(h8)
	if ar == 0 {
		a9 = A
		goto x
	}
	h9 = 0
	ia = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, ia+A, h9, ar)
	a9 = A
	goto x
a0:
	h3 = 0
	eW = *(*int64)(unsafe.Add(a, _consts[107]))
	eX = *(*int64)(unsafe.Add(a, _consts[108]))
	cc = eW + eX
	aM = int64(*(*uint32)(unsafe.Add(a, _consts[109])))
	eY = *(*int64)(unsafe.Add(a, _consts[110]))
	if eY < 51 {
		aO = aM
		goto bm
	}
	eZ = *(*int64)(unsafe.Add(a, _consts[111]))
	cd = eZ << 1
	ce = 134217728
	if cd < ce {
		goto bn
	}
	aN = ce
bo:
	if aM < aN {
		goto bp
	}
	cf = aM
bq:
	aO = cf
bm:
	cg = 134217728
	ch = int64(*(*uint32)(unsafe.Add(a, _consts[71])))
	if uint64(ch) < uint64(cg) {
		goto br
	}
	ab = 0
bs:
	ci = 1048576
	if uint64(ci) < uint64(ab) {
		goto bt
	}
	cj = ci
bu:
	if uint64(ab) < uint64(aO) {
		goto bv
	}
	ck = aO
bw:
	if cc < ck {
		goto bx
	}
	*(*int64)(unsafe.Add(a, _consts[107])) = 0
	Fn3717(m, cc)
	a = m.M
bx:
	if uint32(S) < 8193 {
		goto by
	}
	h4 = Fn3718(m, S, 0)
	a = m.M
	a9 = h4
	goto x
bn:
	aN = cd
	goto bo
bp:
	cf = aN
	goto bq
br:
	ab = int64(uint64(cg-ch) >> 2)
	goto bs
bt:
	cj = ab
	goto bu
bv:
	ck = cj
	goto bw
by:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(S+7)>>3))+uint32(_consts[104]))))
	h5 = Fn3716(m, a7)
	a = m.M
	if h5 == 0 {
		goto bk
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(a7<<1)+uint32(_consts[36]))))
	a8 = a7 * 12
	A = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[37])))
	h6 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[38])))
	if uint32(h6) <= uint32(A) {
		S = ar
		goto H
	}
	goto bl
bi:
	ik = m.G0
	C = ik - 32
	m.G0 = C
	T = as
J:
	il = *(*int32)(unsafe.Add(a, _consts[58]))
	if il != 0 {
		goto bz
	}
	Fn3698(m)
	a = m.M
	goto J
bA:
	U = bd
	goto j
bB:
	iu = 0
	iv = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(C+16))) = iv
	*(*int32)(unsafe.Add(a, uint32(C))) = T
	e5 = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = int64(uint64(e5) >> 20)
	iw = *(*int32)(unsafe.Add(a, _consts[106]))
	ix = Fn3668(m, iw, 33562026, C)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.G0 = C + 32
	goto bA
bC:
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[37]))) = D + at
	iq = *(*int32)(unsafe.Add(a, _consts[39]))
	ir = -2
	*(*uint8)(unsafe.Add(a, uint32(iq+int32(uint32(D)>>4)))) = uint8(ir)
	if at == 0 {
		bd = D
		goto y
	}
	is = 0
	it = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, it+D, is, at)
	bd = D
	goto y
bz:
	im = 0
	e1 = *(*int64)(unsafe.Add(a, _consts[107]))
	e2 = *(*int64)(unsafe.Add(a, _consts[108]))
	cl = e1 + e2
	aP = int64(*(*uint32)(unsafe.Add(a, _consts[109])))
	e3 = *(*int64)(unsafe.Add(a, _consts[110]))
	if e3 < 51 {
		aR = aP
		goto bD
	}
	e4 = *(*int64)(unsafe.Add(a, _consts[111]))
	cm = e4 << 1
	cn = 134217728
	if cm < cn {
		goto bE
	}
	aQ = cn
bF:
	if aP < aQ {
		goto bG
	}
	co = aP
bH:
	aR = co
bD:
	cp = 134217728
	cq = int64(*(*uint32)(unsafe.Add(a, _consts[71])))
	if uint64(cq) < uint64(cp) {
		goto bI
	}
	ac = 0
bJ:
	cr = 1048576
	if uint64(cr) < uint64(ac) {
		goto bK
	}
	cs = cr
bL:
	if uint64(ac) < uint64(aR) {
		goto bM
	}
	ct = aR
bN:
	if cl < ct {
		goto bO
	}
	*(*int64)(unsafe.Add(a, _consts[107])) = 0
	Fn3717(m, cl)
	a = m.M
bO:
	if uint32(T) < 8193 {
		goto bP
	}
	in = Fn3718(m, T, 0)
	a = m.M
	bd = in
	goto y
bE:
	aQ = cm
	goto bF
bG:
	co = aQ
	goto bH
bI:
	ac = int64(uint64(cp-cq) >> 2)
	goto bJ
bK:
	cs = ac
	goto bL
bM:
	ct = cs
	goto bN
bP:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(T+7)>>3))+uint32(_consts[104]))))
	io = Fn3716(m, bb)
	a = m.M
	if io == 0 {
		goto bB
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(bb<<1)+uint32(_consts[36]))))
	bc = bb * 12
	D = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[37])))
	ip = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[38])))
	if uint32(ip) <= uint32(D) {
		T = at
		goto J
	}
	goto bC
bg:
	au = U
	goto bh
bc:
	iz = 44
	*(*uint8)(unsafe.Add(a, uint32(be+r)+12)) = uint8(iz)
	goto bd
be:
	bf = 2147483647
	goto bf
a3:
	*(*uint8)(unsafe.Add(a, uint32(W+bg)+12)) = uint8(df)
	goto a4
a5:
	fO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fP
	iS = Fn1796(m, b+912)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cA
	fQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fQ
	if base.I32_wrap_i64(cA) != 7 {
		ay = iF
		goto z
	}
	jy = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	X = base.I32_trunc_sat_f64_u(jy)
	dq = e + X
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(dq)+6)))
	if bj == 0 {
		ay = X
		goto z
	}
	fR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fS
	iU = Fn1796(m, b+896)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	if iU != 0 {
		ay = X
		goto z
	}
	dr = 0
	iW = *(*int32)(unsafe.Add(a, _consts[112]))
	ds = e + iW + bj*24
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(ds)+22)))
	if iX == dr {
		goto bQ
	}
	ay = X
z:
	fT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fU
	Fn1594(m, b+1456, b+880)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	jz = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	dt = base.I32_trunc_sat_f64_u(jz)
	iZ = *(*int32)(unsafe.Add(a, uint32(e+dt)))
	du = 0
	bk = ay
	bl = iZ
	dv = dt
	bm = 65536
bR:
	if bl == 0 {
		aC = E
		goto t
	}
	bn = base.I32_trunc_sat_f64_u(k)
	az = 0
	dw = 1
	dx = e + bn
	cB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	jA = *(*float64)(unsafe.Add(a, uint32(l1)))
	bo = 8
	aA = du
	s = az
	bp = az
	G = E
	bq = az
bS:
	if bm != 65536 {
		goto bT
	}
	h = b + 1440
	dy = *(*int32)(unsafe.Add(a, _consts[1]))
	br = dy + dv
	i2 = *(*int32)(unsafe.Add(a, uint32(br)))
	if uint32(i2) <= uint32(s) {
		goto bU
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(br)+8))
	if uint32(s) < uint32(i3) {
		goto bV
	}
bU:
	cC = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = cC
	*(*int64)(unsafe.Add(a, uint32(h))) = cC
c:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+1448))
	if bt == 5 {
		I = G
		goto k
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	if iS == 0 {
		goto bW
	}
	if cB == 0 {
		goto K
	}
	if base.B2i32(cB != 7)|base.B2i32(base.I32_trunc_sat_f64_u(jA) != az)^dw != 0 {
		goto K
	}
	fV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = fY
	Fn1791(m, b+1520, b+864, b+848)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	jB = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	if base.F64_eq(jB, float64(0)) != 0 {
		I = G
		goto k
	}
bW:
	if base.B2i32(j != 7)|base.B2i32(bk != bn) != 0 {
		goto d
	}
	i8 = int32(*(*uint16)(unsafe.Add(a, uint32(e+bk)+6)))
	if bm != i8 {
		goto d
	}
	bu = e + aA
	i9 = *(*int32)(unsafe.Add(a, uint32(bu+4)))
	if i9 != base.I32_trunc_sat_f64_u(J) {
		goto d
	}
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(bu+9))))
	if bt != ja {
		goto d
	}
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(bu+8))))
	if jb&1 != 0 {
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(dx)+12))
	jc = int32(*(*uint16)(unsafe.Add(a, uint32(dx)+6)))
	if jc != 0 {
		goto bX
	}
	aB = b + 1520
	jd = m.G0
	d = jd - 48
	m.G0 = d
	je = *(*int32)(unsafe.Add(a, _consts[1]))
	dz = je + (bq + bv)
	dN = *(*float64)(unsafe.Add(a, uint32(dz)+8))
	K = int64(*(*uint8)(unsafe.Add(a, uint32(dz)+17)))
	if K != 58 {
		goto bY
	}
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = K
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = dN
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = K
	cF = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = cF
	*(*int64)(unsafe.Add(a, uint32(d))) = cF
	Fn3784(m, d+32, d)
	a = m.M
	fZ = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(aB))) = f0
bZ:
	m.G0 = d + 48
b0:
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = f3
b1:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cL
	gt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = gA
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cL
	gB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = gI
	jn = Fn2044(m, G, b+704, b+688, b+672, b+656, b+640, l4+dw, b+624, b+608)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	I = jn
k:
	dC = 8
	dD = s + 1
	if bl != dD {
		bo = bo + dC
		aA = aA + 12
		s = dD
		bp = bp + dC
		G = I
		bq = bq + 20
		goto bS
	}
	aC = I
	goto t
u:
	cu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = cu
	goto v
a7:
	if n&4398046511104 != 0 {
		dk = b + 1520
		*(*int64)(unsafe.Add(a, uint32(dk)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(dk))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto v
I:
	fu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fx
	Fn1679(m, b+1408, b+560, b+544)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	goto w
a8:
	fo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fr
	Fn1759(m, b+1520, b+592, b+576)
	a = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ft
	goto w
ba:
	Y = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	if base.F64_gt(Y, float64(-1)) == 0 {
		goto L
	}
	if base.F64_lt(Y, float64(4.294967296e+09)) == 0 {
		goto L
	}
	F = base.I32_trunc_sat_f64_u(Y)
b2:
	if 2147483646 < uint32(F) {
		goto M
	}
	if base.F64_ne(Y, base.F64_convert_i32_u(F)) != 0 {
		goto M
	}
	g = b + 1392
	dm = *(*int32)(unsafe.Add(a, _consts[1]))
	bi = dm + base.I32_trunc_sat_f64_u(k)
	iK = *(*int32)(unsafe.Add(a, uint32(bi)))
	if uint32(iK) <= uint32(F) {
		goto b3
	}
	iL = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	if uint32(F) < uint32(iL) {
		goto b4
	}
b3:
	cw = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cw
	*(*int64)(unsafe.Add(a, uint32(g))) = cw
e:
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fh
	goto w
L:
	if base.F64_gt(Y, float64(0)) != 0 {
		goto b5
	}
	dl = 0
b6:
	F = dl
	goto b2
b5:
	dl = -1
	goto b6
M:
	fa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fd
	Fn1759(m, b+1520, b+528, b+512)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ff
	goto e
b4:
	iM = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	o = *(*int64)(unsafe.Add(a, uint32(dm+iM+F<<3)))
	if o == 0 {
		cx = 0
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = cx
		*(*int64)(unsafe.Add(a, uint32(g))) = cx
		goto e
	}
	if !(18444492273895866367 < uint64(o)) {
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(g))) = o
		goto e
	}
	if o&4398046511104 != 0 {
		Fn3675(m, g, o)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto e
bQ:
	i0 = *(*int32)(unsafe.Add(a, uint32(ds)+8))
	i1 = int32(*(*uint16)(unsafe.Add(a, uint32(dq))))
	du = i0 + 8
	bk = X
	bl = i1
	dv = dr
	bm = bj
	goto bR
bT:
	bs = e + aA
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(bs+8))))
	if i5&4 == 0 {
		I = G
		goto k
	}
	cE = int64(*(*uint8)(unsafe.Add(a, uint32(bs+9))))
	if cE == 5 {
		I = G
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cE
	i6 = *(*int32)(unsafe.Add(a, uint32(bs+4)))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(i6)
	goto c
bV:
	i4 = *(*int32)(unsafe.Add(a, uint32(br)+4))
	p = *(*int64)(unsafe.Add(a, uint32(dy+i4+s<<3)))
	if p == 0 {
		cD = 0
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = cD
		*(*int64)(unsafe.Add(a, uint32(h))) = cD
		goto c
	}
	if !(18444492273895866367 < uint64(p)) {
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(h))) = p
		goto c
	}
	if p&4398046511104 != 0 {
		Fn3675(m, h, p)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto c
l:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cI
	goto b1
N:
	gp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = gs
	Fn1679(m, b+1392, b+800, b+784)
	a = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	goto l
K:
	Fn3694(m, 42, 50256)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if bt != 1 {
		goto b7
	}
	switch j + -67 {
	case 0:
		goto N
	case 1, 2, 3, 4:
		goto b8
	case 5:
		goto b9
	default:
	}
	if j == 195 {
		goto N
	}
b8:
	gc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = gf
	Fn1759(m, b+1520, b+736, b+720)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = gh
	goto l
bX:
	f1 = int64(*(*uint8)(unsafe.Add(a, uint32(e+(s+bv+bp&-64)))))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = f1
	jC = *(*float64)(unsafe.Add(a, uint32(e+(bv+(bo+s&-8)))))
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = jC
	goto b0
bY:
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = K
	*(*float64)(unsafe.Add(a, uint32(aB))) = dN
	goto bZ
b7:
	gi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = gl
	Fn1759(m, b+1520, b+832, b+816)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = gn
	goto l
b9:
	if base.F64_gt(J, float64(-1)) == 0 {
		goto O
	}
	if base.F64_lt(J, float64(4.294967296e+09)) == 0 {
		goto O
	}
	H = base.I32_trunc_sat_f64_u(J)
ca:
	if 2147483646 < uint32(H) {
		goto P
	}
	if base.F64_ne(J, base.F64_convert_i32_u(H)) != 0 {
		goto P
	}
	i = b + 1376
	dB = *(*int32)(unsafe.Add(a, _consts[1]))
	bw = dB + bn
	jf = *(*int32)(unsafe.Add(a, uint32(bw)))
	if uint32(jf) <= uint32(H) {
		goto cb
	}
	jg = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	if uint32(H) < uint32(jg) {
		goto cc
	}
cb:
	cG = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = cG
	*(*int64)(unsafe.Add(a, uint32(i))) = cG
f:
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = gb
	goto l
O:
	if base.F64_gt(J, float64(0)) != 0 {
		goto cd
	}
	dA = 0
ce:
	H = dA
	goto ca
cd:
	dA = -1
	goto ce
P:
	f4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = f7
	Fn1759(m, b+1520, b+768, b+752)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = f9
	goto f
cc:
	jh = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	q = *(*int64)(unsafe.Add(a, uint32(dB+jh+H<<3)))
	if q == 0 {
		cH = 0
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = cH
		*(*int64)(unsafe.Add(a, uint32(i))) = cH
		goto f
	}
	if !(18444492273895866367 < uint64(q)) {
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(i))) = q
		goto f
	}
	if q&4398046511104 != 0 {
		Fn3675(m, i, q)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto f
}
func Fn1586(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, cB, gd, ge, al, cC, gf, gg, cD, cE, gh, gi, gj, am, cF, gk int64
	var gl, gm, gn, gp, an, bg, n, cG, gq, gr, cH, gs, gt, cI, gu, gv int64
	var gw, gx, gy, gz, gA, gB, bh, bi, cJ, cK, cL, gC, gD, gE, gF, gG int64
	var gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, cM, gU, gV int64
	var gW, cN, gX, cO, cP, gY, gZ, ao, cQ, cR, g0, g1, g2, g3, ap, cS int64
	var cT, g4, g5, cU, aq, cV, cW, g6, g7, g8, g9, ha, hb, cX, cY, cZ int64
	var c0, hc, c1, c2, hd, he, hf, hg, hh, hi, c3, c4, hj, hk, hl, hm int64
	var hn, ho, ar, hp, c5, hq, hr, hs, ht, c6, c7, hu, hv, hw, hx, hy int64
	var hz, hA, hB, c8, bj, hC, hD, c9, da, bk, db, bl, dc, dd, as, de int64
	var df, dg, hE, hF, hG, dh, bm, hH, hI, di, dj, bn, dk, bo, dl, dm int64
	var at, dn, do, dp, hJ, hK, hL, hM, hN, hO, hP, dq, hQ, hR, hS, hT int64
	var hU, hV, hW, hX, hY, hZ, h0, dr, bp, h1, h2, ds, dt, bq, du, br int64
	var dv, dw, au, dx, dy, dz, h3, h4, h5, dA, bs, h6, h7, dB, dC, bt int64
	var dD, bu, dE, dF, av, dG, dH, dI, h8 int64
	var h9, c, ia, dJ, dK, bv, aw, ib, ic, id, ie, P, ig, dL, ax, dM int32
	var e, dN, dO, dP, bw, ay, ih, ii, ij, Q, h, dQ, dR, dS, ik, il int32
	var t, im, az, bx, dT, u, by, dU, dV, dW, dX, bz, dY, bA, R, dZ int32
	var d0, d1, d2, aA, bB, S, d3, d4, d5, bC, bD, d6, d7, d8, d9, ea int32
	var bE, aB, eb, ec, in, ed, aC, bF, io, ee, bG, ef, eg, T, eh, ei int32
	var o, aD, bH, bI, v, ej, ek, el, em, aE, en, ip, iq, eo, ep, U int32
	var bJ, ir, eq, is, er, bK, bL, aF, es, et, eu, aG, bM, aH, it, ev int32
	var V, ew, ex, iu, ey, ez, iv, eA, bN, iw, ix, eB, bO, eC, eD, W int32
	var eE, iy, iz, bP, bQ, bR, iA, eF, iB, w, iC, eG, iD, iE, aI, eH int32
	var iF, iG, eI, eJ, eK, eL, eM, aJ, iH, bS, bT, iI, eN, eO, iJ, eP int32
	var eQ, iK, eR, eS, iL, eT, eU, eV, iM, iN, bU, bV, X, bW, bX, p int32
	var f, q, d, b, iO, iP, iQ, iR, bY, iS, iT, eW, aK, eX, eY, bZ int32
	var aL, iU, iV, iW, Y, Z, eZ, iX, e0, e1, b0, aM, iY, iZ, i0, aa int32
	var ab, e2, i1, i2, e3, i3, i4, i5, i6, e4, e5, aN, e6, i7, aO, aP int32
	var ac, e7, e8, ad, b1, e9, fa, b2, fb, fc, fd, b3, i8, fe, ff, fg int32
	var b4, aQ, i9, ja, jb, aR, b5, fh, fi, fj, jc, jd, fk, x, je, jf int32
	var jg, ae, aS, fl, jh, aT, aU, fm, aV, b6, fn, fo, b7, fp, fq, fr int32
	var b8, fs, ft, aW, fu, ji, y, af, jj, jk, jl, b9, jm, aX, ca, z int32
	var jn, jo, jp, jq, jr, cb, js, jt, ju, jv, fv, aY, cc, A, jw, jx int32
	var jy, jz, jA, B, ag, jB, jC, jD, cd, jE, aZ, ce, C, jF, jG, jH int32
	var jI, jJ, cf, jK, jL, jM, jN, ah, fw, cg, ch, fx, jO, jP, jQ, fy int32
	var fz, a0, ci, D, jR, jS, jT, jU, jV, jW, fA, cj, fB, ck, fC, fD int32
	var fE, fF, cl, a1, jX, jY, jZ, j0, a2, j1, fG, a3, fH, j2, j3, cm int32
	var a4, a5, j4, a6, cn, fI, fJ, fK, fL, a7, j5, E, ai, j6, j7, j8 int32
	var co, j9, a8, cp, F, ka, kb, kc, kd, ke, cq, kf, kg, kh, ki, fM int32
	var a9, cr, G, kj, kk, kl, km, kn, H, aj, ko, kp, kq, cs, kr, ba int32
	var ct, I, ks, kt, ku, kv, kw, cu, kx, ky, kz, kA, ak, fN, fO, cv int32
	var fP, fQ, fR, fS int32
	var fT, kB, fU, fV, fW, fX, cw, kC, fY, fZ, bb, i, r, J, f0, cx float64
	var f1, kD, kE, K, cy, f2, f3, bc, kF, bd, L, j, kG, be, kH, kI float64
	var f4, f5, f6, bf, N, k, s, l, f7, f8, f9, cz, ga, O, gb, cA float64
	var gc float64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = iM, jk, js, jv, jC, jK, jN, j7, kf, ki, kp, kx, kA
	g = 0
	h9 = m.G0
	c = h9 - 1136
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+1080)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+1072)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+1040)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+1048)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+1064)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+1056)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+1032)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+1024)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+1016)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+1008)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+1000)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+992)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+984)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+976)) = g
	cB = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if cB == 6 {
		p = l0
		f = l1
		q = l2
		d = l3
		b = c
		cK = g
		f1 = float64(0)
		cL = cB
		goto V
	}
	gd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+768)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+776)) = ge
	Fn1707(m, c+1120, c+768)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	fT = float64(0)
	al = 0
	kB = *(*float64)(unsafe.Add(a, uint32(c)+1120))
	if base.F64_eq(kB, fT) != 0 {
		bU = l0
		bV = l1
		X = l2
		bW = l3
		bX = c
		bh = al
		cx = fT
		bi = al
		goto s
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(dJ<<1)+uint32(_consts[36]))))
	bv = dJ * 12
	aw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[37])))
	ib = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[38])))
	if uint32(ib) <= uint32(aw) {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[37]))) = aw + dK
	ic = *(*int32)(unsafe.Add(a, _consts[39]))
	id = 72
	*(*uint8)(unsafe.Add(a, uint32(ic+int32(uint32(aw)>>4)))) = uint8(id)
	P = aw
X:
	ig = 0
	dL = *(*int32)(unsafe.Add(a, _consts[1]))
	ax = dL + P
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = ig
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = 4
	dM = P + 16
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = dM
	*(*int32)(unsafe.Add(a, uint32(ax))) = 0
	base.MemoryFill(m, dL+dM, int32(0), int32(32))
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	dN = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	dO = 7
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(dN<<1)+uint32(_consts[36]))))
	bw = dN * 12
	ay = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[37])))
	ih = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[38])))
	if uint32(ih) <= uint32(ay) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[37]))) = ay + dP
	ii = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*uint8)(unsafe.Add(a, uint32(ii+int32(uint32(ay)>>4)))) = uint8(dO)
	Q = ay
Z:
	h = e + Q
	*(*int64)(unsafe.Add(a, uint32(h))) = 281474976841728
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	dQ = Q + 16
	dR = 2147483647
	if uint32(dQ) < uint32(dR) {
		goto aa
	}
	dS = dR
ab:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = dS
	cC = 7
	*(*int64)(unsafe.Add(a, uint32(c)+1080)) = cC
	fU = base.F64_convert_i32_u(Q)
	*(*float64)(unsafe.Add(a, uint32(c)+1072)) = fU
	*(*int64)(unsafe.Add(a, uint32(c)+1064)) = cC
	*(*float64)(unsafe.Add(a, uint32(c)+1056)) = fU
	gf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+752)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+760)) = gg
	Fn1760(m, c+1120, c+752)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	fV = float64(0)
	fW = base.F64_convert_i32_u(P)
	cD = 72
	fX = *(*float64)(unsafe.Add(a, uint32(c)+1120))
	if base.F64_gt(fX, fV) == 0 {
		bU = l0
		bV = l1
		X = l2
		bW = l3
		bX = c
		bh = cD
		cx = fW
		bi = al
		goto s
	}
	cw = fV
ac:
	cE = 1
	*(*int64)(unsafe.Add(a, uint32(c)+1064)) = cE
	*(*float64)(unsafe.Add(a, uint32(c)+1056)) = cw
	gh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+736)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+744)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(c)+1056))
	*(*int64)(unsafe.Add(a, uint32(c)+720)) = gj
	*(*int64)(unsafe.Add(a, uint32(c)+728)) = cE
	Fn1762(m, c+1120, c+736, c+720)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	am = 0
	*(*int64)(unsafe.Add(a, uint32(c)+1040)) = am
	*(*int64)(unsafe.Add(a, uint32(c)+1048)) = am
	kC = *(*float64)(unsafe.Add(a, uint32(c)+1120))
	fY = float64(0)
	cF = *(*int64)(unsafe.Add(a, uint32(c)+1128))
	t = base.I32_wrap_i64(cF)
	if 66 < t {
		goto ad
	}
	if uint32(t+-35) < 2 {
		goto e
	}
	if t == 1 {
		goto e
	}
	bb = fY
	bg = am
t:
	if base.I32_trunc_sat_f64_u(bb) == 0 {
		goto c
	}
	i = bb
	n = bg
ae:
	az = base.I32_wrap_i64(n)
	if az == 5 {
		o = 0
		goto u
	}
	bx = base.I32_trunc_sat_f64_u(i)
	dT = 2147483647
	if uint32(bx) < uint32(dT) {
		goto af
	}
	u = dT
ag:
	by = *(*int32)(unsafe.Add(a, uint32(e+bx)))
	if az != 67 {
		goto ah
	}
	dU = 1
	dV = by << (uint(dU) % 32)
	if dU <= dV {
		goto ai
	}
	T = 374761393
j:
	eh = (int32(uint32(T)>>15) ^ T) * -2048144777
	ei = (int32(uint32(eh)>>13) ^ eh) * -1028477379
	o = int32(uint32(ei)>>16) ^ ei
u:
	if Q == 0 {
		goto b
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(h)+6)))
	if aD != 0 {
		goto aj
	}
	bH = *(*int32)(unsafe.Add(a, uint32(h)))
	bI = bH * 20
	v = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ej = bI + v
	if az != 5 {
		goto ak
	}
	if bI < 1 {
		goto b
	}
	ek = base.I32_trunc_sat_f64_u(i)
	el = 2147483647
	if uint32(ek) < uint32(el) {
		goto al
	}
	em = el
am:
	aE = v
an:
	en = e + aE
	ip = *(*int32)(unsafe.Add(a, uint32(en+4)))
	if ip != em {
		goto ao
	}
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(en+18))))
	if iq&255 == 5 {
		w = aE
		goto d
	}
ao:
	eo = aE + 20
	if eo < ej {
		aE = eo
		goto an
	}
b:
	gw = *(*int64)(unsafe.Add(a, uint32(c)+1080))
	*(*int64)(unsafe.Add(a, uint32(c)+600)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(c)+1072))
	*(*int64)(unsafe.Add(a, uint32(c)+592)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(c)+1040))
	*(*int64)(unsafe.Add(a, uint32(c)+576)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(c)+1048))
	*(*int64)(unsafe.Add(a, uint32(c)+584)) = gz
	iM = Fn1532(m, c+592, c+576, o, 14)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	gA = *(*int64)(unsafe.Add(a, uint32(c)+1040))
	*(*int64)(unsafe.Add(a, uint32(c)+560)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(c)+1048))
	*(*int64)(unsafe.Add(a, uint32(c)+568)) = gB
	Fn3779(m, c+1120, P, c+560)
	a = m.M
c:
	f0 = base.F64_add(cw, float64(1))
	if base.F64_lt(f0, fX) != 0 {
		cw = f0
		goto ac
	}
	bU = l0
	bV = l1
	X = l2
	bW = l3
	bX = c
	bh = cD
	cx = fW
	bi = al
s:
	cJ = 0
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = cJ
	*(*int64)(unsafe.Add(a, uint32(X))) = cJ
	p = bU
	f = bV
	q = X
	d = bW
	b = bX
	cK = bh
	f1 = cx
	cL = bi
V:
	iO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch iO + -35 {
	case 0:
		goto ap
	case 1:
		goto aq
	default:
	}
v:
	gP = *(*int64)(unsafe.Add(a, uint32(d)+8))
	bY = base.I32_wrap_i64(gP)
	if bY != 1 {
		goto ar
	}
	iS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if iS != 1 {
		goto as
	}
	kD = *(*float64)(unsafe.Add(a, uint32(d)))
	K = kD
at:
	cy = float64(0)
	if base.F64_gt(K, cy)|base.F64_lt(K, cy) != 1 {
		bc = cy
		goto k
	}
	if base.F64_ne(base.F64_abs(K), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto au
	}
	bc = K
k:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = bc
	eW = *(*int32)(unsafe.Add(a, _consts[1]))
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	eX = 72
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(aK<<1)+uint32(_consts[36]))))
	bZ = aK * 12
	aL = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[37])))
	iU = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[38])))
	if uint32(iU) <= uint32(aL) {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[37]))) = aL + eY
	iV = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*uint8)(unsafe.Add(a, uint32(iV+int32(uint32(aL)>>4)))) = uint8(eX)
	Y = aL
aw:
	Z = eW + Y
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = Y + 16
	eZ = 0
	*(*int32)(unsafe.Add(a, uint32(Z))) = eZ
	gS = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gT
	Fn3768(m, Y, eZ, b+352)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z))) = 2
	*(*int64)(unsafe.Add(a, uint32(Z)+24)) = 4621819117588971520
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(Y)
	cM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cM
	gU = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gU
	Fn1673(m, b+1024, b+336)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	e0 = 72
	e1 = int32(*(*uint16)(unsafe.Add(a, uint32(aK<<1)+uint32(_consts[36]))))
	b0 = aK * 12
	aM = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[37])))
	iY = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[38])))
	if uint32(iY) <= uint32(aM) {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[37]))) = aM + e1
	iZ = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*uint8)(unsafe.Add(a, uint32(iZ+int32(uint32(aM)>>4)))) = uint8(e0)
	aa = aM
ay:
	ab = eW + aa
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aa + 16
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(ab))) = e2
	gV = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gW
	Fn3768(m, aa, e2, b+320)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab))) = 2
	*(*int64)(unsafe.Add(a, uint32(ab)+24)) = -2243003720663040
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(aa)
	cN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cN
	gX = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gX
	Fn1672(m, b+1008, b+304)
	a = m.M
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	cO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cO
	cP = 4677078372977737728
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cO
	gY = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gZ
	Fn2106(m, d, b+288, b+272)
	a = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
w:
	kF = *(*float64)(unsafe.Add(a, uint32(d)))
	e4 = base.I32_trunc_sat_f64_u(kF)
	cX = int64(*(*uint32)(unsafe.Add(a, uint32(d)+8)))
	if cX != 0 {
		goto az
	}
	if e4 == 0 {
		goto x
	}
az:
	e5 = *(*int32)(unsafe.Add(a, _consts[1]))
	aN = e5 + e4
	e6 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if e6 != -1 {
		b3 = e6
		goto y
	}
	bd = float64(0)
	i7 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(e5+(i7-aO)+-4)))
	if aP < 0 {
		j = bd
		goto f
	}
	ac = base.I32_wrap_i64(cX)
	if 83 <= ac {
		goto aA
	}
	ad = 1
l:
	b1 = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	if -1 < b1 {
		goto aB
	}
	if aP < aO {
		j = bd
		goto f
	}
	L = base.F64_floor(base.F64_div(base.F64_convert_i32_s(aP-aO), base.F64_convert_i32_u(ad)))
	if base.F64_gt(L, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(L, float64(2.147483648e+09)) == 0 {
		goto z
	}
	b2 = base.I32_trunc_sat_f64_s(L)
aC:
	if b2 < 0 {
		j = bd
		goto f
	}
	fb = b2
aD:
	j = base.F64_convert_i32_u(fb)
f:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto A
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto A
	}
	b3 = base.I32_trunc_sat_f64_s(j)
y:
	if b3 != 0 {
		goto x
	}
	cY = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cY
	*(*int64)(unsafe.Add(a, uint32(d))) = cY
x:
	cZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cZ
	if base.I32_wrap_i64(cL) != 0 {
		goto aE
	}
	kG = *(*float64)(unsafe.Add(a, uint32(q)))
	if base.I32_trunc_sat_f64_u(kG) == 0 {
		goto aF
	}
aE:
	i8 = *(*int32)(unsafe.Add(a, _consts[1]))
	fe = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	ff = 7
	fg = int32(*(*uint16)(unsafe.Add(a, uint32(fe<<1)+uint32(_consts[36]))))
	b4 = fe * 12
	aQ = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[37])))
	i9 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[38])))
	if uint32(i9) <= uint32(aQ) {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[37]))) = aQ + fg
	ja = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*uint8)(unsafe.Add(a, uint32(ja+int32(uint32(aQ)>>4)))) = uint8(ff)
	aR = aQ
aH:
	b5 = i8 + aR
	*(*int64)(unsafe.Add(a, uint32(b5))) = 281474976841728
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = 0
	fh = aR + 16
	fi = 2147483647
	if uint32(fh) < uint32(fi) {
		goto aI
	}
	fj = fi
aJ:
	*(*int32)(unsafe.Add(a, uint32(b5)+12)) = fj
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(aR)
	c0 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c0
	hc = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = hc
	c1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c1
	c2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c2
	hd = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = he
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c1
	hf = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hg
	Fn1764(m, b+1120, b+256, b+240, b+224)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	hh = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = hi
aF:
	c3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c3
	c4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c4
	hj = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = hk
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c3
	hl = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ho
	Fn1546(m, b+1120, b+208, b+192, b+176, b+160)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ar
	hp = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(f))) = hp
	be = *(*float64)(unsafe.Add(a, uint32(f)))
	fk = base.I32_trunc_sat_f64_u(be)
	x = base.I32_wrap_i64(ar)
	if x != 0 {
		goto B
	}
	if fk != 0 {
		goto B
	}
	c5 = 0
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = c5
	*(*int64)(unsafe.Add(a, uint32(p))) = c5
m:
	m.G0 = b + 1136
	return
a:
	return
W:
	ie = Fn3696(m, dK, 72)
	a = m.M
	P = ie
	goto X
Y:
	ij = Fn3696(m, dP, dO)
	a = m.M
	Q = ij
	goto Z
aa:
	dS = dQ
	goto ab
e:
	*(*int64)(unsafe.Add(a, uint32(c)+1128)) = cF
	*(*float64)(unsafe.Add(a, uint32(c)+1120)) = kC
	if t&-129 != 67 {
		goto aK
	}
	gk = *(*int64)(unsafe.Add(a, uint32(c)+1128))
	*(*int64)(unsafe.Add(a, uint32(c)+1112)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(c)+1120))
	*(*int64)(unsafe.Add(a, uint32(c)+1104)) = gl
aL:
	gp = *(*int64)(unsafe.Add(a, uint32(c)+1104))
	*(*int64)(unsafe.Add(a, uint32(c)+1040)) = gp
	an = *(*int64)(unsafe.Add(a, uint32(c)+1112))
	*(*int64)(unsafe.Add(a, uint32(c)+1048)) = an
	fZ = *(*float64)(unsafe.Add(a, uint32(c)+1040))
	if base.I32_wrap_i64(an) != 0 {
		i = fZ
		n = an
		goto ae
	}
	bb = fZ
	bg = an
	goto t
ad:
	if t == 195 {
		goto e
	}
	if t != 67 {
		bb = fY
		bg = am
		goto t
	}
	goto e
aK:
	gm = *(*int64)(unsafe.Add(a, uint32(c)+1128))
	*(*int64)(unsafe.Add(a, uint32(c)+712)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(c)+1120))
	*(*int64)(unsafe.Add(a, uint32(c)+704)) = gn
	Fn1506(m, c+1104, c+704)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	goto aL
af:
	u = bx
	goto ag
ah:
	bE = by + u
	if by < 4 {
		aC = u
		bF = 374761393
		goto aM
	}
	aB = u
	eb = 374761393
aN:
	ec = aB + 4
	in = *(*int32)(unsafe.Add(a, uint32(e+4+aB)))
	ed = base.I32_rotl(in*-1028477379+eb, int32(17)) * 668265263
	if aB+8 <= bE {
		aB = ec
		eb = ed
		goto aN
	}
	aC = ec
	bF = ed
aM:
	if bE == aC {
		bG = bF
		goto aO
	}
	io = *(*int32)(unsafe.Add(a, uint32(e+aC)+4))
	ee = -1
	bG = base.I32_rotl(io&int32(int64(ee<<(uint((bE-aC)<<3)%32))^int64(ee))*-1028477379+bF, int32(17)) * 668265263
aO:
	ef = (int32(uint32(bG)>>15) ^ bG) * -2048144777
	eg = (int32(uint32(ef)>>13) ^ ef) * -1028477379
	o = int32(uint32(eg)>>16) ^ eg
	goto u
ai:
	dW = dV + u
	dX = 0
	bz = dX
	dY = dX
	bA = 374761393
	R = u + 2
aP:
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(e+R+2))))
	d0 = int32(int64(dZ&255<<(uint(bz)%32)) | int64(dY))
	d1 = bz + 8
	if d1 != 32 {
		aA = d1
		bB = d0
		S = bA
		goto aQ
	}
	d2 = 0
	aA = d2
	bB = d2
	S = base.I32_rotl(d0*-1028477379+bA, int32(17)) * 668265263
aQ:
	d3 = int32(uint32(dZ) >> 8)
	if d3 == 0 {
		bC = aA
		bD = bB
		goto aR
	}
	d4 = int32(int64(d3<<(uint(aA)%32)) | int64(bB))
	d5 = aA + 8
	if d5 == 32 {
		goto aS
	}
	bC = d5
	bD = d4
aR:
	if dW <= R {
		goto aT
	}
	d8 = bC
	d9 = bD
	ea = S
aU:
	bz = d8
	dY = d9
	bA = ea
	R = R + 2
	goto aP
aT:
	if bC == 0 {
		T = S
		goto j
	}
	T = base.I32_rotl(bD*-1028477379+S, int32(17)) * 668265263
	goto j
aS:
	d6 = base.I32_rotl(d4*-1028477379+S, int32(17)) * 668265263
	d7 = 0
	if R < dW {
		d8 = d7
		d9 = d7
		ea = d6
		goto aU
	}
	T = d6
	goto j
C:
	if eV != 0 {
		goto c
	}
	goto b
D:
	if base.F64_lt(J, float64(0)) != 0 {
		goto aV
	}
	eT = 2147483647
aW:
	if base.F64_ne(J, J) != 0 {
		goto aX
	}
	eU = eT
aY:
	eV = eU
	goto C
aj:
	if az != 5 {
		goto aZ
	}
	eG = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if eG == 0 {
		goto b
	}
	iD = *(*int32)(unsafe.Add(a, _consts[112]))
	iE = *(*int32)(unsafe.Add(a, uint32(e+iD+aD*24)+8))
	aI = e + 17 + iE
	eH = eG
a0:
	iF = *(*int32)(unsafe.Add(a, uint32(aI+-5)))
	if iF != base.I32_trunc_sat_f64_u(i) {
		goto a1
	}
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if iG&255 == 5 {
		goto c
	}
a1:
	eI = eH + -1
	if eI == 0 {
		goto b
	}
	aI = aI + 12
	eH = eI
	goto a0
d:
	if w == 0 {
		goto b
	}
	iC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	J = base.F64_add(base.F64_div(base.F64_convert_i32_s(w-iC), float64(20)), float64(1))
	if base.F64_gt(J, float64(-2.147483649e+09)) == 0 {
		goto D
	}
	if base.F64_lt(J, float64(2.147483648e+09)) == 0 {
		goto D
	}
	eV = base.I32_trunc_sat_f64_s(J)
	goto C
ak:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ep&8 != 0 {
		goto a2
	}
	if bI < 1 {
		goto b
	}
	U = v
a3:
	bJ = e + U
	ir = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if ir != o {
		goto a4
	}
	eq = *(*int32)(unsafe.Add(a, uint32(bJ+4)))
	if eq == base.I32_trunc_sat_f64_u(i) {
		w = U
		goto d
	}
	cG = int64(*(*uint8)(unsafe.Add(a, uint32(bJ+18))))
	*(*float64)(unsafe.Add(a, uint32(c)+1104)) = i
	*(*float64)(unsafe.Add(a, uint32(c)+1120)) = base.F64_convert_i32_s(eq)
	*(*int64)(unsafe.Add(a, uint32(c)+632)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+616)) = cG
	*(*int64)(unsafe.Add(a, uint32(c)+1112)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+1128)) = cG
	gq = *(*int64)(unsafe.Add(a, uint32(c)+1104))
	*(*int64)(unsafe.Add(a, uint32(c)+624)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(c)+1120))
	*(*int64)(unsafe.Add(a, uint32(c)+608)) = gr
	is = Fn3787(m, c+624, c+608)
	a = m.M
	if is != 0 {
		w = U
		goto d
	}
a4:
	er = U + 20
	if er < ej {
		U = er
		goto a3
	}
	goto b
al:
	em = ek
	goto am
a2:
	if ep&32 == 0 {
		goto a5
	}
	bK = e + v
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+19)))
	aF = bL & 31
	es = int32(1) << (uint(bL) % 32)
	if es < 16 {
		aG = 0
		goto E
	}
	if 15 < uint32(aF) {
		goto a6
	}
	r = base.F64_convert_i32_u(int32(5) << (uint(aF) % 32))
a7:
	if base.F64_gt(r, float64(-2.147483649e+09)) == 0 {
		goto F
	}
	if base.F64_lt(r, float64(2.147483648e+09)) == 0 {
		goto F
	}
	aG = base.I32_trunc_sat_f64_s(r)
E:
	bM = int32(int64(bK) + int64(int32(20)<<(uint(bL)%32)))
	if aG == 0 {
		goto a8
	}
	base.MemoryFill(m, bM, int32(0), aG)
a8:
	if bH < 1 {
		goto a9
	}
	aH = 0
ba:
	it = *(*int32)(unsafe.Add(a, uint32(bK+aH*20)))
	ev = it
bb:
	V = ev & int32(int64(int32(2)<<(uint(aF)%32))+int64(int32(-1)))
	if es < 32769 {
		goto bc
	}
	ew = 2
	ex = bM + int32(uint32(V)>>(uint(ew)%32))*20 + V<<(uint(ew)%32)&12
	iu = *(*int32)(unsafe.Add(a, uint32(ex)))
	if iu != 0 {
		goto G
	}
	ey = aH + 1
	*(*int32)(unsafe.Add(a, uint32(ex))) = ey
	bN = ey
bd:
	if bN != bH {
		aH = bN
		goto ba
	}
a9:
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	ix = iw & 223
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(ix)
a5:
	eB = e + v
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(eB)+19)))
	eC = int32(int64(eB) + int64(int32(20)<<(uint(bO)%32)))
	eD = o
be:
	W = eD & int32(int64(int32(2)<<(uint(bO)%32))+int64(int32(-1)))
	if int32(1)<<(uint(bO)%32) < 32769 {
		goto bf
	}
	eE = 2
	iy = *(*int32)(unsafe.Add(a, uint32(eC+int32(uint32(W)>>(uint(eE)%32))*20+W<<(uint(eE)%32)&12)))
	bP = iy
bg:
	if bP == 0 {
		goto b
	}
	bQ = v + -20 + bP*20
	bR = e + bQ
	iA = *(*int32)(unsafe.Add(a, uint32(bR)))
	if iA != o {
		goto bh
	}
	eF = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	if eF == base.I32_trunc_sat_f64_u(i) {
		w = bQ
		goto d
	}
	cH = int64(*(*uint8)(unsafe.Add(a, uint32(bR)+18)))
	*(*float64)(unsafe.Add(a, uint32(c)+1104)) = i
	*(*float64)(unsafe.Add(a, uint32(c)+1120)) = base.F64_convert_i32_s(eF)
	*(*int64)(unsafe.Add(a, uint32(c)+664)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+648)) = cH
	*(*int64)(unsafe.Add(a, uint32(c)+1112)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+1128)) = cH
	gs = *(*int64)(unsafe.Add(a, uint32(c)+1104))
	*(*int64)(unsafe.Add(a, uint32(c)+656)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(c)+1120))
	*(*int64)(unsafe.Add(a, uint32(c)+640)) = gt
	iB = Fn3787(m, c+656, c+640)
	a = m.M
	if iB != 0 {
		w = bQ
		goto d
	}
bh:
	eD = W + 1
	goto be
F:
	if base.F64_lt(r, float64(0)) != 0 {
		goto bi
	}
	et = 2147483647
bj:
	if base.F64_ne(r, r) != 0 {
		goto bk
	}
	eu = et
bl:
	aG = eu
	goto E
a6:
	r = base.F64_convert_i32_s(int32(10) << (uint(aF) % 32))
	goto a7
bi:
	et = -2147483648
	goto bj
bk:
	eu = 0
	goto bl
bm:
	eA = aH + 1
	*(*uint16)(unsafe.Add(a, uint32(ez))) = uint16(eA)
	bN = eA
	goto bd
G:
	ev = V + 1
	goto bb
bc:
	ez = bM + V>>3*20 + V<<1&14
	iv = int32(*(*uint16)(unsafe.Add(a, uint32(ez))))
	if iv == 0 {
		goto bm
	}
	goto G
bf:
	iz = int32(*(*uint16)(unsafe.Add(a, uint32(eC+W>>3*20+W<<1&14))))
	bP = iz
	goto bg
aZ:
	if aD == 1 {
		goto b
	}
	eJ = *(*int32)(unsafe.Add(a, _consts[112]))
	eK = aD * 24
	eL = eJ + eK
	eM = e + eL
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(eM)+6)))
	if 11 < uint32(aJ) {
		goto bn
	}
	if aJ == 0 {
		goto b
	}
	iH = *(*int32)(unsafe.Add(a, uint32(eM)+8))
	bS = e + iH + 8
	bT = 0
bo:
	iI = *(*int32)(unsafe.Add(a, uint32(bS)))
	if iI == o {
		goto bp
	}
	eN = bT + 1
	if aJ != eN {
		bS = bS + 12
		bT = eN
		goto bo
	}
	goto b
H:
	iK = *(*int32)(unsafe.Add(a, uint32(e+eQ+eK)+8))
	eR = e + iK + eP*12
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	if eS == base.I32_trunc_sat_f64_u(i) {
		goto c
	}
	cI = int64(*(*uint8)(unsafe.Add(a, uint32(eR+5))))
	*(*float64)(unsafe.Add(a, uint32(c)+1104)) = i
	*(*float64)(unsafe.Add(a, uint32(c)+1120)) = base.F64_convert_i32_s(eS)
	*(*int64)(unsafe.Add(a, uint32(c)+696)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+680)) = cI
	*(*int64)(unsafe.Add(a, uint32(c)+1112)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+1128)) = cI
	gu = *(*int64)(unsafe.Add(a, uint32(c)+1104))
	*(*int64)(unsafe.Add(a, uint32(c)+688)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(c)+1120))
	*(*int64)(unsafe.Add(a, uint32(c)+672)) = gv
	iL = Fn3787(m, c+688, c+672)
	a = m.M
	if iL == 0 {
		goto b
	}
	goto c
bp:
	eP = bT + 1
	eQ = eJ
	goto H
bn:
	eO = Fn2050(m, eL, aJ, o)
	a = m.M
	if eO == 0 {
		goto b
	}
	iJ = *(*int32)(unsafe.Add(a, _consts[112]))
	eP = eO
	eQ = iJ
	goto H
aV:
	eT = -2147483648
	goto aW
aX:
	eU = 0
	goto aY
aq:
	gI = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if gI&4294967167 != 67 {
		goto bq
	}
	gJ = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = gK
br:
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(d))) = gO
	goto v
ap:
	iP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if iP != 1 {
		goto bs
	}
	gC = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = gD
bt:
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(d))) = gH
	goto v
bs:
	gE = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = gF
	Fn1514(m, b+1120, b+528)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	goto bt
bq:
	gL = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gM
	Fn1506(m, b+1120, b+544)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	goto br
ar:
	if bY&-129 != 67 {
		goto bu
	}
	e3 = bY & 255
	switch e3 + -67 {
	case 0:
		goto bv
	case 1, 2, 3, 4:
		goto bw
	case 5:
		goto bx
	default:
	}
	if e3 == 195 {
		goto by
	}
bw:
	Fn3694(m, 42, 49816)
	a = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
as:
	gQ = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gR
	Fn1514(m, b+1120, b+368)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	kE = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	K = kE
	goto at
au:
	f2 = float64(0)
	f3 = base.F64_trunc(K)
	if base.F64_eq(f3, f2) != 0 {
		bc = f2
		goto k
	}
	bc = f3
	goto k
av:
	iW = Fn3696(m, eY, eX)
	a = m.M
	Y = iW
	goto aw
ax:
	i0 = Fn3696(m, e1, e0)
	a = m.M
	aa = i0
	goto ay
n:
	ha = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(d))) = hb
	goto w
by:
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aq
	cV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cV
	cW = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aq
	g6 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	g7 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = g7
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = g6
	Fn2107(m, b+1120, b+512, b+496, b+480)
	a = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = g9
	goto n
bu:
	cU = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cU
	*(*int64)(unsafe.Add(a, uint32(d))) = cU
	goto w
bv:
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ap
	cS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cS
	cT = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ap
	g4 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = g5
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ap
	Fn2216(m, b+1056, b+416, b+400, b+384)
	a = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	goto n
bx:
	ao = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ao
	cQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cQ
	cR = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ao
	g0 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	g1 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = g1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = g0
	Fn1930(m, b+1120, b+464, b+448, b+432)
	a = m.M
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = g3
	goto n
aA:
	if !(85 <= uint32(ac)) {
		ad = 2
		goto l
	}
	if !(87 <= uint32(ac)) {
		ad = 4
		goto l
	}
	if ac == 90 {
		goto bz
	}
	e7 = 8
bA:
	if ac == 89 {
		goto bB
	}
	e8 = e7
bC:
	ad = e8
	goto l
bz:
	e7 = 4
	goto bA
bB:
	e8 = 2
	goto bC
z:
	if base.F64_lt(L, float64(0)) != 0 {
		goto bD
	}
	e9 = 2147483647
bE:
	if base.F64_ne(L, L) != 0 {
		goto bF
	}
	fa = e9
bG:
	b2 = fa
	goto aC
aB:
	if b1*ad+aO <= aP {
		fb = b1
		goto aD
	}
	j = bd
	goto f
bD:
	e9 = -2147483648
	goto bE
bF:
	fa = 0
	goto bG
A:
	if base.F64_lt(j, float64(0)) != 0 {
		goto bH
	}
	fc = 2147483647
bI:
	if base.F64_ne(j, j) != 0 {
		goto bJ
	}
	fd = fc
bK:
	b3 = fd
	goto y
bH:
	fc = -2147483648
	goto bI
bJ:
	fd = 0
	goto bK
aG:
	jb = Fn3696(m, fg, ff)
	a = m.M
	aR = jb
	goto aH
aI:
	fj = fh
	goto aJ
B:
	if x != 1 {
		goto bL
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ar
	if ar != 1 {
		goto bM
	}
	f4 = be
	f5 = be
bN:
	f6 = base.F64_sub(f5, f4)
	if base.F64_ne(f6, f6) != 0 {
		goto bO
	}
	c6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c6
	c7 = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c7
	hu = *(*int64)(unsafe.Add(a, uint32(f)+8))
	hv = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b))) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hv
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hu
	Fn1867(m, b+1120, b+16, b)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	hw = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = hx
bP:
	hy = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(p))) = hz
	goto m
bL:
	if x&-129 != 67 {
		goto bQ
	}
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	aS = ae + fk
	fl = *(*int32)(unsafe.Add(a, uint32(aS)))
	if fl != -1 {
		b8 = fl
		goto I
	}
	bf = float64(0)
	jh = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(ae+(jh-aT)+-4)))
	if aU < 0 {
		k = bf
		goto g
	}
	if 83 <= uint32(x) {
		goto bR
	}
	aV = 1
J:
	b6 = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	if -1 < b6 {
		goto bS
	}
	if aU < aT {
		k = bf
		goto g
	}
	N = base.F64_floor(base.F64_div(base.F64_convert_i32_s(aU-aT), base.F64_convert_i32_u(aV)))
	if base.F64_gt(N, float64(-2.147483649e+09)) == 0 {
		goto K
	}
	if base.F64_lt(N, float64(2.147483648e+09)) == 0 {
		goto K
	}
	b7 = base.I32_trunc_sat_f64_s(N)
bT:
	if b7 < 0 {
		k = bf
		goto g
	}
	fp = b7
bU:
	k = base.F64_convert_i32_u(fp)
g:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto L
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto L
	}
	b8 = base.I32_trunc_sat_f64_s(k)
I:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 1
	s = base.F64_add(base.F64_convert_i32_s(b8), float64(2))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = s
	if base.F64_gt(s, float64(-2.147483649e+09)) == 0 {
		goto M
	}
	if base.F64_lt(s, float64(2.147483648e+09)) == 0 {
		goto M
	}
	aW = base.I32_trunc_sat_f64_s(s)
bV:
	fu = aW + 12
	if uint32(fu) < 8193 {
		goto bW
	}
	ji = m.G0
	y = ji - 32
	m.G0 = y
	af = fu
N:
	jj = *(*int32)(unsafe.Add(a, _consts[58]))
	if jj != 0 {
		goto bX
	}
	Fn3698(m)
	a = m.M
	goto N
bM:
	hq = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hr
	Fn1523(m, b+1120, b+48)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	hs = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ht
	kH = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	Fn1523(m, b+1104, b+32)
	a = m.M
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	kI = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	f4 = kI
	f5 = kH
	goto bN
bO:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = 4648066659167240192
	goto bP
O:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 1
	a5 = a4 + cm
	j4 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	l = base.F64_convert_i32_s(a6)
	f7 = base.F64_mul(l, float64(4))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = f7
	cn = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	f8 = base.F64_abs(l)
	if base.F64_lt(f7, base.F64_convert_i32_s(j4)) == 0 {
		cv = cm
		goto P
	}
	if base.F64_lt(f8, float64(9.223372036854776e+18)) != 0 {
		fJ = a6
		goto bY
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		fI = 0
		goto bZ
	}
	f9 = float64(4.294967296e+09)
	cz = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), f9)), l)
	if base.F64_lt(cz, float64(0)) != 0 {
		goto b0
	}
	ga = cz
b1:
	fI = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ga))
bZ:
	fJ = fI
bY:
	O = base.F64_add(base.F64_convert_i32_s(fJ<<(uint(cn)%32)), float64(6))
	if base.F64_gt(O, float64(-2.147483649e+09)) == 0 {
		goto Q
	}
	if base.F64_lt(O, float64(2.147483648e+09)) == 0 {
		goto Q
	}
	a7 = base.I32_trunc_sat_f64_s(O)
b2:
	if uint32(a7) < 8193 {
		goto b3
	}
	j5 = m.G0
	E = j5 - 32
	m.G0 = E
	ai = a7
R:
	j6 = *(*int32)(unsafe.Add(a, _consts[58]))
	if j6 != 0 {
		goto b4
	}
	Fn3698(m)
	a = m.M
	goto R
bQ:
	jQ = 0
	fy = *(*int32)(unsafe.Add(a, _consts[1]))
	fz = int32(*(*uint8)(unsafe.Add(a, _consts[114])))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(fz<<1)+uint32(_consts[36]))))
	ci = fz * 12
	D = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[37])))
	jR = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[38])))
	if uint32(jR) <= uint32(D) {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[37]))) = D + a0
	jS = *(*int32)(unsafe.Add(a, _consts[39]))
	jT = -2
	*(*uint8)(unsafe.Add(a, uint32(jS+int32(uint32(D)>>4)))) = uint8(jT)
	if a0 == 0 {
		fA = D
		goto S
	}
	jU = 0
	jV = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, jV+D, jU, a0)
	cj = D
b6:
	fB = 2147483647
	if uint32(cj) < uint32(fB) {
		goto b7
	}
	ck = fB
b8:
	fC = fy + ck
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(fC)+8)) = fD
	*(*int64)(unsafe.Add(a, uint32(fC))) = 2147483648000
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cK
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = f1
	hM = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = hP
	fE = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	fF = int32(*(*uint16)(unsafe.Add(a, uint32(fE<<1)+uint32(_consts[36]))))
	cl = fE * 12
	a1 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[37])))
	jX = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[38])))
	if uint32(jX) <= uint32(a1) {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[37]))) = a1 + fF
	jY = *(*int32)(unsafe.Add(a, _consts[39]))
	jZ = 72
	*(*uint8)(unsafe.Add(a, uint32(jY+int32(uint32(a1)>>4)))) = uint8(jZ)
	a2 = a1
ca:
	j1 = 0
	fG = *(*int32)(unsafe.Add(a, _consts[1]))
	a3 = fG + a2
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = j1
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = 4
	fH = a2 + 16
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = fH
	*(*int32)(unsafe.Add(a, uint32(a3))) = fD
	base.MemoryFill(m, fG+fH, int32(0), int32(32))
	dq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dq
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(a2)
	hQ = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(q)+8))
	hT = *(*int64)(unsafe.Add(a, uint32(q)))
	hU = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hV
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hT
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hS
	hW = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hY
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dq
	j2 = Fn1547(m, ck, b+144, b+128, b+112, 0, b+96, b+80)
	a = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	cm = j2
	a4 = fy
	goto O
bR:
	if !(85 <= uint32(x)) {
		aV = 2
		goto J
	}
	if uint32(x) < 87 {
		goto cb
	}
	fm = 8
cc:
	aV = fm
	goto J
cb:
	fm = 4
	goto cc
K:
	if base.F64_lt(N, float64(0)) != 0 {
		goto cd
	}
	fn = 2147483647
ce:
	if base.F64_ne(N, N) != 0 {
		goto cf
	}
	fo = fn
cg:
	b7 = fo
	goto bT
bS:
	if b6*aV+aT <= aU {
		fp = b6
		goto bU
	}
	k = bf
	goto g
cd:
	fn = -2147483648
	goto ce
cf:
	fo = 0
	goto cg
L:
	if base.F64_lt(k, float64(0)) != 0 {
		goto ch
	}
	fq = 2147483647
ci:
	if base.F64_ne(k, k) != 0 {
		goto cj
	}
	fr = fq
ck:
	b8 = fr
	goto I
ch:
	fq = -2147483648
	goto ci
cj:
	fr = 0
	goto ck
M:
	if base.F64_lt(s, float64(0)) != 0 {
		goto cl
	}
	fs = 2147483647
cm:
	if base.F64_ne(s, s) != 0 {
		goto cn
	}
	ft = fs
co:
	aW = ft
	goto bV
cl:
	fs = -2147483648
	goto cm
cn:
	ft = 0
	goto co
h:
	fw = 2147483647
	if uint32(ah) < uint32(fw) {
		goto cp
	}
	cg = fw
cq:
	ch = ae + cg
	fx = 0
	*(*int32)(unsafe.Add(a, uint32(ch)+8)) = fx
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(ch))) = fx
	hK = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hL
	jO = Fn1684(m, cg, b+64)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	cm = jO
	a4 = ae
	goto O
bW:
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aW+19)>>3))+uint32(_consts[104]))))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(fv<<1)+uint32(_consts[36]))))
	cc = fv * 12
	A = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[37])))
	jw = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[38])))
	if uint32(jw) <= uint32(A) {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[37]))) = A + aY
	jx = 0
	jy = *(*int32)(unsafe.Add(a, _consts[39]))
	jz = 254
	*(*uint8)(unsafe.Add(a, uint32(jy+int32(uint32(A)>>4)))) = uint8(jz)
	if aY == jx {
		ah = A
		goto h
	}
	base.MemoryFill(m, ae+A, int32(0), aY)
	ah = A
	goto h
cs:
	ah = cb
	goto h
ct:
	js = 0
	jt = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(y+16))) = jt
	*(*int32)(unsafe.Add(a, uint32(y))) = af
	hE = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = int64(uint64(hE) >> 20)
	ju = *(*int32)(unsafe.Add(a, _consts[106]))
	jv = Fn3668(m, ju, 33562026, y)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = y + 32
	goto cs
cu:
	*(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[37]))) = z + aX
	jo = *(*int32)(unsafe.Add(a, _consts[39]))
	jp = -2
	*(*uint8)(unsafe.Add(a, uint32(jo+int32(uint32(z)>>4)))) = uint8(jp)
	if aX == 0 {
		cb = z
		goto o
	}
	jq = 0
	jr = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, jr+z, jq, aX)
	cb = z
	goto o
bX:
	jk = 0
	hA = *(*int64)(unsafe.Add(a, _consts[107]))
	hB = *(*int64)(unsafe.Add(a, _consts[108]))
	c8 = hA + hB
	bj = int64(*(*uint32)(unsafe.Add(a, _consts[109])))
	hC = *(*int64)(unsafe.Add(a, _consts[110]))
	if hC < 51 {
		bl = bj
		goto cv
	}
	hD = *(*int64)(unsafe.Add(a, _consts[111]))
	c9 = hD << 1
	da = 134217728
	if c9 < da {
		goto cw
	}
	bk = da
cx:
	if bj < bk {
		goto cy
	}
	db = bj
cz:
	bl = db
cv:
	dc = 134217728
	dd = int64(*(*uint32)(unsafe.Add(a, _consts[71])))
	if uint64(dd) < uint64(dc) {
		goto cA
	}
	as = 0
cB:
	de = 1048576
	if uint64(de) < uint64(as) {
		goto cC
	}
	df = de
cD:
	if uint64(as) < uint64(bl) {
		goto cE
	}
	dg = bl
cF:
	if c8 < dg {
		goto cG
	}
	*(*int64)(unsafe.Add(a, _consts[107])) = 0
	Fn3717(m, c8)
	a = m.M
cG:
	if uint32(af) < 8193 {
		goto cH
	}
	jl = Fn3718(m, af, 0)
	a = m.M
	cb = jl
	goto o
cw:
	bk = c9
	goto cx
cy:
	db = bk
	goto cz
cA:
	as = int64(uint64(dc-dd) >> 2)
	goto cB
cC:
	df = as
	goto cD
cE:
	dg = df
	goto cF
cH:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(af+7)>>3))+uint32(_consts[104]))))
	jm = Fn3716(m, b9)
	a = m.M
	if jm == 0 {
		goto ct
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(b9<<1)+uint32(_consts[36]))))
	ca = b9 * 12
	z = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[37])))
	jn = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[38])))
	if uint32(jn) <= uint32(z) {
		af = aX
		goto N
	}
	goto cu
cr:
	jA = m.G0
	B = jA - 32
	m.G0 = B
	ag = aY
T:
	jB = *(*int32)(unsafe.Add(a, _consts[58]))
	if jB != 0 {
		goto cI
	}
	Fn3698(m)
	a = m.M
	goto T
cJ:
	ah = cf
	goto h
cK:
	jK = 0
	jL = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(B+16))) = jL
	*(*int32)(unsafe.Add(a, uint32(B))) = ag
	hJ = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = int64(uint64(hJ) >> 20)
	jM = *(*int32)(unsafe.Add(a, _consts[106]))
	jN = Fn3668(m, jM, 33562026, B)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = B + 32
	goto cJ
cL:
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[37]))) = C + aZ
	jG = *(*int32)(unsafe.Add(a, _consts[39]))
	jH = -2
	*(*uint8)(unsafe.Add(a, uint32(jG+int32(uint32(C)>>4)))) = uint8(jH)
	if aZ == 0 {
		cf = C
		goto p
	}
	jI = 0
	jJ = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, jJ+C, jI, aZ)
	cf = C
	goto p
cI:
	jC = 0
	hF = *(*int64)(unsafe.Add(a, _consts[107]))
	hG = *(*int64)(unsafe.Add(a, _consts[108]))
	dh = hF + hG
	bm = int64(*(*uint32)(unsafe.Add(a, _consts[109])))
	hH = *(*int64)(unsafe.Add(a, _consts[110]))
	if hH < 51 {
		bo = bm
		goto cM
	}
	hI = *(*int64)(unsafe.Add(a, _consts[111]))
	di = hI << 1
	dj = 134217728
	if di < dj {
		goto cN
	}
	bn = dj
cO:
	if bm < bn {
		goto cP
	}
	dk = bm
cQ:
	bo = dk
cM:
	dl = 134217728
	dm = int64(*(*uint32)(unsafe.Add(a, _consts[71])))
	if uint64(dm) < uint64(dl) {
		goto cR
	}
	at = 0
cS:
	dn = 1048576
	if uint64(dn) < uint64(at) {
		goto cT
	}
	do = dn
cU:
	if uint64(at) < uint64(bo) {
		goto cV
	}
	dp = bo
cW:
	if dh < dp {
		goto cX
	}
	*(*int64)(unsafe.Add(a, _consts[107])) = 0
	Fn3717(m, dh)
	a = m.M
cX:
	if uint32(ag) < 8193 {
		goto cY
	}
	jD = Fn3718(m, ag, 0)
	a = m.M
	cf = jD
	goto p
cN:
	bn = di
	goto cO
cP:
	dk = bn
	goto cQ
cR:
	at = int64(uint64(dl-dm) >> 2)
	goto cS
cT:
	do = at
	goto cU
cV:
	dp = do
	goto cW
cY:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ag+7)>>3))+uint32(_consts[104]))))
	jE = Fn3716(m, cd)
	a = m.M
	if jE == 0 {
		goto cK
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(cd<<1)+uint32(_consts[36]))))
	ce = cd * 12
	C = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[37])))
	jF = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[38])))
	if uint32(jF) <= uint32(C) {
		ag = aZ
		goto T
	}
	goto cL
cp:
	cg = ah
	goto cq
S:
	cj = fA
	goto b6
b5:
	jW = Fn3696(m, a0, jQ)
	a = m.M
	fA = jW
	goto S
b7:
	ck = cj
	goto b8
b9:
	j0 = Fn3696(m, fF, 72)
	a = m.M
	a2 = j0
	goto ca
P:
	if base.F64_lt(f8, float64(9.223372036854776e+18)) != 0 {
		fQ = a6
		goto cZ
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		fP = 0
		goto c0
	}
	gb = float64(4.294967296e+09)
	cA = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), gb)), l)
	if base.F64_lt(cA, float64(0)) != 0 {
		goto c1
	}
	gc = cA
c2:
	fP = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gc))
c0:
	fQ = fP
cZ:
	fR = a4 + cv
	fS = fQ << (uint(cn) % 32)
	if fS == 0 {
		goto c3
	}
	base.MemoryCopy(m, fR+4, a5+12, fS)
c3:
	*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_convert_i32_s(cv)
	*(*int32)(unsafe.Add(a, uint32(fR))) = a6
	if cn == 0 {
		goto c4
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 67
	goto m
b0:
	ga = base.F64_add(cz, f9)
	goto b1
Q:
	if base.F64_lt(O, float64(0)) != 0 {
		goto c5
	}
	fK = 2147483647
c6:
	if base.F64_ne(O, O) != 0 {
		goto c7
	}
	fL = fK
c8:
	a7 = fL
	goto b2
c5:
	fK = -2147483648
	goto c6
c7:
	fL = 0
	goto c8
i:
	fN = 2147483647
	if uint32(ak) < uint32(fN) {
		goto c9
	}
	fO = fN
da:
	cv = fO
	goto P
b3:
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a7+7)>>3))+uint32(_consts[104]))))
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(fM<<1)+uint32(_consts[36]))))
	cr = fM * 12
	G = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[37])))
	kj = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[38])))
	if uint32(kj) <= uint32(G) {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[37]))) = G + a9
	kk = 0
	kl = *(*int32)(unsafe.Add(a, _consts[39]))
	km = 254
	*(*uint8)(unsafe.Add(a, uint32(kl+int32(uint32(G)>>4)))) = uint8(km)
	if a9 == kk {
		ak = G
		goto i
	}
	base.MemoryFill(m, a4+G, int32(0), a9)
	ak = G
	goto i
dc:
	ak = cq
	goto i
dd:
	kf = 0
	kg = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(E+16))) = kg
	*(*int32)(unsafe.Add(a, uint32(E))) = ai
	h3 = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = int64(uint64(h3) >> 20)
	kh = *(*int32)(unsafe.Add(a, _consts[106]))
	ki = Fn3668(m, kh, 33562026, E)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.G0 = E + 32
	goto dc
de:
	*(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[37]))) = F + a8
	kb = *(*int32)(unsafe.Add(a, _consts[39]))
	kc = -2
	*(*uint8)(unsafe.Add(a, uint32(kb+int32(uint32(F)>>4)))) = uint8(kc)
	if a8 == 0 {
		cq = F
		goto q
	}
	kd = 0
	ke = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, ke+F, kd, a8)
	cq = F
	goto q
b4:
	j7 = 0
	hZ = *(*int64)(unsafe.Add(a, _consts[107]))
	h0 = *(*int64)(unsafe.Add(a, _consts[108]))
	dr = hZ + h0
	bp = int64(*(*uint32)(unsafe.Add(a, _consts[109])))
	h1 = *(*int64)(unsafe.Add(a, _consts[110]))
	if h1 < 51 {
		br = bp
		goto df
	}
	h2 = *(*int64)(unsafe.Add(a, _consts[111]))
	ds = h2 << 1
	dt = 134217728
	if ds < dt {
		goto dg
	}
	bq = dt
dh:
	if bp < bq {
		goto di
	}
	du = bp
dj:
	br = du
df:
	dv = 134217728
	dw = int64(*(*uint32)(unsafe.Add(a, _consts[71])))
	if uint64(dw) < uint64(dv) {
		goto dk
	}
	au = 0
dl:
	dx = 1048576
	if uint64(dx) < uint64(au) {
		goto dm
	}
	dy = dx
dn:
	if uint64(au) < uint64(br) {
		goto do
	}
	dz = br
dp:
	if dr < dz {
		goto dq
	}
	*(*int64)(unsafe.Add(a, _consts[107])) = 0
	Fn3717(m, dr)
	a = m.M
dq:
	if uint32(ai) < 8193 {
		goto dr
	}
	j8 = Fn3718(m, ai, 0)
	a = m.M
	cq = j8
	goto q
dg:
	bq = ds
	goto dh
di:
	du = bq
	goto dj
dk:
	au = int64(uint64(dv-dw) >> 2)
	goto dl
dm:
	dy = au
	goto dn
do:
	dz = dy
	goto dp
dr:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ai+7)>>3))+uint32(_consts[104]))))
	j9 = Fn3716(m, co)
	a = m.M
	if j9 == 0 {
		goto dd
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(co<<1)+uint32(_consts[36]))))
	cp = co * 12
	F = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[37])))
	ka = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[38])))
	if uint32(ka) <= uint32(F) {
		ai = a8
		goto R
	}
	goto de
db:
	kn = m.G0
	H = kn - 32
	m.G0 = H
	aj = a9
U:
	ko = *(*int32)(unsafe.Add(a, _consts[58]))
	if ko != 0 {
		goto ds
	}
	Fn3698(m)
	a = m.M
	goto U
dt:
	ak = cu
	goto i
du:
	kx = 0
	ky = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(H+16))) = ky
	*(*int32)(unsafe.Add(a, uint32(H))) = aj
	h8 = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = int64(uint64(h8) >> 20)
	kz = *(*int32)(unsafe.Add(a, _consts[106]))
	kA = Fn3668(m, kz, 33562026, H)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.G0 = H + 32
	goto dt
dv:
	*(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[37]))) = I + ba
	kt = *(*int32)(unsafe.Add(a, _consts[39]))
	ku = -2
	*(*uint8)(unsafe.Add(a, uint32(kt+int32(uint32(I)>>4)))) = uint8(ku)
	if ba == 0 {
		cu = I
		goto r
	}
	kv = 0
	kw = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, kw+I, kv, ba)
	cu = I
	goto r
ds:
	kp = 0
	h4 = *(*int64)(unsafe.Add(a, _consts[107]))
	h5 = *(*int64)(unsafe.Add(a, _consts[108]))
	dA = h4 + h5
	bs = int64(*(*uint32)(unsafe.Add(a, _consts[109])))
	h6 = *(*int64)(unsafe.Add(a, _consts[110]))
	if h6 < 51 {
		bu = bs
		goto dw
	}
	h7 = *(*int64)(unsafe.Add(a, _consts[111]))
	dB = h7 << 1
	dC = 134217728
	if dB < dC {
		goto dx
	}
	bt = dC
dy:
	if bs < bt {
		goto dz
	}
	dD = bs
dA:
	bu = dD
dw:
	dE = 134217728
	dF = int64(*(*uint32)(unsafe.Add(a, _consts[71])))
	if uint64(dF) < uint64(dE) {
		goto dB
	}
	av = 0
dC:
	dG = 1048576
	if uint64(dG) < uint64(av) {
		goto dD
	}
	dH = dG
dE:
	if uint64(av) < uint64(bu) {
		goto dF
	}
	dI = bu
dG:
	if dA < dI {
		goto dH
	}
	*(*int64)(unsafe.Add(a, _consts[107])) = 0
	Fn3717(m, dA)
	a = m.M
dH:
	if uint32(aj) < 8193 {
		goto dI
	}
	kq = Fn3718(m, aj, 0)
	a = m.M
	cu = kq
	goto r
dx:
	bt = dB
	goto dy
dz:
	dD = bt
	goto dA
dB:
	av = int64(uint64(dE-dF) >> 2)
	goto dC
dD:
	dH = av
	goto dE
dF:
	dI = dH
	goto dG
dI:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aj+7)>>3))+uint32(_consts[104]))))
	kr = Fn3716(m, cs)
	a = m.M
	if kr == 0 {
		goto du
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(cs<<1)+uint32(_consts[36]))))
	ct = cs * 12
	I = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[37])))
	ks = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[38])))
	if uint32(ks) <= uint32(I) {
		aj = ba
		goto U
	}
	goto dv
c9:
	fO = ak
	goto da
c1:
	gc = base.F64_add(cA, gb)
	goto c2
c4:
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 195
	goto m
}
func Fn2044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var aZ, b, a0, a1, ai, r, s, N, aj, a2, O, ak, al, am, a3, an int32
	var t, P, c, a4, a5, a6, a7, a8, h, ao, u, v, ap, aq, i, j int32
	var Q, a9, ba, bb, ar, as, at, au, bc, av, w, R, aw, bd, S, x int32
	var T, ax, be, U, ay, az, aA, bf, aB, y, V, d, bg, bh, bi, bj int32
	var bk, k, aC, z, A, aD, aE, e, l, W, bl, bm, bn, X, B, Y int32
	var aF, bo, Z, aG, aH, aI, bp, aJ, C, aa, f, bq, br, bs, bt, bu int32
	var n, aK, D, E, aL, aM, F, o, ab, bv, bw, bx, aN, aO, by, ac int32
	var G, ad, aP, bz, ae, aQ, aR, aS, bA, aT, H, af, g, bB, bC, bD int32
	var bE, bF, p, aU, I, J, aV, aW, K, q, ag, bG, bH, bI, aX int32
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, ah, aY, bT, bU, bV, bW int64
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int64
	var b7, L float64
	aZ = m.G0
	b = aZ - 192
	m.G0 = b
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bQ
	Fn1546(m, b+176, b+160, b+144, b+128, b+112)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l3))) = bS
	a1 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a1 != 0 {
		goto l
	}
	b7 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(b7) == 0 {
		aX = l0
		goto m
	}
l:
	L = *(*float64)(unsafe.Add(a, uint32(l7)))
	ah = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	aY = ah & 4294967295
	if aY != 0 {
		goto n
	}
	ai = base.I32_trunc_sat_f64_u(L)
	if ai == 0 {
		w = l0
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = L
	if ai != 0 {
		goto g
	}
	w = l0
b:
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bW
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	aw = Fn1684(m, w, b+80)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	x = S + aw
	T = *(*int32)(unsafe.Add(a, uint32(x)))
	ax = T + 1
	be = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if ax <= be {
		e = aw
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ay = ax << 1
	az = ay << (uint(U) % 32)
	aA = int32(int64(az) + int64(int32(12)))
	if uint32(aA) < 8193 {
		goto o
	}
	bf = Fn3696(m, aA, 0)
	a = m.M
	k = bf
c:
	aC = 2147483647
	if uint32(k) < uint32(aC) {
		goto p
	}
	z = aC
q:
	A = S + z
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(A))) = T
	aD = T << (uint(U&31) % 32)
	if aD == 0 {
		e = z
		goto h
	}
	aE = 12
	base.MemoryCopy(m, A+aE, x+aE, aD)
	e = z
h:
	l = R + e
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	bl = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if bl == 0 {
		goto r
	}
	bm = 58
	*(*uint16)(unsafe.Add(a, uint32(l+W<<1)+12)) = uint16(bm)
s:
	*(*int32)(unsafe.Add(a, uint32(l))) = W + 1
	if aY != 0 {
		goto t
	}
	if base.I32_trunc_sat_f64_u(L) == 0 {
		aN = e
		goto u
	}
t:
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	B = X + e
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	aF = Y + 1
	bo = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if aF <= bo {
		F = e
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aG = aF << 1
	aH = aG << (uint(Z) % 32)
	aI = int32(int64(aH) + int64(int32(12)))
	if uint32(aI) < 8193 {
		goto v
	}
	bp = Fn3696(m, aI, 0)
	a = m.M
	n = bp
d:
	aK = 2147483647
	if uint32(n) < uint32(aK) {
		goto w
	}
	D = aK
x:
	E = X + D
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(E))) = Y
	aL = Y << (uint(Z&31) % 32)
	if aL == 0 {
		F = D
		goto i
	}
	aM = 12
	base.MemoryCopy(m, E+aM, B+aM, aL)
	F = D
i:
	o = R + F
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	bv = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if bv == 0 {
		goto y
	}
	bw = 32
	*(*uint16)(unsafe.Add(a, uint32(o+ab<<1)+12)) = uint16(bw)
z:
	*(*int32)(unsafe.Add(a, uint32(o))) = ab + 1
	aN = F
u:
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b))) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b6
	aO = Fn1547(m, aN, b+64, b+48, b+32, l6, b+16, b)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	G = ac + aO
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	aP = ad + 1
	bz = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if aP <= bz {
		K = aO
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(G)+8))
	aQ = aP << 1
	aR = aQ << (uint(ae) % 32)
	aS = int32(int64(aR) + int64(int32(12)))
	if uint32(aS) < 8193 {
		goto A
	}
	bA = Fn3696(m, aS, 0)
	a = m.M
	p = bA
e:
	aU = 2147483647
	if uint32(p) < uint32(aU) {
		goto B
	}
	I = aU
C:
	J = ac + I
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(J))) = ad
	aV = ad << (uint(ae&31) % 32)
	if aV == 0 {
		K = I
		goto j
	}
	aW = 12
	base.MemoryCopy(m, J+aW, G+aW, aV)
	K = I
j:
	q = R + K
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	bG = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if bG == 0 {
		goto D
	}
	bH = 44
	*(*uint16)(unsafe.Add(a, uint32(q+ag<<1)+12)) = uint16(bH)
E:
	*(*int32)(unsafe.Add(a, uint32(q))) = ag + 1
	aX = K
m:
	m.G0 = b + 192
	return aX
a:
	return 0
g:
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = r + l0
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	aj = N + 1
	a2 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if aj <= a2 {
		i = l0
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ak = aj << 1
	al = ak << (uint(O) % 32)
	am = int32(int64(al) + int64(int32(12)))
	if uint32(am) < 8193 {
		goto F
	}
	a3 = Fn3696(m, am, 0)
	a = m.M
	h = a3
f:
	ao = 2147483647
	if uint32(h) < uint32(ao) {
		goto G
	}
	u = ao
H:
	v = r + u
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(v))) = N
	ap = N << (uint(O&31) % 32)
	if ap == 0 {
		i = u
		goto k
	}
	aq = 12
	base.MemoryCopy(m, v+aq, s+aq, ap)
	i = u
k:
	j = r + i
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if a9 == 0 {
		goto I
	}
	ba = 10
	*(*uint16)(unsafe.Add(a, uint32(j+Q<<1)+12)) = uint16(ba)
J:
	ar = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Q + ar
	if l6 < ar {
		w = i
		goto b
	}
	as = i
	at = l6
K:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bU
	au = Fn1683(m, as, b+96)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	av = at + -1
	if av != 0 {
		as = au
		at = av
		goto K
	}
	w = au
	goto b
n:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = L
	goto g
F:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(al)+int64(int32(19))))>>3))+uint32(_consts[104]))))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(an<<1)+uint32(_consts[36]))))
	P = an * 12
	c = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[37])))
	a4 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[38])))
	if uint32(a4) <= uint32(c) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[37]))) = c + t
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[39]))
	a7 = 254
	*(*uint8)(unsafe.Add(a, uint32(a6+int32(uint32(c)>>4)))) = uint8(a7)
	if t == a5 {
		h = c
		goto f
	}
	base.MemoryFill(m, r+c, int32(0), t)
	h = c
	goto f
L:
	a8 = Fn3696(m, t, 0)
	a = m.M
	h = a8
	goto f
G:
	u = h
	goto H
I:
	bb = 10
	*(*uint8)(unsafe.Add(a, uint32(j+Q)+12)) = uint8(bb)
	goto J
o:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(az)+int64(int32(19))))>>3))+uint32(_consts[104]))))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(aB<<1)+uint32(_consts[36]))))
	V = aB * 12
	d = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[37])))
	bg = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[38])))
	if uint32(bg) <= uint32(d) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[37]))) = d + y
	bh = 0
	bi = *(*int32)(unsafe.Add(a, _consts[39]))
	bj = 254
	*(*uint8)(unsafe.Add(a, uint32(bi+int32(uint32(d)>>4)))) = uint8(bj)
	if y == bh {
		k = d
		goto c
	}
	base.MemoryFill(m, S+d, int32(0), y)
	k = d
	goto c
M:
	bk = Fn3696(m, y, 0)
	a = m.M
	k = bk
	goto c
p:
	z = k
	goto q
r:
	bn = 58
	*(*uint8)(unsafe.Add(a, uint32(l+W)+12)) = uint8(bn)
	goto s
v:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(aH)+int64(int32(19))))>>3))+uint32(_consts[104]))))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(aJ<<1)+uint32(_consts[36]))))
	aa = aJ * 12
	f = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[37])))
	bq = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[38])))
	if uint32(bq) <= uint32(f) {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[37]))) = f + C
	br = 0
	bs = *(*int32)(unsafe.Add(a, _consts[39]))
	bt = 254
	*(*uint8)(unsafe.Add(a, uint32(bs+int32(uint32(f)>>4)))) = uint8(bt)
	if C == br {
		n = f
		goto d
	}
	base.MemoryFill(m, X+f, int32(0), C)
	n = f
	goto d
N:
	bu = Fn3696(m, C, 0)
	a = m.M
	n = bu
	goto d
w:
	D = n
	goto x
y:
	bx = 32
	*(*uint8)(unsafe.Add(a, uint32(o+ab)+12)) = uint8(bx)
	goto z
A:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(aR)+int64(int32(19))))>>3))+uint32(_consts[104]))))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(aT<<1)+uint32(_consts[36]))))
	af = aT * 12
	g = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[37])))
	bB = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[38])))
	if uint32(bB) <= uint32(g) {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[37]))) = g + H
	bC = 0
	bD = *(*int32)(unsafe.Add(a, _consts[39]))
	bE = 254
	*(*uint8)(unsafe.Add(a, uint32(bD+int32(uint32(g)>>4)))) = uint8(bE)
	if H == bC {
		p = g
		goto e
	}
	base.MemoryFill(m, ac+g, int32(0), H)
	p = g
	goto e
O:
	bF = Fn3696(m, H, 0)
	a = m.M
	p = bF
	goto e
B:
	I = p
	goto C
D:
	bI = 44
	*(*uint8)(unsafe.Add(a, uint32(q+ag)+12)) = uint8(bI)
	goto E
}
func Fn2337(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var aR, a, aS, aT, aU, aV, aW, aX, aY, aZ, a0, f, e, a1, a2, a3 int32
	var a4, a5, a6, K, g, L, A, a7, a8, a9, N, ba, bb, bc, bd, be int32
	var O, h, P, B, bf, bg, bh, Q, bi, bj, bk, bl, bm, v, R, i int32
	var S, C, bn, bo, bp, T, bq, br, bs, bt, bu, bv, U, bw, V, w int32
	var bx, by, bz, bA, W, j, X, D, bB, bC, bD, Y, bE, bF, bG, bH int32
	var bI, bJ, Z, aa, E, x, bK, bL, bM, bN, r, ab, bO, y, ac, ad int32
	var k, ae, F, bP, bQ, bR, af, bS, bT, bU, bV, bW, bX, bY, ag, bZ int32
	var ah, b0, ai, z, b1, b2, b3, b4 int32
	var d, b5, b6, aj, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci int64
	var ak, cj, ck, al, cl, cm, cn, G, co, cp, cq, cr, cs, l, ct, cu int64
	var cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, am, an int64
	var cJ, ao, cK, cL, cM, ap, cN, cO, aq, n, cP, cQ, cR, cS, cT, cU int64
	var cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, ar, as, c7, at int64
	var c8, c9, da, db, dc, au, dd, de, av, H, df, s, I, dg, dh, o int64
	var di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx int64
	var aw, ax, dy, ay, dz, dA, dB, dC, dD, az, dE, dF, dG, dH, dI, dJ int64
	var dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ int64
	var d0, d1, d2, d3, aA, aB, d4, d5, p, d6, d7, d8, d9, ea, eb, ec int64
	var ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, aC, aD, eo, aE, ep int64
	var eq, er, es, et, aF, aG, eu, ev, ew, ex, ey, ez, aH, eA, aI, q int64
	var eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ int64
	var eR, eS, aJ, aK, eT, aL, eU, eV, eW, eX, eY, eZ, aM, aN, e0, e1 int64
	var e2, e3, e4, e5, e6, e7, aO, aP, e8, e9, fa, fb, aQ, fc, fd, fe int64
	var ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu int64
	var fv int64
	var c, fw, fx, J, fy, fz, fA, fB, fC, fD, fE, t, fF, fG, fH, fI float64
	var fJ, u float64
	_, _, _, _ = aU, aV, a1, a2
	aR = m.G0
	a = aR - 3840
	m.G0 = a
	if 33030144 <= uint32(a+1776) {
		goto r
	}
	aS = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(aS-(a+1776)) < 131073 {
		goto r
	}
	Fn1427(m, a+1776)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
r:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = d
	aU = 8
	b5 = *(*int64)(unsafe.Add(b, _consts[115]))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = b5
	aV = 0
	b6 = *(*int64)(unsafe.Add(b, _consts[116]))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = b6
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = d
	aj = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = d
	b7 = *(*int64)(unsafe.Add(b, _consts[115]))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = b7
	b8 = *(*int64)(unsafe.Add(b, _consts[116]))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = b8
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = d
	Fn2464(m, l0, a+1280, a+1264, a+1248)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if aX != 1 {
		goto N
	}
	b9 = *(*int64)(unsafe.Add(b, _consts[117]))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = b9
	ca = *(*int64)(unsafe.Add(b, _consts[118]))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = cc
	Fn1759(m, a+1760, a+1200, a+1184)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
O:
	ak = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = ak
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = ck
	al = 4689989250827943936
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = ak
	Fn2240(m, a+1744, a+1168, a+1152)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	e = *(*int32)(unsafe.Add(b, uint32(a)+1752))
	a1 = base.B2i32(e != 72)
	a2 = base.B2i32(e&-129 != 67)
	c = float64(0)
b:
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1760)) = c
	if e != 72 {
		goto P
	}
	fw = *(*float64)(unsafe.Add(b, uint32(a)+1744))
	a3 = *(*int32)(unsafe.Add(b, uint32(f+base.I32_trunc_sat_f64_u(fw))))
	J = base.F64_convert_i32_u(a3)
	G = 1
Q:
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = G
	*(*float64)(unsafe.Add(b, uint32(a)+3824)) = J
	co = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	if co != 1 {
		goto s
	}
	if G != 1 {
		goto s
	}
	fy = *(*float64)(unsafe.Add(b, uint32(a)+1760))
	if base.F64_lt(fy, J) != 0 {
		goto t
	}
R:
	m.G0 = a + 3840
	return
a:
	return
N:
	cd = *(*int64)(unsafe.Add(b, _consts[118]))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = cd
	ce = *(*int64)(unsafe.Add(b, _consts[117]))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = cg
	Fn1759(m, a+3824, a+1232, a+1216)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = ci
	goto O
u:
	Fn3694(m, 42, 363568)
	b = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = cm
	Fn2465(m, a+3824, a+1136)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	fx = *(*float64)(unsafe.Add(b, uint32(a)+3824))
	J = fx
	G = cn
	goto Q
t:
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1712)) = c
	if e != 72 {
		goto S
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto v
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto v
	}
	g = base.I32_trunc_sat_f64_u(c)
T:
	if 2147483646 < uint32(g) {
		goto w
	}
	if base.F64_ne(c, base.F64_convert_i32_u(g)) != 0 {
		goto w
	}
	fz = *(*float64)(unsafe.Add(b, uint32(a)+1744))
	L = base.I32_trunc_sat_f64_u(fz)
	A = f + L
	a7 = *(*int32)(unsafe.Add(b, uint32(A)))
	if uint32(a7) <= uint32(g) {
		goto c
	}
	a8 = *(*int32)(unsafe.Add(b, uint32(A)+8))
	if uint32(a8) <= uint32(g) {
		goto c
	}
	a9 = *(*int32)(unsafe.Add(b, uint32(A)+4))
	l = *(*int64)(unsafe.Add(b, uint32(f+a9+g<<3)))
	if l == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(l) {
		goto U
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = l
d:
	an = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = an
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = cJ
	if base.I32_wrap_i64(an) != 0 {
		goto V
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = base.F64_convert_i32_u(L)
	ao = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = ao
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = cK
	Fn2157(m, a+1680, a+992, g)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
V:
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = cM
e:
	ap = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = ap
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = cO
	aq = 4689990350339571712
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = ap
	Fn2472(m, a+1728, a+976, a+960)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1712)) = c
	if e != 72 {
		goto W
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto x
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto x
	}
	h = base.I32_trunc_sat_f64_u(c)
X:
	if 2147483646 < uint32(h) {
		goto y
	}
	if base.F64_ne(c, base.F64_convert_i32_u(h)) != 0 {
		goto y
	}
	fA = *(*float64)(unsafe.Add(b, uint32(a)+1744))
	P = base.I32_trunc_sat_f64_u(fA)
	B = f + P
	bf = *(*int32)(unsafe.Add(b, uint32(B)))
	if uint32(bf) <= uint32(h) {
		goto f
	}
	bg = *(*int32)(unsafe.Add(b, uint32(B)+8))
	if uint32(bg) <= uint32(h) {
		goto f
	}
	bh = *(*int32)(unsafe.Add(b, uint32(B)+4))
	n = *(*int64)(unsafe.Add(b, uint32(f+bh+h<<3)))
	if n == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(n) {
		goto Y
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = n
g:
	as = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = as
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = c7
	if base.I32_wrap_i64(as) != 0 {
		goto Z
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1424)) = base.F64_convert_i32_u(P)
	at = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = at
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = c8
	Fn2157(m, a+3824, a+848, h)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = da
Z:
	db = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = dc
h:
	au = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = au
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = de
	av = 4690147030746529792
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = au
	Fn2472(m, a+1664, a+832, a+816)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = H
	df = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = df
	if H == 1 {
		goto aa
	}
	if base.I32_wrap_i64(H) != 1 {
		goto z
	}
	v = a + 1664
A:
	s = *(*int64)(unsafe.Add(b, uint32(v)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = s
	I = *(*int64)(unsafe.Add(b, uint32(v)))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = s
	if s == 1 {
		goto ab
	}
	if base.I32_wrap_i64(s) == 1 {
		goto B
	}
ac:
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1680)) = c
	d4 = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = d5
	if e != 72 {
		goto ad
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto C
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto C
	}
	j = base.I32_trunc_sat_f64_u(c)
ae:
	if 2147483646 < uint32(j) {
		goto D
	}
	if base.F64_ne(c, base.F64_convert_i32_u(j)) != 0 {
		goto D
	}
	fF = *(*float64)(unsafe.Add(b, uint32(a)+1744))
	X = base.I32_trunc_sat_f64_u(fF)
	D = f + X
	bB = *(*int32)(unsafe.Add(b, uint32(D)))
	if uint32(bB) <= uint32(j) {
		goto i
	}
	bC = *(*int32)(unsafe.Add(b, uint32(D)+8))
	if uint32(bC) <= uint32(j) {
		goto i
	}
	bD = *(*int32)(unsafe.Add(b, uint32(D)+4))
	p = *(*int64)(unsafe.Add(b, uint32(f+bD+j<<3)))
	if p == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(p) {
		goto af
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = p
j:
	aD = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = aD
	eo = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = eo
	if base.I32_wrap_i64(aD) != 0 {
		goto ag
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1376)) = base.F64_convert_i32_u(X)
	aE = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aE
	ep = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = ep
	Fn2157(m, a+3824, a+432, j)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = er
ag:
	es = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = es
	et = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = et
k:
	aF = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = aF
	aG = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = aG
	eu = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = ev
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aG
	ew = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = ex
	Fn2467(m, a+3824, a+416, a+400, a+384)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = ez
	bJ = 2
	Z = int32(*(*uint8)(unsafe.Add(b, _consts[32])))
	aa = int32(*(*uint16)(unsafe.Add(b, uint32(Z<<1)+uint32(_consts[36]))))
	E = Z * 12
	x = *(*int32)(unsafe.Add(b, uint32(E)+uint32(_consts[37])))
	bK = *(*int32)(unsafe.Add(b, uint32(E)+uint32(_consts[38])))
	if uint32(bK) <= uint32(x) {
		goto ah
	}
	*(*int32)(unsafe.Add(b, uint32(E)+uint32(_consts[37]))) = x + aa
	bL = *(*int32)(unsafe.Add(b, _consts[39]))
	bM = 72
	*(*uint8)(unsafe.Add(b, uint32(bL+int32(uint32(x)>>4)))) = uint8(bM)
	r = x
ai:
	ab = 0
	bO = *(*int32)(unsafe.Add(b, _consts[1]))
	y = bO + r
	*(*int32)(unsafe.Add(b, uint32(y)+12)) = ab
	*(*int32)(unsafe.Add(b, uint32(y)+8)) = bJ
	*(*int32)(unsafe.Add(b, uint32(y)+4)) = r + 16
	*(*int32)(unsafe.Add(b, uint32(y))) = ab
	aH = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	eA = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	ac = f + r
	*(*int32)(unsafe.Add(b, uint32(ac))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = eA
	fG = *(*float64)(unsafe.Add(b, uint32(a)+1600))
	if aH == 1 {
		goto aj
	}
	aI = -2234207627640831
ak:
	*(*int64)(unsafe.Add(b, uint32(ac)+16)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1584)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = aH
	if e != 72 {
		goto al
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto E
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto E
	}
	k = base.I32_trunc_sat_f64_u(c)
am:
	if 2147483646 < uint32(k) {
		goto F
	}
	if base.F64_ne(c, base.F64_convert_i32_u(k)) != 0 {
		goto F
	}
	fH = *(*float64)(unsafe.Add(b, uint32(a)+1744))
	ae = base.I32_trunc_sat_f64_u(fH)
	F = f + ae
	bP = *(*int32)(unsafe.Add(b, uint32(F)))
	if uint32(bP) <= uint32(k) {
		goto l
	}
	bQ = *(*int32)(unsafe.Add(b, uint32(F)+8))
	if uint32(bQ) <= uint32(k) {
		goto l
	}
	bR = *(*int32)(unsafe.Add(b, uint32(F)+4))
	q = *(*int64)(unsafe.Add(b, uint32(f+bR+k<<3)))
	if q == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(q) {
		goto an
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = q
m:
	aK = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = aK
	eT = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = eT
	if base.I32_wrap_i64(aK) != 0 {
		goto ao
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1344)) = base.F64_convert_i32_u(ae)
	aL = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aL
	eU = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = eU
	Fn2157(m, a+3824, a+272, k)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	eV = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = eW
ao:
	eX = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = eY
n:
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	if eZ != 1 {
		goto ap
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = 1
	fI = *(*float64)(unsafe.Add(b, uint32(a)+1648))
	*(*float64)(unsafe.Add(b, uint32(a)+1552)) = base.F64_add(fI, float64(1))
aq:
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = e6
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = e7
	Fn2470(m, a+1536, a+224, a+208)
	b = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	aO = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = aO
	aP = 4690020174592475136
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aO
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = e9
	Fn2240(m, a+1312, a+192, a+176)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	fa = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = fb
	ag = 1
	Fn3771(m, r, ag, a+160)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+1520)) = base.F64_convert_i32_u(r)
	aQ = int64(*(*uint32)(unsafe.Add(b, uint32(a)+1704)))
	bZ = *(*int32)(unsafe.Add(b, uint32(a)+1624))
	if bZ != ag {
		goto ar
	}
	ah = base.I32_wrap_i64(aQ)
	if ah == 72 {
		goto as
	}
	if ah != 0 {
		goto at
	}
	Fn3694(m, 42, 363568)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = cs
	a5 = Fn3800(m, a+1120, a+1104)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 != -1 {
		goto R
	}
	goto t
c:
	am = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = am
	goto d
S:
	if e&-129 != 67 {
		goto au
	}
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = cA
	Fn1679(m, a+3824, a+1056, a+1040)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = cC
	goto e
v:
	if base.F64_gt(c, float64(0)) != 0 {
		goto av
	}
	K = 0
aw:
	g = K
	goto T
av:
	K = -1
	goto aw
w:
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = cw
	Fn2471(m, a+1696, a+1024, a+1008)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto e
U:
	if l&4398046511104 != 0 {
		N = a + 3824
		*(*int64)(unsafe.Add(b, uint32(N)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(N))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3824)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto d
au:
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = cG
	Fn2471(m, a+3824, a+1088, a+1072)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = cI
	goto e
f:
	ar = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = ar
	goto g
W:
	if e&-129 != 67 {
		goto ax
	}
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = cY
	Fn1679(m, a+3824, a+912, a+896)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = c0
	goto h
x:
	if base.F64_gt(c, float64(0)) != 0 {
		goto ay
	}
	O = 0
az:
	h = O
	goto X
ay:
	O = -1
	goto az
y:
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = cS
	Fn2471(m, a+3824, a+880, a+864)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = cU
	goto h
Y:
	if n&4398046511104 != 0 {
		Q = a + 3824
		*(*int64)(unsafe.Add(b, uint32(Q)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(Q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3824)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto g
ax:
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = c4
	Fn2471(m, a+3824, a+944, a+928)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = c6
	goto h
z:
	v = a + 1728
	goto A
aa:
	fB = *(*float64)(unsafe.Add(b, uint32(a)+1712))
	if base.F64_ne(fB, float64(-1)) != 0 {
		goto z
	}
	v = a + 1664
	goto A
B:
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1680)) = c
	dg = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = dh
	if e != 72 {
		goto aA
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto G
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto G
	}
	i = base.I32_trunc_sat_f64_u(c)
aB:
	if 2147483646 < uint32(i) {
		goto H
	}
	if base.F64_ne(c, base.F64_convert_i32_u(i)) != 0 {
		goto H
	}
	fD = *(*float64)(unsafe.Add(b, uint32(a)+1744))
	S = base.I32_trunc_sat_f64_u(fD)
	C = f + S
	bn = *(*int32)(unsafe.Add(b, uint32(C)))
	if uint32(bn) <= uint32(i) {
		goto o
	}
	bo = *(*int32)(unsafe.Add(b, uint32(C)+8))
	if uint32(bo) <= uint32(i) {
		goto o
	}
	bp = *(*int32)(unsafe.Add(b, uint32(C)+4))
	o = *(*int64)(unsafe.Add(b, uint32(f+bp+i<<3)))
	if o == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(o) {
		goto aC
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = o
p:
	ax = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = ax
	dy = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = dy
	if base.I32_wrap_i64(ax) != 0 {
		goto aD
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1392)) = base.F64_convert_i32_u(S)
	ay = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = ay
	dz = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = dz
	Fn2157(m, a+1616, a+704, i)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
aD:
	dA = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = dB
q:
	dC = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = dD
	bu = Fn3774(m, 372752)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+1600)) = base.F64_convert_i32_u(bu)
	az = int64(*(*uint32)(unsafe.Add(b, uint32(a)+1704)))
	bv = *(*int32)(unsafe.Add(b, uint32(a)+1624))
	if bv != 1 {
		goto aE
	}
	U = base.I32_wrap_i64(az)
	if U == 72 {
		goto aF
	}
	if U != 0 {
		goto aG
	}
	Fn3694(m, 42, 363568)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	fC = *(*float64)(unsafe.Add(b, uint32(a)+1712))
	if base.F64_ne(fC, float64(-1)) != 0 {
		goto ac
	}
	goto B
o:
	aw = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = aw
	goto p
aA:
	if e&-129 != 67 {
		goto aH
	}
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = dp
	Fn1679(m, a+3824, a+768, a+752)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = dr
	goto q
G:
	if base.F64_gt(c, float64(0)) != 0 {
		goto aI
	}
	R = 0
aJ:
	i = R
	goto aB
aI:
	R = -1
	goto aJ
H:
	di = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = dl
	Fn2471(m, a+1632, a+736, a+720)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto q
aC:
	if o&4398046511104 != 0 {
		T = a + 3824
		*(*int64)(unsafe.Add(b, uint32(T)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(T))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3824)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto p
aH:
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = dv
	Fn2471(m, a+3824, a+800, a+784)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	dw = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = dx
	goto q
aE:
	if az == 0 {
		goto aK
	}
	dY = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = d3
	Fn1764(m, a+3824, a+688, a+672, a+656)
	b = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = aA
	c = base.F64_add(c, float64(1))
	goto b
I:
	dW = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = dX
	c = base.F64_add(c, float64(1))
	goto b
aG:
	dQ = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = dV
	Fn1764(m, a+1568, a+576, a+560, a+544)
	b = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto I
aF:
	fE = *(*float64)(unsafe.Add(b, uint32(a)+1696))
	t = *(*float64)(unsafe.Add(b, uint32(a)+1616))
	if base.F64_gt(t, float64(-1)) == 0 {
		goto J
	}
	if base.F64_lt(t, float64(4.294967296e+09)) == 0 {
		goto J
	}
	w = base.I32_trunc_sat_f64_u(t)
aL:
	if 2147483646 < uint32(w) {
		goto K
	}
	if base.F64_ne(t, base.F64_convert_i32_u(w)) != 0 {
		goto K
	}
	dE = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = dF
	Fn3771(m, base.I32_trunc_sat_f64_u(fE), w, a+592)
	b = m.M
	dG = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = dH
aM:
	dO = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = dP
	goto I
J:
	if base.F64_gt(t, float64(0)) != 0 {
		goto aN
	}
	V = 0
aO:
	w = V
	goto aL
aN:
	V = -1
	goto aO
K:
	dI = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = dN
	Fn1764(m, a+1552, a+640, a+624, a+608)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto aM
aK:
	Fn3694(m, 42, 363568)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aC = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = aC
	goto j
ad:
	if e&-129 != 67 {
		goto aP
	}
	ec = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = ef
	Fn1679(m, a+3824, a+496, a+480)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = eh
	goto k
C:
	if base.F64_gt(c, float64(0)) != 0 {
		goto aQ
	}
	W = 0
aR:
	j = W
	goto ae
aQ:
	W = -1
	goto aR
D:
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = d9
	Fn2471(m, a+3824, a+464, a+448)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	ea = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = eb
	goto k
af:
	if p&4398046511104 != 0 {
		Y = a + 3824
		*(*int64)(unsafe.Add(b, uint32(Y)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(Y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3824)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto j
aP:
	ei = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = el
	Fn2471(m, a+3824, a+528, a+512)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	em = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = em
	en = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = en
	goto k
ah:
	bN = Fn3696(m, aa, 72)
	b = m.M
	r = bN
	goto ai
aj:
	aI = base.I64_extend_i32_u(base.F64_ne(fG, float64(-1))) | -2234207627640832
	goto ak
l:
	aJ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = aJ
	goto m
al:
	if e&-129 != 67 {
		goto aS
	}
	eH = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = eK
	Fn1679(m, a+3824, a+336, a+320)
	b = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	eL = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = eM
	goto n
E:
	if base.F64_gt(c, float64(0)) != 0 {
		goto aT
	}
	ad = 0
aU:
	k = ad
	goto am
aT:
	ad = -1
	goto aU
F:
	eB = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = eE
	Fn2471(m, a+3824, a+304, a+288)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	eF = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = eG
	goto n
an:
	if q&4398046511104 != 0 {
		af = a + 3824
		*(*int64)(unsafe.Add(b, uint32(af)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(af))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3824)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto m
aS:
	eN = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = eQ
	Fn2471(m, a+3824, a+368, a+352)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	eR = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = eS
	goto n
ap:
	aM = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = aM
	aN = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = aN
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = e1
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aN
	Fn1974(m, a+3824, a+256, a+240)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = e3
	goto aq
ar:
	if aQ == 0 {
		goto u
	}
	fq = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = fq
	fr = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = fr
	fs = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = fs
	ft = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ft
	fu = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = fu
	fv = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = fv
	Fn1764(m, a+3824, a+144, a+128, a+112)
	b = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	c = base.F64_add(c, float64(1))
	goto b
at:
	fk = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = fk
	fl = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = fl
	fm = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = fn
	fo = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a))) = fo
	fp = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = fp
	Fn1764(m, a+3824, a+32, a+16, a)
	b = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	c = base.F64_add(c, float64(1))
	goto b
as:
	fJ = *(*float64)(unsafe.Add(b, uint32(a)+1696))
	u = *(*float64)(unsafe.Add(b, uint32(a)+1616))
	if base.F64_gt(u, float64(-1)) == 0 {
		goto L
	}
	if base.F64_lt(u, float64(4.294967296e+09)) == 0 {
		goto L
	}
	z = base.I32_trunc_sat_f64_u(u)
aV:
	if 2147483646 < uint32(z) {
		goto M
	}
	if base.F64_ne(u, base.F64_convert_i32_u(z)) != 0 {
		goto M
	}
	fc = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = fc
	fd = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = fd
	Fn3771(m, base.I32_trunc_sat_f64_u(fJ), z, a+48)
	b = m.M
	c = base.F64_add(c, float64(1))
	goto b
L:
	if base.F64_gt(u, float64(0)) != 0 {
		goto aW
	}
	ai = 0
aX:
	z = ai
	goto aV
aW:
	ai = -1
	goto aX
M:
	fe = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ff
	fg = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = fh
	fi = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = fj
	Fn1764(m, a+3824, a+96, a+80, a+64)
	b = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	c = base.F64_add(c, float64(1))
	goto b
	goto u
}
