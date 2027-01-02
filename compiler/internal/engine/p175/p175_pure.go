package p175

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p174"
	"math"
	"unsafe"
)

func Fn1677(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bb, b, bc, bd, d, c, v, w, f, be, x, bf, bg, bh, bi, y int32
	var bj, bk, bl, z, bm, bn, bo, bp, bq, br, bs, A, bt, bu, bv, B int32
	var bw, bx, by, bz, bA, bB, bC, bD, C, bE, bF, bG, bH, D, E, bI int32
	var bJ, bK, bL, bM, bN, F, bO, bP, bQ, bR, bS, bT, G, bU, bV, H int32
	var I, bW, bX, J, K, bY, bZ, b0, L, b1, b2, N, O, b3, b4 int32
	var e, b5, P, b6, b7, b8, b9, ca, Q, cb, R, cc, cd, ce, S, cf int64
	var cg, T, ch, k, U, V, ci, cj, ck, cl, cm, cn, co, W, X, Y int64
	var g, Z, aa, ab, cp, cq, cr, cs, ac, ct, ad, cu, cv, cw, ae, cx int64
	var cy, af, cz, l, ag, ah, cA, cB, cC, cD, cE, cF, cG, ai, aj, ak int64
	var h, al, am, an, cH, cI, cJ, cK, ao, cL, ap, cM, aq, cN, cO, cP int64
	var ar, cQ, cR, as, cS, at, cT, au, cU, n, av, aw, cV, cW, cX, cY int64
	var cZ, c0, c1, ax, ay, az, i, aA, aB, aC, c2, c3, c4, c5, aD, c6 int64
	var o, aE, aF, c7, c8, c9, da, db, dc, dd, aG, aH, aI, j, aJ, aK int64
	var aL, de, df, dg, dh, aM, di, dj, dk, q, dl, dm, dn, aN, aO, do int64
	var dp, dq, dr, ds, r, dt, du, dv, aP, aQ, dw, dx, dy, s, dz, dA int64
	var dB, aR, dC, dD, dE, t, dF, dG, dH, dI, aS, dJ, dK, dL, aT, aU int64
	var p, dM, dN, dO, dP, aV int64
	var dQ, aW, dR, dS, dT, aX, aY, dU, dV, dW, aZ, a0, dX, dY, dZ, d0 float64
	var a1, a2, d1, d2, d3, d4, u, d5, a3, a4, d6, a5, a6, d7, a7, a8 float64
	var d8, a9, ba, d9, ea float64
	bb = m.G0
	b = bb - 4096
	m.G0 = b
	if 33030144 <= uint32(b+2048) {
		goto i
	}
	bc = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(bc-(b+2048)) < 131073 {
		goto i
	}
	Fn8678(m, b+2048)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
i:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = e
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	c = d + l1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	dQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aW = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = base.I64_extend_i32_u(v) & 255
	w = 3
	Fn9120(m, b+2000, w)
	a = m.M
	dR = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	f = d + base.I32_trunc_sat_f64_u(dR)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(b5)
	be = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(be)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(v)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4692461227845091328
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = dQ
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = aW
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(w)
	x = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[1])))
	if x != 0 {
		goto p
	}
	bf = Fn10115(m, 510536)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = base.F64_convert_i32_u(bf)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = P
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = b8
	Fn9394(m, b+1872, b+1184, 2309784, b+1168)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
q:
	dS = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = dS
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = ca
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = Q
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cb
	bh = Fn10129(m, b+1152, 504448, 6)
	a = m.M
	if bh == 0 {
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	y = d + bi
	R = int64(*(*uint8)(unsafe.Add(a, uint32(y)+48)))
	dT = *(*float64)(unsafe.Add(a, uint32(y)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = R
	cc = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ce
	Fn9878(m, b+1840, b+1136, b+1120)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	if 1 < uint64(S+-1) {
		goto r
	}
	aX = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	aY = float64(0)
	if base.F64_gt(aX, aY)|base.F64_lt(aX, aY) == 1 {
		goto j
	}
e:
	dV = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = dV
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ac
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ct
	br = Fn10129(m, b+928, 124488, 9)
	a = m.M
	if br != 0 {
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	A = d + bs
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(A)+80)))
	dW = *(*float64)(unsafe.Add(a, uint32(A)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ad
	cu = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cw
	Fn9878(m, b+1680, b+912, b+896)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	if 1 < uint64(ae+-1) {
		goto s
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	a0 = float64(0)
	if base.F64_gt(aZ, a0)|base.F64_lt(aZ, a0) != 1 {
		goto b
	}
t:
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	B = d + bv
	af = int64(*(*uint8)(unsafe.Add(a, uint32(B)+64)))
	dX = *(*float64)(unsafe.Add(a, uint32(B)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = af
	cz = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cz
	Fn10157(m, b+1984, b+864, 509464, 4394760)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = l
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ag
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cB
	Fn9870(m, b+1952, b+848, b+832, b+816)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	if cC&4294967167 != 67 {
		goto u
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = cE
v:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = aj
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ak
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = 4692515928548573184
	Fn10143(m, b+1920, 3, b+1616)
	a = m.M
	al = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = h
	am = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = h
	an = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = h
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cI
	Fn9118(m, b+1600, b+784, b+768, b+752, b+736)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cK
	Fn10015(m, b+720)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
p:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(x)
	goto q
j:
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	z = d + bl
	T = int64(*(*uint8)(unsafe.Add(a, uint32(z)+64)))
	dU = *(*float64)(unsafe.Add(a, uint32(z)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = T
	ch = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ch
	Fn10157(m, b+1984, b+1088, 509464, 4394688)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = k
	U = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = U
	ci = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cj
	Fn9870(m, b+1952, b+1072, b+1056, b+1040)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	if ck&4294967167 != 67 {
		goto w
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = cm
x:
	W = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = X
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = Y
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = 4692515241353805824
	Fn10143(m, b+1920, 3, b+1776)
	a = m.M
	Z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = g
	aa = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = g
	ab = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = g
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cq
	Fn9118(m, b+1760, b+1008, b+992, b+976, b+960)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cs
	Fn10015(m, b+944)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if S == 0 {
		goto e
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cg
	bk = Fn10003(m, b+1104)
	a = m.M
	if bk == 0 {
		goto e
	}
	goto j
w:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = co
	Fn9072(m, b+1872, b+1024)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto x
b:
	dY = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = dY
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ao
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cL
	bB = Fn10129(m, b+704, 124488, 9)
	a = m.M
	if bB != 0 {
		goto c
	}
	dZ = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = dZ
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ap
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cM
	bC = Fn10129(m, b+688, 510672, 10)
	a = m.M
	if bC != 0 {
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	C = d + bD
	aq = int64(*(*uint8)(unsafe.Add(a, uint32(C)+96)))
	d0 = *(*float64)(unsafe.Add(a, uint32(C)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aq
	cN = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cP
	Fn9878(m, b+1504, b+672, b+656)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	if 1 < uint64(ar+-1) {
		goto y
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	a2 = float64(0)
	if base.F64_gt(a1, a2)|base.F64_lt(a1, a2) == 1 {
		goto k
	}
c:
	u = base.F64_convert_i32_u(l1)
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	G = d + bT
	d5 = *(*float64)(unsafe.Add(a, uint32(G)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = d5
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(G)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aM
	di = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dk
	Fn9878(m, b+1872, b+272, b+256)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = q
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = dl
	if 1 < uint64(q+-1) {
		goto z
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	a4 = float64(0)
	if base.F64_gt(a3, a4)|base.F64_lt(a3, a4) != 1 {
		goto f
	}
l:
	r = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = r
	dt = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = dt
	if 1 < uint64(r+-1) {
		goto A
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	a6 = float64(0)
	if base.F64_gt(a5, a6)|base.F64_lt(a5, a6) != 1 {
		goto g
	}
m:
	s = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = s
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = dz
	if 1 < uint64(s+-1) {
		goto B
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	a8 = float64(0)
	if base.F64_gt(a7, a8)|base.F64_lt(a7, a8) != 1 {
		goto h
	}
n:
	t = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = t
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = dF
	if 1 < uint64(t+-1) {
		goto C
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	ba = float64(0)
	if base.F64_gt(a9, ba)|base.F64_lt(a9, ba) != 1 {
		goto d
	}
o:
	aS = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	ea = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aS
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dL
	Fn9878(m, b+1872, b+80, b+64)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aU
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aT
	*(*int64)(unsafe.Add(a, uint32(b))) = aU
	Fn9876(m, b+1872, b+48, b+32, b+16, b)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	*(*int64)(unsafe.Add(a, uint32(l0))) = aV
	m.G0 = b + 4096
	return
s:
	if ae == 0 {
		goto b
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cy
	bu = Fn10003(m, b+880)
	a = m.M
	if bu == 0 {
		goto b
	}
	goto t
u:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cG
	Fn9072(m, b+1872, b+800)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto v
k:
	d1 = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = d1
	as = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = as
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cS
	bG = Fn10129(m, b+624, 510688, 11)
	a = m.M
	if bG != 0 {
		goto D
	}
	d2 = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = d2
	at = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = at
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cT
	bH = Fn10129(m, b+608, 510704, 11)
	a = m.M
	if bH == 0 {
		goto E
	}
D:
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 37
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(D)
	E = d + D
	au = int64(*(*uint8)(unsafe.Add(a, uint32(E)+64)))
	d3 = *(*float64)(unsafe.Add(a, uint32(E)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = au
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cU
	Fn10157(m, b+1968, b+592, 509464, 4394832)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = n
	av = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = av
	cV = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cW
	Fn9870(m, b+1936, b+576, b+560, b+544)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	if cX&4294967167 != 67 {
		goto F
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = cZ
G:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ay
	az = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = az
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = 4692517715254968320
	Fn10143(m, b+1904, 3, b+1408)
	a = m.M
	aA = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = i
	aB = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = i
	aC = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = i
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c3
	Fn9118(m, b+1392, b+512, b+496, b+480, b+464)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c5
	Fn10015(m, b+448)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	if ar == 0 {
		goto c
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cR
	bF = Fn10003(m, b+640)
	a = m.M
	if bF == 0 {
		goto c
	}
	goto k
E:
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	F = d + bN
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(F)+64)))
	d4 = *(*float64)(unsafe.Add(a, uint32(F)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aD
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c6
	Fn10157(m, b+1984, b+432, 509464, 4394904)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = o
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aE
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c8
	Fn9870(m, b+1952, b+416, b+400, b+384)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	if c9&4294967167 != 67 {
		goto H
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = db
I:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = aH
	aI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aI
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = 4692519914278223872
	Fn10143(m, b+1920, 3, b+1280)
	a = m.M
	aJ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = j
	aK = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = j
	aL = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = j
	de = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = df
	Fn9118(m, b+1264, b+352, b+336, b+320, b+304)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dh
	Fn10015(m, b+288)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c1
	Fn9072(m, b+1872, b+528)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto G
H:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dd
	Fn9072(m, b+1872, b+368)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto I
f:
	aN = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aN
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aN
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = base.F64_convert_i32_u(H)
	I = d + H
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(I)+48)))
	d6 = *(*float64)(unsafe.Add(a, uint32(I)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aO
	do = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dq
	Fn9878(m, b+1872, b+224, b+208)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = ds
	goto l
z:
	if q == 0 {
		goto f
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dn
	bV = Fn10003(m, b+240)
	a = m.M
	if bV != 0 {
		goto l
	}
	goto f
g:
	aP = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aP
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aP
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(J)
	K = d + J
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(K)+96)))
	d7 = *(*float64)(unsafe.Add(a, uint32(K)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aQ
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dy
	Fn9878(m, b+1984, b+176, b+160)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto m
A:
	if r == 0 {
		goto g
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dv
	bX = Fn10003(m, b+192)
	a = m.M
	if bX != 0 {
		goto m
	}
	goto g
h:
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = u
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	L = d + b0
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(L)+80)))
	d8 = *(*float64)(unsafe.Add(a, uint32(L)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aR
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dE
	Fn9878(m, b+1968, b+128, b+112)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto n
B:
	if s == 0 {
		goto h
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dB
	bZ = Fn10003(m, b+144)
	a = m.M
	if bZ != 0 {
		goto n
	}
	goto h
d:
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 37
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(N)
	O = d + N
	dI = int64(*(*uint8)(unsafe.Add(a, uint32(O)+128)))
	d9 = *(*float64)(unsafe.Add(a, uint32(O)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = dI
	goto o
C:
	if t == 0 {
		goto d
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dH
	b2 = Fn10003(m, b+96)
	a = m.M
	if b2 != 0 {
		goto o
	}
	goto d
	goto d
}
func Fn5062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aZ, b, a0, a1, a2, a3, g, f, D, s, E, d, F, a4, a5, G int32
	var a6, t, a7, a8, a9, H, ba, bb, bc, bd, e, be, bf, bg, bh, bi int32
	var bj, bk, I, bl, bm, J, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, u, bD, bE, v, bF, bG, K, i, bH, L int32
	var bI, bJ, N, h, bK, bL, O, bM, bN, bO int32
	var c, P, bP, bQ, bR, bS, j, bT, bU, bV, bW, k, Q, R, bX, bY int64
	var bZ, b0, b1, b2, b3, S, T, U, b4, V, b5, w, x, l, W, b6 int64
	var b7, X, Y, b8, b9, Z, ca, cb, aa, cc, cd, ab, ce, cf, ac, ad int64
	var y, cg, ch, ci, ae, af, cj, ck, cl, cm, cn, co, ag, ah, ai, aj int64
	var ak, cp, cq, cr, cs, ct, al, n, cu, cv, cw, cx, cy, cz, cA, cB int64
	var cC, am, cD, cE, an, ao, z, A, ap, cF, cG, cH, cI, cJ, aq, ar int64
	var as, at, cK, cL, cM, cN, cO, cP, au, o, cQ, cR, cS, cT, cU, cV int64
	var cW, av, cX, cY, aw, cZ, c0, c1, c2, c3, c4, ax, ay, c5, c6, az int64
	var c7, c8, c9, da, db, dc, dd, aA, aB, aC, aD, de, aE, aF, df, dg int64
	var dh, di, dj, dk, aG, aH, dl, dm, dn, do, aI, aJ, p, dp, q, aK int64
	var dq, dr, ds, dt, du, dv, aL, dw, dx, dy, dz, dA, dB, dC int64
	var dD, B, dE, aM, aN, dF, dG, aO, aP, dH, dI, dJ, dK, aQ, aR, dL float64
	var dM, dN, dO, aS, aT, aU, aV, aW, aX, dP, C, dQ, r, dR, aY, dS float64
	var dT float64
	aZ = m.G0
	b = aZ - 3488
	m.G0 = b
	if 33030144 <= uint32(b+1440) {
		goto k
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(a0-(b+1440)) < 131073 {
		goto k
	}
	Fn8678(m, b+1440)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
k:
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
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = c
	dD = *(*float64)(unsafe.Add(a, uint32(l5)))
	P = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = c
	if P == 72 {
		goto t
	}
	bP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bQ
	Fn9115(m, b+1424, b+912)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bS
	Fn10116(m, b+896)
	a = m.M
t:
	a3 = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	f = g + l1
	D = base.I32_trunc_sat_f64_u(dD)
	s = g + D
	E = b + 1008
	B = base.F64_convert_i32_u(l1)
	d = a3
b:
	if P != 72 {
		goto u
	}
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if F <= d {
		goto c
	}
	if uint32(F) <= uint32(d) {
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(a4) <= uint32(d) {
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	j = *(*int64)(unsafe.Add(a, uint32(g+a5+d<<3)))
	if j == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(j) {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = j
e:
	U = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = U
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = b4
	if base.I32_wrap_i64(U) != 0 {
		goto w
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(D)
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = V
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = b5
	Fn9424(m, b+1392, b+832, d)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
w:
	e = d + 1
f:
	w = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = w
	Fn10157(m, b+1152, b+816, 428544, 5457264)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = l
	W = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = W
	if l == 0 {
		d = e
		goto b
	}
	if l != 7 {
		goto x
	}
	dG = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	if base.I32_trunc_sat_f64_u(dG) == 0 {
		d = e
		goto b
	}
x:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = b7
	Fn10157(m, b+1152, b+800, 98880, 5457336)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = X
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = b9
	Fn9881(m, b+1104, b+784, b+768)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if 1 < uint64(Z+-1) {
		goto y
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	aP = float64(0)
	if base.F64_gt(aO, aP)|base.F64_lt(aO, aP) != 1 {
		d = e
		goto b
	}
z:
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aa
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cd
	ab = 4683291163430486016
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aa
	Fn9900(m, b+1344, b+736, b+720)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cf
	Fn10157(m, b+1152, b+704, 214592, 5457408)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ac
	Fn10157(m, b+1312, b+688, 128032, 5457480)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = y
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cg
	if y != 0 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = 0
l:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = co
	J = *(*int32)(unsafe.Add(a, uint32(b)+1352))
	if J == 81 {
		goto B
	}
	if J != 72 {
		goto C
	}
	dI = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	bn = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(dI))+12))
	if bn == 0 {
		goto D
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ag
	Fn10157(m, b+1264, b+480, 266656, 5457624)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aj
	dJ = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[3])))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = dJ
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[4]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ai
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ak
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cr
	Fn9870(m, b+1152, b+464, b+448, b+432)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ct
E:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cA
m:
	av = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	if 1 < uint64(av+-1) {
		goto F
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	aT = float64(0)
	if base.F64_gt(aS, aT)|base.F64_lt(aS, aT) != 1 {
		d = e
		goto b
	}
G:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	if 1 < uint64(aw+-1) {
		goto H
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	aV = float64(0)
	if base.F64_gt(aU, aV)|base.F64_lt(aU, aV) == 1 {
		d = e
		goto b
	}
n:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c4
	Fn10157(m, b+1152, b+272, 712648, 5459496)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ay
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ax
	Fn5063(m, b+1216, b+256, b+240)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if 1 < uint64(az+-1) {
		goto I
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	aX = float64(0)
	if base.F64_gt(aW, aX)|base.F64_lt(aW, aX) == 1 {
		goto o
	}
p:
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = 0
g:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dk
J:
	aG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aG
	aH = 4694372866248933376
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aG
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dm
	Fn9233(m, b+1280, b+160, b+144)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	v = Fn10106(m, 0, 2)
	a = m.M
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = do
	Fn10157(m, b+1152, b+128, 214592, 5459568)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aI
	Fn10157(m, b+1248, b+112, 128032, 5459640)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	if p == 0 {
		goto K
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	if p != 7 {
		r = C
		q = p
		goto q
	}
	if base.I32_trunc_sat_f64_u(C) != 0 {
		r = C
		q = p
		goto q
	}
K:
	dp = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[5]))))
	dQ = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[6])))
	r = dQ
	q = dp
q:
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = r
	K = 3
	Fn9120(m, b+1200, K)
	a = m.M
	dR = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	i = g + base.I32_trunc_sat_f64_u(dR)
	bH = 50115
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(bH)
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(q)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4688354277037441024
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = 4694373690882654208
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = r
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(K)
	L = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[7])))
	if L != 0 {
		goto L
	}
	bI = Fn10115(m, 713248)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(bI)
	aK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aK
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ds
	Fn9394(m, b+1152, b+96, 2471568, b+80)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
M:
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = du
	Fn10112(m, v, 0, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+v))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 72
	aY = base.F64_convert_i32_u(v)
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = aY
	N = 4
	Fn9120(m, b+1168, N)
	a = m.M
	dS = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	h = g + base.I32_trunc_sat_f64_u(dS)
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = 4694372179054166016
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4694371904176259072
	bK = 50115
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(bK)
	dT = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = dT
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(dv)
	bL = 72
	*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(bL)
	*(*float64)(unsafe.Add(a, uint32(h)+48)) = aY
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(N)
	O = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8])))
	if O != 0 {
		goto N
	}
	bM = Fn10115(m, 713288)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(bM)
	aL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aL
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dy
	Fn9394(m, b+1152, b+48, 2471640, b+32)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
O:
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dC
	Fn5061(m, b+1152, l1, b+16, b)
	a = m.M
	bO = m.ExcPending
	if bO == 0 {
		d = e
		goto b
	}
a:
	return
d:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = T
	goto e
c:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	if bZ != 0 {
		goto P
	}
	dF = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	if base.I32_trunc_sat_f64_u(dF) == 0 {
		goto Q
	}
P:
	Fn10117(m)
	a = m.M
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = b1
	Fn9116(m, b+1152, b+848)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
Q:
	bc = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bc == 0 {
		goto R
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b3
S:
	m.G0 = b + 3488
	return
u:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bU
	Fn9207(m, b+1152, b+880)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bW
	dE = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	t = g + base.I32_trunc_sat_f64_u(dE)
	a7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(a7) < 3 {
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(a8) <= 2 {
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	k = *(*int64)(unsafe.Add(a, uint32(g+a9)+16))
	if k == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(k) {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = k
i:
	R = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	if 1 < uint64(R+-1) {
		goto U
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	aN = float64(0)
	if base.F64_gt(aM, aN)|base.F64_lt(aM, aN) != 1 {
		e = d
		goto f
	}
	goto c
v:
	if j&4398046511104 != 0 {
		G = b + 1152
		*(*int64)(unsafe.Add(a, uint32(G)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(G))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto e
h:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = Q
	goto i
T:
	if k&4398046511104 != 0 {
		H = b + 1120
		*(*int64)(unsafe.Add(a, uint32(H)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(H))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto i
U:
	if R == 0 {
		e = d
		goto f
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bY
	ba = Fn10003(m, b+864)
	a = m.M
	if ba == 0 {
		e = d
		goto f
	}
	goto c
R:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
	goto S
y:
	if Z == 0 {
		d = e
		goto b
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cb
	bh = Fn10003(m, b+752)
	a = m.M
	if bh == 0 {
		d = e
		goto b
	}
	goto z
A:
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 2
	dH = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	I = base.B2i32(y != 7) | base.B2i32(base.I32_trunc_sat_f64_u(dH) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(I)
	if I != 1 {
		goto l
	}
	ch = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ci
	Fn10157(m, b+1152, b+672, 687072, 5457552)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ae
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ck
	Fn9886(m, b+1152, b+656, b+640)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cm
	goto l
r:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cW
	goto m
j:
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = B
	au = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[4]))))
	dO = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[3])))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = au
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = o
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = o
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cS
	Fn9629(m, b+1152, b+528, b+512, b+496)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cU
	goto r
C:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aq
	Fn10157(m, b+1152, b+368, 266656, 6290160)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 37
	dM = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = dM
	as = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	dN = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[3])))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = as
	at = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[4]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = at
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = as
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = at
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cN
	Fn9870(m, b+1152, b+352, b+336, b+320)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cP
	goto m
B:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cC
	Fn8778(m, b+1056, b+624)
	a = m.M
	am = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if 1 < uint64(am+-1) {
		goto V
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	aR = float64(0)
	if base.F64_gt(aQ, aR)|base.F64_lt(aQ, aR) == 1 {
		goto s
	}
	goto j
D:
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = B
	al = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[4]))))
	dK = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[3])))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = al
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = n
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = n
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cw
	Fn9195(m, b+1152, b+416, b+400, b+384)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cy
	goto E
s:
	an = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = an
	Fn10157(m, b+1152, b+592, 266656, 5459424)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = z
	dL = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[3])))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = dL
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[4]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = z
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ap
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cH
	Fn9870(m, b+1152, b+576, b+560, b+544)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cJ
	goto r
V:
	if am == 0 {
		goto j
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cE
	br = Fn10003(m, b+608)
	a = m.M
	if br == 0 {
		goto j
	}
	goto s
F:
	if av == 0 {
		d = e
		goto b
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cY
	bx = Fn10003(m, b+304)
	a = m.M
	if bx == 0 {
		d = e
		goto b
	}
	goto G
H:
	if aw == 0 {
		goto n
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c0
	by = Fn10003(m, b+288)
	a = m.M
	if by != 0 {
		d = e
		goto b
	}
	goto n
o:
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if c9&4294967167 != 67 {
		goto W
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = db
X:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aB
	*(*int64)(unsafe.Add(a, uint32(E))) = aB
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = aA
	aC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = 0
	Fn10143(m, b+1152, 3, b+992)
	a = m.M
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aD
	de = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = de
	u = base.I32_wrap_i64(aD)
	if u < 6 {
		goto g
	}
	dP = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	if base.B2i32(u == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dP) == 0) != 0 {
		goto g
	}
	if u|128 == 195 {
		goto g
	}
	aE = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aE
	aF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aF
	df = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	Fn9293(m, b+1152, b+192, b+176)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = di
	goto J
I:
	if az == 0 {
		goto p
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c8
	bB = Fn10003(m, b+224)
	a = m.M
	if bB == 0 {
		goto p
	}
	goto o
W:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dd
	Fn9072(m, b+1152, b+208)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto X
L:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(L)
	goto M
N:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(O)
	goto O
}
func Fn5556(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var bm, a, bn, bo, bp, bq, br, bs, bt, bu, e, V, v, f, W, bv int32
	var bw, X, bx, w, by, bz, bA, Y, bB, bC, bD, r, g, bE, Z, aa int32
	var x, bF, bG, bH, ab, bI, bJ, bK, ac, y, bL, bM, bN, ad, bO, bP int32
	var bQ, bR, bS, z, bT, bU, bV, ae, A, d, af, bW, bX, ag, bY, bZ int32
	var B, b0, b1, b2, ah, b3, h, b4, b5, b6, b7, b8, b9, ca, cb, cc int32
	var cd, ce, cf, cg, ch int32
	var c, ai, aj, ak, al, p, am, an, ci, cj, ck, cl, ao, ap, cm, cn int64
	var co, cp, i, cq, cr, cs, ct, j, aq, ar, cu, cv, cw, cx, cy, as int64
	var at, cz, au, cA, cB, C, av, aw, cC, cD, ax, ay, D, az, q, k int64
	var cE, E, aA, cF, F, aB, aC, cG, cH, aD, aE, cI, cJ, G, cK, H int64
	var s, l, aF, aG, cL, cM, aH, aI, cN, cO, cP, cQ, cR, cS, cT, cU int64
	var cV, aJ, I, cW, aK, cX, cY, aL, J, K, cZ, c0, c1, c2, aM, aN int64
	var aO, c3, c4, c5, c6, n, c7, L, aP, c8, c9, N, da, db, O, o int64
	var aQ, aR, dc, dd, t, de, df, aS, dg, dh, aT, aU, aV, aW, di, dj int64
	var dk, dl, dm, dn, do, dp, dq, dr, P, ds, dt, du, dv, aX, dw, dx int64
	var aY, aZ, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL int64
	var dM, dN, dO, dP, dQ, dR, dS, a0, dT, dU, a1, a2, a3, a4, a5, a6 int64
	var dV, dW, dX, dY, dZ, d0, d1, d2 int64
	var d3, d4, a7, a8, d5, a9, d6, d7, ba, d8, Q, d9, ea, eb, ec, R float64
	var bb, ed, bc, ee, S, T, ef, bd, be, u, bf, bg, U, bh, bi, bj float64
	var eg, bk, bl float64
	bm = m.G0
	a = bm - 3664
	m.G0 = a
	if 33030144 <= uint32(a+1600) {
		goto s
	}
	bn = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(bn-(a+1600)) < 131073 {
		goto s
	}
	Fn8678(m, a+1600)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
s:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = c
	ai = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = ai
	aj = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = aj
	ak = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = c
	Fn8869(m, a+1584, a+1008, a+992, a+976)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	al = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = al
	p = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = p
	am = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = p
	an = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = p
	Fn8869(m, l0, a+960, a+944, a+928)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = cj
	Fn10157(m, a+1568, a+912, 127048, 4920576)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = cl
	Fn10157(m, a+1552, a+896, 622128, 4920648)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	ao = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = ao
	d3 = *(*float64)(unsafe.Add(b, uint32(a)+1552))
	ap = int64(*(*uint32)(unsafe.Add(b, uint32(a)+1560)))
	if ap == 72 {
		goto G
	}
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = cn
	Fn9115(m, a+1536, a+880)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = cp
	Fn10116(m, a+864)
	b = m.M
G:
	bu = 0
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	V = base.I32_trunc_sat_f64_u(d3)
	v = e + V
	f = bu
t:
	if ap != 72 {
		goto H
	}
	W = *(*int32)(unsafe.Add(b, uint32(v)))
	if W <= f {
		goto e
	}
	if uint32(W) <= uint32(f) {
		goto f
	}
	bv = *(*int32)(unsafe.Add(b, uint32(v)+8))
	if uint32(bv) <= uint32(f) {
		goto f
	}
	bw = *(*int32)(unsafe.Add(b, uint32(v)+4))
	i = *(*int64)(unsafe.Add(b, uint32(e+bw+f<<3)))
	if i == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(i) {
		goto I
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = i
g:
	at = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = at
	cz = *(*int64)(unsafe.Add(b, uint32(a)+3648))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = cz
	if base.I32_wrap_i64(at) != 0 {
		goto J
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1264)) = base.F64_convert_i32_u(V)
	au = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = au
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = cA
	Fn9424(m, a+1504, a+800, f)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
J:
	r = f + 1
h:
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = cB
	C = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = C
	av = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = av
	a9 = *(*float64)(unsafe.Add(b, uint32(a)+1520))
	g = base.I32_wrap_i64(av)
	if uint32(g+-80) < 12 {
		F = C
		goto u
	}
	aw = 0
	if g == 72 {
		q = aw
		goto v
	}
	if g == 195 {
		q = aw
		goto v
	}
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = cD
	Fn9115(m, a+3648, a+784)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+3648))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = ax
	Fn10116(m, a+768)
	b = m.M
	d6 = *(*float64)(unsafe.Add(b, uint32(a)+1504))
	Z = base.I32_trunc_sat_f64_u(d6)
	D = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	az = D & 4294967295
	if az != 0 {
		goto w
	}
	if Z != 0 {
		goto w
	}
	q = D
v:
	if g != 72 {
		F = q
		goto u
	}
	aa = base.I32_trunc_sat_f64_u(a9)
	x = e + aa
	bF = *(*int32)(unsafe.Add(b, uint32(x)))
	if bF == 0 {
		goto b
	}
	bG = *(*int32)(unsafe.Add(b, uint32(x)+8))
	if bG == 0 {
		goto b
	}
	bH = *(*int32)(unsafe.Add(b, uint32(x)+4))
	k = *(*int64)(unsafe.Add(b, uint32(e+bH)))
	if k == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(k) {
		goto K
	}
	Q = base.F64_reinterpret_i64(k)
	H = 1
	s = q
x:
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = H
	*(*float64)(unsafe.Add(b, uint32(a)+1488)) = Q
	if g != 72 {
		goto L
	}
	ac = base.I32_trunc_sat_f64_u(a9)
	y = e + ac
	bL = *(*int32)(unsafe.Add(b, uint32(y)))
	if uint32(bL) < 2 {
		goto i
	}
	bM = *(*int32)(unsafe.Add(b, uint32(y)+8))
	if uint32(bM) <= 1 {
		goto i
	}
	bN = *(*int32)(unsafe.Add(b, uint32(y)+4))
	l = *(*int64)(unsafe.Add(b, uint32(e+bN)+8))
	if l == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(l) {
		goto M
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = l
j:
	I = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = I
	cW = *(*int64)(unsafe.Add(b, uint32(a)+3648))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = cW
	if base.I32_wrap_i64(I) != 0 {
		aL = I
		goto N
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1184)) = base.F64_convert_i32_u(ac)
	aK = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = aK
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = cX
	Fn9424(m, a+1456, a+576, 1)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	aL = cY
N:
	ec = *(*float64)(unsafe.Add(b, uint32(a)+1456))
	z = 0
	R = ec
	J = aL
	K = s
y:
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = J
	*(*float64)(unsafe.Add(b, uint32(a)+1472)) = R
	if K != 0 {
		goto O
	}
	if z == 0 {
		goto P
	}
O:
	Fn10117(m)
	b = m.M
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = c0
	Fn9116(m, a+3648, a+560)
	b = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
P:
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = c2
	Fn10157(m, a+3648, a+544, 622760, 4920720)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aM = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = aN
	bb = *(*float64)(unsafe.Add(b, uint32(a)+3648))
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = bb
	aO = aN & 4294967295
	if aO == 72 {
		goto Q
	}
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = c4
	Fn9115(m, a+1440, a+528)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = c6
	Fn10116(m, a+512)
	b = m.M
Q:
	ae = base.I32_trunc_sat_f64_u(bb)
	A = e + ae
	d = 0
c:
	if aO != 72 {
		goto R
	}
	af = *(*int32)(unsafe.Add(b, uint32(A)))
	if af <= d {
		goto k
	}
	if uint32(af) <= uint32(d) {
		goto d
	}
	bW = *(*int32)(unsafe.Add(b, uint32(A)+8))
	if uint32(bW) <= uint32(d) {
		goto d
	}
	bX = *(*int32)(unsafe.Add(b, uint32(A)+4))
	n = *(*int64)(unsafe.Add(b, uint32(e+bX+d<<3)))
	if n == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(n) {
		goto S
	}
	S = base.F64_reinterpret_i64(n)
	N = 1
z:
	h = d + 1
	u = S
	t = N
l:
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = t
	*(*float64)(unsafe.Add(b, uint32(a)+1424)) = u
	de = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = df
	Fn8778(m, a+1104, a+288)
	b = m.M
	aS = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	if 1 < uint64(aS+-1) {
		goto T
	}
	bf = *(*float64)(unsafe.Add(b, uint32(a)+1104))
	bg = float64(0)
	if base.F64_gt(bf, bg)|base.F64_lt(bf, bg) == 1 {
		goto A
	}
B:
	do = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = dr
	Fn8803(m, a+3648, a+176, a+160)
	b = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
U:
	P = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	U = *(*float64)(unsafe.Add(b, uint32(a)+3648))
	*(*float64)(unsafe.Add(b, uint32(a)+3648)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = P
	if 1 < uint64(P+-1) {
		goto V
	}
	bh = float64(0)
	if base.F64_gt(U, bh)|base.F64_lt(U, bh) == 1 {
		d = h
		goto c
	}
C:
	du = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = dv
	Fn8778(m, a+1072, a+128)
	b = m.M
	aX = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	if 1 < uint64(aX+-1) {
		goto W
	}
	bi = *(*float64)(unsafe.Add(b, uint32(a)+1072))
	bj = float64(0)
	if base.F64_gt(bi, bj)|base.F64_lt(bi, bj) == 1 {
		goto D
	}
E:
	dI = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a))) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = dL
	Fn8871(m, a+3648, a+16, a)
	b = m.M
	cc = m.ExcPending
	if cc == 0 {
		dM = *(*int64)(unsafe.Add(b, uint32(a)+3656))
		*(*int64)(unsafe.Add(b, uint32(a)+1416)) = dM
		dN = *(*int64)(unsafe.Add(b, uint32(a)+3648))
		*(*int64)(unsafe.Add(b, uint32(a)+1408)) = dN
		d = h
		goto c
	}
a:
	return
f:
	as = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = as
	goto g
e:
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	if cw != 0 {
		goto X
	}
	d5 = *(*float64)(unsafe.Add(b, uint32(a)+1536))
	if base.I32_trunc_sat_f64_u(d5) == 0 {
		goto Y
	}
X:
	Fn10117(m)
	b = m.M
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = cy
	Fn9116(m, a+3648, a+816)
	b = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
Y:
	m.G0 = a + 3664
	return
H:
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = cr
	Fn9207(m, a+3648, a+848)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+3648))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = ct
	d4 = *(*float64)(unsafe.Add(b, uint32(a)+1536))
	w = e + base.I32_trunc_sat_f64_u(d4)
	by = *(*int32)(unsafe.Add(b, uint32(w)))
	if uint32(by) < 3 {
		goto m
	}
	bz = *(*int32)(unsafe.Add(b, uint32(w)+8))
	if uint32(bz) <= 2 {
		goto m
	}
	bA = *(*int32)(unsafe.Add(b, uint32(w)+4))
	j = *(*int64)(unsafe.Add(b, uint32(e+bA)+16))
	if j == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(j) {
		goto Z
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = j
n:
	ar = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	if 1 < uint64(ar+-1) {
		goto aa
	}
	a7 = *(*float64)(unsafe.Add(b, uint32(a)+1248))
	a8 = float64(0)
	if base.F64_gt(a7, a8)|base.F64_lt(a7, a8) != 1 {
		r = f
		goto h
	}
	goto e
I:
	if i&4398046511104 != 0 {
		X = a + 3648
		*(*int64)(unsafe.Add(b, uint32(X)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(X))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3648)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto g
m:
	aq = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = aq
	goto n
Z:
	if j&4398046511104 != 0 {
		Y = a + 1248
		*(*int64)(unsafe.Add(b, uint32(Y)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(Y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1248)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto n
aa:
	if ar == 0 {
		r = f
		goto h
	}
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = cv
	bB = Fn10003(m, a+832)
	b = m.M
	if bB == 0 {
		r = f
		goto h
	}
	goto e
i:
	aJ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = aJ
	goto j
w:
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = cR
	Fn9207(m, a+3648, a+736)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = cS
	ea = *(*float64)(unsafe.Add(b, uint32(a)+3648))
	*(*float64)(unsafe.Add(b, uint32(a)+1488)) = ea
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = cU
	Fn9207(m, a+3648, a+720)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	eb = *(*float64)(unsafe.Add(b, uint32(a)+3648))
	z = base.B2i32(az == 0) | base.B2i32(Z != 0)
	R = eb
	J = cV
	K = D
	goto y
o:
	cK = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	d8 = *(*float64)(unsafe.Add(b, uint32(a)+3648))
	Q = d8
	H = cK
	s = G
	goto x
u:
	if g&-129 != 67 {
		goto ab
	}
	aB = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = aB
	aC = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = aC
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = cH
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = aC
	Fn9060(m, a+3648, a+672, a+656)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	G = F
	goto o
b:
	*(*float64)(unsafe.Add(b, uint32(a)+1232)) = base.F64_convert_i32_u(aa)
	aA = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = aA
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = cF
	Fn9424(m, a+3648, a+752, 0)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	G = q
	goto o
K:
	if k&4398046511104 == 0 {
		goto ac
	}
	ab = a + 3648
	*(*int64)(unsafe.Add(b, uint32(ab)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(ab))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
	cE = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	d7 = *(*float64)(unsafe.Add(b, uint32(a)+3648))
	ba = d7
	E = cE
ad:
	if base.I32_wrap_i64(E) != 0 {
		Q = ba
		H = E
		s = q
		goto x
	}
	goto b
ac:
	ba = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	E = int64(uint64(k)>>43) & 255
	goto ad
ab:
	aD = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = aD
	aE = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = aE
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = cJ
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = aE
	Fn9878(m, a+3648, a+704, a+688)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	G = F
	goto o
L:
	if g&-129 != 67 {
		goto ae
	}
	aF = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = aF
	aG = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = aG
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = cM
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = aG
	Fn9060(m, a+3648, a+608, a+592)
	b = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
af:
	cP = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	d9 = *(*float64)(unsafe.Add(b, uint32(a)+3648))
	z = 0
	R = d9
	J = cP
	K = s
	goto y
M:
	if l&4398046511104 != 0 {
		ad = a + 3648
		*(*int64)(unsafe.Add(b, uint32(ad)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ad))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3648)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto j
ae:
	aH = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = aH
	aI = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = aI
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = cO
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = aI
	Fn9878(m, a+3648, a+640, a+624)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto af
k:
	dO = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	if dO != 0 {
		goto ag
	}
	eg = *(*float64)(unsafe.Add(b, uint32(a)+1440))
	if base.I32_trunc_sat_f64_u(eg) == 0 {
		goto ah
	}
ag:
	Fn10117(m)
	b = m.M
	dP = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = dQ
	Fn9116(m, a+3648, a+464)
	b = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
ah:
	dR = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = dS
	Fn8778(m, a+1040, a+448)
	b = m.M
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	if 1 < uint64(a0+-1) {
		goto ai
	}
	bk = *(*float64)(unsafe.Add(b, uint32(a)+1040))
	bl = float64(0)
	if base.F64_gt(bk, bl)|base.F64_lt(bk, bl) == 1 {
		goto p
	}
F:
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = d2
	Fn8871(m, a+3648, a+336, a+320)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	f = r
	goto t
R:
	da = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = db
	Fn9207(m, a+3648, a+496)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	T = *(*float64)(unsafe.Add(b, uint32(a)+3648))
	ef = *(*float64)(unsafe.Add(b, uint32(a)+1440))
	B = e + base.I32_trunc_sat_f64_u(ef)
	b0 = *(*int32)(unsafe.Add(b, uint32(B)))
	if uint32(b0) < 3 {
		goto q
	}
	b1 = *(*int32)(unsafe.Add(b, uint32(B)+8))
	if uint32(b1) <= 2 {
		goto q
	}
	b2 = *(*int32)(unsafe.Add(b, uint32(B)+4))
	o = *(*int64)(unsafe.Add(b, uint32(e+b2)+16))
	if o == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(o) {
		goto aj
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = o
r:
	aR = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	if 1 < uint64(aR+-1) {
		goto ak
	}
	bd = *(*float64)(unsafe.Add(b, uint32(a)+1120))
	be = float64(0)
	if base.F64_gt(bd, be)|base.F64_lt(bd, be) != 1 {
		h = d
		u = T
		t = O
		goto l
	}
	goto k
d:
	*(*float64)(unsafe.Add(b, uint32(a)+1136)) = base.F64_convert_i32_u(ae)
	aP = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aP
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c8
	Fn9424(m, a+3648, a+304, d)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	ee = *(*float64)(unsafe.Add(b, uint32(a)+3648))
	S = ee
	N = c9
	goto z
S:
	if n&4398046511104 == 0 {
		goto al
	}
	ag = a + 3648
	*(*int64)(unsafe.Add(b, uint32(ag)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(ag))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	ed = *(*float64)(unsafe.Add(b, uint32(a)+3648))
	bc = ed
	L = c7
am:
	if base.I32_wrap_i64(L) != 0 {
		S = bc
		N = L
		goto z
	}
	goto d
al:
	bc = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	L = int64(uint64(n)>>43) & 255
	goto am
q:
	aQ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = aQ
	goto r
aj:
	if o&4398046511104 != 0 {
		ah = a + 1120
		*(*int64)(unsafe.Add(b, uint32(ah)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ah))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1120)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto r
ak:
	if aR == 0 {
		h = d
		u = T
		t = O
		goto l
	}
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = dd
	b3 = Fn10003(m, a+480)
	b = m.M
	if b3 != 0 {
		goto k
	}
	h = d
	u = T
	t = O
	goto l
A:
	aT = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = aU
	aV = 4686342583075471360
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = aV
	aW = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aW
	Fn9303(m, a+1392, a+256, a+240, -1535856657)
	b = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = dn
	Fn9870(m, a+3648, a+224, a+208, a+192)
	b = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto U
T:
	if aS == 0 {
		goto B
	}
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = dh
	b4 = Fn10003(m, a+272)
	b = m.M
	if b4 == 0 {
		goto B
	}
	goto A
V:
	if P == 0 {
		goto C
	}
	ds = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+3648))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = dt
	b8 = Fn10003(m, a+144)
	b = m.M
	if b8 != 0 {
		d = h
		goto c
	}
	goto C
D:
	aY = 4676515423024316416
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = aY
	aZ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = aZ
	dy = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = dB
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aZ
	Fn9303(m, a+1376, a+96, a+80, -130334799)
	b = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	dF = *(*int64)(unsafe.Add(b, uint32(l0)))
	dG = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = dH
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = dF
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = dE
	Fn9870(m, a+1408, a+64, a+48, a+32)
	b = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	d = h
	goto c
W:
	if aX == 0 {
		goto E
	}
	dw = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = dx
	b9 = Fn10003(m, a+112)
	b = m.M
	if b9 == 0 {
		goto E
	}
	goto D
p:
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = a2
	a3 = 4676515423024316416
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = a3
	a4 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = a4
	Fn9303(m, a+3648, a+416, a+400, -130334799)
	b = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+3648))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = a5
	dV = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = dY
	Fn9870(m, a+3648, a+384, a+368, a+352)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	f = r
	goto t
ai:
	if a0 == 0 {
		goto F
	}
	dT = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = dU
	ce = Fn10003(m, a+432)
	b = m.M
	if ce == 0 {
		goto F
	}
	goto p
	goto p
}
func Fn5685(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, b, A, B, e, f, C, D, E, g, F, h, c, G, H, i int32
	var I, J, j, d, k, K, L, N, O, P, Q, R, S, T, U, V int32
	var W int32
	var l, n, X, Y, Z, o, aa, ab, ac, ad, ae, p, q, af, ag, ah int64
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax int64
	var r, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, s, t, aK int64
	var aL, u int64
	var aM, aN, v, w, aO, aP, aQ, x, y float64
	z = m.G0
	b = z - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(A-(b+512)) < 131073 {
		goto c
	}
	Fn8678(m, b+512)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(l1)
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = l
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = e + l1
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1120)))
	aM = *(*float64)(unsafe.Add(a, uint32(f)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = n
	X = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = X
	Fn10157(m, b+464, b+336, 487464, 5271432)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Z
	Fn10157(m, b+432, b+320, 368, 5271504)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 2
	aN = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if base.I32_trunc_sat_f64_u(aN) != 0 {
		goto e
	}
	v = float64(1)
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if E == 7 {
		goto g
	}
	w = float64(0)
h:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = w
	g = Fn10106(m, 0, 2)
	a = m.M
	aO = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[6])))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[5]))))
	h = 3
	Fn9120(m, b+432, h)
	a = m.M
	aP = *(*float64)(unsafe.Add(a, uint32(b)+432))
	c = e + base.I32_trunc_sat_f64_u(aP)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(F)
	G = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(G)
	H = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(H)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = aO
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(h)
	i = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9])))
	if i != 0 {
		goto i
	}
	I = Fn10115(m, 694040)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(I)
	o = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = o
	aa = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ac
	Fn9394(m, b+384, b+304, 2456016, b+288)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
j:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ae
	Fn10112(m, g, 0, b+272)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+g))) = 1
	j = 4
	Fn9120(m, b+416, j)
	a = m.M
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+416))
	d = e + base.I32_trunc_sat_f64_u(aQ)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 122161091
	p = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4694208351821627392
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = base.F64_convert_i32_u(g)
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = p
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(j)
	k = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[10])))
	if k != 0 {
		goto k
	}
	K = Fn10115(m, 694080)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(K)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	af = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ah
	Fn9394(m, b+384, b+256, 2456088, b+240)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
l:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ap
	Fn9876(m, b+384, b+224, b+208, b+192, b+176)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ar
	Fn10157(m, b+496, b+160, 693920, 5271576)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = at
	Fn10157(m, b+480, b+144, 593888, 5271648)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ax
	Fn9886(m, b+352, b+128, b+112)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if 1 < uint64(r+-1) {
		goto m
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+352))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) == 1 {
		goto b
	}
d:
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	Fn5675(m, b+384, l1, b+64)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
n:
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
	Fn10157(m, b+384, b+48, 593864, 5271720)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aJ
	Fn10157(m, b+384, b+32, 593888, 5271792)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = t
	aK = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aL
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	Fn9887(m, b+384, b+16, b)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		u = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
		*(*int64)(unsafe.Add(a, uint32(l0))) = u
		m.G0 = b + 2560
		return
	}
a:
	return
e:
	v = float64(0)
	goto f
g:
	w = v
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(i)
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(k)
	goto l
b:
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aB
	Fn5676(m, b+384, l1, b+80)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto n
m:
	if r == 0 {
		goto d
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = az
	R = Fn10003(m, b+96)
	a = m.M
	if R == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn6816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aY, b, aZ, a0, e, k, i, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var q, r, ba, bb, bc, bd, be, bf, bg, bh, s, t, bi, bj, bk, bl int32
	var bm, bn, bo, bp, bq, br, bs, bt, bu, bv, H, I, f, J, u, bw int32
	var bx, by, K, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, L, bK int32
	var bL, v, bM, N, l, bN, bO, bP, O, n, P, Q, w, bQ, bR, j int32
	var R, S, bS, bT, bU, T, U, V, W, X, bV, Y, Z, bW, bX, bY int32
	var c, aa, ab, ac, bZ, b0, b1, b2, b3, b4, ad, b5, b6, ae, af, ag int64
	var ah, b7, b8, b9, ca, ai, aj, ak, al, cb, cc, cd, ce, am, cf, cg int64
	var ch, ci, cj, ck, cl, cm, cn, co, cp, an, cq, cr, cs, ao, ct, cu int64
	var ap, aq, x, y, cv, cw, cx, cy, cz, cA, ar, as, z, A, cB, cC int64
	var cD, cE, cF, cG, at, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR int64
	var au, o, cS, cT, cU, cV, cW, av, aw, ax, ay, az, cX, cY, cZ, c0 int64
	var c1, c2, c3, c4, c5, c6, aA, aB, c7, c8, aC, c9, g, da, B, aD int64
	var db, dc, C, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp int64
	var dq, dr, ds, dt, du, aE, aF, aG, aH, dv, dw, aI, dx, dy, aJ, aK int64
	var aL, aM, aN, aO, dz, dA, dB, p, dC, dD, dE, dF, dG, dH, dI, dJ int64
	var dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ int64
	var d0, d1, d2, d3, d4, d5, d6, D, E, d7, d8, d9, ea int64
	var eb, ec, aP, aQ, aR, aS, aT, aU, d, ed, ee, ef, eg, aV, eh, F float64
	var ei, ej, ek, el, em, h, en, eo, aW, G, aX float64
	aY = m.G0
	b = aY - 3584
	m.G0 = b
	if 33030144 <= uint32(b+1536) {
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(aZ-(b+1536)) < 131073 {
		goto f
	}
	Fn8678(m, b+1536)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
f:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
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
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	k = Fn10114(m, l1, 2)
	a = m.M
	i = e + k
	eb = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = eb
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(aa)
	if uint32(base.I32_wrap_i64(aa)) < 3 {
		goto t
	}
	Fn10056(m, k)
	a = m.M
t:
	ec = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = ec
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(i)+32)) = uint8(ab)
	if uint32(base.I32_wrap_i64(ab)) < 3 {
		goto u
	}
	Fn10056(m, k)
	a = m.M
u:
	ac = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(ac+-1) {
		goto v
	}
	aP = *(*float64)(unsafe.Add(a, uint32(l4)))
	aQ = float64(0)
	if base.F64_gt(aP, aQ)|base.F64_lt(aP, aQ) == 1 {
		goto g
	}
h:
	co = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cp
	Fn10157(m, b+1264, b+912, 641488, 4829928)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = an
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = cq
	if base.I32_wrap_i64(an) != 6 {
		goto w
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cs
	Fn8778(m, b+1232, b+832)
	a = m.M
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	if 1 < uint64(ao+-1) {
		goto x
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	aU = float64(0)
	if base.F64_gt(aT, aU)|base.F64_lt(aT, aU) == 1 {
		goto i
	}
j:
	bh = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	s = Fn10049(m, bh, 72)
	a = m.M
	t = e + s
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = s + 16
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	at = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = at
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_u(s)
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cK = *(*int64)(unsafe.Add(a, uint32(l3)))
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cJ
	Fn9302(m, b+1264, b+736, b+720, b+704)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cN
y:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = cP
d:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = cR
	bj = *(*int32)(unsafe.Add(a, _consts[12]))
	bk = Fn10113(m, bj+8449, k)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = base.F64_convert_i32_u(bk)
	au = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = au
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = au
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cU
	Fn9870(m, l0, b+688, b+672, b+656)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	d = float64(0)
z:
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = d
	cV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cW
	Fn10157(m, b+1264, b+640, 597000, 4830216)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = av
	Fn10157(m, b+1264, b+624, 596928, 4830288)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ax
	Fn10157(m, b+1264, b+608, 263232, 4830360)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = az
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cX
	if base.I32_wrap_i64(az) != 72 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 1
	ed = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	bp = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(ed))))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = base.F64_convert_i32_u(bp)
B:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	if c0 != 1 {
		goto C
	}
	ee = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	if base.F64_lt(d, ee) != 0 {
		goto k
	}
D:
	d5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d6
	Fn10157(m, b+1264, b+544, 641536, 4831080)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = E
	d7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ea
	Fn9870(m, b+1264, b+528, b+512, b+496)
	a = m.M
	bY = m.ExcPending
	if bY == 0 {
		m.G0 = b + 3584
		return
	}
a:
	return
g:
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = b2
	Fn10157(m, b+1504, b+1136, 641456, 4829784)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+1512))
	if a3 != 6 {
		goto E
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = b4
	Fn8778(m, b+1280, b+1056)
	a = m.M
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if 1 < uint64(ad+-1) {
		goto F
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	aS = float64(0)
	if base.F64_gt(aR, aS)|base.F64_lt(aR, aS) == 1 {
		goto l
	}
m:
	a9 = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	q = Fn10049(m, a9, 72)
	a = m.M
	r = e + q
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = q + 16
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	am = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = am
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(q)
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ci = *(*int64)(unsafe.Add(a, uint32(l3)))
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ch
	Fn9302(m, b+1264, b+960, b+944, b+928)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cl
G:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = cn
	goto d
v:
	if ac == 0 {
		goto h
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = b0
	a1 = Fn10003(m, b+1152)
	a = m.M
	if a1 == 0 {
		goto h
	}
	goto g
E:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ai
	Fn10157(m, b+1408, b+1120, 207472, 6273384)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = al
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ce
	Fn9870(m, b+1488, b+1104, b+1088, b+1072)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto d
l:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ae
	Fn10157(m, b+1440, b+1024, 207472, 4829856)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ah
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ca
	Fn9870(m, b+1472, b+1008, b+992, b+976)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto G
F:
	if ad == 0 {
		goto m
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = b6
	a4 = Fn10003(m, b+1040)
	a = m.M
	if a4 == 0 {
		goto m
	}
	goto l
w:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ar
	Fn10157(m, b+1264, b+896, 207472, 6273456)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = z
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = z
	cD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cE
	Fn9870(m, b+1264, b+880, b+864, b+848)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = cG
	goto d
i:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ap
	Fn10157(m, b+1264, b+800, 207472, 4830000)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = x
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = x
	cx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cy
	Fn9870(m, b+1264, b+784, b+768, b+752)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cA
	goto y
x:
	if ao == 0 {
		goto j
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cu
	bc = Fn10003(m, b+816)
	a = m.M
	if bc == 0 {
		goto j
	}
	goto i
A:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cZ
	Fn9872(m, b+1456, b+592)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto B
k:
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c6
	Fn10157(m, b+1264, b+480, 597000, 4830432)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aA
	Fn10157(m, b+1424, b+464, 596928, 4830504)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c8
	Fn10157(m, b+1264, b+448, 263232, 4830576)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aC
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = d
	H = base.I32_wrap_i64(aC)
	if H != 72 {
		goto H
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto n
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto n
	}
	f = base.I32_trunc_sat_f64_u(d)
I:
	if 2147483646 < uint32(f) {
		goto o
	}
	if base.F64_ne(d, base.F64_convert_i32_u(f)) != 0 {
		goto o
	}
	ef = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	J = base.I32_trunc_sat_f64_u(ef)
	u = e + J
	bw = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(bw) <= uint32(f) {
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(bx) <= uint32(f) {
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(u)+4))
	g = *(*int64)(unsafe.Add(a, uint32(e+by+f<<3)))
	if g == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(g) {
		goto J
	}
	C = 1
	F = base.F64_reinterpret_i64(g)
p:
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = F
e:
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = du
	Fn10157(m, b+1264, b+320, 183536, 4830648)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aE
	Fn10157(m, b+1264, b+304, 111736, 4830720)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = aH
	dv = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aG
	Fn9900(m, b+1360, b+288, b+272)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	if aI == 0 {
		goto b
	}
	if aI != 7 {
		goto K
	}
	ei = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	if base.I32_trunc_sat_f64_u(ei) == 0 {
		goto b
	}
K:
	dx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dy
	Fn10157(m, b+1264, b+256, 597000, 4830792)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aJ
	Fn10157(m, b+1264, b+240, 596928, 4830864)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aL
	Fn10157(m, b+1264, b+224, 263232, 4830936)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aN
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	L = e + bJ
	dz = int64(*(*uint8)(unsafe.Add(a, uint32(L)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dz
	ej = *(*float64)(unsafe.Add(a, uint32(L)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = ej
	Fn9120(m, b+1328, 2)
	a = m.M
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dB
	Fn10157(m, b+1312, b+208, 641512, 4831008)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dH
	Fn9876(m, b+1296, b+192, b+176, b+160, b+144)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+1400))
	if v == 72 {
		goto L
	}
	if v == 81 {
		goto M
	}
	if v != 0 {
		goto N
	}
	Fn10017(m, 42, 96824)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c4
	br = Fn10149(m, b+576, b+560)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br != -1 {
		goto D
	}
	goto k
H:
	if H&-129 != 67 {
		goto O
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dk
	Fn9060(m, b+1264, b+400, b+384)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dm
	goto e
n:
	if base.F64_gt(d, float64(0)) != 0 {
		goto P
	}
	I = 0
Q:
	f = I
	goto I
P:
	I = -1
	goto Q
o:
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dg
	Fn9878(m, b+1376, b+368, b+352)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto e
c:
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(J)
	aD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aD
	db = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = db
	Fn9424(m, b+1264, b+336, f)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	eh = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	C = dc
	F = eh
	goto p
J:
	if g&4398046511104 == 0 {
		goto R
	}
	K = b + 1264
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(K))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
	da = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	eg = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	B = da
	aV = eg
S:
	if base.I32_wrap_i64(B) != 0 {
		C = B
		F = aV
		goto p
	}
	goto c
R:
	B = int64(uint64(g)>>43) & 255
	aV = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto S
O:
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dq
	Fn9878(m, b+1264, b+432, b+416)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ds
	goto e
b:
	d = base.F64_add(d, float64(1))
	goto z
N:
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b))) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d4
	Fn9292(m, b+1264, b+32, b+16, b)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto b
M:
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	if dQ != 1 {
		goto T
	}
	el = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	h = el
U:
	if base.F64_gt(d, float64(-1)) == 0 {
		goto q
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto q
	}
	n = base.I32_trunc_sat_f64_u(d)
V:
	if base.F64_ne(d, base.F64_convert_i32_u(n)) != 0 {
		goto b
	}
	en = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	P = e + base.I32_trunc_sat_f64_u(en)
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q != -1 {
		X = Q
		goto W
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dW
	w = b + 112
	bQ = 0
	bR = m.G0
	j = bR - 16
	m.G0 = j
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	eo = *(*float64)(unsafe.Add(a, uint32(w)))
	S = R + base.I32_trunc_sat_f64_u(eo)
	bS = *(*int32)(unsafe.Add(a, uint32(S)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(S)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(bS-bT+R)))
	if bU&2147483647 == 2147483646 {
		W = bQ
		goto X
	}
	dX = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(j))) = dY
	T = Fn9061(m, j)
	a = m.M
	U = 0
	if U < T {
		goto Y
	}
	V = U
Z:
	W = V
X:
	m.G0 = j + 16
	X = W
W:
	if uint32(X) <= uint32(n) {
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto aa
	}
	Z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
ab:
	*(*uint8)(unsafe.Add(a, uint32(e+bV+n)+4)) = uint8(Z)
	goto b
L:
	ek = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	if base.F64_gt(d, float64(-1)) == 0 {
		goto r
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto r
	}
	l = base.I32_trunc_sat_f64_u(d)
ac:
	if 2147483646 < uint32(l) {
		goto s
	}
	if base.F64_ne(d, base.F64_convert_i32_u(l)) != 0 {
		goto s
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dJ
	Fn10112(m, base.I32_trunc_sat_f64_u(ek), l, b+48)
	a = m.M
	goto b
r:
	if base.F64_gt(d, float64(0)) != 0 {
		goto ad
	}
	N = 0
ae:
	l = N
	goto ac
ad:
	N = -1
	goto ae
s:
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dP
	Fn9292(m, b+1264, b+96, b+80, b+64)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto b
T:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+1304))
	if bO != 1 {
		goto af
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dS
ag:
	em = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	h = em
	goto U
af:
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dU
	Fn9062(m, b+1264, b+128)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto ag
q:
	if base.F64_gt(d, float64(0)) != 0 {
		goto ah
	}
	O = 0
ai:
	n = O
	goto V
ah:
	O = -1
	goto ai
Y:
	V = T
	goto Z
aa:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		Y = 0
		goto aj
	}
	aW = float64(4.294967296e+09)
	G = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), aW)), h)
	if base.F64_lt(G, float64(0)) != 0 {
		goto ak
	}
	aX = G
al:
	Y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aX))
aj:
	Z = Y
	goto ab
ak:
	aX = base.F64_add(G, aW)
	goto al
}
func Fn6835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bw, b, bx, by, bz, bA, bB, Y, e, f, bC, g, F, bD, Z, aa int32
	var ab, bE, bF, ac, bG, bH, ad, h, bI, i, G, bJ, ae, af, ag, bK int32
	var bL, ah, c, j, bM, k, H, bN, ai, aj, ak, bO, bP, bQ, bR, bS int32
	var bT, bU, al, l, bV, n, I, bW, am, an, ao, bX, bY, ap, o, bZ int32
	var p, J, b0, aq, ar, as, b1, b2, b3, at, q, b4, r, K, b5, au int32
	var av, aw, b6, b7, ax, s, b8, t, L, b9, ay, az, aA, ca, cb, cc int32
	var cd, ce, aB, u, cf, v, N, cg, aC, aD, aE, ch, ci, aF, w, cj int32
	var x, O, ck, aG, aH, aI, cl, cm, aJ, y, cn, z, P, co, aK, aL int32
	var aM, cp, cq, aN, A, cr, B, Q, cs, aO, aP, aQ, ct, cu, cv, cw int32
	var aR, C, cx, D, R, cy, aS, aT, aU, cz, cA, cB int32
	var d, cC, cD, aV, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP int64
	var S, T, cQ, cR, cS, cT, aW, E, cU, cV, cW, aX, cX, cY, cZ, c0 int64
	var c1, c2, aY, aZ, c3, c4, c5, c6, c7, c8, c9, da, U, V, a0, a1 int64
	var db, dc, dd, de, df, dg, a2, dh, di, dj, dk, dl, dm, a3, a4, dn int64
	var do, dp, dq, dr, ds, dt, du, a5, a6, dv, dw, dx, dy, dz, dA, dB int64
	var dC, dD, dE, dF, dG, a7, a8, dH, dI, dJ, dK, dL, dM, dN, dO, W int64
	var X, a9, ba, dP, dQ, bb, dR, dS, dT, dU, dV, dW, dX, dY, bc, dZ int64
	var d0, d1, d2, d3, d4, bd, be, d5, d6, d7, d8, d9, ea, eb, ec, bf int64
	var bg, bh, bi, ed, ee, ef, eg, eh, ei, bj, bk, ej, ek, el, em, en int64
	var eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD int64
	var eE, eF, eG, bl, bm, eH, eI, eJ, eK, bn int64
	var bo, bp, eL, eM, eN, bq, br, eO, eP, eQ, eR, eS, bs, bt, eT, eU float64
	var eV, eW, eX, eY, eZ, e0, bu, bv, e1, e2, e3, e4, e5, e6, e7, e8 float64
	var e9, fa float64
	bw = m.G0
	b = bw - 3200
	m.G0 = b
	if 33030144 <= uint32(b+1152) {
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(bx-(b+1152)) < 131073 {
		goto f
	}
	Fn8678(m, b+1152)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
f:
	d = 0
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
	cC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cD
	Fn10157(m, b+1136, b+912, 146776, 3922008)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	if 1 < uint64(aV+-1) {
		goto w
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	bp = float64(0)
	if base.F64_gt(bo, bp)|base.F64_lt(bo, bp) == 1 {
		goto g
	}
h:
	c5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c6
	ah = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	eQ = *(*float64)(unsafe.Add(a, uint32(l3)))
	c7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if c7 == 7 {
		goto x
	}
	j = ah
y:
	if j == 0 {
		k = ah
		goto z
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = bM
z:
	if k == 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[13])))
	if int32(uint32(H)>>16) != k {
		goto i
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	ai = c + bN
	aj = H & 65535
	ak = aj << 3
	c8 = int64(*(*uint8)(unsafe.Add(a, uint32(ai+aj+ak&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = c8
	eR = *(*float64)(unsafe.Add(a, uint32(ai+ak+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = eR
A:
	U = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = U
	a0 = 4638355772470722560
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = a0
	a1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = V
	db = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a0
	Fn9870(m, b+1008, b+672, b+656, b+640)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = de
	Fn10157(m, b+1104, b+624, 146936, 3922368)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+1112))
	if bR != 72 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 1
	eS = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	bS = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(eS))))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(bS)
C:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if 1 < uint64(a2+-1) {
		goto D
	}
	bs = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	bt = float64(0)
	if base.F64_gt(bs, bt)|base.F64_lt(bs, bt) == 1 {
		goto j
	}
b:
	dJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dK
	ax = 0
	eZ = *(*float64)(unsafe.Add(a, uint32(l3)))
	dL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dL == 7 {
		goto E
	}
	s = ax
F:
	if s == 0 {
		t = ax
		goto G
	}
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = b8
G:
	if t == 0 {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[14])))
	if int32(uint32(L)>>16) != t {
		goto k
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	ay = c + b9
	az = L & 65535
	aA = az << 3
	dM = int64(*(*uint8)(unsafe.Add(a, uint32(ay+az+aA&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dM
	e0 = *(*float64)(unsafe.Add(a, uint32(ay+aA+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = e0
H:
	W = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = W
	a9 = 4638496509959077888
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = a9
	ba = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = X
	dP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a9
	Fn9870(m, b+1008, b+384, b+368, b+352)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	bb = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if bb != 9 {
		goto I
	}
	dR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dS
	Fn8799(m, b+1008, b+320)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dU
J:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if 1 < uint64(bc+-1) {
		goto K
	}
	bu = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	bv = float64(0)
	if base.F64_gt(bu, bv)|base.F64_lt(bu, bv) == 1 {
		goto l
	}
c:
	aR = 0
	e9 = *(*float64)(unsafe.Add(a, uint32(l3)))
	eD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eD == 7 {
		goto L
	}
	C = aR
M:
	if C == 0 {
		D = aR
		goto N
	}
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(c+C)+6)))
	D = cx
N:
	if D == 0 {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+D<<2&28)+uint32(_consts[15])))
	if int32(uint32(R)>>16) != D {
		goto m
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c+C)+12))
	aS = c + cy
	aT = R & 65535
	aU = aT << 3
	eE = int64(*(*uint8)(unsafe.Add(a, uint32(aS+aT+aU&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = eE
	fa = *(*float64)(unsafe.Add(a, uint32(aS+aU+R&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = fa
O:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bl
	eH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eI
	Fn9881(m, b+1008, b+16, b)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
d:
	cB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cB == 0 {
		goto P
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eK
Q:
	m.G0 = b + 3200
	return
a:
	return
g:
	cG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cH
	Fn10157(m, b+1104, b+880, 146776, 3922080)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cL
	Y = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	eL = *(*float64)(unsafe.Add(a, uint32(l3)))
	cM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cM == 7 {
		goto R
	}
	f = Y
S:
	if f == 0 {
		g = Y
		goto T
	}
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(e+f)+6)))
	g = bC
T:
	if g == 0 {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(e+g<<2&28)+uint32(_consts[16])))
	if int32(uint32(F)>>16) != g {
		goto n
	}
	bD = *(*int32)(unsafe.Add(a, uint32(e+f)+12))
	Z = e + bD
	aa = F & 65535
	ab = aa << 3
	cN = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cN
	eM = *(*float64)(unsafe.Add(a, uint32(Z+ab+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = eM
U:
	S = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = S
	cQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cT
	Fn9870(m, b+1008, b+848, b+832, b+816)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(l1)
	ac = e + l1
	aW = int64(*(*uint8)(unsafe.Add(a, uint32(ac)+144)))
	eN = *(*float64)(unsafe.Add(a, uint32(ac)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = eN
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = E
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cW
	Fn9870(m, b+992, b+800, b+784, b+768)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if 1 < uint64(aX+-1) {
		goto V
	}
	bq = *(*float64)(unsafe.Add(a, uint32(b)+992))
	br = float64(0)
	if base.F64_gt(bq, br)|base.F64_lt(bq, br) != 1 {
		goto e
	}
	goto d
w:
	if aV == 0 {
		goto h
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cF
	bA = Fn10003(m, b+896)
	a = m.M
	if bA == 0 {
		goto h
	}
	goto g
R:
	f = base.I32_trunc_sat_f64_u(eL)
	goto S
n:
	cO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cP
	Fn9162(m, b+1008, b+864, 443768, 3922152)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto U
e:
	ad = 0
	eO = *(*float64)(unsafe.Add(a, uint32(l3)))
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cZ == 7 {
		goto W
	}
	h = ad
X:
	if h == 0 {
		i = ad
		goto Y
	}
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(e+h)+6)))
	i = bI
Y:
	if i == 0 {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(e+i<<2&28)+uint32(_consts[17])))
	if int32(uint32(G)>>16) != i {
		goto o
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e+h)+12))
	ae = e + bJ
	af = G & 65535
	ag = af << 3
	c0 = int64(*(*uint8)(unsafe.Add(a, uint32(ae+af+ag&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = c0
	eP = *(*float64)(unsafe.Add(a, uint32(ae+ag+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = eP
Z:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aY
	c3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c4
	Fn9881(m, b+1008, b+720, b+704)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto d
V:
	if aX == 0 {
		goto e
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cY
	bH = Fn10003(m, b+752)
	a = m.M
	if bH != 0 {
		goto d
	}
	goto e
W:
	h = base.I32_trunc_sat_f64_u(eO)
	goto X
o:
	c1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c2
	Fn9162(m, b+1008, b+736, 268064, 3922224)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto Z
x:
	j = base.I32_trunc_sat_f64_u(eQ)
	goto y
i:
	c9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = da
	Fn9162(m, b+1008, b+688, 444056, 3922296)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto A
B:
	df = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dg
	Fn9872(m, b+1088, b+608)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto C
j:
	al = 0
	eT = *(*float64)(unsafe.Add(a, uint32(l3)))
	dj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dj == 7 {
		goto aa
	}
	l = al
ab:
	if l == 0 {
		n = al
		goto ac
	}
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = bV
ac:
	if n == 0 {
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[18])))
	if int32(uint32(I)>>16) != n {
		goto p
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	am = c + bW
	an = I & 65535
	ao = an << 3
	dk = int64(*(*uint8)(unsafe.Add(a, uint32(am+an+ao&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dk
	eU = *(*float64)(unsafe.Add(a, uint32(am+ao+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = eU
ad:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a3
	dn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = do
	Fn9881(m, b+1008, b+560, b+544)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dq
	ap = 0
	eV = *(*float64)(unsafe.Add(a, uint32(l3)))
	dr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dr == 7 {
		goto ae
	}
	o = ap
af:
	if o == 0 {
		p = ap
		goto ag
	}
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = bZ
ag:
	if p == 0 {
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[19])))
	if int32(uint32(J)>>16) != p {
		goto q
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	aq = c + b0
	ar = J & 65535
	as = ar << 3
	ds = int64(*(*uint8)(unsafe.Add(a, uint32(aq+ar+as&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ds
	eW = *(*float64)(unsafe.Add(a, uint32(aq+as+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = eW
ah:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = a5
	dv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dw
	Fn10157(m, b+1024, b+512, 146936, 3922584)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dA = *(*int64)(unsafe.Add(a, uint32(l3)))
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dz
	Fn9870(m, b+1008, b+496, b+480, b+464)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	at = 0
	eX = *(*float64)(unsafe.Add(a, uint32(l3)))
	dD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dD == 7 {
		goto ai
	}
	q = at
aj:
	if q == 0 {
		r = at
		goto ak
	}
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = b4
ak:
	if r == 0 {
		goto r
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[20])))
	if int32(uint32(K)>>16) != r {
		goto r
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	au = c + b5
	av = K & 65535
	aw = av << 3
	dE = int64(*(*uint8)(unsafe.Add(a, uint32(au+av+aw&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dE
	eY = *(*float64)(unsafe.Add(a, uint32(au+aw+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = eY
al:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a7
	dH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dI
	Fn9881(m, b+1008, b+432, b+416)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto b
D:
	if a2 == 0 {
		goto b
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = di
	bU = Fn10003(m, b+592)
	a = m.M
	if bU == 0 {
		goto b
	}
	goto j
aa:
	l = base.I32_trunc_sat_f64_u(eT)
	goto ab
p:
	dl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dm
	Fn9162(m, b+1008, b+576, 444040, 3922440)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto ad
ae:
	o = base.I32_trunc_sat_f64_u(eV)
	goto af
q:
	dt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = du
	Fn9162(m, b+1008, b+528, 444120, 3922512)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto ah
ai:
	q = base.I32_trunc_sat_f64_u(eX)
	goto aj
r:
	dF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dG
	Fn9162(m, b+1008, b+448, 444040, 3922656)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto al
E:
	s = base.I32_trunc_sat_f64_u(eZ)
	goto F
k:
	dN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dO
	Fn9162(m, b+1008, b+400, 444056, 3922728)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto H
I:
	dV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dW
	Fn10157(m, b+1008, b+336, 46288, 3922800)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dY
	goto J
l:
	aB = 0
	e1 = *(*float64)(unsafe.Add(a, uint32(l3)))
	d1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if d1 == 7 {
		goto am
	}
	u = aB
an:
	if u == 0 {
		v = aB
		goto ao
	}
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = cf
ao:
	if v == 0 {
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[21])))
	if int32(uint32(N)>>16) != v {
		goto s
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	aC = c + cg
	aD = N & 65535
	aE = aD << 3
	d2 = int64(*(*uint8)(unsafe.Add(a, uint32(aC+aD+aE&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = d2
	e2 = *(*float64)(unsafe.Add(a, uint32(aC+aE+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = e2
ap:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bd
	d5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d6
	Fn9881(m, b+1008, b+272, b+256)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = d8
	aF = 0
	e3 = *(*float64)(unsafe.Add(a, uint32(l3)))
	d9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if d9 == 7 {
		goto aq
	}
	w = aF
ar:
	if w == 0 {
		x = aF
		goto as
	}
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = cj
as:
	if x == 0 {
		goto t
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[22])))
	if int32(uint32(O)>>16) != x {
		goto t
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	aG = c + ck
	aH = O & 65535
	aI = aH << 3
	ea = int64(*(*uint8)(unsafe.Add(a, uint32(aG+aH+aI&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ea
	e4 = *(*float64)(unsafe.Add(a, uint32(aG+aI+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = e4
at:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bg
	bh = 4687774422092742656
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bh
	bi = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bf
	ed = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ee = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ed
	Fn9870(m, b+1008, b+224, b+208, b+192)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	aJ = 0
	e5 = *(*float64)(unsafe.Add(a, uint32(l3)))
	ef = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ef == 7 {
		goto au
	}
	y = aJ
av:
	if y == 0 {
		z = aJ
		goto aw
	}
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = cn
aw:
	if z == 0 {
		goto u
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[23])))
	if int32(uint32(P)>>16) != z {
		goto u
	}
	co = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	aK = c + co
	aL = P & 65535
	aM = aL << 3
	eg = int64(*(*uint8)(unsafe.Add(a, uint32(aK+aL+aM&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = eg
	e6 = *(*float64)(unsafe.Add(a, uint32(aK+aM+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = e6
ax:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bj
	ej = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ek
	Fn9881(m, b+1008, b+160, b+144)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	el = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = em
	aN = 0
	e7 = *(*float64)(unsafe.Add(a, uint32(l3)))
	en = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if en == 7 {
		goto ay
	}
	A = aN
az:
	if A == 0 {
		B = aN
		goto aA
	}
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = cr
aA:
	if B == 0 {
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[24])))
	if int32(uint32(Q)>>16) != B {
		goto v
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	aO = c + cs
	aP = Q & 65535
	aQ = aP << 3
	eo = int64(*(*uint8)(unsafe.Add(a, uint32(aO+aP+aQ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = eo
	e8 = *(*float64)(unsafe.Add(a, uint32(aO+aQ+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = e8
aB:
	er = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = es
	if bb != 9 {
		goto aC
	}
	et = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eu
	Fn8799(m, b+1040, b+96)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
aD:
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	eA = *(*int64)(unsafe.Add(a, uint32(l3)))
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ez
	Fn9870(m, b+1008, b+80, b+64, b+48)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto c
K:
	if bc == 0 {
		goto c
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d0
	ce = Fn10003(m, b+304)
	a = m.M
	if ce == 0 {
		goto c
	}
	goto l
am:
	u = base.I32_trunc_sat_f64_u(e1)
	goto an
s:
	d3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d4
	Fn9162(m, b+1008, b+288, 444040, 3922872)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto ap
aq:
	w = base.I32_trunc_sat_f64_u(e3)
	goto ar
t:
	eb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ec
	Fn9162(m, b+1008, b+240, 444072, 3922944)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto at
au:
	y = base.I32_trunc_sat_f64_u(e5)
	goto av
u:
	eh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ei
	Fn9162(m, b+1008, b+176, 444040, 3923016)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto ax
ay:
	A = base.I32_trunc_sat_f64_u(e7)
	goto az
v:
	ep = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eq
	Fn9162(m, b+1008, b+128, 443768, 3923088)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto aB
aC:
	ev = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ew
	Fn10157(m, b+1040, b+112, 46288, 3923160)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto aD
L:
	C = base.I32_trunc_sat_f64_u(e9)
	goto M
m:
	eF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eG
	Fn9162(m, b+1008, b+32, 268064, 3923232)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto O
P:
	bn = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bn
	*(*int64)(unsafe.Add(a, uint32(l0))) = bn
	goto Q
}
func Fn7322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bl, b, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, y int32
	var w, bz, L, bA, bB, bC, bD, j, x, bE, d, N, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, bN, bO, O, bP, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var bY, bZ int32
	var c, P, b0, b1, f, b2, b3, b4, b5, b6, b7, b8, b9, Q, ca, cb int64
	var cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, R, cm, cn, co, cp, cq int64
	var h, S, cr, cs, ct, cu, cv, cw, T, cx, U, V, cy, cz, cA, cB int64
	var cC, cD, cE, cF, cG, cH, W, cI, cJ, X, cK, cL, cM, cN, cO, Y int64
	var cP, cQ, cR, cS, Z, aa, cT, cU, ab, ac, ad, cV, z, ae, af, ag int64
	var cW, A, ah, ai, cX, cY, cZ, c0, aj, c1, c2, c3, c4, c5, c6, c7 int64
	var c8, ak, c9, al, da, db, dc, am, dd, de, df, dg, an, ao, ap, aq int64
	var ar, dh, B, as, at, au, av, di, C, aw, ax, ay, az, dj, D, aA int64
	var aB, aC, aD, dk, E, aE, aF, aG, aH, dl, F, dm, dn, do, dp, dq int64
	var dr, ds, dt, aI, aJ, aK, aL, aM, du, G, aN, aO, aP, aQ, dv, H int64
	var aR, aS, aT, aU, dw, I, aV, aW, aX, aY, dx, J, aZ, a0, a1, a2 int64
	var dy, K, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM int64
	var dN, dO, dP, dQ, a3, i, a4, a5, a6, a7, dR, dS int64
	var dT, g, k, a8, a9, ba, dU, e, bb, bc, dV, bd, be, dW, dX, bf float64
	var bg, bh, bi, dY, bj, bk, l, n, o, p, q, r, s, t, u, v float64
	bl = m.G0
	b = bl - 3456
	m.G0 = b
	if 33030144 <= uint32(b+1392) {
		goto u
	}
	bm = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(bm-(b+1392)) < 131073 {
		goto u
	}
	Fn8678(m, b+1392)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
u:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if P == c {
		goto v
	}
	if P != 7 {
		goto P
	}
	dT = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(dT) == 0 {
		goto v
	}
P:
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = b1
	Fn10157(m, b+3440, b+848, 430896, 4169688)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+3440))
	f = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = b3
	Fn10157(m, b+1360, b+832, 428544, 4169760)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b7
	Fn10157(m, b+1344, b+816, 317016, 4169832)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = b9
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	k = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	Fn10157(m, b+1312, b+800, 430904, 4169904)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cd
	Fn10157(m, b+1280, b+784, 430920, 4169976)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ch
	Fn10157(m, b+1248, b+768, 130592, 4170048)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = g
	if 1 < uint64(f+-1) {
		goto Q
	}
	a8 = float64(0)
	if base.F64_gt(g, a8)|base.F64_lt(g, a8) != 1 {
		goto d
	}
	h = f
	e = g
b:
	S = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	if 1 < uint64(S+-1) {
		goto R
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	bc = float64(0)
	if base.F64_gt(bb, bc)|base.F64_lt(bb, bc) == 1 {
		goto w
	}
x:
	a3 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = a3
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = i
	a4 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = a4
	a5 = 4691703664333553664
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = a5
	a6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = i
	a7 = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	Fn9118(m, b+1088, b+64, b+48, b+32, b+16)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b))) = dS
	Fn10015(m, b)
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
e:
	Fn10017(m, 42, 243456)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = b + 3456
	return
g:
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	dI = *(*int64)(unsafe.Add(a, uint32(l0)))
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dH
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dQ
	Fn9924(m, b+1136, b+160, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto f
v:
	Fn10017(m, 42, 96968)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	R = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	if 1 < uint64(R+-1) {
		goto S
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	ba = float64(0)
	if base.F64_gt(a9, ba)|base.F64_lt(a9, ba) == 1 {
		goto y
	}
	h = f
	e = g
	goto b
Q:
	if f == 0 {
		goto d
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cl
	bu = Fn10003(m, b+752)
	a = m.M
	if bu != 0 {
		h = f
		e = g
		goto b
	}
	goto d
y:
	co = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cp
	Fn10157(m, b+3440, b+720, 430896, 4170120)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	dU = *(*float64)(unsafe.Add(a, uint32(b)+3440))
	h = cq
	e = dU
	goto b
S:
	if R == 0 {
		h = f
		e = g
		goto b
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cn
	bv = Fn10003(m, b+736)
	a = m.M
	if bv == 0 {
		h = f
		e = g
		goto b
	}
	goto y
w:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cw
	Fn9878(m, b+1232, b+688, b+672)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	w = y + l1
	bz = *(*int32)(unsafe.Add(a, uint32(w)))
	L = y + bz
	T = int64(*(*uint8)(unsafe.Add(a, uint32(L)+16)))
	dV = *(*float64)(unsafe.Add(a, uint32(L)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = T
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cx
	Fn10157(m, b+1168, b+656, 431608, 4170192)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = U
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cD
	Fn9876(m, b+1216, b+640, b+624, b+608, b+592)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cH
	Fn9900(m, l0, b+576, b+560)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(W+-1) {
		goto T
	}
	bd = *(*float64)(unsafe.Add(a, uint32(l0)))
	be = float64(0)
	if base.F64_gt(bd, be)|base.F64_lt(bd, be) != 1 {
		goto h
	}
c:
	bO = *(*int32)(unsafe.Add(a, uint32(w)))
	O = y + bO
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(O)+32)))
	dY = *(*float64)(unsafe.Add(a, uint32(O)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ak
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c9
	Fn10157(m, b+3440, b+336, 460344, 4170336)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = al
	da = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = da
	if base.I32_wrap_i64(al) != 6 {
		goto U
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dc
	Fn8778(m, b+976, b+256)
	a = m.M
	am = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if 1 < uint64(am+-1) {
		goto V
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+976))
	bk = float64(0)
	if base.F64_gt(bj, bk)|base.F64_lt(bj, bk) == 1 {
		goto z
	}
	goto g
R:
	if S == 0 {
		goto x
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cs
	bx = Fn10003(m, b+704)
	a = m.M
	if bx == 0 {
		goto x
	}
	goto w
h:
	dW = *(*float64)(unsafe.Add(a, uint32(w)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = dW
	X = int64(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = X
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cK
	j = b + 1008
	x = b + 528
	bE = m.G0
	d = bE - 48
	m.G0 = d
	N = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if N == 6 {
		goto W
	}
	if N != 33 {
		goto X
	}
	cL = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cM
	Fn8721(m, d+32, d+16)
	a = m.M
	cN = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = cO
	Fn8779(m, j, d)
	a = m.M
A:
	m.G0 = d + 48
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if 1 < uint64(Y+-1) {
		goto Y
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	bg = float64(0)
	if base.F64_gt(bf, bg)|base.F64_lt(bf, bg) == 1 {
		goto B
	}
	goto e
T:
	if W == 0 {
		goto h
	}
	cI = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cJ
	bD = Fn10003(m, b+544)
	a = m.M
	if bD != 0 {
		goto c
	}
	goto h
W:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	bF = *(*int32)(unsafe.Add(a, _consts[0]))
	dX = *(*float64)(unsafe.Add(a, uint32(x)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF+base.I32_trunc_sat_f64_u(dX))))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+uint32(_consts[25]))))
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_convert_i32_u(int32(uint32(bH)>>4) & 1)
	goto A
X:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	goto A
B:
	Fn9120(m, b+1184, 16)
	a = m.M
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cS
	Fn10157(m, b+3440, b+496, 376, 4170264)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aa
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = Z
	Fn9306(m, b+3440, b+480, b+464)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	ab = h + -1
	if 3 < uint64(ab) {
		goto i
	}
	switch base.I32_wrap_i64(ab) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto Z
	}
	ac = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(ac) {
		goto aa
	}
	ad = ac
ab:
	z = ad
C:
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = z
	ae = Q + -1
	if 3 < uint64(ae) {
		goto j
	}
	switch base.I32_wrap_i64(ae) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto ac
	}
	af = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(af) {
		goto ad
	}
	ag = af
ae:
	A = ag
D:
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = A
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ai
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ai
	Fn9895(m, b+3440, b+448, b+432, b+416, 2, b+992)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c0
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	if 1 < uint64(aj+-1) {
		goto af
	}
	bh = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	bi = float64(0)
	if base.F64_gt(bh, bi)|base.F64_lt(bh, bi) == 1 {
		goto E
	}
	goto c
Y:
	if Y == 0 {
		goto e
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cQ
	bI = Fn10003(m, b+512)
	a = m.M
	if bI == 0 {
		goto e
	}
	goto B
i:
	z = h<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto C
Z:
	if base.F64_ge(e, float64(0)) == 0 {
		goto ag
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto i
	}
ag:
	cV = Fn9997(m, e)
	a = m.M
	z = cV
	goto C
aa:
	ad = 9221120237041090560
	goto ab
j:
	A = Q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto D
ac:
	if base.F64_ge(k, float64(0)) == 0 {
		goto ah
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto j
	}
ah:
	cW = Fn9997(m, k)
	a = m.M
	A = cW
	goto D
ad:
	ag = 9221120237041090560
	goto ae
E:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c8
	Fn9901(m, b+3440, b+384, b+368, b+352)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto c
af:
	if aj == 0 {
		goto c
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c2
	bM = Fn10003(m, b+400)
	a = m.M
	if bM == 0 {
		goto c
	}
	goto E
U:
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dt
	Fn10157(m, b+1104, b+320, 96720, 6235728)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aI
	r = *(*float64)(unsafe.Add(a, uint32(l0)))
	aJ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	aK = aJ + -1
	if 3 < uint64(aK) {
		goto k
	}
	switch base.I32_wrap_i64(aK) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto ai
	}
	aL = base.I64_reinterpret_f64(r)
	if 18444492273895866367 < uint64(aL) {
		goto aj
	}
	aM = aL
ak:
	G = aM
F:
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = G
	s = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	aO = aN + -1
	if 3 < uint64(aO) {
		goto l
	}
	switch base.I32_wrap_i64(aO) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto al
	}
	aP = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(aP) {
		goto am
	}
	aQ = aP
an:
	H = aQ
G:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = H
	t = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	aS = aR + -1
	if 3 < uint64(aS) {
		goto m
	}
	switch base.I32_wrap_i64(aS) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto ao
	}
	aT = base.I64_reinterpret_f64(t)
	if 18444492273895866367 < uint64(aT) {
		goto ap
	}
	aU = aT
aq:
	I = aU
H:
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = I
	u = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	aW = aV + -1
	if 3 < uint64(aW) {
		goto n
	}
	switch base.I32_wrap_i64(aW) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto ar
	}
	aX = base.I64_reinterpret_f64(u)
	if 18444492273895866367 < uint64(aX) {
		goto as
	}
	aY = aX
at:
	J = aY
I:
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = J
	v = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	a0 = aZ + -1
	if 3 < uint64(a0) {
		goto o
	}
	switch base.I32_wrap_i64(a0) {
	default:
	case 1, 2:
		goto o
	case 3:
		goto au
	}
	a1 = base.I64_reinterpret_f64(v)
	if 18444492273895866367 < uint64(a1) {
		goto av
	}
	a2 = a1
aw:
	K = a2
J:
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = K
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dE
	Fn9895(m, b+1152, b+304, b+288, b+272, 5, b+864)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto f
z:
	df = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dg
	Fn10157(m, b+1120, b+224, 96720, 4170408)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = an
	l = *(*float64)(unsafe.Add(a, uint32(l0)))
	ao = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	ap = ao + -1
	if 3 < uint64(ap) {
		goto p
	}
	switch base.I32_wrap_i64(ap) {
	default:
	case 1, 2:
		goto p
	case 3:
		goto ax
	}
	aq = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(aq) {
		goto ay
	}
	ar = aq
az:
	B = ar
K:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = B
	n = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	as = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	at = as + -1
	if 3 < uint64(at) {
		goto q
	}
	switch base.I32_wrap_i64(at) {
	default:
	case 1, 2:
		goto q
	case 3:
		goto aA
	}
	au = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(au) {
		goto aB
	}
	av = au
aC:
	C = av
L:
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = C
	o = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	ax = aw + -1
	if 3 < uint64(ax) {
		goto r
	}
	switch base.I32_wrap_i64(ax) {
	default:
	case 1, 2:
		goto r
	case 3:
		goto aD
	}
	ay = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(ay) {
		goto aE
	}
	az = ay
aF:
	D = az
M:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = D
	p = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	aB = aA + -1
	if 3 < uint64(aB) {
		goto s
	}
	switch base.I32_wrap_i64(aB) {
	default:
	case 1, 2:
		goto s
	case 3:
		goto aG
	}
	aC = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(aC) {
		goto aH
	}
	aD = aC
aI:
	E = aD
N:
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = E
	q = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	aF = aE + -1
	if 3 < uint64(aF) {
		goto t
	}
	switch base.I32_wrap_i64(aF) {
	default:
	case 1, 2:
		goto t
	case 3:
		goto aJ
	}
	aG = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(aG) {
		goto aK
	}
	aH = aG
aL:
	F = aH
O:
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = F
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dr
	Fn9895(m, b+1136, b+208, b+192, b+176, 5, b+920)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto f
V:
	if am == 0 {
		goto g
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = de
	bQ = Fn10003(m, b+240)
	a = m.M
	if bQ == 0 {
		goto g
	}
	goto z
p:
	B = ao<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto K
ax:
	if base.F64_ge(l, float64(0)) == 0 {
		goto aM
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto p
	}
aM:
	dh = Fn9997(m, l)
	a = m.M
	B = dh
	goto K
ay:
	ar = 9221120237041090560
	goto az
q:
	C = as<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto L
aA:
	if base.F64_ge(n, float64(0)) == 0 {
		goto aN
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto q
	}
aN:
	di = Fn9997(m, n)
	a = m.M
	C = di
	goto L
aB:
	av = 9221120237041090560
	goto aC
r:
	D = aw<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto M
aD:
	if base.F64_ge(o, float64(0)) == 0 {
		goto aO
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto r
	}
aO:
	dj = Fn9997(m, o)
	a = m.M
	D = dj
	goto M
aE:
	az = 9221120237041090560
	goto aF
s:
	E = aA<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto N
aG:
	if base.F64_ge(p, float64(0)) == 0 {
		goto aP
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto s
	}
aP:
	dk = Fn9997(m, p)
	a = m.M
	E = dk
	goto N
aH:
	aD = 9221120237041090560
	goto aI
t:
	F = aE<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto O
aJ:
	if base.F64_ge(q, float64(0)) == 0 {
		goto aQ
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto t
	}
aQ:
	dl = Fn9997(m, q)
	a = m.M
	F = dl
	goto O
aK:
	aH = 9221120237041090560
	goto aL
k:
	G = aJ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(r)) | -2251799813685248
	goto F
ai:
	if base.F64_ge(r, float64(0)) == 0 {
		goto aR
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		goto k
	}
aR:
	du = Fn9997(m, r)
	a = m.M
	G = du
	goto F
aj:
	aM = 9221120237041090560
	goto ak
l:
	H = aN<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(s)) | -2251799813685248
	goto G
al:
	if base.F64_ge(s, float64(0)) == 0 {
		goto aS
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto l
	}
aS:
	dv = Fn9997(m, s)
	a = m.M
	H = dv
	goto G
am:
	aQ = 9221120237041090560
	goto an
m:
	I = aR<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(t)) | -2251799813685248
	goto H
ao:
	if base.F64_ge(t, float64(0)) == 0 {
		goto aT
	}
	if base.F64_lt(t, float64(4.294967296e+09)) != 0 {
		goto m
	}
aT:
	dw = Fn9997(m, t)
	a = m.M
	I = dw
	goto H
ap:
	aU = 9221120237041090560
	goto aq
n:
	J = aV<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(u)) | -2251799813685248
	goto I
ar:
	if base.F64_ge(u, float64(0)) == 0 {
		goto aU
	}
	if base.F64_lt(u, float64(4.294967296e+09)) != 0 {
		goto n
	}
aU:
	dx = Fn9997(m, u)
	a = m.M
	J = dx
	goto I
as:
	aY = 9221120237041090560
	goto at
o:
	K = aZ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(v)) | -2251799813685248
	goto J
au:
	if base.F64_ge(v, float64(0)) == 0 {
		goto aV
	}
	if base.F64_lt(v, float64(4.294967296e+09)) != 0 {
		goto o
	}
aV:
	dy = Fn9997(m, v)
	a = m.M
	K = dy
	goto J
av:
	a2 = 9221120237041090560
	goto aw
}
func Fn7627(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aP, b, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, a5, a6, h, y, a7, a8, a9, ba, bb, bc, bd, z, be, bf, bg int32
	var bh, A, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM int32
	var c, bN, bO, bP, bQ, B, C, D, bR, bS, bT, bU, i, bV, bW, bX int64
	var bY, bZ, j, b0, b1, b2, b3, b4, k, b5, b6, b7, E, F, b8, b9 int64
	var ca, cb, G, H, I, J, K, d, cc, cd, ce, L, cf, cg, ch, ci int64
	var N, cj, ck, cl, cm, l, cn, co, cp, cq, cr, e, cs, ct, cu, n int64
	var cv, cw, cx, cy, f, cz, cA, cB, o, cC, cD, O, P, cE, cF, cG int64
	var cH, p, cI, cJ, cK, cL, cM, q, cN, Q, R, cO, cP, cQ, cR, r int64
	var s, S, T, U, cS, cT, cU, cV, cW, V, W, cX, cY, X, Y, cZ int64
	var c0, c1, c2, t, u, Z, aa, ab, c3, c4, c5, c6, c7, ac, ad, c8 int64
	var c9, g, ae, af, ag, da, db, dc, dd, ah, ai, aj, ak, de, df, dg int64
	var dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw int64
	var al, am, v, dx, dy, dz, an, ao, dA, dB, ap, aq, dC, dD int64
	var dE, ar, as, at, au, av, aw, ax, ay, az, dF, aA, aB, aC, aD, aE float64
	var aF, dG, aG, w, aH, dH, aI, x, aJ, aK, aL, dI, dJ, dK, dL, dM float64
	var dN, aM, aN, aO float64
	aP = m.G0
	b = aP - 3616
	m.G0 = b
	if 33030144 <= uint32(b+1552) {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(aQ-(b+1552)) < 131073 {
		goto m
	}
	Fn8678(m, b+1552)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
m:
	c = 0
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
	bN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bO
	Fn10157(m, b+1536, b+1136, 135176, 3834096)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+1544))
	if aT != 72 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = 1
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	dE = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+base.I32_trunc_sat_f64_u(dE))))
	ar = base.F64_convert_i32_u(aV)
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = ar
	at = ar
x:
	if base.F64_ne(at, float64(1)) != 0 {
		goto g
	}
y:
	bT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bU
	Fn10157(m, b+3600, b+1072, 127936, 3834168)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = i
	bV = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = bV
	if 1 < uint64(i+-1) {
		goto z
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	av = float64(0)
	if base.F64_gt(au, av)|base.F64_lt(au, av) != 1 {
		goto h
	}
d:
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a4 == 0 {
		goto A
	}
	E = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = E
	F = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = E
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = b9
	Fn10004(m, l0, b+976, b+960)
	a = m.M
b:
	m.G0 = b + 3616
	return
a:
	return
g:
	aX = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aX == 0 {
		goto B
	}
	C = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = C
	D = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = C
	bR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bS
	Fn10004(m, l0, b+1104, b+1088)
	a = m.M
	goto b
C:
	if base.I32_wrap_i64(B) != 1 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(as) == 1 {
		goto y
	}
	goto g
w:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bQ
	Fn9872(m, b+1520, b+1120)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	B = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	if B != 1 {
		goto C
	}
	at = as
	goto x
B:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
i:
	ca = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cb
	Fn10157(m, b+3600, b+944, 135176, 3834384)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = H
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = I
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = G
	Fn9878(m, b+1504, b+928, b+912)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(l1)
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	y = h + l1
	K = int64(*(*uint8)(unsafe.Add(a, uint32(y)+144)))
	dF = *(*float64)(unsafe.Add(a, uint32(y)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = dF
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = d
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ce
	Fn9870(m, b+1328, b+896, b+880, b+864)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	if 1 < uint64(L+-1) {
		goto D
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	aB = float64(0)
	if base.F64_gt(aA, aB)|base.F64_lt(aA, aB) == 1 {
		goto n
	}
c:
	bl = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bl == 0 {
		goto E
	}
	O = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = O
	P = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	cE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cF
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto b
h:
	bY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bZ
	Fn10157(m, b+3600, b+1040, 127960, 3834240)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = j
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = b0
	if 1 < uint64(j+-1) {
		goto F
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	ax = float64(0)
	if base.F64_gt(aw, ax)|base.F64_lt(aw, ax) != 1 {
		goto j
	}
	goto d
z:
	if i == 0 {
		goto h
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bX
	aZ = Fn10003(m, b+1056)
	a = m.M
	if aZ != 0 {
		goto d
	}
	goto h
j:
	b3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = b4
	Fn10157(m, b+3600, b+1008, 135528, 3834312)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = k
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = b5
	if 1 < uint64(k+-1) {
		goto G
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	az = float64(0)
	if base.F64_gt(ay, az)|base.F64_lt(ay, az) == 1 {
		goto d
	}
	goto i
F:
	if j == 0 {
		goto j
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = b2
	a1 = Fn10003(m, b+1024)
	a = m.M
	if a1 != 0 {
		goto d
	}
	goto j
G:
	if k == 0 {
		goto i
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = b7
	a3 = Fn10003(m, b+992)
	a = m.M
	if a3 == 0 {
		goto i
	}
	goto d
A:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
e:
	cG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cH
	Fn10155(m, b+3600, b+672, 443848, 3834744, 1)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = p
	cI = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = cI
	if 1 < uint64(p+-1) {
		goto H
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	aL = float64(0)
	if base.F64_gt(aK, aL)|base.F64_lt(aK, aL) == 1 {
		goto o
	}
p:
	dv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dw
	Fn10155(m, b+3600, b+128, 444352, 3835680, 1)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = al
	Fn10157(m, b+3600, b+112, 444824, 3835752)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = v
	dx = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dx
	if 1 < uint64(v+-1) {
		goto I
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	aO = float64(0)
	if base.F64_gt(aN, aO)|base.F64_lt(aN, aO) == 1 {
		goto q
	}
r:
	bM = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bM == 0 {
		goto J
	}
	ap = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ap
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ap
	dC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dD
	Fn10004(m, l0, b+48, b+32)
	a = m.M
	goto b
n:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ci
	Fn10157(m, b+1488, b+832, 127912, 3834456)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	if 1 < uint64(N+-1) {
		goto K
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) != 1 {
		goto k
	}
	goto c
D:
	if L == 0 {
		goto c
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cg
	a8 = Fn10003(m, b+848)
	a = m.M
	if a8 == 0 {
		goto c
	}
	goto n
k:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cm
	Fn10157(m, b+3600, b+800, 128088, 3834528)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = l
	cn = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = cn
	if 1 < uint64(l+-1) {
		goto L
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	aF = float64(0)
	if base.F64_gt(aE, aF)|base.F64_lt(aE, aF) != 1 {
		goto l
	}
	goto c
K:
	if N == 0 {
		goto k
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ck
	ba = Fn10003(m, b+816)
	a = m.M
	if ba != 0 {
		goto c
	}
	goto k
l:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cr
	Fn10157(m, b+3600, b+768, 127208, 3834600)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = e
	cs = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = cs
	if e == 0 {
		goto f
	}
	dG = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	z = base.I32_trunc_sat_f64_u(dG)
	if e != 7 {
		goto M
	}
	if z == 0 {
		goto f
	}
M:
	if base.I32_wrap_i64(e) != 72 {
		goto N
	}
	be = *(*int32)(unsafe.Add(a, uint32(h+z)))
	w = base.F64_convert_i32_u(be)
O:
	aH = float64(0)
	if base.F64_gt(w, aH)|base.F64_lt(w, aH) != 1 {
		goto f
	}
	goto c
L:
	if l == 0 {
		goto l
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cp
	bc = Fn10003(m, b+784)
	a = m.M
	if bc != 0 {
		goto c
	}
	goto l
f:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cy
	Fn10157(m, b+3600, b+720, 127232, 3834672)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = f
	cz = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = cz
	if f == 0 {
		goto e
	}
	dH = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	A = base.I32_trunc_sat_f64_u(dH)
	if f != 7 {
		goto P
	}
	if A == 0 {
		goto e
	}
P:
	if base.I32_wrap_i64(f) != 72 {
		goto Q
	}
	bi = *(*int32)(unsafe.Add(a, uint32(h+A)))
	x = base.F64_convert_i32_u(bi)
R:
	aJ = float64(0)
	if base.F64_gt(x, aJ)|base.F64_lt(x, aJ) == 1 {
		goto c
	}
	goto e
S:
	if n == 0 {
		goto f
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cw
	bg = Fn10003(m, b+736)
	a = m.M
	if bg != 0 {
		goto c
	}
	goto f
N:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cu
	Fn9872(m, b+3600, b+752)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	aG = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	n = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = aG
	if 1 < uint64(n+-1) {
		goto S
	}
	w = aG
	goto O
T:
	if o == 0 {
		goto e
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cD
	bk = Fn10003(m, b+688)
	a = m.M
	if bk == 0 {
		goto e
	}
	goto c
Q:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cB
	Fn9872(m, b+3600, b+704)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	o = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = aI
	if 1 < uint64(o+-1) {
		goto T
	}
	x = aI
	goto R
E:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
o:
	cL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cM
	Fn10157(m, b+3600, b+640, 128032, 3834816)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = q
	cN = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = cN
	if q == 0 {
		goto U
	}
	if q != 7 {
		goto s
	}
	dI = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	if base.I32_trunc_sat_f64_u(dI) != 0 {
		goto s
	}
U:
	bp = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bp == 0 {
		goto V
	}
	Q = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = Q
	R = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Q
	cO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cP
	Fn10004(m, l0, b+160, b+144)
	a = m.M
	goto b
H:
	if p == 0 {
		goto p
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cK
	bn = Fn10003(m, b+656)
	a = m.M
	if bn == 0 {
		goto p
	}
	goto o
s:
	cQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cR
	Fn10155(m, b+3600, b+624, 443848, 3834888, 1)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = r
	Fn10157(m, b+3600, b+608, 443864, 3834960)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = dJ
	S = 4687710100662517760
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = S
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = U
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cV
	Fn9876(m, b+1264, b+592, b+576, b+560, b+544)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	V = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = V
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = V
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cY
	bt = Fn10154(m, b+528, b+512)
	a = m.M
	if bt != 0 {
		goto W
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bu == 0 {
		goto X
	}
	X = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = X
	Y = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = X
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c0
	Fn10004(m, l0, b+192, b+176)
	a = m.M
	goto b
V:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
W:
	c1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c2
	Fn10155(m, b+3600, b+496, 443848, 3835032, 1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = t
	Fn10157(m, b+3600, b+480, 443864, 3835104)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	dK = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = dK
	Z = 4687716697732284416
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = Z
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ab
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	c7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c6
	Fn9876(m, b+1456, b+464, b+448, b+432, b+416)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	if ac == 0 {
		goto Y
	}
	if ac != 7 {
		goto t
	}
	dL = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	if base.I32_trunc_sat_f64_u(dL) != 0 {
		goto t
	}
Y:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ad
u:
	bz = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bz == 0 {
		goto Z
	}
	af = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = af
	ag = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = af
	da = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = db
	Fn10004(m, l0, b+224, b+208)
	a = m.M
	goto b
X:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
v:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dd
	Fn10157(m, b+3600, b+384, 128032, 3835248)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ah
	Fn10157(m, b+3600, b+368, 128016, 3835320)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aj
	Fn10157(m, b+3600, b+352, 222232, 3835392)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = de
	dN = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = dN
	df = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dg
	Fn10157(m, b+1440, b+336, 128032, 3835464)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = di
	Fn10157(m, b+1424, b+320, 128016, 3835536)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dk
	Fn10157(m, b+1408, b+304, 222232, 3835608)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = do
	bG = Fn10154(m, b+288, b+272)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 2
	if bG != 0 {
		goto aa
	}
	aM = float64(1)
ab:
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = aM
	bH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bH == 0 {
		goto ac
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ds
	Fn10004(m, l0, b+256, b+240)
	a = m.M
	goto b
t:
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c9
	Fn10157(m, b+3600, b+400, 128032, 3835176)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = g
	ae = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ae
	if g == 0 {
		goto u
	}
	if g != 7 {
		goto v
	}
	dM = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	if base.I32_trunc_sat_f64_u(dM) != 0 {
		goto v
	}
	goto u
Z:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
aa:
	aM = float64(0)
	goto ab
ac:
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(l0))) = du
	goto b
q:
	bL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bL == 0 {
		goto ad
	}
	an = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = an
	ao = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = an
	dA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dB
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto b
I:
	if v == 0 {
		goto r
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dz
	bK = Fn10003(m, b+96)
	a = m.M
	if bK == 0 {
		goto r
	}
	goto q
ad:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
J:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
}
func Fn7676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aX, b, aY, aZ, g, o, f, L, c, a0, N, O, P, a1, a2, a3 int32
	var a4, a5, a6, Q, R, a7, a8, S, B, T, e, U, a9, ba, V, bb int32
	var bc, C, bd, be, bf, W, bg, h, D, bh, bi, bj, bk, bl, bm, bn int32
	var bo, bp, bq, br, bs, s, t, X, bt, bu, bv, bw, bx, by, bz, bA int32
	var u, v, Y, Z, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, w, x, aa, bU, ab, bV, bW, bX, bY int32
	var y, p, ac, bZ, b0, b1, ad, b2, b3, b4 int32
	var d, q, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, ae, cf, cg, E int64
	var af, F, ag, ch, ci, ah, ai, cj, aj, ck, cl, cm, cn, l, co, G int64
	var ak, cp, cq, H, cr, cs, I, n, al, am, ct, cu, r, an, cv, cw int64
	var ao, cx, cy, cz, ap, cA, cB, cC, cD, cE, cF, cG, cH, cI, i, aq int64
	var cJ, cK, cL, ar, cM, cN, cO, as, cP, cQ, cR, cS, cT, at, cU, cV int64
	var cW, cX, cY, cZ, c0, c1, c2, c3, au, c4, c5, c6, c7, c8, c9, da int64
	var db, dc, dd, de, df, dg, dh, av, di, dj, dk, aw, dl, dm, dn, do int64
	var dp, j, dq, dr, ds, dt, du, dv, dw, dx, k, ax, dy, dz, dA, dB int64
	var dC, ay, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, az, dO, aA int64
	var aB, aC, aD, dP, dQ, aE, aF, z, aG, dR, dS, dT, dU, aH, aI, aJ int64
	var aK, aL, dV, dW, aM, aN, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6 int64
	var d7, d8, d9, aO, ea, eb, ec, ed, aP, ee, J, K, ef, aQ, aR, A float64
	var aS, eg, aT, eh, ei, ej, ek, el, aU, em, aV, en, aW, eo, ep, eq float64
	var er, es float64
	aX = m.G0
	b = aX - 3648
	m.G0 = b
	if 33030144 <= uint32(b+1584) {
		goto k
	}
	aY = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(aY-(b+1584)) < 131073 {
		goto k
	}
	Fn8678(m, b+1584)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
k:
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
	g = Fn10114(m, l1, 6)
	a = m.M
	o = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	L = Fn10106(m, o, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+L))) = o
	c = f + g
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = base.F64_convert_i32_u(L)
	a0 = 72
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(a0)
	Fn10056(m, g)
	a = m.M
	N = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(N)
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = d
	Fn10056(m, g)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = d
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(N)
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = d
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	Fn10056(m, g)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	q = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if q == d {
		goto l
	}
	if q != 7 {
		goto u
	}
	d7 = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(d7) == 0 {
		goto l
	}
u:
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 2
	O = base.I32_wrap_i64(q)
	P = base.B2i32(2 < uint32(O&-5)) & base.B2i32(O&-129 != 67)
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_u(P)
	if P == 0 {
		F = q
		goto m
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = b6
	Fn8719(m, b+3632, b+1088)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	d8 = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	if base.F64_ne(d8, float64(0)) != 0 {
		F = q
		goto m
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = b8
	Fn10157(m, b+1568, b+1072, 444040, 4491600)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(l6))) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cc
	Fn10157(m, b+3632, b+1056, 571280, 4491672)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ce
	d9 = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = d9
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(ae)
	if uint32(base.I32_wrap_i64(ae)) < 3 {
		goto v
	}
	Fn10056(m, g)
	a = m.M
v:
	cf = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cg
	Fn10157(m, b+3632, b+1040, 571296, 4491744)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = E
	af = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = af
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l5))) = af
	F = E & 4294967295
m:
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 2
	ag = F & 4294967295
	if ag == 6 {
		goto w
	}
	aO = float64(0)
x:
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = aO
	if ag != 6 {
		goto n
	}
	a5 = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(a5)
	ea = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = ea
	Fn10056(m, g)
	a = m.M
e:
	bF = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if bF != 33 {
		goto y
	}
	bG = *(*int32)(unsafe.Add(a, _consts[26]))
	if bG != 0 {
		aV = float64(87816)
		goto z
	}
	bH = Fn9361(m)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aV = base.F64_convert_i32_u(bH)
z:
	av = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = av
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = aV
	di = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = av
	Fn9164(m, b+3632, b+896, b+880)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	en = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	if base.F64_ne(en, float64(0)) != 0 {
		goto o
	}
	bK = *(*int32)(unsafe.Add(a, _consts[27]))
	if bK != 0 {
		aW = float64(87880)
		goto A
	}
	bL = Fn9376(m)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aW = base.F64_convert_i32_u(bL)
A:
	aw = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aw
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = aW
	dl = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aw
	Fn9164(m, b+3632, b+864, b+848)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
B:
	ep = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	if base.F64_eq(ep, float64(0)) != 0 {
		goto p
	}
	bT = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	w = Fn10049(m, bT, 72)
	a = m.M
	x = f + w
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = w + 16
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = aa
	dw = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dx
	Fn10109(m, w, aa, b+832)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x))) = 1
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(w)
	ax = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = k
	dy = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	dz = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ax
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dy
	Fn9185(m, b+3632, b+816, b+800, b+784, b+768)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(l6))) = dC
p:
	ab = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if ab != 1 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = 0
	ay = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = ay
	dD = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if dD != ay {
		goto D
	}
	eq = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.F64_gt(eq, float64(0)) != 0 {
		goto q
	}
c:
	ad = b + 3632
	Fn9120(m, ad, 2)
	a = m.M
	aI = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = aJ
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = aK
	aL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aI
	dV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dW
	Fn9432(m, ad, b+528, b+512, b+496)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aM
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aN
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dY
	Fn7677(m, b+3632, g, b+480, b+464)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = d0
	b4 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if b4 == 0 {
		goto E
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d4
	Fn10004(m, l0, b+448, b+432)
	a = m.M
F:
	m.G0 = b + 3648
	return
a:
	return
n:
	ch = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ci
	Fn8719(m, b+3632, b+1024)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	eb = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	if base.F64_eq(eb, float64(0)) != 0 {
		goto e
	}
	Q = 0
	R = Fn10106(m, Q, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+R))) = Q
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = base.F64_convert_i32_u(R)
	a7 = 72
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(a7)
	Fn10056(m, g)
	a = m.M
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ai
	cj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cj
	aj = ai & 4294967295
	if aj == 72 {
		goto G
	}
	ck = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cl
	Fn9115(m, b+1536, b+1008)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cn
	Fn10116(m, b+992)
	a = m.M
G:
	ec = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	S = base.I32_trunc_sat_f64_u(ec)
	B = f + S
	T = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	e = 0
b:
	if aj != 72 {
		goto H
	}
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if U <= e {
		goto f
	}
	if uint32(U) <= uint32(e) {
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(a9) <= uint32(e) {
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(B)+4))
	l = *(*int64)(unsafe.Add(a, uint32(f+ba+e<<3)))
	if l == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(l) {
		goto I
	}
	H = 1
	J = base.F64_reinterpret_i64(l)
r:
	h = e + 1
	r = H
	A = J
g:
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = A
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = r
	D = base.I32_wrap_i64(r)
	if D&-129 != 67 {
		goto J
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = cw
s:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+1512))
	if bu != 0 {
		goto K
	}
	ej = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	if base.I32_trunc_sat_f64_u(ej) == 0 {
		e = h
		goto b
	}
K:
	ek = *(*float64)(unsafe.Add(a, uint32(c)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = ek
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ar
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cO
	Fn9879(m, b+1328, b+224, b+208)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = 0
	as = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = as
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	if cP != as {
		goto L
	}
	el = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	if base.F64_lt(el, float64(0)) == 0 {
		e = h
		goto b
	}
M:
	at = int64(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = at
	aU = *(*float64)(unsafe.Add(a, uint32(c)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = aU
	if at != 72 {
		goto N
	}
	by = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(aU))+12))
	if by == 0 {
		goto O
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cV
	Fn10157(m, b+1472, b+96, 111680, 4491816)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c1
	Fn9870(m, b+3632, b+80, b+64, b+48)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	e = h
	goto b
l:
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = 0
	goto n
w:
	aO = float64(1)
	goto x
f:
	df = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	if df != 0 {
		goto P
	}
	em = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	if base.I32_trunc_sat_f64_u(em) == 0 {
		goto e
	}
P:
	Fn10117(m)
	a = m.M
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dh
	Fn9116(m, b+3632, b+944)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto e
H:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cs
	Fn9207(m, b+3632, b+976)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	K = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	ef = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	C = f + base.I32_trunc_sat_f64_u(ef)
	bd = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(bd) < 3 {
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(be) <= 2 {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(C)+4))
	n = *(*int64)(unsafe.Add(a, uint32(f+bf)+16))
	if n == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(n) {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = n
i:
	am = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	if 1 < uint64(am+-1) {
		goto R
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	aR = float64(0)
	if base.F64_gt(aQ, aR)|base.F64_lt(aQ, aR) != 1 {
		h = e
		r = I
		A = K
		goto g
	}
	goto f
d:
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(S)
	ak = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ak
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cp
	Fn9424(m, b+3632, b+416, e)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	ee = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	H = cq
	J = ee
	goto r
I:
	if l&4398046511104 == 0 {
		goto S
	}
	V = b + 3632
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(V))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
	co = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	ed = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	G = co
	aP = ed
T:
	if base.I32_wrap_i64(G) != 0 {
		H = G
		J = aP
		goto r
	}
	goto d
S:
	G = int64(uint64(l)>>43) & 255
	aP = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto T
h:
	al = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = al
	goto i
Q:
	if n&4398046511104 != 0 {
		W = b + 1424
		*(*int64)(unsafe.Add(a, uint32(W)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(W))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto i
R:
	if am == 0 {
		h = e
		r = I
		A = K
		goto g
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cu
	bg = Fn10003(m, b+960)
	a = m.M
	if bg != 0 {
		goto f
	}
	h = e
	r = I
	A = K
	goto g
J:
	if D == 1 {
		goto j
	}
	if D != 33 {
		goto U
	}
	bh = *(*int32)(unsafe.Add(a, _consts[27]))
	if bh != 0 {
		aS = float64(87880)
		goto V
	}
	bi = Fn9376(m)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	aS = base.F64_convert_i32_u(bi)
V:
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = aS
	ao = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ao
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ao
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cz
	Fn9164(m, b+3632, b+368, b+352)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	eg = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	if base.F64_ne(eg, float64(0)) != 0 {
		goto j
	}
	bl = *(*int32)(unsafe.Add(a, _consts[26]))
	if bl != 0 {
		aT = float64(87816)
		goto W
	}
	bm = Fn9361(m)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	aT = base.F64_convert_i32_u(bm)
W:
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = aT
	ap = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ap
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ap
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cC
	Fn9164(m, b+3632, b+336, b+320)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
X:
	ei = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	if base.F64_eq(ei, float64(0)) != 0 {
		goto s
	}
j:
	s = Fn10049(m, T, 72)
	a = m.M
	t = f + s
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = s + 16
	X = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = X
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cI
	Fn10109(m, s, X, b+304)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(s)
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = i
	aq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cL
	Fn9185(m, b+1504, b+288, b+272, b+256, b+240)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto s
U:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cE
	bp = *(*int32)(unsafe.Add(a, _consts[28]))
	Fn9034(m, b+3632, b+400, 36, bp)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	eh = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	if base.F64_ne(eh, float64(0)) != 0 {
		goto j
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cG
	br = *(*int32)(unsafe.Add(a, _consts[29]))
	Fn9034(m, b+3632, b+384, 35, br)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto X
L:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cT
	bw = Fn10149(m, b+192, b+176)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw != -1 {
		e = h
		goto b
	}
	goto M
N:
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c8
	Fn10157(m, b+1456, b+160, 111680, 6255888)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = de
	Fn9870(m, b+3632, b+144, b+128, b+112)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	e = h
	goto b
O:
	u = Fn10049(m, T, 72)
	a = m.M
	v = f + u
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 2
	Y = 16
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = u + Y
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = Z
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c3
	Fn10109(m, u, Z, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = base.F64_convert_i32_u(u)
	au = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = au
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b))) = c6
	Fn9301(m, b+3632, b+Y, b)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	e = h
	goto b
Y:
	du = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dv
	bR = *(*int32)(unsafe.Add(a, _consts[28]))
	Fn9034(m, b+3632, b+912, 36, bR)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto B
o:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = j
	dq = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dr
	Fn9068(m, b+3632, b+752, b+736, b+720)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(l6))) = dt
	goto p
y:
	do = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dp
	bO = *(*int32)(unsafe.Add(a, _consts[29]))
	Fn9034(m, b+3632, b+928, 35, bO)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	eo = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	if base.F64_eq(eo, float64(0)) != 0 {
		goto Y
	}
	goto o
t:
	Fn10056(m, g)
	a = m.M
	goto c
C:
	if ab&-129 != 67 {
		goto c
	}
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aF
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = z
	aG = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = z
	dR = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = z
	Fn9938(m, b+3632, b+704, b+688, b+672)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = dU
	es = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = es
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(aH)
	if uint32(base.I32_wrap_i64(aH)) < 3 {
		goto c
	}
	goto t
q:
	dI = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dJ
	Fn9075(m, b+3632, b+624)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = dL
	bY = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	y = Fn10049(m, bY, 72)
	a = m.M
	p = f + y
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = y + 16
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dN
	Fn10109(m, y, ac, b+608)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(y)
	az = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = az
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dO
	Fn8762(m, l6, b+592)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aA
	aB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aB
	aC = 4693154744804311040
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = aC
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aA
	dP = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dQ
	Fn9530(m, b+1552, b+576, b+560, b+544)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	er = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = er
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(aE)
	if 2 < uint32(base.I32_wrap_i64(aE)) {
		goto t
	}
	goto c
D:
	dE = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dH
	bV = Fn10149(m, b+656, b+640)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV != 1 {
		goto c
	}
	goto q
E:
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d6
	goto F
}
func Fn8772(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, bR, fr, fs, ft, fu, fv, fw, fx, bS, e, bT, fy, fz, fA, fB int64
	var bU, bV, fC, fD, bW, fE, fF, fG, fH, bX, fI, fJ, bY, H, bZ, fK int64
	var fL, b0, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, b1, fX, fY int64
	var b2, b3, fZ, b4, b5, aM, f0, f1, f2, f3, b6, b7, b8, b9, ca, f4 int64
	var f5, f6, f7, cb, cc, f8, f9, cd, ga, gb, ce, gc, gd, ge, gf, I int64
	var cf, gg, gh, gi, gj, gk, gl, gm, cg, ch, gn, gp, gq, gr, J, ci int64
	var gs, gt, gu, gv, gw, aN, gx, gy, gz, gA, gB, cj, gC, gD, gE, gF int64
	var gG, gH, ck, gI, gJ, aO, gK, gL int64
	var gM, b, aP, gN, cl, gO, aQ, cm, gP, c, i, o, k, gQ, aR, K int32
	var cn, co, cp, cq, ac, cr, gR, gS, cs, ct, L, aS, gT, cu, gU, cv int32
	var cw, gV, cx, ad, gW, aT, aU, ae, cy, cz, gX, af, aV, ag, gY, cA int32
	var N, cB, cC, gZ, cD, cE, g0, cF, aW, g1, g2, cG, aX, cH, cI, O int32
	var cJ, g3, g4, aY, aZ, a0, g5, cK, g6, s, g7, cL, g8, g9, ha, ah int32
	var a1, hb, hc, cM, cN, cO, cP, cQ, t, hd, a2, a3, he, cR, u, a4 int32
	var cS, cT, ai, aj, a5, hf, cU, ak, a6, v, hg, hh, hi, hj, hk, P int32
	var cV, al, a7, hl, cW, cX, cY, cZ, hm, a8, c0, c1, c2, c3, c4, c5 int32
	var c6, hn, c7, c8, c9, a9, ho, am, da, hp, db, dc, hq, dd, de, ba int32
	var an, l, ao, hr, df, hs, dg, ht, dh, di, hu, hv, w, Q, hw, hx int32
	var hy, bb, hz, ap, bc, x, hA, hB, hC, hD, hE, aq, hF, hG, hH, hI int32
	var hJ, hK, dj, dk, dl, dm, dn, R, hL, do, dp, dq, dr, bd, hM, hN int32
	var hO, hP, hQ, hR, ds, dt, du, dv, hS, be, j, dw, bf, hT, bg, hU int32
	var ar, dx, as, dy, hV, dz, dA, bh, at, hW, hX, hY, au, hZ, bi, dB int32
	var h0, h1, h2, h3, dC, dD, h4, dE, dF, h5, h6, h7, dG, h8, h9, ia int32
	var dH, dI, ib, ic, id, ie, dJ, dK, ig, ih, ii, ij, p, dL, dM, S int32
	var d, av, ik, bj, T, dN, aw, dO, il, im, dP, dQ, U, bk, in, dR int32
	var io, dS, dT, ip, dU, ax, iq, bl, bm, ay, dV, dW, ir, az, bn, aA int32
	var is, dX, V, dY, dZ, it, d0, d1, iu, d2, bo, iv, iw, d3, bp, d4 int32
	var d5, W, d6, ix, iy, bq, br, bs, iz, d7, iA, y, iB, d8, iC, iD int32
	var iE, aB, bt, iF, iG, d9, ea, eb, ec, ed, z, iH, bu, bv, iI, ee int32
	var A, bw, ef, eg, aC, aD, bx, iJ, eh, aE, by, B, iK, iL, iM, iN int32
	var iO, X, ei, aF, bz, iP, ej, ek, el, em, iQ, bA, en, eo, ep, eq int32
	var er, es, et, iR, eu, ev, ew, bB, iS, aG, ex, iT, ey, ez, iU, eA int32
	var eB, bC, C, q, eC, bD, bE, iV, iW, iX, iY, iZ, i0, eD, eE, eF int32
	var i1, i2, f, i3, eG, i4, eH, eI, i5, i6, bF, n, aH, i7, i8, i9 int32
	var eJ, eK, eL, ja, eM, eN, eO, jb, eP, jc, eQ, eR, eS, eT, jd, eU int32
	var eV, eW, eX, eY, eZ, Y, bG, e0, e1, e2, aI, e3, bH, bI, je, jf int32
	var jg, jh, ji, jj, e4, e5, e6, jk, jl, g, jm, e7, jn, e8, e9, jo int32
	var fa, jp, jq, jr, fb, js, jt, ju, fc, jv, jw, D, Z, jx, jy, jz int32
	var bJ, jA, aJ, bK, E, jB, jC, jD, jE, jF, aK, jG, jH, jI, jJ, jK int32
	var jL, fd, fe, ff, fg, fh, aL, bL, fi, fj, fk, bM, jM int32
	var bN, fl, fm, h, jN, aa, F, fn, jO, jP, jQ, jR, bO, bP, bQ, jS float64
	var ab, G, fo, jT, jU, fp, jV, fq, jW float64
	_, _, _, _, _, _, _ = hx, hF, hI, jt, jy, jG, jJ
	r = 0
	gM = m.G0
	b = gM - 672
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = r
	bN = *(*float64)(unsafe.Add(a, uint32(l1)))
	bR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aP = base.I32_wrap_i64(bR)
	if aP != 6 {
		goto L
	}
	fr = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fs
	Fn9295(m, b+656, b+528)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto b
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)+664))
	fl = *(*float64)(unsafe.Add(a, uint32(b)+656))
	bS = ft
	fm = fl
	aQ = base.I32_trunc_sat_f64_u(fl)
	cm = 65536
M:
	gP = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	i = c + aQ
	o = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	k = cm | o
	e = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	h = *(*float64)(unsafe.Add(a, uint32(l2)))
	if aQ == gP {
		goto d
	}
	if o != 0 {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bS
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = fm
	gQ = *(*int32)(unsafe.Add(a, uint32(i)))
	aR = gQ * 20
	K = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cn = aR + K
	if base.I32_wrap_i64(e) != 5 {
		goto O
	}
	if aR < 1 {
		goto d
	}
	co = base.I32_trunc_sat_f64_u(h)
	cp = 2147483647
	if uint32(co) < uint32(cp) {
		goto P
	}
	cq = cp
Q:
	ac = K
R:
	cr = c + ac
	gR = *(*int32)(unsafe.Add(a, uint32(cr+4)))
	if gR != cq {
		goto S
	}
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(cr+18))))
	if gS&255 == 5 {
		s = ac
		goto e
	}
S:
	cs = ac + 20
	if cn <= cs {
		goto d
	}
	ac = cs
	goto R
a:
	m.G0 = b + 672
	return
L:
	cl = base.I32_trunc_sat_f64_u(bN)
	if cl == 0 {
		goto T
	}
	if aP == 7 {
		bS = bR
		fm = bN
		aQ = cl
		cm = 0
		goto M
	}
T:
	fu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fx
	Fn9303(m, l0, b+560, b+544, l3)
	a = m.M
	gO = m.ExcPending
	if gO == 0 {
		goto a
	}
b:
	return
f:
	b1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = b1
	if aP != 6 {
		goto U
	}
	fX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fY
	Fn8752(m, b+656, b+352)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto b
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if base.I32_wrap_i64(b2) == 0 {
		goto V
	}
	jQ = *(*float64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = b2
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = jQ
W:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b3
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fZ
	jR = *(*float64)(unsafe.Add(a, uint32(b)+608))
	bP = jR
	aM = b3
X:
	if base.I32_wrap_i64(aM) != 7 {
		goto o
	}
	if base.I32_trunc_sat_f64_u(bP) != 0 {
		goto Y
	}
o:
	f0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f3
	Fn9303(m, l0, b+48, b+32, l3)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto b
	}
	goto a
d:
	if o != 0 {
		goto f
	}
	fT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fW
	Fn9303(m, l0, b+16, b, l3)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto b
	}
	goto a
i:
	l = an + -1
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	if o == 0 {
		do = ao
		goto p
	}
	hr = *(*int32)(unsafe.Add(a, _consts[30]))
	if ao != 0 {
		goto Z
	}
	df = i + 12
aa:
	hs = *(*int32)(unsafe.Add(a, uint32(df)))
	if ao != 0 {
		goto ab
	}
	dg = 20
ac:
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(c+hs+l*dg+16))))
	if ht&1 != 0 {
		dh = -2
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c+l4+o<<2&28))) = l | o<<16
	dh = -3
ad:
	di = *(*int32)(unsafe.Add(a, _consts[31]))
	if di != 0 {
		dj = di
		goto q
	}
	hu = 0
	hv = m.G0
	w = hv - 32
	m.G0 = w
	Q = 81920
r:
	hw = *(*int32)(unsafe.Add(a, _consts[32]))
	if hw != 0 {
		goto ae
	}
	Fn10023(m)
	a = m.M
	goto r
af:
	an = a1 + 1
	goto i
s:
	if ba == 0 {
		goto d
	}
	an = ba
	goto i
t:
	if base.F64_lt(F, float64(0)) != 0 {
		goto ag
	}
	dd = 2147483647
ah:
	if base.F64_ne(F, F) != 0 {
		goto ai
	}
	de = dd
aj:
	ba = de
	goto s
N:
	if base.I32_wrap_i64(e) != 5 {
		goto ak
	}
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if cL == 0 {
		goto f
	}
	g8 = 0
	g9 = *(*int32)(unsafe.Add(a, _consts[30]))
	ha = *(*int32)(unsafe.Add(a, uint32(c+g9+o*24)+8))
	ah = ha + c + 17
	a1 = g8
al:
	hb = *(*int32)(unsafe.Add(a, uint32(ah+-5)))
	if hb != base.I32_trunc_sat_f64_u(h) {
		goto am
	}
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if hc&255 == 5 {
		goto af
	}
am:
	cM = a1 + 1
	if cL == cM {
		goto d
	}
	ah = ah + 12
	a1 = cM
	goto al
e:
	if s == 0 {
		goto d
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	F = base.F64_add(base.F64_div(base.F64_convert_i32_s(s-g7), float64(20)), float64(1))
	if base.F64_gt(F, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(F, float64(2.147483648e+09)) == 0 {
		goto t
	}
	ba = base.I32_trunc_sat_f64_s(F)
	goto s
O:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ct&8 != 0 {
		goto an
	}
	if aR < 1 {
		goto d
	}
	L = K
ao:
	aS = c + L
	gT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if gT != l3 {
		goto ap
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aS+4)))
	if cu == base.I32_trunc_sat_f64_u(h) {
		s = L
		goto e
	}
	bT = int64(*(*uint8)(unsafe.Add(a, uint32(aS+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_s(cu)
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bT
	fy = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fz
	gU = Fn10130(m, b+432, b+416)
	a = m.M
	if gU != 0 {
		s = L
		goto e
	}
ap:
	cv = L + 20
	if cn <= cv {
		goto d
	}
	L = cv
	goto ao
P:
	cq = co
	goto Q
an:
	if ct&32 == 0 {
		goto aq
	}
	fA = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fB
	cw = b + 656
	gV = 0
	cx = *(*int32)(unsafe.Add(a, _consts[0]))
	jN = *(*float64)(unsafe.Add(a, uint32(b+480)))
	ad = cx + base.I32_trunc_sat_f64_u(jN)
	gW = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	aT = cx + gW
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+19)))
	ae = aU & 31
	cy = *(*int32)(unsafe.Add(a, uint32(ad)))
	cz = int32(1) << (uint(aU) % 32)
	if cz < 16 {
		af = gV
		goto u
	}
	if 15 < uint32(ae) {
		goto ar
	}
	aa = base.F64_convert_i32_u(int32(5) << (uint(ae) % 32))
as:
	if base.F64_gt(aa, float64(-2.147483649e+09)) == 0 {
		goto v
	}
	if base.F64_lt(aa, float64(2.147483648e+09)) == 0 {
		goto v
	}
	af = base.I32_trunc_sat_f64_s(aa)
u:
	aV = int32(int64(aT) + int64(int32(20)<<(uint(aU)%32)))
	if af == 0 {
		goto at
	}
	base.MemoryFill(m, aV, int32(0), af)
at:
	if cy < 1 {
		goto au
	}
	ag = 0
av:
	gY = *(*int32)(unsafe.Add(a, uint32(aT+ag*20)))
	cA = gY
aw:
	N = cA & int32(int64(int32(2)<<(uint(ae)%32))+int64(int32(-1)))
	if cz < 32769 {
		goto ax
	}
	cB = 2
	cC = aV + int32(uint32(N)>>(uint(cB)%32))*20 + N<<(uint(cB)%32)&12
	gZ = *(*int32)(unsafe.Add(a, uint32(cC)))
	if gZ != 0 {
		goto w
	}
	cD = ag + 1
	*(*int32)(unsafe.Add(a, uint32(cC))) = cD
	aW = cD
ay:
	if aW != cy {
		ag = aW
		goto av
	}
au:
	bU = 0
	*(*int64)(unsafe.Add(a, uint32(cw))) = bU
	*(*int64)(unsafe.Add(a, uint32(cw)+8)) = bU
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+4)))
	g2 = g1 & 223
	*(*uint8)(unsafe.Add(a, uint32(ad)+4)) = uint8(g2)
aq:
	cG = c + K
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+19)))
	cH = int32(int64(cG) + int64(int32(20)<<(uint(aX)%32)))
	cI = l3
az:
	O = cI & int32(int64(int32(2)<<(uint(aX)%32))+int64(int32(-1)))
	if int32(1)<<(uint(aX)%32) < 32769 {
		goto aA
	}
	cJ = 2
	g3 = *(*int32)(unsafe.Add(a, uint32(cH+int32(uint32(O)>>(uint(cJ)%32))*20+O<<(uint(cJ)%32)&12)))
	aY = g3
aB:
	if aY == 0 {
		goto d
	}
	aZ = K + -20 + aY*20
	a0 = c + aZ
	g5 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if g5 != l3 {
		goto aC
	}
	cK = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if cK == base.I32_trunc_sat_f64_u(h) {
		s = aZ
		goto e
	}
	bV = int64(*(*uint8)(unsafe.Add(a, uint32(a0)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_s(cK)
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bV
	fC = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fD
	g6 = Fn10130(m, b+464, b+448)
	a = m.M
	if g6 != 0 {
		s = aZ
		goto e
	}
aC:
	cI = O + 1
	goto az
v:
	gX = Fn10005(m, aa)
	a = m.M
	af = gX
	goto u
ar:
	aa = base.F64_convert_i32_s(int32(10) << (uint(ae) % 32))
	goto as
aD:
	cF = ag + 1
	*(*uint16)(unsafe.Add(a, uint32(cE))) = uint16(cF)
	aW = cF
	goto ay
w:
	cA = N + 1
	goto aw
ax:
	cE = aV + N>>3*20 + N<<1&14
	g0 = int32(*(*uint16)(unsafe.Add(a, uint32(cE))))
	if g0 == 0 {
		goto aD
	}
	goto w
aA:
	g4 = int32(*(*uint16)(unsafe.Add(a, uint32(cH+O>>3*20+O<<1&14))))
	aY = g4
	goto aB
ak:
	if o == 1 {
		goto f
	}
	cN = *(*int32)(unsafe.Add(a, _consts[30]))
	cO = o * 24
	cP = cN + cO
	cQ = c + cP
	t = int32(*(*uint16)(unsafe.Add(a, uint32(cQ)+6)))
	if 11 < uint32(t) {
		goto aE
	}
	if t == 0 {
		goto f
	}
	hd = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	a2 = c + hd + 8
	a3 = 0
aF:
	he = *(*int32)(unsafe.Add(a, uint32(a2)))
	if he == l3 {
		goto aG
	}
	cR = a3 + 1
	if t == cR {
		goto d
	}
	a2 = a2 + 12
	a3 = cR
	goto aF
x:
	hp = *(*int32)(unsafe.Add(a, uint32(c+da+cO)+8))
	db = c + hp + am*12
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	if dc == base.I32_trunc_sat_f64_u(h) {
		an = am
		goto i
	}
	bW = int64(*(*uint8)(unsafe.Add(a, uint32(db+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_s(dc)
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bW
	fE = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fF
	hq = Fn10130(m, b+512, b+496)
	a = m.M
	if hq == 0 {
		goto d
	}
	an = am
	goto i
aG:
	am = a3 + 1
	da = cN
	goto x
aE:
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	a4 = u + cP
	cS = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	ai = 32
aH:
	aj = ai << 1
	if ai < t<<1 {
		ai = aj
		goto aH
	}
	a5 = ai + -1
	if cS != 0 {
		c0 = cS
		goto aI
	}
	if uint32(aj) < 8193 {
		goto aJ
	}
	hf = Fn10019(m, aj, 0)
	a = m.M
	P = hf
k:
	cV = 2147483647
	if uint32(P) < uint32(cV) {
		goto aK
	}
	al = cV
aL:
	if t < 1 {
		goto aM
	}
	a7 = 0
aN:
	hl = *(*int32)(unsafe.Add(a, uint32(u+cT+8+a7*12)))
	cW = hl
aO:
	cX = cW & a5
	cY = 1
	cZ = u + al + cX<<(uint(cY)%32)
	hm = int32(*(*uint16)(unsafe.Add(a, uint32(cZ))))
	if hm != 0 {
		cW = cX + cY
		goto aO
	}
	a8 = a7 + 1
	*(*uint16)(unsafe.Add(a, uint32(cZ))) = uint16(a8)
	if a8 < t {
		a7 = a8
		goto aN
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = al
	c0 = al
aI:
	c1 = u + c0
	c2 = l3 & a5
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(c1+c2<<1))))
	if c3 == 0 {
		goto y
	}
	c4 = c3
	c5 = c2
aP:
	c6 = c4 & 65535
	hn = *(*int32)(unsafe.Add(a, uint32(u+cT+-4+c6*12)))
	if hn == l3 {
		goto aQ
	}
	c7 = 1
	c8 = (c5 + c7) & a5
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(c1+c8<<(uint(c7)%32)))))
	if c9 == 0 {
		goto y
	}
	c4 = c9
	c5 = c8
	goto aP
z:
	if a9 == 0 {
		goto f
	}
	ho = *(*int32)(unsafe.Add(a, _consts[30]))
	am = a9
	da = ho
	goto x
aJ:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aj)>>3))+uint32(_consts[33]))))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(cU<<1)+uint32(_consts[34]))))
	a6 = cU * 12
	v = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[35])))
	hg = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[36])))
	if uint32(hg) <= uint32(v) {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[35]))) = v + ak
	hh = 0
	hi = *(*int32)(unsafe.Add(a, _consts[37]))
	hj = 254
	*(*uint8)(unsafe.Add(a, uint32(hi+int32(uint32(v)>>4)))) = uint8(hj)
	if ak == hh {
		P = v
		goto k
	}
	base.MemoryFill(m, u+v, int32(0), ak)
	P = v
	goto k
aR:
	hk = Fn10019(m, ak, 0)
	a = m.M
	P = hk
	goto k
aK:
	al = P
	goto aL
y:
	a9 = 0
	goto z
aQ:
	a9 = c6
	goto z
ag:
	dd = -2147483648
	goto ah
ai:
	de = 0
	goto aj
p:
	dp = do & 65535
	if dp != 0 {
		goto aS
	}
	dq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dr = l * 20
	bd = c + dq + dr
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(bd+16))))
	if hM&1 == 0 {
		goto aT
	}
	ds = dq
	dt = dr + 8
aU:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 6
	du = *(*int32)(unsafe.Add(a, uint32(c+dt+ds)))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(du)
	if du != 0 {
		goto aV
	}
	bY = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bY
	*(*int64)(unsafe.Add(a, uint32(l0))) = bY
	goto a
Z:
	df = c + hr + ao*24 + 8
	goto aa
ab:
	dg = 12
	goto ac
q:
	dk = 15
	dl = k<<(uint(dk)%32) ^ l3
	dm = (int32(uint32(dl)>>(uint(dk)%32)) ^ dl) * -2048144777
	dn = (int32(uint32(dm)>>13) ^ dm) * -1028477379
	R = c + dj + (int32(uint32(dn)>>16)^dn)&4095*20
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = base.I32_trunc_sat_f64_u(h)
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = dh
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(R))) = k
	hL = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	do = hL
	goto p
aW:
	*(*int32)(unsafe.Add(a, _consts[31])) = aq
	hJ = 0
	base.MemoryFill(m, c+aq, hJ, int32(81920))
	hK = *(*int32)(unsafe.Add(a, _consts[31]))
	dj = hK
	goto q
aX:
	hF = 0
	hG = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(w+16))) = hG
	*(*int32)(unsafe.Add(a, uint32(w))) = Q
	fJ = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = int64(uint64(fJ) >> 20)
	hH = *(*int32)(unsafe.Add(a, _consts[40]))
	hI = Fn9991(m, hH, 33555012, w)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.G0 = w + 32
	goto aW
aY:
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[35]))) = x + ap
	hB = *(*int32)(unsafe.Add(a, _consts[37]))
	hC = -2
	*(*uint8)(unsafe.Add(a, uint32(hB+int32(uint32(x)>>4)))) = uint8(hC)
	if ap == 0 {
		aq = x
		goto l
	}
	hD = 0
	hE = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, hE+x, hD, ap)
	aq = x
	goto l
ae:
	hx = 0
	fG = *(*int64)(unsafe.Add(a, _consts[41]))
	fH = *(*int64)(unsafe.Add(a, _consts[42]))
	bX = fG + fH
	fI = Fn10050(m)
	a = m.M
	if bX < fI {
		goto aZ
	}
	*(*int64)(unsafe.Add(a, _consts[41])) = 0
	Fn10051(m, bX)
	a = m.M
aZ:
	if !(uint32(Q) < 8193) {
		hy = Fn10052(m, Q, hu)
		a = m.M
		aq = hy
		goto l
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Q+7)>>3))+uint32(_consts[33]))))
	hz = Fn10048(m, bb)
	a = m.M
	if hz == 0 {
		goto aX
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(bb<<1)+uint32(_consts[34]))))
	bc = bb * 12
	x = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[35])))
	hA = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[36])))
	if uint32(hA) <= uint32(x) {
		Q = ap
		goto r
	}
	goto aY
aV:
	fP = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fS
	Fn9881(m, l0, b+400, b+384)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto b
	}
	goto a
a0:
	ia = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dH = c + ia
	dI = l << 3
	fO = int64(*(*uint8)(unsafe.Add(a, uint32(dH+l+dI&-64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fO
	jP = *(*float64)(unsafe.Add(a, uint32(dH+dI+l&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = jP
	goto a
aT:
	fn = *(*float64)(unsafe.Add(a, uint32(bd)+8))
	H = int64(*(*uint8)(unsafe.Add(a, uint32(bd)+17)))
	if H != 58 {
		goto a1
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = H
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bZ
	dv = b + 656
	hS = m.G0
	be = hS - 16
	m.G0 = be
	jO = *(*float64)(unsafe.Add(a, uint32(b+368)))
	j = base.I32_trunc_sat_f64_u(jO)
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = j
	dw = *(*int32)(unsafe.Add(a, _consts[0]))
	bf = dw + j
	hT = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(dw+hT)+8))
	hU = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	if hU != 0 {
		goto g
	}
	if bg != 0 {
		goto a2
	}
	ar = 195
a3:
	dx = *(*int32)(unsafe.Add(a, uint32(bf)))
	as = dx << (uint(bg) % 32)
	dy = int32(int64(as) + int64(int32(4)))
	if uint32(dy) < 8193 {
		goto a4
	}
	hV = Fn10019(m, dy, ar)
	a = m.M
	au = hV
A:
	hZ = 0
	bi = *(*int32)(unsafe.Add(a, _consts[0]))
	dB = bi + au
	*(*int32)(unsafe.Add(a, uint32(dB))) = dx
	if as == hZ {
		goto a5
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(bi+j)+4))
	base.MemoryCopy(m, dB+4, bi+h0+12, as)
a5:
	h1 = 0
	h2 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(h2+j)+8)) = au
	if j == h1 {
		goto g
	}
	h3 = 0
	dC = *(*int32)(unsafe.Add(a, _consts[32]))
	if dC == h3 {
		goto g
	}
	dD = int32(uint32(j) >> 4)
	if uint32(j) < uint32(dC) {
		goto a6
	}
	h4 = *(*int32)(unsafe.Add(a, _consts[43]))
	dE = int32(uint32(j) >> 5)
	dF = h4 + dE&134217472 + dE&224
	fK = *(*int64)(unsafe.Add(a, uint32(dF)))
	fL = *(*int64)(unsafe.Add(a, uint32(dF)+16))
	if fK&(int64(1)<<(uint(base.I64_extend_i32_u(dD))%64))&(fL^-1) == 0 {
		goto a7
	}
a6:
	h5 = *(*int32)(unsafe.Add(a, _consts[44]))
	h6 = 1
	*(*uint8)(unsafe.Add(a, uint32(h5+int32(uint32(j)>>9)))) = uint8(h6)
a7:
	h7 = *(*int32)(unsafe.Add(a, _consts[37]))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(h7+dD))))
	if dG == 58 {
		goto g
	}
	if dG == 246 {
		goto g
	}
	Fn10053(m, j, 58)
	a = m.M
g:
	if bg != 0 {
		goto a8
	}
	b0 = 195
a9:
	*(*int64)(unsafe.Add(a, uint32(dv)+8)) = b0
	h8 = *(*int32)(unsafe.Add(a, _consts[0]))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8+j)+8))
	*(*float64)(unsafe.Add(a, uint32(dv))) = base.F64_convert_i32_u(h9)
	m.G0 = be + 16
	fM = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fN
	goto a
aS:
	hN = 0
	hO = *(*int32)(unsafe.Add(a, _consts[30]))
	hP = *(*int32)(unsafe.Add(a, uint32(c+hO+dp*24)+8))
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(c+hP+l*12+16))))
	if hQ&1 == hN {
		goto a0
	}
	hR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ds = hR
	dt = l<<3 + l&-8 + 8
	goto aU
a1:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*float64)(unsafe.Add(a, uint32(l0))) = fn
	goto a
a2:
	ar = 67
	goto a3
a4:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(as)+int64(int32(11))))>>3))+uint32(_consts[33]))))
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(dz<<1)+uint32(_consts[34]))))
	bh = dz * 12
	at = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[35])))
	hW = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[36])))
	if !(uint32(hW) <= uint32(at)) {
		*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[35]))) = at + dA
		hX = *(*int32)(unsafe.Add(a, _consts[37]))
		*(*uint8)(unsafe.Add(a, uint32(hX+int32(uint32(at)>>4)))) = uint8(ar)
		au = at
		goto A
	}
	hY = Fn10019(m, dA, ar)
	a = m.M
	au = hY
	goto A
a8:
	b0 = 67
	goto a9
Y:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b6
	p = base.I32_trunc_sat_f64_u(h)
	dL = 2147483647
	if uint32(p) < uint32(dL) {
		goto ba
	}
	dM = dL
bb:
	b8 = e & 4294967295
	bQ = bP
	b9 = aM
bc:
	S = base.I32_trunc_sat_f64_u(bQ)
	if S == 0 {
		goto c
	}
	d = c + S
	av = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if av != 0 {
		goto bd
	}
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b9
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bQ
	ik = *(*int32)(unsafe.Add(a, uint32(d)))
	bj = ik * 20
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dN = bj + T
	if b8 != 5 {
		goto be
	}
	if bj < 1 {
		goto c
	}
	aw = T
bf:
	dO = c + aw
	il = *(*int32)(unsafe.Add(a, uint32(dO+4)))
	if il != dM {
		goto bg
	}
	im = int32(*(*uint8)(unsafe.Add(a, uint32(dO+18))))
	if im&255 == 5 {
		y = aw
		goto h
	}
bg:
	dP = aw + 20
	if dP < dN {
		aw = dP
		goto bf
	}
c:
	gv = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gw
	Fn8752(m, b+656, b+128)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto b
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aN
	gx = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = gx
	fa = base.I32_wrap_i64(aN)
	if fa != 0 {
		goto bh
	}
	jp = Fn9364(m)
	a = m.M
	jq = m.ExcPending
	if jq != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(jp)
	cj = 7
bi:
	fq = *(*float64)(unsafe.Add(a, uint32(b)+608))
	fb = base.I32_trunc_sat_f64_u(fq)
	if fb == 0 {
		goto bj
	}
	jW = *(*float64)(unsafe.Add(a, uint32(b)+576))
	if fb != base.I32_trunc_sat_f64_u(jW) {
		goto bk
	}
bj:
	gC = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gF
	Fn8773(m, b+656, b+80, b+64)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto b
	}
	jt = 0
	ju = *(*int32)(unsafe.Add(a, _consts[45]))
	fc = *(*int32)(unsafe.Add(a, _consts[31]))
	if fc != 0 {
		fd = fc
		goto B
	}
	jv = 0
	jw = m.G0
	D = jw - 32
	m.G0 = D
	Z = 81920
C:
	jx = *(*int32)(unsafe.Add(a, _consts[32]))
	if jx != 0 {
		goto bl
	}
	Fn10023(m)
	a = m.M
	goto C
U:
	dJ = c + base.I32_trunc_sat_f64_u(bN)
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(dJ)+5)))
	if dK == 7 {
		goto bm
	}
	if dK != 0 {
		goto o
	}
	ig = Fn9364(m)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 7
	bO = base.F64_convert_i32_u(ig)
	b5 = 7
bn:
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bO
	bP = bO
	aM = b5
	goto X
V:
	Fn9435(m, b+656, 6)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto b
	}
	goto W
bm:
	b4 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b4
	ii = *(*int32)(unsafe.Add(a, uint32(dJ)+8))
	bO = base.F64_convert_i32_s(ii)
	b5 = b4
	goto bn
ba:
	dM = p
	goto bb
j:
	if C < 65536 {
		goto bo
	}
	q = C + -1
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if eC != 0 {
		goto bp
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bE = q * 20
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(c+bD+bE+16))))
	if iV&1 == 0 {
		goto bq
	}
	eD = bD
	eE = bE + 8
br:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 6
	eF = *(*int32)(unsafe.Add(a, uint32(c+eE+eD)))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(eF)
	if eF != 0 {
		goto bs
	}
	ce = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ce
	*(*int64)(unsafe.Add(a, uint32(l0))) = ce
	goto a
bt:
	C = bt + 1
	goto j
D:
	if bC == 0 {
		goto c
	}
	C = bC
	goto j
E:
	if base.F64_lt(G, float64(0)) != 0 {
		goto bu
	}
	eA = 2147483647
bv:
	if base.F64_ne(G, G) != 0 {
		goto bw
	}
	eB = eA
bx:
	bC = eB
	goto D
bd:
	if b8 != 5 {
		goto by
	}
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if d8 == 0 {
		goto c
	}
	iC = 0
	iD = *(*int32)(unsafe.Add(a, _consts[30]))
	iE = *(*int32)(unsafe.Add(a, uint32(c+iD+av*24)+8))
	aB = c + 17 + iE
	bt = iC
bz:
	iF = *(*int32)(unsafe.Add(a, uint32(aB+-5)))
	if iF != p {
		goto bA
	}
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if iG&255 == 5 {
		goto bt
	}
bA:
	d9 = bt + 1
	if d8 != d9 {
		aB = aB + 12
		bt = d9
		goto bz
	}
	goto c
h:
	if y == 0 {
		goto c
	}
	iB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	G = base.F64_add(base.F64_div(base.F64_convert_i32_s(y-iB), float64(20)), float64(1))
	if base.F64_gt(G, float64(-2.147483649e+09)) == 0 {
		goto E
	}
	if base.F64_lt(G, float64(2.147483648e+09)) == 0 {
		goto E
	}
	bC = base.I32_trunc_sat_f64_s(G)
	goto D
be:
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if dQ&8 != 0 {
		goto bB
	}
	if bj < 1 {
		goto c
	}
	U = T
bC:
	bk = c + U
	in = *(*int32)(unsafe.Add(a, uint32(bk)))
	if in != l3 {
		goto bD
	}
	dR = *(*int32)(unsafe.Add(a, uint32(bk+4)))
	if dR == p {
		y = U
		goto h
	}
	ca = int64(*(*uint8)(unsafe.Add(a, uint32(bk+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_s(dR)
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ca
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f5
	io = Fn10130(m, b+256, b+240)
	a = m.M
	if io != 0 {
		y = U
		goto h
	}
bD:
	dS = U + 20
	if dS < dN {
		U = dS
		goto bC
	}
	goto c
bB:
	if dQ&32 == 0 {
		goto bE
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f7
	dT = b + 656
	ip = 0
	dU = *(*int32)(unsafe.Add(a, _consts[0]))
	jS = *(*float64)(unsafe.Add(a, uint32(b+304)))
	ax = dU + base.I32_trunc_sat_f64_u(jS)
	iq = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	bl = dU + iq
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+19)))
	ay = bm & 31
	dV = *(*int32)(unsafe.Add(a, uint32(ax)))
	dW = int32(1) << (uint(bm) % 32)
	if dW < 16 {
		az = ip
		goto F
	}
	if 15 < uint32(ay) {
		goto bF
	}
	ab = base.F64_convert_i32_u(int32(5) << (uint(ay) % 32))
bG:
	if base.F64_gt(ab, float64(-2.147483649e+09)) == 0 {
		goto G
	}
	if base.F64_lt(ab, float64(2.147483648e+09)) == 0 {
		goto G
	}
	az = base.I32_trunc_sat_f64_s(ab)
F:
	bn = int32(int64(bl) + int64(int32(20)<<(uint(bm)%32)))
	if az == 0 {
		goto bH
	}
	base.MemoryFill(m, bn, int32(0), az)
bH:
	if dV < 1 {
		goto bI
	}
	aA = 0
bJ:
	is = *(*int32)(unsafe.Add(a, uint32(bl+aA*20)))
	dX = is
bK:
	V = dX & int32(int64(int32(2)<<(uint(ay)%32))+int64(int32(-1)))
	if dW < 32769 {
		goto bL
	}
	dY = 2
	dZ = bn + int32(uint32(V)>>(uint(dY)%32))*20 + V<<(uint(dY)%32)&12
	it = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if it != 0 {
		goto H
	}
	d0 = aA + 1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d0
	bo = d0
bM:
	if bo != dV {
		aA = bo
		goto bJ
	}
bI:
	cb = 0
	*(*int64)(unsafe.Add(a, uint32(dT))) = cb
	*(*int64)(unsafe.Add(a, uint32(dT)+8)) = cb
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+4)))
	iw = iv & 223
	*(*uint8)(unsafe.Add(a, uint32(ax)+4)) = uint8(iw)
bE:
	d3 = c + T
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(d3)+19)))
	d4 = int32(int64(d3) + int64(int32(20)<<(uint(bp)%32)))
	d5 = l3
bN:
	W = d5 & int32(int64(int32(2)<<(uint(bp)%32))+int64(int32(-1)))
	if int32(1)<<(uint(bp)%32) < 32769 {
		goto bO
	}
	d6 = 2
	ix = *(*int32)(unsafe.Add(a, uint32(d4+int32(uint32(W)>>(uint(d6)%32))*20+W<<(uint(d6)%32)&12)))
	bq = ix
bP:
	if bq == 0 {
		goto c
	}
	br = T + -20 + bq*20
	bs = c + br
	iz = *(*int32)(unsafe.Add(a, uint32(bs)))
	if iz != l3 {
		goto bQ
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if d7 == p {
		y = br
		goto h
	}
	cc = int64(*(*uint8)(unsafe.Add(a, uint32(bs)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_s(d7)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cc
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f9
	iA = Fn10130(m, b+288, b+272)
	a = m.M
	if iA != 0 {
		y = br
		goto h
	}
bQ:
	d5 = W + 1
	goto bN
G:
	ir = Fn10005(m, ab)
	a = m.M
	az = ir
	goto F
bF:
	ab = base.F64_convert_i32_s(int32(10) << (uint(ay) % 32))
	goto bG
bR:
	d2 = aA + 1
	*(*uint16)(unsafe.Add(a, uint32(d1))) = uint16(d2)
	bo = d2
	goto bM
H:
	dX = V + 1
	goto bK
bL:
	d1 = bn + V>>3*20 + V<<1&14
	iu = int32(*(*uint16)(unsafe.Add(a, uint32(d1))))
	if iu == 0 {
		goto bR
	}
	goto H
bO:
	iy = int32(*(*uint16)(unsafe.Add(a, uint32(d4+W>>3*20+W<<1&14))))
	bq = iy
	goto bP
by:
	if av == 1 {
		goto c
	}
	ea = *(*int32)(unsafe.Add(a, _consts[30]))
	eb = av * 24
	ec = ea + eb
	ed = c + ec
	z = int32(*(*uint16)(unsafe.Add(a, uint32(ed)+6)))
	if 11 < uint32(z) {
		goto bS
	}
	if z == 0 {
		goto c
	}
	iH = *(*int32)(unsafe.Add(a, uint32(ed)+8))
	bu = c + iH + 8
	bv = 0
bT:
	iI = *(*int32)(unsafe.Add(a, uint32(bu)))
	if iI == l3 {
		goto bU
	}
	ee = bv + 1
	if z != ee {
		bu = bu + 12
		bv = ee
		goto bT
	}
	goto c
I:
	iT = *(*int32)(unsafe.Add(a, uint32(c+ex+eb)+8))
	ey = c + iT + aG*12
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	if ez == p {
		C = aG
		goto j
	}
	cd = int64(*(*uint8)(unsafe.Add(a, uint32(ey+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_s(ez)
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cd
	ga = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gb
	iU = Fn10130(m, b+336, b+320)
	a = m.M
	if iU == 0 {
		goto c
	}
	C = aG
	goto j
bU:
	aG = bv + 1
	ex = ea
	goto I
bS:
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	bw = A + ec
	ef = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	aC = 32
bV:
	aD = aC << 1
	if aC < z<<1 {
		aC = aD
		goto bV
	}
	bx = aC + -1
	if ef != 0 {
		en = ef
		goto bW
	}
	if uint32(aD) < 8193 {
		goto bX
	}
	iJ = Fn10019(m, aD, 0)
	a = m.M
	X = iJ
m:
	ei = 2147483647
	if uint32(X) < uint32(ei) {
		goto bY
	}
	aF = ei
bZ:
	if z < 1 {
		goto b0
	}
	bz = 0
b1:
	iP = *(*int32)(unsafe.Add(a, uint32(A+eg+8+bz*12)))
	ej = iP
b2:
	ek = ej & bx
	el = 1
	em = A + aF + ek<<(uint(el)%32)
	iQ = int32(*(*uint16)(unsafe.Add(a, uint32(em))))
	if iQ != 0 {
		ej = ek + el
		goto b2
	}
	bA = bz + 1
	*(*uint16)(unsafe.Add(a, uint32(em))) = uint16(bA)
	if bA < z {
		bz = bA
		goto b1
	}
b0:
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = aF
	en = aF
bW:
	eo = A + en
	ep = l3 & bx
	eq = int32(*(*uint16)(unsafe.Add(a, uint32(eo+ep<<1))))
	if eq == 0 {
		goto J
	}
	er = eq
	es = ep
b3:
	et = er & 65535
	iR = *(*int32)(unsafe.Add(a, uint32(A+eg+-4+et*12)))
	if iR == l3 {
		goto b4
	}
	eu = 1
	ev = (es + eu) & bx
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(eo+ev<<(uint(eu)%32)))))
	if ew == 0 {
		goto J
	}
	er = ew
	es = ev
	goto b3
K:
	if bB == 0 {
		goto c
	}
	iS = *(*int32)(unsafe.Add(a, _consts[30]))
	aG = bB
	ex = iS
	goto I
bX:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aD)>>3))+uint32(_consts[33]))))
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(eh<<1)+uint32(_consts[34]))))
	by = eh * 12
	B = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[35])))
	iK = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[36])))
	if uint32(iK) <= uint32(B) {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[35]))) = B + aE
	iL = 0
	iM = *(*int32)(unsafe.Add(a, _consts[37]))
	iN = 254
	*(*uint8)(unsafe.Add(a, uint32(iM+int32(uint32(B)>>4)))) = uint8(iN)
	if aE == iL {
		X = B
		goto m
	}
	base.MemoryFill(m, A+B, int32(0), aE)
	X = B
	goto m
b5:
	iO = Fn10019(m, aE, 0)
	a = m.M
	X = iO
	goto m
bY:
	aF = X
	goto bZ
J:
	bB = 0
	goto K
b4:
	bB = et
	goto K
bu:
	eA = -2147483648
	goto bv
bw:
	eB = 0
	goto bx
bo:
	jU = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if S == base.I32_trunc_sat_f64_u(jU) {
		bF = -1
		goto b6
	}
	gj = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gm
	Fn8773(m, b+656, b+224, b+208)
	a = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		goto b
	}
	i6 = *(*int32)(unsafe.Add(a, _consts[45]))
	bF = i6
b6:
	n = C + -1
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if aH != 0 {
		goto b7
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eJ = c + i7 + n*20
	eK = 0
b8:
	eL = b + 656
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(eJ+16))))
	if ja&1 != 0 {
		goto b9
	}
	eM = eK
ca:
	if aH != 0 {
		goto cb
	}
	eN = 0
cc:
	eO = eN | n
	jb = 0
	eP = *(*int32)(unsafe.Add(a, _consts[31]))
	if eP == jb {
		goto cd
	}
	jc = *(*int32)(unsafe.Add(a, _consts[0]))
	eU = eP
	eV = jc
ce:
	cg = 0
	*(*int64)(unsafe.Add(a, uint32(eL))) = cg
	*(*int64)(unsafe.Add(a, uint32(eL)+8)) = cg
	eW = 15
	eX = l3 ^ k<<(uint(eW)%32)
	eY = (int32(uint32(eX)>>(uint(eW)%32)) ^ eX) * -2048144777
	eZ = (int32(uint32(eY)>>13) ^ eY) * -1028477379
	Y = eV + eU + (int32(uint32(eZ)>>16)^eZ)&4095*20
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = bF
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = eO
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(Y))) = k
	bG = l4 + 32
	e0 = *(*int32)(unsafe.Add(a, uint32(c+bG)))
	if e0 != 0 {
		goto cf
	}
	e1 = bG
cg:
	if e0 != k {
		goto ch
	}
	e2 = bG
ci:
	aI = c + e2
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = bF
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = eO
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(aI))) = k
	e3 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if e3 != 0 {
		goto cj
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bI = n * 20
	je = int32(*(*uint8)(unsafe.Add(a, uint32(c+bH+bI+16))))
	if je&1 == 0 {
		goto ck
	}
	e4 = bH
	e5 = bI + 8
cl:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 6
	e6 = *(*int32)(unsafe.Add(a, uint32(c+e5+e4)))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(e6)
	if e6 != 0 {
		goto cm
	}
	ch = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ch
	*(*int64)(unsafe.Add(a, uint32(l0))) = ch
	goto a
cn:
	i4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eH = c + i4
	eI = q << 3
	gi = int64(*(*uint8)(unsafe.Add(a, uint32(eH+q+eI&-64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gi
	jT = *(*float64)(unsafe.Add(a, uint32(eH+eI+q&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = jT
	goto a
bq:
	i2 = m.G0
	f = i2 - 48
	m.G0 = f
	i3 = *(*int32)(unsafe.Add(a, _consts[0]))
	eG = i3 + (bD + bE)
	fo = *(*float64)(unsafe.Add(a, uint32(eG)+8))
	I = int64(*(*uint8)(unsafe.Add(a, uint32(eG)+17)))
	if I != 58 {
		goto co
	}
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = I
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = fo
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = I
	cf = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = cf
	*(*int64)(unsafe.Add(a, uint32(f))) = cf
	Fn10127(m, f+32, f)
	a = m.M
	gg = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gh
cp:
	m.G0 = f + 48
	goto a
bp:
	iW = 0
	iX = *(*int32)(unsafe.Add(a, _consts[30]))
	iY = *(*int32)(unsafe.Add(a, uint32(c+iX+eC*24)+8))
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(c+iY+q*12+16))))
	if iZ&1 == iW {
		goto cn
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eD = i0
	eE = q<<3 + q&-8 + 8
	goto br
bs:
	gc = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gf
	Fn9881(m, l0, b+160, b+144)
	a = m.M
	i1 = m.ExcPending
	if i1 != 0 {
		goto b
	}
	goto a
co:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*float64)(unsafe.Add(a, uint32(l0))) = fo
	goto cp
b7:
	i8 = *(*int32)(unsafe.Add(a, _consts[30]))
	i9 = *(*int32)(unsafe.Add(a, uint32(c+i8+aH*24)+8))
	eJ = c + i9 + n*12
	eK = aH << 16
	goto b8
b9:
	eM = 0
	goto ca
cb:
	eN = eM
	goto cc
cd:
	eQ = 0
	eR = 81920
	eS = Fn10019(m, eR, eQ)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[31])) = eS
	eT = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, eS+eT, eQ, eR)
	jd = *(*int32)(unsafe.Add(a, _consts[31]))
	eU = jd
	eV = eT
	goto ce
cf:
	e1 = l4 + 48
	goto cg
ch:
	e2 = e1
	goto ci
cq:
	jn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e8 = c + jn
	e9 = n << 3
	gu = int64(*(*uint8)(unsafe.Add(a, uint32(e8+n+e9&-64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gu
	jV = *(*float64)(unsafe.Add(a, uint32(e8+e9+n&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = jV
	goto a
ck:
	jl = m.G0
	g = jl - 48
	m.G0 = g
	jm = *(*int32)(unsafe.Add(a, _consts[0]))
	e7 = jm + (bH + bI)
	fp = *(*float64)(unsafe.Add(a, uint32(e7)+8))
	J = int64(*(*uint8)(unsafe.Add(a, uint32(e7)+17)))
	if J != 58 {
		goto cr
	}
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = J
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = fp
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = J
	ci = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = ci
	*(*int64)(unsafe.Add(a, uint32(g))) = ci
	Fn10127(m, g+32, g)
	a = m.M
	gs = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gt
cs:
	m.G0 = g + 48
	goto a
cj:
	jf = 0
	jg = *(*int32)(unsafe.Add(a, _consts[30]))
	jh = *(*int32)(unsafe.Add(a, uint32(c+jg+e3*24)+8))
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(c+jh+n*12+16))))
	if ji&1 == jf {
		goto cq
	}
	jj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e4 = jj
	e5 = n<<3 + n&-8 + 8
	goto cl
cm:
	gn = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gr
	Fn9881(m, l0, b+192, b+176)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto b
	}
	goto a
cr:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	*(*float64)(unsafe.Add(a, uint32(l0))) = fp
	goto cs
bh:
	if fa == 7 {
		cj = aN
		goto bi
	}
	gy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gB
	Fn9303(m, l0, b+112, b+96, l3)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto b
	}
	goto a
bk:
	gK = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = gL
	bQ = fq
	b9 = cj
	goto bc
B:
	fe = 15
	ff = k<<(uint(fe)%32) ^ l3
	fg = (int32(uint32(ff)>>(uint(fe)%32)) ^ ff) * -2048144777
	fh = (int32(uint32(fg)>>13) ^ fg) * -1028477379
	aL = c + fd + (int32(uint32(fh)>>16)^fh)&4095*20
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = ju
	*(*int64)(unsafe.Add(a, uint32(aL)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aL))) = k
	bL = l4 + 32
	fi = *(*int32)(unsafe.Add(a, uint32(c+bL)))
	if fi != 0 {
		goto ct
	}
	fj = bL
cu:
	if fi != k {
		goto cv
	}
	fk = bL
cw:
	bM = c + fk
	jM = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = jM
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(bM)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(bM))) = k
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aO
	*(*int64)(unsafe.Add(a, uint32(l0))) = aO
	goto a
cx:
	*(*int32)(unsafe.Add(a, _consts[31])) = aK
	jK = 0
	base.MemoryFill(m, c+aK, jK, int32(81920))
	jL = *(*int32)(unsafe.Add(a, _consts[31]))
	fd = jL
	goto B
cy:
	jG = 0
	jH = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(D+16))) = jH
	*(*int32)(unsafe.Add(a, uint32(D))) = Z
	gJ = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = int64(uint64(gJ) >> 20)
	jI = *(*int32)(unsafe.Add(a, _consts[40]))
	jJ = Fn9991(m, jI, 33555012, D)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = D + 32
	goto cx
cz:
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[35]))) = E + aJ
	jC = *(*int32)(unsafe.Add(a, _consts[37]))
	jD = -2
	*(*uint8)(unsafe.Add(a, uint32(jC+int32(uint32(E)>>4)))) = uint8(jD)
	if aJ == 0 {
		aK = E
		goto n
	}
	jE = 0
	jF = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, jF+E, jE, aJ)
	aK = E
	goto n
bl:
	jy = 0
	gG = *(*int64)(unsafe.Add(a, _consts[41]))
	gH = *(*int64)(unsafe.Add(a, _consts[42]))
	ck = gG + gH
	gI = Fn10050(m)
	a = m.M
	if ck < gI {
		goto cA
	}
	*(*int64)(unsafe.Add(a, _consts[41])) = 0
	Fn10051(m, ck)
	a = m.M
cA:
	if !(uint32(Z) < 8193) {
		jz = Fn10052(m, Z, jv)
		a = m.M
		aK = jz
		goto n
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Z+7)>>3))+uint32(_consts[33]))))
	jA = Fn10048(m, bJ)
	a = m.M
	if jA == 0 {
		goto cy
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(bJ<<1)+uint32(_consts[34]))))
	bK = bJ * 12
	E = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[35])))
	jB = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[36])))
	if uint32(jB) <= uint32(E) {
		Z = aJ
		goto C
	}
	goto cz
ct:
	fj = l4 + 48
	goto cu
cv:
	fk = fj
	goto cw
}
func Fn8826(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, C, ay, dV, dW, dX, dY, dZ, d0, d1, d2, l, bt, W, az, d3 int64
	var d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, aA, ee, aB, D, ef, eg int64
	var eh, ei, aC, n, bu, ej, ek, el, em, g, o, bv, en, eo, ep, bw int64
	var eq, er, bx, es, et, eu, ev, ew, ex, ey, ez, by, eA, eB, bz, eC int64
	var eD, bA, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR int64
	var eS, aD, eT, aE int64
	var eU, c, eV, eW, eX, aF, eY, eZ, bB, i, e0, X, Y, bC, bD, bE int32
	var e1, Z, bF, bG, E, e2, e3, bH, bI, aG, bJ, r, aH, bK, bL, bM int32
	var bN, aI, bO, F, aJ, bP, bQ, bR, bS, aa, aK, G, bT, bU, bV, aL int32
	var aM, bW, bX, bY, bZ, b0, aN, ab, b1, b2, e4, b3, ac, aO, e5, b4 int32
	var aP, b5, b6, H, b7, b8, aQ, e6, e7, b9, ca, aR, e8, e9, fa, cb int32
	var fb, fc, ad, b, I, e, ae, j, af, ag, fd, cc, fe, cd, J, ff int32
	var ah, ce, K, p, cf, s, fg, fh, fi, cg, fj, fk, ch, ci, t, fl int32
	var fm, fn, cj, fo, ck, aS, fp, fq, L, cl, ai, aT, cm, u, aU, cn int32
	var co, cp, cq, aV, cr, N, aW, cs, ct, cu, cv, aj, aX, O, cw, cx int32
	var cy, aY, aZ, cz, cA, cB, cC, cD, a0, ak, cE, cF, fr, cG, al, a1 int32
	var fs, cH, a2, cI, cJ, P, cK, cL, k, cM, am, a3, a4, v, cN, cO int32
	var cP, cQ, an, cR, ft, fu, cS, cT, Q, a5, fv, cU, fw, cV, a6, a7 int32
	var ao, cW, cX, cY, ap, a8, aq, fx, cZ, R, c0, c1, fy, c2, c3, fz int32
	var c4, a9, fA, fB, c5, ba, c6, c7, S, c8, fC, fD, bb, bc, bd, fE int32
	var c9, fF, w, fG, da, fH, fI, ar, db, fJ, fK, dc, dd, de, df, dg int32
	var x, fL, be, bf, fM, dh, y, bg, di, dj, as, at, bh, fN, dk, au int32
	var bi, z, fO, fP, fQ, fR, fS, T, dl, av, bj, fT, dm, dn, do, dp int32
	var fU, bk, dq, dr, ds, dt, du, dv, dw, fV, dx, dy, dz, bl, fW, dA int32
	var dB, fX, dC, dD, fY, dE, dF, dG, fZ, f0, dH, dI, bm, f1, bn, d int32
	var bo, bp, dJ, dK, dL, dM, bq, f2, f3, f4, dN, f5, f6, A, U, V int32
	var f7 int32
	var dO, f8, f9, ga, gb, gc, gd, dP, dQ, ge, gf, aw, br, gg, f, ax float64
	var dR, dS, bs, q, B, dT, gh, gi, dU float64
	_, _ = e6, fZ
	h = 0
	eU = m.G0
	c = eU - 656
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+600)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+592)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+584)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+576)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+544)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+552)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+568)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+560)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+520)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+512)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+504)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+496)) = h
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if C == h {
		goto H
	}
	dO = *(*float64)(unsafe.Add(a, uint32(l1)))
	if C != 7 {
		goto p
	}
	if base.I32_trunc_sat_f64_u(dO) != 0 {
		goto p
	}
H:
	eV = Fn10106(m, 0, 4)
	a = m.M
	A = l0
	U = c
	V = eV
f:
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_convert_i32_u(V)
	m.G0 = U + 656
	return
q:
	Fn10017(m, 42, 7336)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ay == 0 {
		goto q
	}
	if ay != 7 {
		goto I
	}
	f8 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(f8) == 0 {
		goto q
	}
I:
	if base.I32_wrap_i64(ay) != 33 {
		goto J
	}
	dV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+432)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+440)) = dW
	Fn8827(m, c+640, c+432, 0)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
K:
	f9 = *(*float64)(unsafe.Add(a, uint32(c)+640))
	dZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+424)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+416)) = d0
	aF = base.I32_trunc_sat_f64_u(f9)
	eY = Fn9094(m, c+416)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	if eY == 0 {
		A = l0
		U = c
		V = aF
		goto f
	}
	bB = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	e0 = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	X = Fn10049(m, e0, 7)
	a = m.M
	Y = i + X
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = bB
	*(*int64)(unsafe.Add(a, uint32(Y))) = 281474976841728
	bC = X + 16
	bD = 2147483647
	if uint32(bC) < uint32(bD) {
		goto L
	}
	bE = bD
M:
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = bE
	*(*int64)(unsafe.Add(a, uint32(c)+600)) = 7
	*(*float64)(unsafe.Add(a, uint32(c)+592)) = base.F64_convert_i32_u(X)
	d1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+400)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = d2
	Fn9310(m, c+640, c+400, 1)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	ga = *(*float64)(unsafe.Add(a, uint32(c)+640))
	Z = i + base.I32_trunc_sat_f64_u(ga)
	bF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if bF < 1 {
		goto N
	}
	bG = bF
	E = bB
O:
	if uint32(bG) <= uint32(E) {
		goto h
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if uint32(e2) <= uint32(E) {
		goto h
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	l = *(*int64)(unsafe.Add(a, uint32(i+e3+E<<3)))
	if l == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(l) {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(c)+648)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+640)) = l
i:
	W = *(*int64)(unsafe.Add(a, uint32(c)+648))
	*(*int64)(unsafe.Add(a, uint32(c)+568)) = W
	az = *(*int64)(unsafe.Add(a, uint32(c)+640))
	*(*int64)(unsafe.Add(a, uint32(c)+560)) = az
	*(*int64)(unsafe.Add(a, uint32(c)+576)) = az
	*(*int64)(unsafe.Add(a, uint32(c)+584)) = W
	*(*int64)(unsafe.Add(a, uint32(c)+544)) = az
	*(*int64)(unsafe.Add(a, uint32(c)+552)) = W
	bI = base.I32_wrap_i64(W)
	if bI == 5 {
		aQ = 0
		goto r
	}
	gb = *(*float64)(unsafe.Add(a, uint32(c)+544))
	aG = base.I32_trunc_sat_f64_u(gb)
	bJ = 2147483647
	if uint32(aG) < uint32(bJ) {
		goto Q
	}
	r = bJ
R:
	aH = *(*int32)(unsafe.Add(a, uint32(i+aG)))
	if bI != 67 {
		goto S
	}
	bK = 1
	bL = aH << (uint(bK) % 32)
	if bK <= bL {
		goto T
	}
	H = 374761393
j:
	b7 = (int32(uint32(H)>>15) ^ H) * -2048144777
	b8 = (int32(uint32(b7)>>13) ^ b7) * -1028477379
	aQ = int32(uint32(b8)>>16) ^ b8
r:
	d3 = *(*int64)(unsafe.Add(a, uint32(c)+600))
	*(*int64)(unsafe.Add(a, uint32(c)+392)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(c)+592))
	*(*int64)(unsafe.Add(a, uint32(c)+384)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(c)+560))
	*(*int64)(unsafe.Add(a, uint32(c)+368)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(c)+568))
	*(*int64)(unsafe.Add(a, uint32(c)+376)) = d6
	e6 = Fn9137(m, c+384, c+368, aQ, 14)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	b9 = E + 1
	ca = *(*int32)(unsafe.Add(a, uint32(Z)))
	if b9 < ca {
		bG = ca
		E = b9
		goto O
	}
N:
	*(*int64)(unsafe.Add(a, uint32(c)+616)) = C
	*(*float64)(unsafe.Add(a, uint32(c)+608)) = dO
	*(*int64)(unsafe.Add(a, uint32(c)+648)) = C
	d7 = *(*int64)(unsafe.Add(a, uint32(c)+608))
	*(*int64)(unsafe.Add(a, uint32(c)+640)) = d7
	aR = base.I32_wrap_i64(C)
	if aR == 7 {
		goto s
	}
	if aR != 33 {
		goto U
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(c)+616))
	*(*int64)(unsafe.Add(a, uint32(c)+360)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(c)+608))
	*(*int64)(unsafe.Add(a, uint32(c)+352)) = d9
	Fn9297(m, c+624, c+352)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	ea = *(*int64)(unsafe.Add(a, uint32(c)+632))
	gc = *(*float64)(unsafe.Add(a, uint32(c)+624))
	dP = gc
	aA = ea
V:
	if base.I32_wrap_i64(aA) == 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(c)+648)) = aA
	*(*float64)(unsafe.Add(a, uint32(c)+640)) = dP
W:
	ee = *(*int64)(unsafe.Add(a, uint32(c)+640))
	*(*int64)(unsafe.Add(a, uint32(c)+528)) = ee
	aB = *(*int64)(unsafe.Add(a, uint32(c)+648))
	*(*int64)(unsafe.Add(a, uint32(c)+536)) = aB
	if aB == 0 {
		A = l0
		U = c
		V = aF
		goto f
	}
	ad = l0
	b = c
	D = aB
	I = aF
	e = i
	ae = X
	j = Y
	af = i + 17
	ag = i + 4
X:
	dQ = *(*float64)(unsafe.Add(a, uint32(b)+528))
	if D != 7 {
		goto Y
	}
	if base.I32_trunc_sat_f64_u(dQ) == 0 {
		A = ad
		U = b
		V = I
		goto f
	}
Y:
	ef = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eg
	Fn9310(m, b+640, b+320, 1)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 72
	ge = *(*float64)(unsafe.Add(a, uint32(b)+640))
	cc = base.I32_trunc_sat_f64_u(ge)
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(cc)
	eh = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ei
	Fn9310(m, b+640, b+304, 5)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 72
	gf = *(*float64)(unsafe.Add(a, uint32(b)+640))
	cd = base.I32_trunc_sat_f64_u(gf)
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(cd)
	J = e + cc
	ff = *(*int32)(unsafe.Add(a, uint32(J)))
	if ff == 0 {
		bn = ad
		d = b
		bo = I
		bp = e
		dJ = ae
		dK = j
		dL = af
		dM = ag
		goto Z
	}
	ah = e + cd
	ce = 0
	aw = float64(0)
	K = ce
	p = ce
aa:
	if -1 < K {
		s = K
		goto ab
	}
	if base.F64_gt(aw, float64(0)) != 0 {
		goto ac
	}
	cf = 0
ad:
	s = cf
ab:
	if 2147483646 < uint32(s) {
		goto u
	}
	if base.F64_ne(aw, base.F64_convert_i32_u(s)) != 0 {
		goto u
	}
	br = float64(0)
	aC = 0
	fg = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(fg) <= uint32(s) {
		f = br
		g = aC
		goto c
	}
	fh = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if uint32(fh) <= uint32(s) {
		f = br
		g = aC
		goto c
	}
	fi = *(*int32)(unsafe.Add(a, uint32(J)+4))
	n = *(*int64)(unsafe.Add(a, uint32(e+fi+s<<3)))
	if n == 0 {
		f = br
		g = aC
		goto c
	}
	if 18444492273895866367 < uint64(n) {
		goto ae
	}
	f = base.F64_reinterpret_i64(n)
	g = 1
c:
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = f
	ax = base.F64_convert_i32_s(p)
	fk = *(*int32)(unsafe.Add(a, uint32(ah)))
	ch = base.F64_lt(ax, base.F64_convert_i32_u(fk))
	if ch != 0 {
		goto af
	}
	if ch != 0 {
		goto ag
	}
	dR = float64(0)
ah:
	bs = dR
ai:
	cl = p + 1
	ai = base.I32_wrap_i64(g)
	if ai == 5 {
		k = 0
		goto v
	}
	aT = base.I32_trunc_sat_f64_u(f)
	cm = 2147483647
	if uint32(aT) < uint32(cm) {
		goto aj
	}
	u = cm
ak:
	aU = *(*int32)(unsafe.Add(a, uint32(e+aT)))
	if ai != 67 {
		goto al
	}
	cn = 1
	co = aU << (uint(cn) % 32)
	if cn <= co {
		goto am
	}
	P = 374761393
k:
	cK = (int32(uint32(P)>>15) ^ P) * -2048144777
	cL = (int32(uint32(cK)>>13) ^ cK) * -1028477379
	k = int32(uint32(cL)>>16) ^ cL
v:
	if cl < p {
		goto an
	}
	cM = cl
ao:
	if ae == 0 {
		goto b
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(j)+6)))
	if am != 0 {
		goto ap
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	a4 = a3 * 20
	v = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cN = a4 + v
	if ai != 5 {
		goto aq
	}
	if a4 < 1 {
		goto b
	}
	cO = base.I32_trunc_sat_f64_u(f)
	cP = 2147483647
	if uint32(cO) < uint32(cP) {
		goto ar
	}
	cQ = cP
as:
	an = v
at:
	cR = e + an
	ft = *(*int32)(unsafe.Add(a, uint32(cR+4)))
	if ft != cQ {
		goto au
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(cR+18))))
	if fu&255 == 5 {
		w = an
		goto d
	}
au:
	cS = an + 20
	if cS < cN {
		an = cS
		goto at
	}
b:
	eG = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eJ
	fZ = Fn9137(m, b+64, b+48, k, 14)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	if base.F64_eq(bs, float64(0)) != 0 {
		goto e
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eL
	Fn10120(m, b+640, I, b+32)
	a = m.M
e:
	if base.F64_ne(bs, float64(0)) != 0 {
		goto av
	}
	dH = p
aw:
	dI = K + 1
	if dI < K {
		goto ax
	}
	bm = dI
ay:
	dT = base.F64_convert_i32_s(bm)
	f1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if base.F64_lt(dT, base.F64_convert_i32_u(f1)) != 0 {
		aw = dT
		K = bm
		p = dH
		goto aa
	}
	bn = ad
	d = b
	bo = I
	bp = e
	dJ = ae
	dK = j
	dL = af
	dM = ag
Z:
	*(*int64)(unsafe.Add(a, uint32(d)+616)) = D
	*(*float64)(unsafe.Add(a, uint32(d)+608)) = dQ
	*(*int64)(unsafe.Add(a, uint32(d)+648)) = D
	eM = *(*int64)(unsafe.Add(a, uint32(d)+608))
	*(*int64)(unsafe.Add(a, uint32(d)+640)) = eM
	bq = base.I32_wrap_i64(D)
	if bq == 7 {
		goto l
	}
	if bq != 33 {
		goto az
	}
	eN = *(*int64)(unsafe.Add(a, uint32(d)+616))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(d)+608))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = eO
	Fn9297(m, d+624, d+16)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(a, uint32(d)+632))
	gh = *(*float64)(unsafe.Add(a, uint32(d)+624))
	dU = gh
	aD = eP
aA:
	if base.I32_wrap_i64(aD) == 0 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(d)+648)) = aD
	*(*float64)(unsafe.Add(a, uint32(d)+640)) = dU
aB:
	eT = *(*int64)(unsafe.Add(a, uint32(d)+640))
	*(*int64)(unsafe.Add(a, uint32(d)+528)) = eT
	aE = *(*int64)(unsafe.Add(a, uint32(d)+648))
	*(*int64)(unsafe.Add(a, uint32(d)+536)) = aE
	if aE != 0 {
		ad = bn
		b = d
		D = aE
		I = bo
		e = bp
		ae = dJ
		j = dK
		af = dL
		ag = dM
		goto X
	}
	A = bn
	U = d
	V = bo
	goto f
J:
	dX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+448)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+456)) = dY
	Fn9310(m, c+640, c+448, 5)
	a = m.M
	eX = m.ExcPending
	if eX == 0 {
		goto K
	}
a:
	return
L:
	bE = bC
	goto M
h:
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(c)+648)) = bt
	*(*int64)(unsafe.Add(a, uint32(c)+640)) = bt
	goto i
P:
	if l&4398046511104 != 0 {
		bH = c + 640
		*(*int64)(unsafe.Add(a, uint32(bH)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bH))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(c)+648)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+640)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto i
Q:
	r = aG
	goto R
S:
	aN = r + aH
	if aH < 4 {
		ac = r
		aO = 374761393
		goto aC
	}
	ab = r
	b1 = 374761393
aD:
	b2 = ab + 4
	e4 = *(*int32)(unsafe.Add(a, uint32(i+4+ab)))
	b3 = base.I32_rotl(e4*-1028477379+b1, int32(17)) * 668265263
	if ab+8 <= aN {
		ab = b2
		b1 = b3
		goto aD
	}
	ac = b2
	aO = b3
aC:
	if aN == ac {
		aP = aO
		goto aE
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(i+ac)+4))
	b4 = -1
	aP = base.I32_rotl(e5&int32(int64(b4<<(uint((aN-ac)<<3)%32))^int64(b4))*-1028477379+aO, int32(17)) * 668265263
aE:
	b5 = (int32(uint32(aP)>>15) ^ aP) * -2048144777
	b6 = (int32(uint32(b5)>>13) ^ b5) * -1028477379
	aQ = int32(uint32(b6)>>16) ^ b6
	goto r
T:
	bM = r + bL
	bN = 0
	aI = bN
	bO = bN
	F = r + 2
	aJ = 374761393
aF:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(i+F+2))))
	bQ = int32(int64(bP&255<<(uint(aI)%32)) | int64(bO))
	bR = aI + 8
	if bR != 32 {
		aa = bR
		aK = bQ
		G = aJ
		goto aG
	}
	bS = 0
	aa = bS
	aK = bS
	G = base.I32_rotl(bQ*-1028477379+aJ, int32(17)) * 668265263
aG:
	bT = int32(uint32(bP) >> 8)
	if bT == 0 {
		aL = aa
		aM = aK
		goto aH
	}
	bU = int32(int64(bT<<(uint(aa)%32)) | int64(aK))
	bV = aa + 8
	if bV == 32 {
		goto aI
	}
	aL = bV
	aM = bU
aH:
	if bM <= F {
		goto aJ
	}
	bY = aL
	bZ = aM
	b0 = G
aK:
	aI = bY
	bO = bZ
	F = F + 2
	aJ = b0
	goto aF
aJ:
	if aL == 0 {
		H = G
		goto j
	}
	H = base.I32_rotl(aM*-1028477379+G, int32(17)) * 668265263
	goto j
aI:
	bW = base.I32_rotl(bU*-1028477379+G, int32(17)) * 668265263
	bX = 0
	if F < bM {
		bY = bX
		bZ = bX
		b0 = bW
		goto aK
	}
	H = bW
	goto j
t:
	Fn9435(m, c+640, aR)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	goto W
s:
	gd = *(*float64)(unsafe.Add(a, uint32(c)+640))
	cb = i + base.I32_trunc_sat_f64_u(gd)
	ed = int64(*(*uint8)(unsafe.Add(a, uint32(cb)+5)))
	fb = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	dP = base.F64_convert_i32_s(fb)
	aA = ed
	goto V
U:
	eb = *(*int64)(unsafe.Add(a, uint32(c)+616))
	*(*int64)(unsafe.Add(a, uint32(c)+344)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(c)+608))
	*(*int64)(unsafe.Add(a, uint32(c)+336)) = ec
	Fn9295(m, c+640, c+336)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	fa = *(*int32)(unsafe.Add(a, uint32(c)+648))
	if fa != 7 {
		goto t
	}
	goto s
ac:
	cf = -1
	goto ad
x:
	em = *(*int64)(unsafe.Add(a, uint32(b)+648))
	gg = *(*float64)(unsafe.Add(a, uint32(b)+640))
	f = gg
	g = em
	goto c
u:
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aw
	bu = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bu
	ej = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bu
	el = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = el
	Fn9290(m, b+640, b+288, b+272)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	goto x
ae:
	if n&4398046511104 != 0 {
		cg = b + 640
		*(*int64)(unsafe.Add(a, uint32(cg)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cg))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto x
	}
	f = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	g = int64(uint64(n)>>43) & 255
	goto c
af:
	if -1 < p {
		t = p
		goto aL
	}
	if base.F64_gt(ax, float64(0)) != 0 {
		goto aM
	}
	ci = 0
aN:
	t = ci
aL:
	if 2147483646 < uint32(t) {
		goto y
	}
	if base.F64_ne(ax, base.F64_convert_i32_u(t)) != 0 {
		goto y
	}
	fl = *(*int32)(unsafe.Add(a, uint32(ah)))
	if uint32(fl) <= uint32(t) {
		goto m
	}
	fm = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if uint32(fm) <= uint32(t) {
		goto m
	}
	fn = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	o = *(*int64)(unsafe.Add(a, uint32(e+fn+t<<3)))
	if o == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(o) {
		goto aO
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = o
n:
	eq = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = er
aP:
	dS = *(*float64)(unsafe.Add(a, uint32(b)+576))
	bx = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if bx != 1 {
		goto aQ
	}
	L = base.B2i32(g == 1) & base.F64_eq(dS, f)
g:
	bs = base.F64_convert_i32_s(L)
	goto ai
ag:
	dR = float64(1)
	goto ah
aM:
	ci = -1
	goto aN
m:
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bw
	goto n
y:
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = ax
	bv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bv
	en = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bv
	ep = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ep
	Fn9290(m, b+576, b+256, b+240)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	goto aP
aO:
	if o&4398046511104 != 0 {
		cj = b + 640
		*(*int64)(unsafe.Add(a, uint32(cj)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cj))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto n
aQ:
	ck = base.I32_wrap_i64(g)
	aS = base.I32_wrap_i64(bx)
	if aS&-129 != 67 {
		goto aR
	}
	if ck&-129 == 67 {
		es = *(*int64)(unsafe.Add(a, uint32(b)+584))
		*(*int64)(unsafe.Add(a, uint32(b)+200)) = es
		et = *(*int64)(unsafe.Add(a, uint32(b)+576))
		*(*int64)(unsafe.Add(a, uint32(b)+192)) = et
		eu = *(*int64)(unsafe.Add(a, uint32(b)+544))
		*(*int64)(unsafe.Add(a, uint32(b)+176)) = eu
		ev = *(*int64)(unsafe.Add(a, uint32(b)+552))
		*(*int64)(unsafe.Add(a, uint32(b)+184)) = ev
		fp = Fn10130(m, b+192, b+176)
		a = m.M
		L = fp
		goto g
	}
aR:
	if aS != ck {
		L = 0
		goto g
	}
	if aS == 4 {
		ew = *(*int64)(unsafe.Add(a, uint32(b)+584))
		*(*int64)(unsafe.Add(a, uint32(b)+232)) = ew
		ex = *(*int64)(unsafe.Add(a, uint32(b)+576))
		*(*int64)(unsafe.Add(a, uint32(b)+224)) = ex
		ey = *(*int64)(unsafe.Add(a, uint32(b)+544))
		*(*int64)(unsafe.Add(a, uint32(b)+208)) = ey
		ez = *(*int64)(unsafe.Add(a, uint32(b)+552))
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = ez
		fq = Fn10146(m, b+224, b+208)
		a = m.M
		L = base.B2i32(fq == 0)
		goto g
	}
	L = base.B2i32(base.I32_trunc_sat_f64_u(dS) == base.I32_trunc_sat_f64_u(f))
	goto g
aj:
	u = aT
	goto ak
al:
	a0 = aU + u
	if aU < 4 {
		al = u
		a1 = 374761393
		goto aS
	}
	ak = u
	cE = 374761393
aT:
	cF = ak + 4
	fr = *(*int32)(unsafe.Add(a, uint32(ag+ak)))
	cG = base.I32_rotl(fr*-1028477379+cE, int32(17)) * 668265263
	if ak+8 <= a0 {
		ak = cF
		cE = cG
		goto aT
	}
	al = cF
	a1 = cG
aS:
	if a0 == al {
		a2 = a1
		goto aU
	}
	fs = *(*int32)(unsafe.Add(a, uint32(e+al)+4))
	cH = -1
	a2 = base.I32_rotl(fs&int32(int64(cH<<(uint((a0-al)<<3)%32))^int64(cH))*-1028477379+a1, int32(17)) * 668265263
aU:
	cI = (int32(uint32(a2)>>15) ^ a2) * -2048144777
	cJ = (int32(uint32(cI)>>13) ^ cI) * -1028477379
	k = int32(uint32(cJ)>>16) ^ cJ
	goto v
am:
	cp = co + u
	cq = 0
	aV = cq
	cr = cq
	N = u + 2
	aW = 374761393
aV:
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(e+N+2))))
	ct = int32(int64(cs&255<<(uint(aV)%32)) | int64(cr))
	cu = aV + 8
	if cu != 32 {
		aj = cu
		aX = ct
		O = aW
		goto aW
	}
	cv = 0
	aj = cv
	aX = cv
	O = base.I32_rotl(ct*-1028477379+aW, int32(17)) * 668265263
aW:
	cw = int32(uint32(cs) >> 8)
	if cw == 0 {
		aY = aj
		aZ = aX
		goto aX
	}
	cx = int32(int64(cw<<(uint(aj)%32)) | int64(aX))
	cy = aj + 8
	if cy == 32 {
		goto aY
	}
	aY = cy
	aZ = cx
aX:
	if cp <= N {
		goto aZ
	}
	cB = aY
	cC = aZ
	cD = O
a0:
	aV = cB
	cr = cC
	N = N + 2
	aW = cD
	goto aV
aZ:
	if aY == 0 {
		P = O
		goto k
	}
	P = base.I32_rotl(aZ*-1028477379+O, int32(17)) * 668265263
	goto k
aY:
	cz = base.I32_rotl(cx*-1028477379+O, int32(17)) * 668265263
	cA = 0
	if N < cp {
		cB = cA
		cC = cA
		cD = cz
		goto a0
	}
	P = cz
	goto k
an:
	cM = 2147483647
	goto ao
z:
	if dG != 0 {
		goto e
	}
	goto b
A:
	if base.F64_lt(B, float64(0)) != 0 {
		goto a1
	}
	dE = 2147483647
a2:
	if base.F64_ne(B, B) != 0 {
		goto a3
	}
	dF = dE
a4:
	dG = dF
	goto z
ap:
	if ai != 5 {
		goto a5
	}
	da = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if da == 0 {
		goto b
	}
	fH = *(*int32)(unsafe.Add(a, _consts[30]))
	fI = *(*int32)(unsafe.Add(a, uint32(e+fH+am*24)+8))
	ar = af + fI
	db = da
a6:
	fJ = *(*int32)(unsafe.Add(a, uint32(ar+-5)))
	if fJ != base.I32_trunc_sat_f64_u(f) {
		goto a7
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if fK&255 == 5 {
		goto e
	}
a7:
	dc = db + -1
	if dc == 0 {
		goto b
	}
	ar = ar + 12
	db = dc
	goto a6
d:
	if w == 0 {
		goto b
	}
	fG = *(*int32)(unsafe.Add(a, uint32(j)+12))
	B = base.F64_add(base.F64_div(base.F64_convert_i32_s(w-fG), float64(20)), float64(1))
	if base.F64_gt(B, float64(-2.147483649e+09)) == 0 {
		goto A
	}
	if base.F64_lt(B, float64(2.147483648e+09)) == 0 {
		goto A
	}
	dG = base.I32_trunc_sat_f64_s(B)
	goto z
aq:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if cT&8 != 0 {
		goto a8
	}
	if a4 < 1 {
		goto b
	}
	Q = v
a9:
	a5 = e + Q
	fv = *(*int32)(unsafe.Add(a, uint32(a5)))
	if fv != k {
		goto ba
	}
	cU = *(*int32)(unsafe.Add(a, uint32(a5+4)))
	if cU == base.I32_trunc_sat_f64_u(f) {
		w = Q
		goto d
	}
	by = int64(*(*uint8)(unsafe.Add(a, uint32(a5+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_s(cU)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = by
	eA = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eB
	fw = Fn10130(m, b+96, b+80)
	a = m.M
	if fw != 0 {
		w = Q
		goto d
	}
ba:
	cV = Q + 20
	if cV < cN {
		Q = cV
		goto a9
	}
	goto b
ar:
	cQ = cO
	goto as
a8:
	if cT&32 == 0 {
		goto bb
	}
	a6 = e + v
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+19)))
	ao = a7 & 31
	cW = int32(1) << (uint(a7) % 32)
	if cW < 16 {
		ap = 0
		goto B
	}
	if 15 < uint32(ao) {
		goto bc
	}
	q = base.F64_convert_i32_u(int32(5) << (uint(ao) % 32))
bd:
	if base.F64_gt(q, float64(-2.147483649e+09)) == 0 {
		goto C
	}
	if base.F64_lt(q, float64(2.147483648e+09)) == 0 {
		goto C
	}
	ap = base.I32_trunc_sat_f64_s(q)
B:
	a8 = int32(int64(a6) + int64(int32(20)<<(uint(a7)%32)))
	if ap == 0 {
		goto be
	}
	base.MemoryFill(m, a8, int32(0), ap)
be:
	if a3 < 1 {
		goto bf
	}
	aq = 0
bg:
	fx = *(*int32)(unsafe.Add(a, uint32(a6+aq*20)))
	cZ = fx
bh:
	R = cZ & int32(int64(int32(2)<<(uint(ao)%32))+int64(int32(-1)))
	if cW < 32769 {
		goto bi
	}
	c0 = 2
	c1 = a8 + int32(uint32(R)>>(uint(c0)%32))*20 + R<<(uint(c0)%32)&12
	fy = *(*int32)(unsafe.Add(a, uint32(c1)))
	if fy != 0 {
		goto D
	}
	c2 = aq + 1
	*(*int32)(unsafe.Add(a, uint32(c1))) = c2
	a9 = c2
bj:
	if a9 != a3 {
		aq = a9
		goto bg
	}
bf:
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	fB = fA & 223
	*(*uint8)(unsafe.Add(a, uint32(j)+4)) = uint8(fB)
bb:
	c5 = e + v
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+19)))
	c6 = int32(int64(c5) + int64(int32(20)<<(uint(ba)%32)))
	c7 = k
bk:
	S = c7 & int32(int64(int32(2)<<(uint(ba)%32))+int64(int32(-1)))
	if int32(1)<<(uint(ba)%32) < 32769 {
		goto bl
	}
	c8 = 2
	fC = *(*int32)(unsafe.Add(a, uint32(c6+int32(uint32(S)>>(uint(c8)%32))*20+S<<(uint(c8)%32)&12)))
	bb = fC
bm:
	if bb == 0 {
		goto b
	}
	bc = v + -20 + bb*20
	bd = e + bc
	fE = *(*int32)(unsafe.Add(a, uint32(bd)))
	if fE != k {
		goto bn
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	if c9 == base.I32_trunc_sat_f64_u(f) {
		w = bc
		goto d
	}
	bz = int64(*(*uint8)(unsafe.Add(a, uint32(bd)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_s(c9)
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bz
	eC = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eD
	fF = Fn10130(m, b+128, b+112)
	a = m.M
	if fF != 0 {
		w = bc
		goto d
	}
bn:
	c7 = S + 1
	goto bk
C:
	if base.F64_lt(q, float64(0)) != 0 {
		goto bo
	}
	cX = 2147483647
bp:
	if base.F64_ne(q, q) != 0 {
		goto bq
	}
	cY = cX
br:
	ap = cY
	goto B
bc:
	q = base.F64_convert_i32_s(int32(10) << (uint(ao) % 32))
	goto bd
bo:
	cX = -2147483648
	goto bp
bq:
	cY = 0
	goto br
bs:
	c4 = aq + 1
	*(*uint16)(unsafe.Add(a, uint32(c3))) = uint16(c4)
	a9 = c4
	goto bj
D:
	cZ = R + 1
	goto bh
bi:
	c3 = a8 + R>>3*20 + R<<1&14
	fz = int32(*(*uint16)(unsafe.Add(a, uint32(c3))))
	if fz == 0 {
		goto bs
	}
	goto D
bl:
	fD = int32(*(*uint16)(unsafe.Add(a, uint32(c6+S>>3*20+S<<1&14))))
	bb = fD
	goto bm
a5:
	if am == 1 {
		goto b
	}
	dd = *(*int32)(unsafe.Add(a, _consts[30]))
	de = am * 24
	df = dd + de
	dg = e + df
	x = int32(*(*uint16)(unsafe.Add(a, uint32(dg)+6)))
	if 11 < uint32(x) {
		goto bt
	}
	if x == 0 {
		goto b
	}
	fL = *(*int32)(unsafe.Add(a, uint32(dg)+8))
	be = e + fL + 8
	bf = 0
bu:
	fM = *(*int32)(unsafe.Add(a, uint32(be)))
	if fM == k {
		goto bv
	}
	dh = bf + 1
	if x != dh {
		be = be + 12
		bf = dh
		goto bu
	}
	goto b
E:
	fX = *(*int32)(unsafe.Add(a, uint32(e+dB+de)+8))
	dC = e + fX + dA*12
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	if dD == base.I32_trunc_sat_f64_u(f) {
		goto e
	}
	bA = int64(*(*uint8)(unsafe.Add(a, uint32(dC+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_s(dD)
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bA
	eE = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eF
	fY = Fn10130(m, b+160, b+144)
	a = m.M
	if fY == 0 {
		goto b
	}
	goto e
bv:
	dA = bf + 1
	dB = dd
	goto E
bt:
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	bg = y + df
	di = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	as = 32
bw:
	at = as << 1
	if as < x<<1 {
		as = at
		goto bw
	}
	bh = as + -1
	if di != 0 {
		dq = di
		goto bx
	}
	if uint32(at) < 8193 {
		goto by
	}
	fN = Fn10019(m, at, 0)
	a = m.M
	T = fN
o:
	dl = 2147483647
	if uint32(T) < uint32(dl) {
		goto bz
	}
	av = dl
bA:
	if x < 1 {
		goto bB
	}
	bj = 0
bC:
	fT = *(*int32)(unsafe.Add(a, uint32(y+dj+8+bj*12)))
	dm = fT
bD:
	dn = dm & bh
	do = 1
	dp = y + av + dn<<(uint(do)%32)
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(dp))))
	if fU != 0 {
		dm = dn + do
		goto bD
	}
	bk = bj + 1
	*(*uint16)(unsafe.Add(a, uint32(dp))) = uint16(bk)
	if bk < x {
		bj = bk
		goto bC
	}
bB:
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = av
	dq = av
bx:
	dr = y + dq
	ds = k & bh
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(dr+ds<<1))))
	if dt == 0 {
		goto F
	}
	du = dt
	dv = ds
bE:
	dw = du & 65535
	fV = *(*int32)(unsafe.Add(a, uint32(y+dj+-4+dw*12)))
	if fV == k {
		goto bF
	}
	dx = 1
	dy = (dv + dx) & bh
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(dr+dy<<(uint(dx)%32)))))
	if dz == 0 {
		goto F
	}
	du = dz
	dv = dy
	goto bE
G:
	if bl == 0 {
		goto b
	}
	fW = *(*int32)(unsafe.Add(a, _consts[30]))
	dA = bl
	dB = fW
	goto E
by:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(at)>>3))+uint32(_consts[33]))))
	au = int32(*(*uint16)(unsafe.Add(a, uint32(dk<<1)+uint32(_consts[34]))))
	bi = dk * 12
	z = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[35])))
	fO = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[36])))
	if uint32(fO) <= uint32(z) {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[35]))) = z + au
	fP = 0
	fQ = *(*int32)(unsafe.Add(a, _consts[37]))
	fR = 254
	*(*uint8)(unsafe.Add(a, uint32(fQ+int32(uint32(z)>>4)))) = uint8(fR)
	if au == fP {
		T = z
		goto o
	}
	base.MemoryFill(m, y+z, int32(0), au)
	T = z
	goto o
bG:
	fS = Fn10019(m, au, 0)
	a = m.M
	T = fS
	goto o
bz:
	av = T
	goto bA
F:
	bl = 0
	goto G
bF:
	bl = dw
	goto G
a1:
	dE = -2147483648
	goto a2
a3:
	dF = 0
	goto a4
av:
	dH = cM
	goto aw
ax:
	bm = 2147483647
	goto ay
w:
	Fn9435(m, d+640, bq)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	goto aB
l:
	gi = *(*float64)(unsafe.Add(a, uint32(d)+640))
	dN = bp + base.I32_trunc_sat_f64_u(gi)
	eS = int64(*(*uint8)(unsafe.Add(a, uint32(dN)+5)))
	f5 = *(*int32)(unsafe.Add(a, uint32(dN)+8))
	dU = base.F64_convert_i32_s(f5)
	aD = eS
	goto aA
az:
	eQ = *(*int64)(unsafe.Add(a, uint32(d)+616))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(d)+608))
	*(*int64)(unsafe.Add(a, uint32(d))) = eR
	Fn9295(m, d+640, d)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(d)+648))
	if f4 != 7 {
		goto w
	}
	goto l
	goto l
}
func Fn9085(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Y, d7, d8, ba, bb, bc, d9, ea, o, bd, be, bf, eb, ec, aD, ed int64
	var bg, bh, ee, ef, eg, eh, bi, ei, ej, bj, aE, aF, p, bk, bl, ek int64
	var el, em, u, en, eo, bm, bn, bo, ep, eq, er, es, bp, et, eu, bq int64
	var aG, br, bs, ev, ew, ex, ey, ez, q, bt, bu, bv, eA, eB, bw, eC int64
	var eD, bx, eE, eF, eG, eH, eI, by, eJ, eK, bz, aH, bA, eL, eM, eN int64
	var eO, eP, aI, eQ, bB, bC, eR, eS, eT, eU, eV, eW, bD, eX, eY, bE int64
	var eZ, e0, e1, e2, bF, e3, e4, Z, e5, e6, e7, e8, e9, fa, fb, bG int64
	var bH, bI, fc, bJ, bK, aJ, bL, bM, bN, fd, bO, bP, aK int64
	var fe, b, e, c, bQ, bR, ff, bS, aa, fg, ab, ac, bT, E, bU, bV int32
	var F, bW, aL, fh, bX, aM, G, bY, bZ, v, f, fi, fj, fk, fl, b0 int32
	var b1, b2, fm, b3, ad, fn, ae, af, b4, H, b5, b6, I, b7, aN, fo int32
	var b8, aO, J, b9, ca, cb, fp, fq, fr, cc, fs, cd, ft, fu, fv, fw int32
	var ce, cf, cg, fx, ch, ag, fy, ah, ai, ci, K, cj, ck, L, cl, aP int32
	var fz, cm, aQ, N, cn, co, cp, fA, fB, fC, cq, fD, cr, cs, d, fE int32
	var fF, fG, fH, ct, cu, cv, fI, cw, aj, fJ, ak, al, cx, O, cy, cz int32
	var P, cA, aR, fK, cB, aS, Q, cC, cD, cE, fL, fM, fN, cF, fO, cG int32
	var aT, fP, fQ, fR, fS, fT, fU, aU, cH, cI, cJ, cK, am, h, an, cL int32
	var cM, cN, cO, cP, fV, w, R, fW, fX, fY, aV, fZ, cQ, aW, ao, f0 int32
	var f1, cR, f2, f3, f4, f5, cS, cT, aX, ap, f6, f7, cU, cV, f8, x int32
	var S, f9, ga, gb, aY, gc, cW, aZ, aq, gd, ge, cX, gf, gg, gh, gi int32
	var ar, as, at, cY, cZ, gj, gk, gl, c0, c1, gm, gn, gp, gq, c2, c3 int32
	var a0, c4, c5, c6, a1, c7, a2, c8, c9, da, db, au, dc, dd, de, av int32
	var df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, T, ds, dt int32
	var du, aw, dv, dw, dx, dy, dz, dA, a3, dB, ax, gr, dC, gs, gt, gu int32
	var gv, gw int32
	var gx, gy, ay, gz, az, dD, dE, dF, a4, gA, y, gB, aA, dG, dH, dI float64
	var a5, U, V, gC, aB, dJ, dK, gD, z, dL, a6, dM, dN, r, l, i float64
	var dO, dP, A, g, dQ, dR, gE, dS, a7, j, dT, a8, dU, gF, s, a9 float64
	var dV, dW, B, dX, dY, gG, k, dZ, n, C, d0, d1, W, X, D, t float64
	var d2, d3, d4, d5, d6, aC float64
	_, _, _, _, _, _ = fX, f2, f5, ga, gf, gi
	Y = 0
	fe = m.G0
	b = fe - 656
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = Y
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	gx = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = e + base.I32_trunc_sat_f64_u(gx)
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if bQ != -1 {
		v = bQ
		goto ac
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d8
	bR = b + 464
	ff = 0
	bS = *(*int32)(unsafe.Add(a, _consts[0]))
	gy = *(*float64)(unsafe.Add(a, uint32(bR)))
	aa = bS + base.I32_trunc_sat_f64_u(gy)
	fg = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(bS+(fg-ab)+-4)))
	if ff <= ac {
		goto ad
	}
	G = -1
g:
	bY = 0
	if bY < G {
		goto ae
	}
	bZ = bY
af:
	v = bZ
ac:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 80 < f {
		goto ag
	}
	if f == 67 {
		goto C
	}
	if f != 72 {
		goto D
	}
	fi = *(*int32)(unsafe.Add(a, uint32(c)))
	if fi == 0 {
		goto ah
	}
	fj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fj != 0 {
		goto ai
	}
ah:
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ba
d:
	be = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = be
h:
	bi = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bi
	ei = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ej
	bj = 4663697316467703808
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bi
	dE = *(*float64)(unsafe.Add(a, uint32(b)+624))
	aE = int64(*(*uint32)(unsafe.Add(a, uint32(b)+632)))
	cc = Fn10151(m, b+368, b+352)
	a = m.M
	if cc != 2 {
		cd = cc
		goto aj
	}
	if base.B2i32(aE != 2)&base.B2i32(aE != 1) != 0 {
		goto i
	}
	if aE == 2 {
		goto ak
	}
	dF = dE
al:
	if base.F64_ne(dF, float64(0)) != 0 {
		goto i
	}
	fs = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[47])))
	cd = base.B2i32(fs == 0)
aj:
	if cd == 0 {
		goto i
	}
	d = 1
	a5 = float64(1)
am:
	U = float64(3.33)
	V = float64(10)
	if v-d < 2 {
		l = U
		h = d
		i = V
		goto b
	}
	if 80 < f {
		goto an
	}
	if f == 67 {
		goto E
	}
	if f != 72 {
		goto F
	}
	fE = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(fE) <= uint32(d) {
		goto ao
	}
	fF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(d) < uint32(fF) {
		goto ap
	}
ao:
	br = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = br
e:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bu
j:
	by = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = by
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eK
	bz = 4658850669212467200
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = by
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+624))
	aH = int64(*(*uint32)(unsafe.Add(a, uint32(b)+632)))
	cF = Fn10151(m, b+144, b+128)
	a = m.M
	if cF != 2 {
		cG = cF
		goto aq
	}
	if base.B2i32(aH != 2)&base.B2i32(aH != 1) != 0 {
		l = U
		h = d
		i = V
		goto b
	}
	if aH == 2 {
		goto ar
	}
	dK = dJ
as:
	if base.F64_ne(dK, float64(0)) != 0 {
		l = U
		h = d
		i = V
		goto b
	}
	fO = *(*int32)(unsafe.Add(a, uint32(e)+3016))
	cG = base.B2i32(fO == 0)
aq:
	if cG == 0 {
		l = U
		h = d
		i = V
		goto b
	}
	aT = d + 1
	if f == 67 {
		goto at
	}
	if f != 195 {
		goto au
	}
	fP = *(*int32)(unsafe.Add(a, uint32(c)))
	if fP <= aT {
		goto av
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(c+aT)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(fQ)
	aU = b + 624
G:
	z = *(*float64)(unsafe.Add(a, uint32(aU)))
	if base.F64_lt(base.F64_abs(z), float64(9.223372036854776e+18)) == 0 {
		goto aw
	}
	cI = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(z))
ax:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 1
	dN = base.F64_convert_i32_s(cI | 32)
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = dN
	r = dN
ay:
	if base.F64_gt(r, float64(-2.147483649e+09)) == 0 {
		goto H
	}
	if base.F64_lt(r, float64(2.147483648e+09)) == 0 {
		goto H
	}
	am = base.I32_trunc_sat_f64_s(r)
az:
	if am == 98 {
		goto aA
	}
	if am == 111 {
		goto aB
	}
	if am != 120 {
		l = U
		h = d
		i = V
		goto b
	}
	l = float64(4)
	h = d | 2
	i = float64(16)
b:
	if h == 0 {
		goto aC
	}
	if v == h {
		goto aD
	}
aC:
	dO = float64(0)
	an = v - h
	if an < 13 {
		g = dO
		goto I
	}
	bD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bD
	dP = base.F64_mul(base.F64_mul(l, base.F64_convert_i32_u(an)), float64(0.03125))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = dP
	A = base.F64_add(base.F64_ceil(dP), float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = A
	if base.F64_gt(A, float64(3.3554433e+07)) != 0 {
		goto aE
	}
	if base.F64_gt(A, float64(-1)) == 0 {
		goto J
	}
	if base.F64_lt(A, float64(4.294967296e+09)) == 0 {
		goto J
	}
	cM = base.I32_trunc_sat_f64_u(A)
aF:
	cN = cM << 2
	cO = cN + 8
	if uint32(cO) < 8193 {
		goto aG
	}
	cP = 4
	fV = m.G0
	w = fV - 32
	m.G0 = w
	R = cO
K:
	fW = *(*int32)(unsafe.Add(a, _consts[32]))
	if fW != 0 {
		goto aH
	}
	Fn10023(m)
	a = m.M
	goto K
ad:
	bT = *(*int32)(unsafe.Add(a, uint32(aa)))
	if -1 < bT {
		aM = bT
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	if 83 <= E {
		goto aI
	}
	F = 1
l:
	bW = -1
	aL = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if bW < aL {
		goto aJ
	}
	if ac < ab {
		aM = bW
		goto k
	}
	ay = base.F64_floor(base.F64_div(base.F64_convert_i32_s(ac-ab), base.F64_convert_i32_u(F)))
	if base.F64_gt(ay, float64(-2.147483649e+09)) == 0 {
		goto L
	}
	if base.F64_lt(ay, float64(2.147483648e+09)) == 0 {
		goto L
	}
	G = base.I32_trunc_sat_f64_s(ay)
	goto g
k:
	G = aM
	goto g
aI:
	if !(85 <= uint32(E)) {
		F = 2
		goto l
	}
	if !(87 <= uint32(E)) {
		F = 4
		goto l
	}
	if E == 90 {
		goto aK
	}
	bU = 8
aL:
	if E == 89 {
		goto aM
	}
	bV = bU
aN:
	F = bV
	goto l
aK:
	bU = 4
	goto aL
aM:
	bV = 2
	goto aN
aJ:
	if ac < aL*F+ab {
		goto aO
	}
	bX = aL
aP:
	aM = bX
	goto k
L:
	fh = Fn10005(m, ay)
	a = m.M
	G = fh
	goto g
aO:
	bX = -1
	goto aP
ae:
	bZ = G
	goto af
D:
	bg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bg
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bh
	ee = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ef = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ee
	Fn9290(m, b+640, b+400, b+384)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eh
	goto h
aQ:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b1 != -1 {
		cb = b1
		goto aR
	}
	eb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ec
	b2 = b + 448
	fm = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[0]))
	gz = *(*float64)(unsafe.Add(a, uint32(b2)))
	ad = b3 + base.I32_trunc_sat_f64_u(gz)
	fn = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	af = *(*int32)(unsafe.Add(a, uint32(b3+(fn-ae)+-4)))
	if fm <= af {
		goto aS
	}
	J = -1
m:
	b9 = 0
	if b9 < J {
		goto aT
	}
	ca = b9
aU:
	cb = ca
aR:
	if cb != 0 {
		goto aV
	}
	aD = 0
	dD = float64(0)
aW:
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aD
	ed = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ed
	goto h
ai:
	fl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = *(*int64)(unsafe.Add(a, uint32(e+fl)))
	if o != 0 {
		goto aX
	}
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bd
	goto d
C:
	bb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bb
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bc
	d9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bb
	Fn9060(m, b+624, b+432, b+416)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	goto h
ag:
	if f == 81 {
		goto aQ
	}
	if f != 195 {
		goto D
	}
	goto C
a:
	return
aX:
	if !(18444492273895866367 < uint64(o)) {
		*(*int64)(unsafe.Add(a, uint32(b)+648)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+640)) = o
		goto d
	}
	if o&4398046511104 != 0 {
		b0 = b + 640
		*(*int64)(unsafe.Add(a, uint32(b0)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(b0))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto d
aS:
	b4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if -1 < b4 {
		aO = b4
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	if 83 <= H {
		goto aY
	}
	I = 1
o:
	b7 = -1
	aN = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if b7 < aN {
		goto aZ
	}
	if af < ae {
		aO = b7
		goto n
	}
	az = base.F64_floor(base.F64_div(base.F64_convert_i32_s(af-ae), base.F64_convert_i32_u(I)))
	if base.F64_gt(az, float64(-2.147483649e+09)) == 0 {
		goto M
	}
	if base.F64_lt(az, float64(2.147483648e+09)) == 0 {
		goto M
	}
	J = base.I32_trunc_sat_f64_s(az)
	goto m
n:
	J = aO
	goto m
aY:
	if !(85 <= uint32(H)) {
		I = 2
		goto o
	}
	if !(87 <= uint32(H)) {
		I = 4
		goto o
	}
	if H == 90 {
		goto a0
	}
	b5 = 8
a1:
	if H == 89 {
		goto a2
	}
	b6 = b5
a3:
	I = b6
	goto o
a0:
	b5 = 4
	goto a1
a2:
	b6 = 2
	goto a3
aZ:
	if af < aN*I+ae {
		goto a4
	}
	b8 = aN
a5:
	aO = b8
	goto n
M:
	fo = Fn10005(m, az)
	a = m.M
	J = fo
	goto m
a4:
	b8 = -1
	goto a5
aT:
	ca = J
	goto aU
aV:
	fp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(e+fp)+4)))
	aD = 1
	dD = base.F64_convert_i32_u(fq)
	goto aW
i:
	if 80 < f {
		goto a6
	}
	if f == 67 {
		goto N
	}
	if f != 72 {
		goto O
	}
	a4 = float64(0)
	aF = 0
	ft = *(*int32)(unsafe.Add(a, uint32(c)))
	if ft == 0 {
		u = aF
		y = a4
		goto c
	}
	fu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fu == 0 {
		u = aF
		y = a4
		goto c
	}
	fv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = *(*int64)(unsafe.Add(a, uint32(e+fv)))
	if p == 0 {
		u = aF
		y = a4
		goto c
	}
	if 18444492273895866367 < uint64(p) {
		goto a7
	}
	u = 1
	y = base.F64_reinterpret_i64(p)
c:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = y
p:
	bp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bp
	et = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eu
	bq = 4663706112560726016
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bp
	dH = *(*float64)(unsafe.Add(a, uint32(b)+608))
	aG = int64(*(*uint32)(unsafe.Add(a, uint32(b)+616)))
	cq = Fn10151(m, b+256, b+240)
	a = m.M
	if cq != 2 {
		cr = cq
		goto a8
	}
	if base.B2i32(aG != 2)&base.B2i32(aG != 1) != 0 {
		goto q
	}
	if aG == 2 {
		goto a9
	}
	dI = dH
ba:
	if base.F64_ne(dI, float64(0)) != 0 {
		goto q
	}
	fD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[48])))
	cr = base.B2i32(fD == 0)
a8:
	if cr == 0 {
		goto q
	}
	cs = 1
bb:
	d = cs
	a5 = float64(0)
	goto am
ak:
	dF = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dE))
	goto al
O:
	bn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bn
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bo
	ep = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	eq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ep
	Fn9290(m, b+640, b+288, b+272)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = es
	goto p
bc:
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	if cf != -1 {
		cp = cf
		goto bd
	}
	en = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eo
	cg = b + 336
	fx = 0
	ch = *(*int32)(unsafe.Add(a, _consts[0]))
	gB = *(*float64)(unsafe.Add(a, uint32(cg)))
	ag = ch + base.I32_trunc_sat_f64_u(gB)
	fy = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(ch+(fy-ah)+-4)))
	if fx <= ai {
		goto be
	}
	N = -1
r:
	cn = 0
	if cn < N {
		goto bf
	}
	co = cn
bg:
	cp = co
bd:
	if cp != 0 {
		goto bh
	}
	bm = 0
	dG = float64(0)
bi:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bm
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = dG
	goto p
a7:
	if p&4398046511104 == 0 {
		goto bj
	}
	ce = b + 640
	*(*int64)(unsafe.Add(a, uint32(ce)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ce))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
	em = *(*int64)(unsafe.Add(a, uint32(b)+648))
	gA = *(*float64)(unsafe.Add(a, uint32(b)+640))
	u = em
	y = gA
	goto c
N:
	bk = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bk
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bl
	ek = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bk
	Fn9060(m, b+608, b+320, b+304)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	goto p
a6:
	if f == 81 {
		goto bc
	}
	if f != 195 {
		goto O
	}
	goto N
bj:
	u = int64(uint64(p)>>43) & 255
	y = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto c
be:
	ci = *(*int32)(unsafe.Add(a, uint32(ag)))
	if -1 < ci {
		aQ = ci
		goto s
	}
	K = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	if 83 <= K {
		goto bk
	}
	L = 1
t:
	cl = -1
	aP = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if cl < aP {
		goto bl
	}
	if ai < ah {
		aQ = cl
		goto s
	}
	aA = base.F64_floor(base.F64_div(base.F64_convert_i32_s(ai-ah), base.F64_convert_i32_u(L)))
	if base.F64_gt(aA, float64(-2.147483649e+09)) == 0 {
		goto P
	}
	if base.F64_lt(aA, float64(2.147483648e+09)) == 0 {
		goto P
	}
	N = base.I32_trunc_sat_f64_s(aA)
	goto r
s:
	N = aQ
	goto r
bk:
	if !(85 <= uint32(K)) {
		L = 2
		goto t
	}
	if !(87 <= uint32(K)) {
		L = 4
		goto t
	}
	if K == 90 {
		goto bm
	}
	cj = 8
bn:
	if K == 89 {
		goto bo
	}
	ck = cj
bp:
	L = ck
	goto t
bm:
	cj = 4
	goto bn
bo:
	ck = 2
	goto bp
bl:
	if ai < aP*L+ah {
		goto bq
	}
	cm = aP
br:
	aQ = cm
	goto s
P:
	fz = Fn10005(m, aA)
	a = m.M
	N = fz
	goto r
bq:
	cm = -1
	goto br
bf:
	co = N
	goto bg
bh:
	fA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(e+fA)+4)))
	bm = 1
	dG = base.F64_convert_i32_u(fB)
	goto bi
q:
	cs = 0
	goto bb
a9:
	dI = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dH))
	goto ba
F:
	bx = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bx
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(d)
	eE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	eF = *(*int64)(unsafe.Add(a, uint32(l1)))
	eG = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eE
	Fn9290(m, b+640, b+176, b+160)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eI
	goto j
bs:
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	if cu != -1 {
		cE = cu
		goto bt
	}
	eA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eB
	cv = b + 224
	fI = 0
	cw = *(*int32)(unsafe.Add(a, _consts[0]))
	gC = *(*float64)(unsafe.Add(a, uint32(cv)))
	aj = cw + base.I32_trunc_sat_f64_u(gC)
	fJ = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	al = *(*int32)(unsafe.Add(a, uint32(cw+(fJ-ak)+-4)))
	if fI <= al {
		goto bu
	}
	Q = -1
u:
	cC = 0
	if cC < Q {
		goto bv
	}
	cD = cC
bw:
	cE = cD
bt:
	if uint32(cE) <= uint32(d) {
		goto bx
	}
	fL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(e+fL+d)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(fM)
by:
	eC = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eD
	goto j
ap:
	fH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int64)(unsafe.Add(a, uint32(e+fH+d<<3)))
	if q != 0 {
		goto bz
	}
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bt
	goto e
E:
	bs = 1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bs
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(d)
	ev = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ew = *(*int64)(unsafe.Add(a, uint32(l1)))
	ex = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ev
	Fn9060(m, b+640, b+208, b+192)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ez
	goto j
an:
	if f == 81 {
		goto bs
	}
	if f != 195 {
		goto F
	}
	goto E
bz:
	if !(18444492273895866367 < uint64(q)) {
		*(*int64)(unsafe.Add(a, uint32(b)+648)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+640)) = q
		goto e
	}
	if q&4398046511104 != 0 {
		ct = b + 640
		*(*int64)(unsafe.Add(a, uint32(ct)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ct))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto e
bu:
	cx = *(*int32)(unsafe.Add(a, uint32(aj)))
	if -1 < cx {
		aS = cx
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	if 83 <= O {
		goto bA
	}
	P = 1
w:
	cA = -1
	aR = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	if cA < aR {
		goto bB
	}
	if al < ak {
		aS = cA
		goto v
	}
	aB = base.F64_floor(base.F64_div(base.F64_convert_i32_s(al-ak), base.F64_convert_i32_u(P)))
	if base.F64_gt(aB, float64(-2.147483649e+09)) == 0 {
		goto Q
	}
	if base.F64_lt(aB, float64(2.147483648e+09)) == 0 {
		goto Q
	}
	Q = base.I32_trunc_sat_f64_s(aB)
	goto u
v:
	Q = aS
	goto u
bA:
	if !(85 <= uint32(O)) {
		P = 2
		goto w
	}
	if !(87 <= uint32(O)) {
		P = 4
		goto w
	}
	if O == 90 {
		goto bC
	}
	cy = 8
bD:
	if O == 89 {
		goto bE
	}
	cz = cy
bF:
	P = cz
	goto w
bC:
	cy = 4
	goto bD
bE:
	cz = 2
	goto bF
bB:
	if al < aR*P+ak {
		goto bG
	}
	cB = aR
bH:
	aS = cB
	goto v
Q:
	fK = Fn10005(m, aB)
	a = m.M
	Q = fK
	goto u
bG:
	cB = -1
	goto bH
bv:
	cD = Q
	goto bw
bx:
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bw
	goto by
ar:
	dK = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dJ))
	goto as
R:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aI
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eQ
	if base.I32_wrap_i64(aI) != 4 {
		goto bI
	}
	bB = 4629700416936869888
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bB
	bC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bC
	eR = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bC
	Fn9070(m, b+640, 7, b+64, b+48)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	eT = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eU
	gD = *(*float64)(unsafe.Add(a, uint32(b)+608))
	r = gD
	goto ay
at:
	bA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bA
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(aT)
	eL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	eM = *(*int64)(unsafe.Add(a, uint32(l1)))
	eN = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eL
	Fn8877(m, b+640, b+112, b+96)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eP
	goto R
au:
	Fn10017(m, 42, 6360)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
av:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = 9221120237041090560
	goto R
bI:
	if aI == 1 {
		aU = b + 624
		goto G
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eW
	Fn9067(m, b+640, b+80)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	aU = b + 640
	goto G
aw:
	if 9218868437227405311 < base.I64_reinterpret_f64(z)&9223372036854775807 {
		cH = 0
		goto bJ
	}
	dL = float64(4.294967296e+09)
	a6 = base.F64_copysign(base.F64_sub(z, base.F64_mul(base.F64_trunc(base.F64_mul(z, float64(2.3283064365386963e-10))), dL)), z)
	if base.F64_lt(a6, float64(0)) != 0 {
		goto bK
	}
	dM = a6
bL:
	cH = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dM))
bJ:
	cI = cH
	goto ax
bK:
	dM = base.F64_add(a6, dL)
	goto bL
H:
	if base.F64_lt(r, float64(0)) != 0 {
		goto bM
	}
	cJ = 2147483647
bN:
	if base.F64_ne(r, r) != 0 {
		goto bO
	}
	cK = cJ
bP:
	am = cK
	goto az
bM:
	cJ = -2147483648
	goto bN
bO:
	cK = 0
	goto bP
aA:
	l = float64(1)
	h = d | 2
	i = float64(2)
	goto b
aB:
	l = float64(3)
	h = d | 2
	i = float64(8)
	goto b
bQ:
	Fn10017(m, 44, 6432)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn10017(m, 42, 6504)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	Fn10017(m, 45, 6472)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	Fn10017(m, 44, 6432)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	if v <= h {
		D = float64(1)
		t = dO
		goto bR
	}
	dQ = float64(1)
	as = h
	dR = float64(0)
bS:
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Z
	e5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = e5
	if Z == 0 {
		goto S
	}
	gE = *(*float64)(unsafe.Add(a, uint32(b)+624))
	at = base.I32_trunc_sat_f64_u(gE)
	if Z != 7 {
		goto bT
	}
	if at == 0 {
		goto S
	}
bT:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 1
	dS = base.F64_convert_i32_s(as)
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = dS
	cY = base.I32_wrap_i64(Z)
	if cY == 67 {
		goto bU
	}
	if cY != 195 {
		goto bV
	}
	cZ = e + at
	gj = *(*int32)(unsafe.Add(a, uint32(cZ)))
	a7 = base.F64_convert_i32_s(gj)
	if base.F64_lt(dS, a7) == 0 {
		goto bW
	}
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(cZ+as)+4)))
	k = base.F64_convert_i32_u(gk)
f:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto T
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto T
	}
	a0 = base.I32_trunc_sat_f64_s(k)
bX:
	c4 = a0 | 32 + -87
	if c4 < 10 {
		goto bY
	}
	c5 = c4
bZ:
	c6 = a0 + -48
	if 9 < c6 {
		goto b0
	}
	a1 = c6
b1:
	dZ = base.F64_convert_i32_s(a1)
	if int32(uint32(a1)>>31)|base.F64_le(i, dZ) != 0 {
		goto bQ
	}
	n = base.F64_mul(i, dQ)
	C = base.F64_add(base.F64_mul(dR, i), dZ)
	if an < 13 {
		W = n
		X = C
		goto x
	}
	if base.F64_gt(base.F64_mul(i, n), float64(4.294967295e+09)) == 0 {
		W = n
		X = C
		goto x
	}
	bG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bG
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bG
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = n
	if base.F64_gt(g, float64(-1))&base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		a2 = base.I32_trunc_sat_f64_u(g)
		goto b2
	}
	if base.F64_gt(g, float64(0)) != 0 {
		goto b3
	}
	c7 = 0
b4:
	a2 = c7
b2:
	if base.F64_gt(n, float64(-1)) == 0 {
		goto U
	}
	if base.F64_lt(n, float64(4.294967296e+09)) == 0 {
		goto U
	}
	c9 = base.I32_trunc_sat_f64_u(n)
b5:
	if base.F64_gt(C, float64(-1)) == 0 {
		goto V
	}
	if base.F64_lt(C, float64(4.294967296e+09)) == 0 {
		goto V
	}
	db = base.I32_trunc_sat_f64_u(C)
b6:
	bH = base.I64_extend_i32_u(db)
	au = e + a2
	dc = *(*int32)(unsafe.Add(a, uint32(au)+4))
	dd = dc + 2
	if uint32(dd) < 3 {
		aJ = bH
		di = dc
		dj = dd
		goto b7
	}
	de = 2
	av = e + 8 + a2
	bI = bH
b8:
	fc = int64(*(*uint32)(unsafe.Add(a, uint32(av))))
	bJ = fc*base.I64_extend_i32_u(c9) + bI
	*(*uint32)(unsafe.Add(a, uint32(av))) = uint32(bJ)
	bK = int64(uint64(bJ) >> 32)
	df = de + 1
	dg = *(*int32)(unsafe.Add(a, uint32(au)+4))
	dh = dg + 2
	if uint32(df) < uint32(dh) {
		de = df
		av = av + 4
		bI = bK
		goto b8
	}
	aJ = bK
	di = dg
	dj = dh
b7:
	d0 = float64(1)
	d1 = float64(0)
	if aJ == 0 {
		W = d0
		X = d1
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = di + 1
	*(*uint32)(unsafe.Add(a, uint32(au+dj<<2))) = uint32(aJ)
	W = d0
	X = d1
x:
	dk = as + 1
	if dk != v {
		dQ = W
		as = dk
		dR = X
		goto bS
	}
	D = W
	t = X
bR:
	if 12 < an {
		goto b9
	}
	if base.F64_ne(a5, float64(0)) != 0 {
		goto ca
	}
	d2 = t
cb:
	aC = d2
y:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(l0))) = aC
	m.G0 = b + 656
	return
J:
	if base.F64_gt(A, float64(0)) != 0 {
		goto cc
	}
	cL = 0
cd:
	cM = cL
	goto aF
cc:
	cL = -1
	goto cd
z:
	*(*int32)(unsafe.Add(a, uint32(e+ar)+4)) = 0
	g = base.F64_convert_i32_u(ar)
	goto I
aG:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cN+15)>>3))+uint32(_consts[33]))))
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(cS<<1)+uint32(_consts[34]))))
	aX = cS * 12
	ap = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[35])))
	f6 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[36])))
	if uint32(f6) <= uint32(ap) {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[35]))) = ap + cT
	f7 = *(*int32)(unsafe.Add(a, _consts[37]))
	cU = 4
	*(*uint8)(unsafe.Add(a, uint32(f7+int32(uint32(ap)>>(uint(cU)%32))))) = uint8(cU)
	ar = ap
	goto z
cf:
	ar = cR
	goto z
cg:
	f2 = 0
	f3 = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(w+16))) = f3
	*(*int32)(unsafe.Add(a, uint32(w))) = R
	e0 = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = int64(uint64(e0) >> 20)
	f4 = *(*int32)(unsafe.Add(a, _consts[40]))
	f5 = Fn9991(m, f4, 33555012, w)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	m.G0 = w + 32
	goto cf
ch:
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[35]))) = ao + cQ
	f1 = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*uint8)(unsafe.Add(a, uint32(f1+int32(uint32(ao)>>4)))) = uint8(cP)
	cR = ao
	goto W
aH:
	fX = 0
	eX = *(*int64)(unsafe.Add(a, _consts[41]))
	eY = *(*int64)(unsafe.Add(a, _consts[42]))
	bE = eX + eY
	eZ = Fn10050(m)
	a = m.M
	if bE < eZ {
		goto ci
	}
	*(*int64)(unsafe.Add(a, _consts[41])) = 0
	Fn10051(m, bE)
	a = m.M
ci:
	if !(uint32(R) < 8193) {
		fY = Fn10052(m, R, cP)
		a = m.M
		cR = fY
		goto W
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(R+7)>>3))+uint32(_consts[33]))))
	fZ = Fn10048(m, aV)
	a = m.M
	if fZ == 0 {
		goto cg
	}
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(aV<<1)+uint32(_consts[34]))))
	aW = aV * 12
	ao = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[35])))
	f0 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[36])))
	if uint32(f0) <= uint32(ao) {
		R = cQ
		goto K
	}
	goto ch
ce:
	cV = 4
	f8 = m.G0
	x = f8 - 32
	m.G0 = x
	S = cT
X:
	f9 = *(*int32)(unsafe.Add(a, _consts[32]))
	if f9 != 0 {
		goto cj
	}
	Fn10023(m)
	a = m.M
	goto X
ck:
	ar = cX
	goto z
cl:
	gf = 0
	gg = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(x+16))) = gg
	*(*int32)(unsafe.Add(a, uint32(x))) = S
	e4 = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = int64(uint64(e4) >> 20)
	gh = *(*int32)(unsafe.Add(a, _consts[40]))
	gi = Fn9991(m, gh, 33555012, x)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	m.G0 = x + 32
	goto ck
cm:
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[35]))) = aq + cW
	ge = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*uint8)(unsafe.Add(a, uint32(ge+int32(uint32(aq)>>4)))) = uint8(cV)
	cX = aq
	goto Y
cj:
	ga = 0
	e1 = *(*int64)(unsafe.Add(a, _consts[41]))
	e2 = *(*int64)(unsafe.Add(a, _consts[42]))
	bF = e1 + e2
	e3 = Fn10050(m)
	a = m.M
	if bF < e3 {
		goto cn
	}
	*(*int64)(unsafe.Add(a, _consts[41])) = 0
	Fn10051(m, bF)
	a = m.M
cn:
	if !(uint32(S) < 8193) {
		gb = Fn10052(m, S, cV)
		a = m.M
		cX = gb
		goto Y
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(S+7)>>3))+uint32(_consts[33]))))
	gc = Fn10048(m, aY)
	a = m.M
	if gc == 0 {
		goto cl
	}
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(aY<<1)+uint32(_consts[34]))))
	aZ = aY * 12
	aq = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[35])))
	gd = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[36])))
	if uint32(gd) <= uint32(aq) {
		S = cW
		goto X
	}
	goto cm
bU:
	e8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fb
	Fn8877(m, b+640, b+32, b+16)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	gG = *(*float64)(unsafe.Add(a, uint32(b)+640))
	k = gG
	goto f
bV:
	Fn10017(m, 42, 6360)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	gl = *(*int32)(unsafe.Add(a, uint32(b)+616))
	if gl != 1 {
		goto co
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+608))
	if base.F64_ge(j, float64(0)) == 0 {
		s = j
		goto A
	}
	if base.F64_lt(j, a7) == 0 {
		s = j
		goto A
	}
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto cp
	}
	c1 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
cq:
	dY = base.F64_add(base.F64_convert_i32_u(at), base.F64_convert_i32_s(c1))
cr:
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(dY))+4)))
	k = base.F64_convert_i32_u(gn)
	goto f
A:
	a9 = float64(0)
	if base.F64_gt(s, a9)|base.F64_lt(s, a9) != 1 {
		B = a9
		goto B
	}
	if base.F64_ne(base.F64_abs(s), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto cs
	}
	B = s
B:
	dX = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_lt(B, float64(0)) != 0 {
		k = dX
		goto f
	}
	if base.F64_ge(B, a7) != 0 {
		k = dX
		goto f
	}
	dY = base.F64_add(B, base.F64_convert_i32_u(at))
	goto cr
co:
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b))) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e7
	Fn9062(m, b+640, b)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	gF = *(*float64)(unsafe.Add(a, uint32(b)+640))
	s = gF
	goto A
cp:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		c0 = 0
		goto ct
	}
	dT = float64(4.294967296e+09)
	a8 = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), dT)), j)
	if base.F64_lt(a8, float64(0)) != 0 {
		goto cu
	}
	dU = a8
cv:
	c0 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dU))
ct:
	c1 = c0
	goto cq
cu:
	dU = base.F64_add(a8, dT)
	goto cv
cs:
	dV = float64(0)
	dW = base.F64_trunc(s)
	if base.F64_eq(dW, dV) != 0 {
		B = dV
		goto B
	}
	B = dW
	goto B
T:
	if base.F64_lt(k, float64(0)) != 0 {
		goto cw
	}
	c2 = 2147483647
cx:
	if base.F64_ne(k, k) != 0 {
		goto cy
	}
	c3 = c2
cz:
	a0 = c3
	goto bX
cw:
	c2 = -2147483648
	goto cx
cy:
	c3 = 0
	goto cz
bY:
	c5 = -1
	goto bZ
b0:
	a1 = c5
	goto b1
b3:
	c7 = -1
	goto b4
U:
	if base.F64_gt(n, float64(0)) != 0 {
		goto cA
	}
	c8 = 0
cB:
	c9 = c8
	goto b5
cA:
	c8 = -1
	goto cB
V:
	if base.F64_gt(C, float64(0)) != 0 {
		goto cC
	}
	da = 0
cD:
	db = da
	goto b6
cC:
	da = -1
	goto cD
b9:
	bL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bL
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = g
	dl = base.F64_gt(g, float64(-1)) & base.F64_lt(g, float64(4.294967296e+09))
	if dl != 1 {
		goto cE
	}
	dn = base.I32_trunc_sat_f64_u(g)
cF:
	if base.F64_gt(D, float64(-1)) == 0 {
		goto Z
	}
	if base.F64_lt(D, float64(4.294967296e+09)) == 0 {
		goto Z
	}
	dp = base.I32_trunc_sat_f64_u(D)
cG:
	if base.F64_gt(t, float64(-1)) == 0 {
		goto aa
	}
	if base.F64_lt(t, float64(4.294967296e+09)) == 0 {
		goto aa
	}
	dr = base.I32_trunc_sat_f64_u(t)
cH:
	bM = base.I64_extend_i32_u(dr)
	T = e + dn
	ds = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dt = ds + 2
	if uint32(dt) < 3 {
		aK = bM
		dy = ds
		dz = dt
		goto cI
	}
	du = 2
	aw = T + 8
	bN = bM
cJ:
	fd = int64(*(*uint32)(unsafe.Add(a, uint32(aw))))
	bO = fd*base.I64_extend_i32_u(dp) + bN
	*(*uint32)(unsafe.Add(a, uint32(aw))) = uint32(bO)
	bP = int64(uint64(bO) >> 32)
	dv = du + 1
	dw = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dx = dw + 2
	if uint32(dv) < uint32(dx) {
		du = dv
		aw = aw + 4
		bN = bP
		goto cJ
	}
	aK = bP
	dy = dw
	dz = dx
cI:
	if aK == 0 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = dy + 1
	*(*uint32)(unsafe.Add(a, uint32(T+dz<<2))) = uint32(aK)
cK:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = g
	if dl == 0 {
		goto cL
	}
	a3 = base.I32_trunc_sat_f64_u(g)
cM:
	dB = base.I32_trunc_sat_f64_s(a5)
	d3 = float64(0)
	ax = e + a3
	gr = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	switch gr {
	case 0:
		aC = d3
		goto y
	case 1:
		d4 = d3
		goto ab
	case 2:
		goto cN
	default:
	}
cO:
	*(*int32)(unsafe.Add(a, uint32(ax))) = dB
	aC = base.F64_add(base.F64_convert_i32_u(a3), float64(2.251799813685248e+15))
	goto y
ca:
	d2 = base.F64_neg(t)
	goto cb
cE:
	if base.F64_gt(g, float64(0)) != 0 {
		goto cP
	}
	dm = 0
cQ:
	dn = dm
	goto cF
cP:
	dm = -1
	goto cQ
Z:
	if base.F64_gt(D, float64(0)) != 0 {
		goto cR
	}
	do = 0
cS:
	dp = do
	goto cG
cR:
	do = -1
	goto cS
aa:
	if base.F64_gt(t, float64(0)) != 0 {
		goto cT
	}
	dq = 0
cU:
	dr = dq
	goto cH
cT:
	dq = -1
	goto cU
cL:
	if base.F64_gt(g, float64(0)) != 0 {
		goto cV
	}
	dA = 0
cW:
	a3 = dA
	goto cM
cV:
	dA = -1
	goto cW
ab:
	gs = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	d5 = base.F64_add(d4, base.F64_convert_i32_u(gs))
	if dB != 0 {
		goto cX
	}
	d6 = d5
cY:
	aC = d6
	goto y
cN:
	dC = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	if 524287 < uint32(dC) {
		goto cO
	}
	d4 = base.F64_mul(base.F64_convert_i32_u(dC), float64(4.294967296e+09))
	goto ab
cX:
	d6 = base.F64_neg(d5)
	goto cY
}
func Fn9207(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, x, dk, aj, dl, dm, bh, y, dn, aa, L, bi, bj, bk, do, bl int64
	var z, bm, bn, bo, dp, dq, dr, ds, A, dt, ak, du, dv, bp, bq, br int64
	var al, dw, dx, bs, bt, am, dy, dz, dA, dB, bu, dC, dD, bv, dE, dF int64
	var N, O, dG, dH, bw, B, bx, dI, dJ, dK, dL, dM, dN, dO, dP, dQ int64
	var dR, by, bz, bA, aF, dS, bB, C, bC, bD, dT, dU, dV, dW, bE, D int64
	var bF, bG, E, bH, bI, dX, dY, dZ, d0, bJ, F, bK, bL, d1, d2, d3 int64
	var d4, bM, G, bN, bO, d5, d6, d7, d8, d9, ea, eb, bP, H, bQ, ec int64
	var ed, bR, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, bS, bT int64
	var bU, aG, eq, aH, er, es, bV, et, eu, ev, bW, ew, ex, ey, bX, I int64
	var bY, bZ, ez, eA, eB, eC, b0, eD, eE, eF, b1, eG, eH, eI, eJ, ab int64
	var b2, b3, b4, b5, eK, eL, b6, b7, eM int64
	var eN, b, g, h, e, eO, eP, eQ, b8, eR, an, eS, eT, b9, eU, ao int32
	var eV, eW, ca, cb, cc, cd, ce, eX, aI, eY, eZ, e0, cf, e1, e2, e3 int32
	var e4, cg, e5, l, e6, e7, e8, e9, fa, fb, aJ, fc, fd, fe, ch, ci int32
	var cj, c, ck, P, ff, fg, fh, cl, n, cm, cn, aK, fi, fj, fk, fl int32
	var fm, Q, co, fn, fo, cp, aL, cq, R, i, cr, cs, S, o, ct, aM int32
	var fp, fq, fr, fs, p, cu, cv, aN, ft, fu, fv, cw, cx, aO, cy, T int32
	var q, cz, aP, fw, fx, fy, fz, aQ, cA, U, r, cB, aR, fA, fB, fC int32
	var fD, aS, cC, V, s, cD, aT, fE, fF, fG, fH, cE, W, t, cF, aU int32
	var fI, fJ, fK, fL, cG, fM, cH, ap, fN, aq, ar, cI, ac, cJ, cK, ad int32
	var cL, aV, fO, cM, aW, as, cN, J, cO, cP, fP, cQ, at, fQ, au, av int32
	var cR, ae, cS, cT, af, aX, fR, aY, aZ, fS, cU, a0, cV, cW, cX, cY int32
	var cZ, c0, fT, fU, c1, a1, fV, fW, fX, fY, fZ, c2, X, u, c3, a2 int32
	var f0, f1, f2, f3, c4, aw, c5, c6, f4, c7, ax, f5, ay, az, c8, ag int32
	var c9, da, ah, a3, f6, a4, a5, f7, db, dc, f8, f9, ga, gb, gc int32
	var gd, ge, a6, a7, dd, a8, gf, K, gg, j, gh, a9, ba, de, bb, gi float64
	var k, bc, gj, Y, bd, be, bf, d, df, gk, Z, gl, gm, gn, aA, aB float64
	var gp, aC, v, dg, dh, bg, gq, di, dj, aD, gr, aE, w, gs, ai, gt float64
	f = 0
	eN = m.G0
	b = eN - 1296
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = f
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	gd = *(*float64)(unsafe.Add(a, uint32(l1)))
	h = base.I32_trunc_sat_f64_u(gd)
	e = g + h
	eO = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(eO) < 3 {
		goto c
	}
	eP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(eP) < 3 {
		goto c
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = *(*int64)(unsafe.Add(a, uint32(g+eQ)+16))
	if x == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(x) {
		goto Y
	}
	a7 = base.F64_reinterpret_i64(x)
Z:
	dd = float64(0)
	if base.F64_gt(a7, dd)|base.F64_lt(a7, dd) == 1 {
		goto C
	}
c:
	a8 = float64(0)
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if an == 0 {
		goto u
	}
	eS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if eS == 0 {
		goto u
	}
	eT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	y = *(*int64)(unsafe.Add(a, uint32(g+eT)))
	if y == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(y) {
		goto aa
	}
	aa = 1
	ao = an
	K = base.F64_reinterpret_i64(y)
v:
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = K
	if uint32(ao) < 4 {
		j = a8
		goto d
	}
	eV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(eV) < 4 {
		j = a8
		goto d
	}
	eW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	L = *(*int64)(unsafe.Add(a, uint32(g+eW)+24))
	if L == 0 {
		j = a8
		goto d
	}
	if 18444492273895866367 < uint64(L) {
		goto ab
	}
	j = base.F64_reinterpret_i64(L)
d:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto D
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto D
	}
	cd = base.I32_trunc_sat_f64_s(j)
ac:
	switch cd {
	case 0:
		goto ad
	default:
	case 4:
		goto ae
	}
	dr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ds
	Fn9149(m, b+1152, b+80)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(e2) < 3 {
		goto e
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(e3) < 3 {
		goto e
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	A = *(*int64)(unsafe.Add(a, uint32(g+e4)+16))
	if A == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(A) {
		goto af
	}
	ba = base.F64_reinterpret_i64(A)
ag:
	de = float64(0)
	if base.F64_gt(ba, de)|base.F64_lt(ba, de) == 1 {
		goto E
	}
e:
	b2 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = b2
	b3 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b2
	Fn10112(m, h, 2, b+48)
	a = m.M
	b4 = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = b4
	b5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b5
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eL
	Fn9303(m, b+1280, b+32, b+16, 344506837)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	b6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = b6
	b7 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = b7
	*(*int64)(unsafe.Add(a, uint32(b))) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b7
	gt = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	Fn10112(m, h, 2, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eM
	*(*float64)(unsafe.Add(a, uint32(l0))) = gt
b:
	m.G0 = b + 1296
	return
C:
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bh
	*(*int64)(unsafe.Add(a, uint32(l0))) = bh
	goto b
ah:
	if aj == 0 {
		goto c
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dm
	eR = Fn10003(m, b+768)
	a = m.M
	if eR == 0 {
		goto c
	}
	goto C
Y:
	if x&4398046511104 == 0 {
		goto ai
	}
	b8 = b + 1280
	*(*int64)(unsafe.Add(a, uint32(b8)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(b8))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	ge = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	a6 = ge
	aj = dk
aj:
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aj
	if 1 < uint64(aj+-1) {
		goto ah
	}
	a7 = a6
	goto Z
ai:
	a6 = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	aj = int64(uint64(x)>>43) & 255
	goto aj
u:
	aa = 0
	ao = an
	K = float64(0)
	goto v
aa:
	if y&4398046511104 != 0 {
		b9 = b + 1280
		*(*int64)(unsafe.Add(a, uint32(b9)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(b9))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
		eU = *(*int32)(unsafe.Add(a, uint32(e)))
		dn = *(*int64)(unsafe.Add(a, uint32(b)+1288))
		gf = *(*float64)(unsafe.Add(a, uint32(b)+1280))
		aa = dn
		ao = eU
		K = gf
		goto v
	}
	aa = int64(uint64(y)>>43) & 255
	ao = an
	K = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto v
ab:
	if L&4398046511104 != 0 {
		ca = b + 1280
		*(*int64)(unsafe.Add(a, uint32(ca)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ca))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(L)), float64(2.251799813685248e+15))
		gg = *(*float64)(unsafe.Add(a, uint32(b)+1280))
		j = gg
		goto d
	}
	j = base.F64_convert_i32_u(base.I32_wrap_i64(L))
	goto d
D:
	if base.F64_lt(j, float64(0)) != 0 {
		goto ak
	}
	cb = 2147483647
al:
	if base.F64_ne(j, j) != 0 {
		goto am
	}
	cc = cb
an:
	cd = cc
	goto ac
ak:
	cb = -2147483648
	goto al
am:
	cc = 0
	goto an
ad:
	l = base.I32_wrap_i64(aa)
	if l != 38 {
		goto ao
	}
	bq = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bq
	br = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bq
	Fn10112(m, h, 2, b+256)
	a = m.M
	al = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = al
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dx
	e6 = Fn9956(m, b+240, b+224, 0)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	if e6 == 0 {
		goto ap
	}
	bs = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bs
	*(*int64)(unsafe.Add(a, uint32(l0))) = bs
	goto b
ae:
	bi = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bi
	bj = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bi
	Fn10112(m, h, 2, b+128)
	a = m.M
	ce = base.I32_trunc_sat_f64_u(K)
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_u(ce)
	bk = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bk
	do = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = do
	Fn9148(m, b+1200, b+112)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	aI = g + ce
	eY = *(*int32)(unsafe.Add(a, uint32(aI)))
	if uint32(eY) < 3 {
		goto aq
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if 2 < uint32(eZ) {
		goto ar
	}
aq:
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bl
n:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bn
	Fn10112(m, h, 2, b+96)
	a = m.M
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dq
	goto b
a:
	return
ar:
	e0 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	z = *(*int64)(unsafe.Add(a, uint32(g+e0)+16))
	if z == 0 {
		bm = 0
		*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bm
		*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bm
		goto n
	}
	if !(18444492273895866367 < uint64(z)) {
		*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+1280)) = z
		goto n
	}
	if z&4398046511104 != 0 {
		cf = b + 1280
		*(*int64)(unsafe.Add(a, uint32(cf)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cf))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(z)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto n
E:
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bp
	*(*int64)(unsafe.Add(a, uint32(l0))) = bp
	goto b
as:
	if ak == 0 {
		goto e
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dv
	e5 = Fn10003(m, b+64)
	a = m.M
	if e5 == 0 {
		goto e
	}
	goto E
af:
	if A&4398046511104 == 0 {
		goto at
	}
	cg = b + 1280
	*(*int64)(unsafe.Add(a, uint32(cg)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(cg))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(A)), float64(2.251799813685248e+15))
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	gh = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	a9 = gh
	ak = dt
au:
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ak
	if 1 < uint64(ak+-1) {
		goto as
	}
	ba = a9
	goto ag
at:
	a9 = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	ak = int64(uint64(A)>>43) & 255
	goto au
ao:
	bb = float64(0)
	fc = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(fc) < 2 {
		k = bb
		goto f
	}
	fd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(fd) < 2 {
		k = bb
		goto f
	}
	fe = *(*int32)(unsafe.Add(a, uint32(e)+4))
	N = *(*int64)(unsafe.Add(a, uint32(g+fe)+8))
	if N == 0 {
		k = bb
		goto f
	}
	if 18444492273895866367 < uint64(N) {
		goto av
	}
	k = base.F64_reinterpret_i64(N)
f:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto F
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto F
	}
	c = base.I32_trunc_sat_f64_s(k)
aw:
	if 1 < uint32(l+-11) {
		goto ax
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 72
	ck = g + base.I32_trunc_sat_f64_u(K)
	P = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_s(P)
	bc = float64(0)
	ff = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(ff) < 8 {
		Y = bc
		goto g
	}
	fg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(fg) < 8 {
		Y = bc
		goto g
	}
	fh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	O = *(*int64)(unsafe.Add(a, uint32(g+fh)+56))
	if O == 0 {
		Y = bc
		goto g
	}
	if 18444492273895866367 < uint64(O) {
		goto ay
	}
	Y = base.F64_reinterpret_i64(O)
g:
	if P == base.I32_trunc_sat_f64_u(Y) {
		Q = c
		goto az
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dH
	n = b + 1168
	cm = 7
	cn = *(*int32)(unsafe.Add(a, _consts[0]))
	aK = cn + h
	fi = *(*int32)(unsafe.Add(a, uint32(aK)))
	if uint32(fi) <= uint32(cm) {
		goto aA
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if uint32(cm) < uint32(fj) {
		goto aB
	}
aA:
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = bw
	*(*int64)(unsafe.Add(a, uint32(n))) = bw
o:
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dL
	fl = Fn8894(m, b+528, b+512, c)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dN
	Fn10112(m, h, 7, b+496)
	a = m.M
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dP
	Q = fl
az:
	bd = base.F64_convert_i32_s(Q)
	co = g + P
	fn = *(*int32)(unsafe.Add(a, uint32(co)))
	be = base.F64_convert_i32_u(fn)
	if base.F64_lt(bd, be) == 0 {
		i = Q
		d = bd
		goto w
	}
	fo = *(*int32)(unsafe.Add(a, uint32(co)+4))
	cp = g + fo
	dQ = *(*int64)(unsafe.Add(a, uint32(cp+Q<<3)))
	if dQ != -1 {
		i = Q
		d = bd
		goto w
	}
	aL = Q
aC:
	cq = aL + 1
	if cq < aL {
		goto aD
	}
	R = cq
aE:
	bf = base.F64_convert_i32_s(R)
	if base.F64_lt(bf, be) == 0 {
		i = R
		d = bf
		goto w
	}
	dR = *(*int64)(unsafe.Add(a, uint32(cp+R<<3)))
	if dR == -1 {
		aL = R
		goto aC
	}
	i = R
	d = bf
w:
	if base.F64_ge(d, be) == 0 {
		goto aF
	}
	by = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = by
	bz = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = by
	Fn10112(m, h, 2, b+480)
	a = m.M
	bA = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bA
	*(*int64)(unsafe.Add(a, uint32(l0))) = bA
	goto b
ap:
	bt = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bt
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bt
	Fn10112(m, h, 2, b+208)
	a = m.M
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = am
	Fn9957(m, b+1280, b+192)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dB
	e9 = Fn9958(m, b+176)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	if e9 != 0 {
		goto aG
	}
	aJ = b + 1280
aH:
	dE = *(*int64)(unsafe.Add(a, uint32(aJ)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(aJ)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dF
	goto b
aG:
	bu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bu
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dD
	bv = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bu
	Fn9303(m, b+1264, b+160, b+144, 344506837)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	aJ = b + 1264
	goto aH
av:
	if N&4398046511104 != 0 {
		ch = b + 1280
		*(*int64)(unsafe.Add(a, uint32(ch)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ch))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(N)), float64(2.251799813685248e+15))
		gi = *(*float64)(unsafe.Add(a, uint32(b)+1280))
		k = gi
		goto f
	}
	k = base.F64_convert_i32_u(base.I32_wrap_i64(N))
	goto f
F:
	if base.F64_lt(k, float64(0)) != 0 {
		goto aI
	}
	ci = 2147483647
aJ:
	if base.F64_ne(k, k) != 0 {
		goto aK
	}
	cj = ci
aL:
	c = cj
	goto aw
aI:
	ci = -2147483648
	goto aJ
aK:
	cj = 0
	goto aL
ax:
	if 11 < uint32(l+-80) {
		goto aM
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = em
	cG = b + 752
	fM = 0
	cH = *(*int32)(unsafe.Add(a, _consts[0]))
	gn = *(*float64)(unsafe.Add(a, uint32(cG)))
	ap = cH + base.I32_trunc_sat_f64_u(gn)
	fN = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(cH+(fN-aq)+-4)))
	if fM <= ar {
		goto aN
	}
	as = -1
x:
	if as <= -1 {
		goto aO
	}
aM:
	cN = base.I32_trunc_sat_f64_u(K)
	J = g + cN
	cO = *(*int32)(unsafe.Add(a, uint32(J)))
	if cO != -1 {
		a0 = cO
		goto aP
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = eo
	cP = b + 736
	aB = float64(0)
	fP = 0
	cQ = *(*int32)(unsafe.Add(a, _consts[0]))
	gp = *(*float64)(unsafe.Add(a, uint32(cP)))
	at = cQ + base.I32_trunc_sat_f64_u(gp)
	fQ = *(*int32)(unsafe.Add(a, uint32(at)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)+8))
	av = *(*int32)(unsafe.Add(a, uint32(cQ+(fQ-au)+-4)))
	if av < fP {
		v = aB
		goto p
	}
	cR = *(*int32)(unsafe.Add(a, uint32(at)))
	if -1 < cR {
		aZ = cR
		goto G
	}
	ep = *(*int64)(unsafe.Add(a, uint32(cP)+8))
	ae = base.I32_wrap_i64(ep)
	if 83 <= ae {
		goto aQ
	}
	af = 1
y:
	aX = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if -1 < aX {
		goto aR
	}
	if av < au {
		v = aB
		goto p
	}
	aC = base.F64_floor(base.F64_div(base.F64_convert_i32_s(av-au), base.F64_convert_i32_u(af)))
	if base.F64_gt(aC, float64(-2.147483649e+09)) == 0 {
		goto H
	}
	if base.F64_lt(aC, float64(2.147483648e+09)) == 0 {
		goto H
	}
	aY = base.I32_trunc_sat_f64_s(aC)
aS:
	if aY < 0 {
		v = aB
		goto p
	}
	aZ = aY
G:
	v = base.F64_convert_i32_u(aZ)
p:
	if base.F64_gt(v, float64(-2.147483649e+09)) == 0 {
		goto I
	}
	if base.F64_lt(v, float64(2.147483648e+09)) == 0 {
		goto I
	}
	cU = base.I32_trunc_sat_f64_s(v)
aT:
	a0 = cU
aP:
	if c < a0 {
		goto aU
	}
	bS = 2
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bS
	bT = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bS
	Fn10112(m, h, 2, b+720)
	a = m.M
	bU = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bU
	*(*int64)(unsafe.Add(a, uint32(l0))) = bU
	goto b
ay:
	if O&4398046511104 != 0 {
		cl = b + 1280
		*(*int64)(unsafe.Add(a, uint32(cl)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cl))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(O)), float64(2.251799813685248e+15))
		gj = *(*float64)(unsafe.Add(a, uint32(b)+1280))
		Y = gj
		goto g
	}
	Y = base.F64_convert_i32_u(base.I32_wrap_i64(O))
	goto g
aB:
	fk = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	B = *(*int64)(unsafe.Add(a, uint32(cn+fk+56)))
	if B == 0 {
		bx = 0
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = bx
		*(*int64)(unsafe.Add(a, uint32(n))) = bx
		goto o
	}
	if !(18444492273895866367 < uint64(B)) {
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(n))) = B
		goto o
	}
	if B&4398046511104 != 0 {
		Fn9998(m, n, B)
		a = m.M
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = int64(uint64(B)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_convert_i32_u(base.I32_wrap_i64(B))
	goto o
aD:
	R = 2147483647
	goto aE
aF:
	cr = 1
	df = base.F64_convert_i32_s(i + cr)
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = df
	aF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aF
	dS = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dS
	Fn10112(m, h, cr, b+464)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aF
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = df
	if l != 11 {
		goto aV
	}
	if -1 < i {
		S = i
		goto aW
	}
	if base.F64_gt(d, float64(0)) != 0 {
		goto aX
	}
	cs = 0
aY:
	S = cs
aW:
	if 2147483646 < uint32(S) {
		goto J
	}
	if base.F64_ne(d, base.F64_convert_i32_u(S)) != 0 {
		goto J
	}
	o = b + 1280
	ct = *(*int32)(unsafe.Add(a, _consts[0]))
	aM = ct + P
	fp = *(*int32)(unsafe.Add(a, uint32(aM)))
	if uint32(fp) <= uint32(S) {
		goto aZ
	}
	fq = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	if uint32(S) < uint32(fq) {
		goto a0
	}
aZ:
	bB = 0
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bB
	*(*int64)(unsafe.Add(a, uint32(o))) = bB
h:
	gk = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dW
	*(*float64)(unsafe.Add(a, uint32(l0))) = gk
	goto b
aV:
	p = b + 1280
	cu = 6
	cv = *(*int32)(unsafe.Add(a, _consts[0]))
	aN = cv + h
	ft = *(*int32)(unsafe.Add(a, uint32(aN)))
	if uint32(ft) <= uint32(cu) {
		goto a1
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if uint32(cu) < uint32(fu) {
		goto a2
	}
a1:
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = bE
	*(*int64)(unsafe.Add(a, uint32(p))) = bE
q:
	Z = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	if base.F64_gt(Z, float64(-2.147483649e+09)) == 0 {
		goto K
	}
	if base.F64_lt(Z, float64(2.147483648e+09)) == 0 {
		goto K
	}
	aO = base.I32_trunc_sat_f64_s(Z)
a3:
	if aO != 1 {
		goto a4
	}
	if -1 < i {
		T = i
		goto a5
	}
	if base.F64_gt(d, float64(0)) != 0 {
		goto a6
	}
	cy = 0
a7:
	T = cy
a5:
	if 2147483646 < uint32(T) {
		goto L
	}
	if base.F64_ne(d, base.F64_convert_i32_u(T)) != 0 {
		goto L
	}
	q = b + 1280
	cz = *(*int32)(unsafe.Add(a, _consts[0]))
	aP = cz + P
	fw = *(*int32)(unsafe.Add(a, uint32(aP)))
	if uint32(fw) <= uint32(T) {
		goto a8
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if uint32(T) < uint32(fx) {
		goto a9
	}
a8:
	bG = 0
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = bG
	*(*int64)(unsafe.Add(a, uint32(q))) = bG
i:
	gl = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d0
	*(*float64)(unsafe.Add(a, uint32(l0))) = gl
	goto b
aX:
	cs = -1
	goto aY
J:
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = d
	bD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bD
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bD
	dV = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dV
	Fn9290(m, b+1280, b+288, b+272)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	goto h
a0:
	fr = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	C = *(*int64)(unsafe.Add(a, uint32(ct+fr+S<<3)))
	if C == 0 {
		bC = 0
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = bC
		*(*int64)(unsafe.Add(a, uint32(o))) = bC
		goto h
	}
	if !(18444492273895866367 < uint64(C)) {
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(o))) = C
		goto h
	}
	if C&4398046511104 != 0 {
		Fn9998(m, o, C)
		a = m.M
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = int64(uint64(C)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto h
a2:
	fv = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	D = *(*int64)(unsafe.Add(a, uint32(cv+fv+48)))
	if D == 0 {
		bF = 0
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = bF
		*(*int64)(unsafe.Add(a, uint32(p))) = bF
		goto q
	}
	if !(18444492273895866367 < uint64(D)) {
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(p))) = D
		goto q
	}
	if D&4398046511104 != 0 {
		Fn9998(m, p, D)
		a = m.M
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto q
K:
	if base.F64_lt(Z, float64(0)) != 0 {
		goto ba
	}
	cw = 2147483647
bb:
	if base.F64_ne(Z, Z) != 0 {
		goto bc
	}
	cx = cw
bd:
	aO = cx
	goto a3
ba:
	cw = -2147483648
	goto bb
bc:
	cx = 0
	goto bd
a4:
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 72
	aQ = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_s(aQ)
	if aO != 2 {
		goto be
	}
	if -1 < i {
		U = i
		goto bf
	}
	if base.F64_gt(d, float64(0)) != 0 {
		goto bg
	}
	cA = 0
bh:
	U = cA
bf:
	if 2147483646 < uint32(U) {
		goto M
	}
	if base.F64_ne(d, base.F64_convert_i32_u(U)) != 0 {
		goto M
	}
	r = b + 1280
	cB = *(*int32)(unsafe.Add(a, _consts[0]))
	aR = cB + aQ
	fA = *(*int32)(unsafe.Add(a, uint32(aR)))
	if uint32(fA) <= uint32(U) {
		goto bi
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if uint32(U) < uint32(fB) {
		goto bj
	}
bi:
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = bJ
	*(*int64)(unsafe.Add(a, uint32(r))) = bJ
j:
	gm = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d4
	*(*float64)(unsafe.Add(a, uint32(l0))) = gm
	goto b
a6:
	cy = -1
	goto a7
L:
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = d
	bI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bI
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bI
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dZ
	Fn9290(m, b+1280, b+320, b+304)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	goto i
a9:
	fy = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	E = *(*int64)(unsafe.Add(a, uint32(cz+fy+T<<3)))
	if E == 0 {
		bH = 0
		*(*int64)(unsafe.Add(a, uint32(q)+8)) = bH
		*(*int64)(unsafe.Add(a, uint32(q))) = bH
		goto i
	}
	if !(18444492273895866367 < uint64(E)) {
		*(*int64)(unsafe.Add(a, uint32(q)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(q))) = E
		goto i
	}
	if E&4398046511104 != 0 {
		Fn9998(m, q, E)
		a = m.M
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto i
be:
	aS = Fn10106(m, 0, 2)
	a = m.M
	if -1 < i {
		V = i
		goto bk
	}
	if base.F64_gt(d, float64(0)) != 0 {
		goto bl
	}
	cC = 0
bm:
	V = cC
bk:
	if 2147483646 < uint32(V) {
		goto N
	}
	if base.F64_ne(d, base.F64_convert_i32_u(V)) != 0 {
		goto N
	}
	s = b + 1184
	cD = *(*int32)(unsafe.Add(a, _consts[0]))
	aT = cD + P
	fE = *(*int32)(unsafe.Add(a, uint32(aT)))
	if uint32(fE) <= uint32(V) {
		goto bn
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if uint32(V) < uint32(fF) {
		goto bo
	}
bn:
	bM = 0
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = bM
	*(*int64)(unsafe.Add(a, uint32(s))) = bM
k:
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d9
	Fn10112(m, aS, 0, b+416)
	a = m.M
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = eb
	if -1 < i {
		W = i
		goto bp
	}
	if base.F64_gt(d, float64(0)) != 0 {
		goto bq
	}
	cE = 0
br:
	W = cE
bp:
	if 2147483646 < uint32(W) {
		goto O
	}
	if base.F64_ne(d, base.F64_convert_i32_u(W)) != 0 {
		goto O
	}
	t = b + 1280
	cF = *(*int32)(unsafe.Add(a, _consts[0]))
	aU = cF + aQ
	fI = *(*int32)(unsafe.Add(a, uint32(aU)))
	if uint32(fI) <= uint32(W) {
		goto bs
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if uint32(W) < uint32(fJ) {
		goto bt
	}
bs:
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = bP
	*(*int64)(unsafe.Add(a, uint32(t))) = bP
r:
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ed
bu:
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ek
	Fn10112(m, aS, 1, b+368)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(aS)
	goto b
bg:
	cA = -1
	goto bh
M:
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = d
	bL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bL
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bL
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d3
	Fn9290(m, b+1280, b+352, b+336)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	goto j
bj:
	fC = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	F = *(*int64)(unsafe.Add(a, uint32(cB+fC+U<<3)))
	if F == 0 {
		bK = 0
		*(*int64)(unsafe.Add(a, uint32(r)+8)) = bK
		*(*int64)(unsafe.Add(a, uint32(r))) = bK
		goto j
	}
	if !(18444492273895866367 < uint64(F)) {
		*(*int64)(unsafe.Add(a, uint32(r)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(r))) = F
		goto j
	}
	if F&4398046511104 != 0 {
		Fn9998(m, r, F)
		a = m.M
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = int64(uint64(F)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(r))) = base.F64_convert_i32_u(base.I32_wrap_i64(F))
	goto j
bl:
	cC = -1
	goto bm
N:
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = d
	bO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bO
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bO
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d7
	Fn9290(m, b+1184, b+448, b+432)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	goto k
bo:
	fG = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	G = *(*int64)(unsafe.Add(a, uint32(cD+fG+V<<3)))
	if G == 0 {
		bN = 0
		*(*int64)(unsafe.Add(a, uint32(s)+8)) = bN
		*(*int64)(unsafe.Add(a, uint32(s))) = bN
		goto k
	}
	if !(18444492273895866367 < uint64(G)) {
		*(*int64)(unsafe.Add(a, uint32(s)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(s))) = G
		goto k
	}
	if G&4398046511104 != 0 {
		Fn9998(m, s, G)
		a = m.M
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = int64(uint64(G)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(s))) = base.F64_convert_i32_u(base.I32_wrap_i64(G))
	goto k
bq:
	cE = -1
	goto br
O:
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = d
	bR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bR
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bR
	eg = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eg
	Fn9290(m, b+1280, b+400, b+384)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ei
	goto bu
bt:
	fK = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	H = *(*int64)(unsafe.Add(a, uint32(cF+fK+W<<3)))
	if H == 0 {
		bQ = 0
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = bQ
		*(*int64)(unsafe.Add(a, uint32(t))) = bQ
		goto r
	}
	if !(18444492273895866367 < uint64(H)) {
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(t))) = H
		goto r
	}
	if H&4398046511104 != 0 {
		Fn9998(m, t, H)
		a = m.M
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = int64(uint64(H)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(t))) = base.F64_convert_i32_u(base.I32_wrap_i64(H))
	goto r
aO:
	Fn10017(m, 42, 5520)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	cI = *(*int32)(unsafe.Add(a, uint32(ap)))
	if -1 < cI {
		aW = cI
		goto z
	}
	ac = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	if 83 <= ac {
		goto bv
	}
	ad = 1
A:
	cL = -1
	aV = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	if cL < aV {
		goto bw
	}
	if ar < aq {
		aW = cL
		goto z
	}
	aA = base.F64_floor(base.F64_div(base.F64_convert_i32_s(ar-aq), base.F64_convert_i32_u(ad)))
	if base.F64_gt(aA, float64(-2.147483649e+09)) == 0 {
		goto P
	}
	if base.F64_lt(aA, float64(2.147483648e+09)) == 0 {
		goto P
	}
	as = base.I32_trunc_sat_f64_s(aA)
	goto x
z:
	as = aW
	goto x
bv:
	if !(85 <= uint32(ac)) {
		ad = 2
		goto A
	}
	if !(87 <= uint32(ac)) {
		ad = 4
		goto A
	}
	if ac == 90 {
		goto bx
	}
	cJ = 8
by:
	if ac == 89 {
		goto bz
	}
	cK = cJ
bA:
	ad = cK
	goto A
bx:
	cJ = 4
	goto by
bz:
	cK = 2
	goto bA
bw:
	if ar < aV*ad+aq {
		goto bB
	}
	cM = aV
bC:
	aW = cM
	goto z
P:
	fO = Fn10005(m, aA)
	a = m.M
	as = fO
	goto x
bB:
	cM = -1
	goto bC
aQ:
	if !(85 <= uint32(ae)) {
		af = 2
		goto y
	}
	if !(87 <= uint32(ae)) {
		af = 4
		goto y
	}
	if ae == 90 {
		goto bD
	}
	cS = 8
bE:
	if ae == 89 {
		goto bF
	}
	cT = cS
bG:
	af = cT
	goto y
bD:
	cS = 4
	goto bE
bF:
	cT = 2
	goto bG
H:
	fR = Fn10005(m, aC)
	a = m.M
	aY = fR
	goto aS
aR:
	if aX*af+au <= av {
		aZ = aX
		goto G
	}
	v = aB
	goto p
I:
	fS = Fn10005(m, v)
	a = m.M
	cU = fS
	goto aT
aU:
	cV = 1
	cW = c + cV
	dg = base.F64_convert_i32_s(cW)
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = dg
	aG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aG
	eq = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eq
	Fn10112(m, h, cV, b+704)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aG
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = dg
	if l != 67 {
		goto Q
	}
	if a0 <= cW {
		goto Q
	}
	cX = J + c<<1
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(cX)+4)))
	if cY&64512 != 55296 {
		goto s
	}
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(cX)+6)))
	if cZ&-1024&65535 != 56320 {
		goto s
	}
	c0 = 2
	dh = base.F64_convert_i32_s(c + c0)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = dh
	aH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aH
	er = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = er
	fT = 1
	Fn10112(m, h, fT, b+544)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aH
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = dh
	fU = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	c1 = Fn10049(m, fU, 67)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	a1 = g + c1
	*(*uint16)(unsafe.Add(a, uint32(a1)+6)) = uint16(cZ)
	*(*uint16)(unsafe.Add(a, uint32(a1)+4)) = uint16(cY)
	*(*int32)(unsafe.Add(a, uint32(a1))) = c0
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(c1)
	goto b
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	*(*float64)(unsafe.Add(a, uint32(l0))) = ai
	goto b
R:
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	gs = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	ab = eJ
	ai = gs
	goto l
S:
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_s(c)
	b1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b1
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b1
	eI = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eI
	Fn9290(m, b+1280, b+608, b+592)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	goto R
bH:
	di = base.F64_convert_i32_s(c)
	if -1 < c {
		aw = c
		goto bI
	}
	if base.F64_gt(di, float64(0)) != 0 {
		goto bJ
	}
	c4 = 0
bK:
	aw = c4
bI:
	dj = float64(0)
	b0 = 0
	if base.F64_ne(di, base.F64_convert_i32_u(aw)) != 0 {
		ab = b0
		ai = dj
		goto l
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if c5 != -1 {
		dc = c5
		goto bL
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eE
	c6 = b + 688
	aD = float64(0)
	f4 = 0
	c7 = *(*int32)(unsafe.Add(a, _consts[0]))
	gr = *(*float64)(unsafe.Add(a, uint32(c6)))
	ax = c7 + base.I32_trunc_sat_f64_u(gr)
	f5 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	az = *(*int32)(unsafe.Add(a, uint32(c7+(f5-ay)+-4)))
	if az < f4 {
		w = aD
		goto t
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if -1 < c8 {
		a5 = c8
		goto T
	}
	eF = *(*int64)(unsafe.Add(a, uint32(c6)+8))
	ag = base.I32_wrap_i64(eF)
	if 83 <= ag {
		goto bM
	}
	ah = 1
B:
	a3 = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	if -1 < a3 {
		goto bN
	}
	if az < ay {
		w = aD
		goto t
	}
	aE = base.F64_floor(base.F64_div(base.F64_convert_i32_s(az-ay), base.F64_convert_i32_u(ah)))
	if base.F64_gt(aE, float64(-2.147483649e+09)) == 0 {
		goto U
	}
	if base.F64_lt(aE, float64(2.147483648e+09)) == 0 {
		goto U
	}
	a4 = base.I32_trunc_sat_f64_s(aE)
bO:
	if a4 < 0 {
		w = aD
		goto t
	}
	a5 = a4
T:
	w = base.F64_convert_i32_u(a5)
t:
	if base.F64_gt(w, float64(-2.147483649e+09)) == 0 {
		goto V
	}
	if base.F64_lt(w, float64(2.147483648e+09)) == 0 {
		goto V
	}
	db = base.I32_trunc_sat_f64_s(w)
bP:
	dc = db
bL:
	if uint32(dc) <= uint32(aw) {
		ab = b0
		ai = dj
		goto l
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(g+f8+aw)+4)))
	ab = 1
	ai = base.F64_convert_i32_u(f9)
	goto l
bQ:
	bg = base.F64_convert_i32_s(c)
	if -1 < c {
		X = c
		goto bR
	}
	if base.F64_gt(bg, float64(0)) != 0 {
		goto bS
	}
	c2 = 0
bT:
	X = c2
bR:
	if 2147483646 < uint32(X) {
		goto W
	}
	if base.F64_ne(bg, base.F64_convert_i32_u(X)) != 0 {
		goto W
	}
	u = b + 1184
	c3 = *(*int32)(unsafe.Add(a, _consts[0]))
	a2 = c3 + cN
	f0 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if uint32(f0) <= uint32(X) {
		goto bU
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	if uint32(X) < uint32(f1) {
		goto bV
	}
bU:
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = bX
	*(*int64)(unsafe.Add(a, uint32(u))) = bX
m:
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	gq = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	ab = eC
	ai = gq
	goto l
s:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(c)
	bW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bW
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bW
	ey = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ey
	Fn9060(m, b+1280, b+576, b+560)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	goto R
Q:
	if 80 < l {
		goto bW
	}
	if l == 67 {
		goto s
	}
	if l != 72 {
		goto S
	}
	fV = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(fV) <= uint32(c) {
		goto X
	}
	fW = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if uint32(fW) <= uint32(c) {
		goto X
	}
	fX = *(*int32)(unsafe.Add(a, uint32(J)+4))
	es = *(*int64)(unsafe.Add(a, uint32(g+fX+c<<3)))
	if es != 0 {
		goto bQ
	}
X:
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(c)
	bV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bV
	et = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bV
	ev = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ev
	Fn9290(m, l0, b+640, b+624)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	goto b
bW:
	if l == 81 {
		goto bH
	}
	if l != 195 {
		goto S
	}
	goto s
bS:
	c2 = -1
	goto bT
W:
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = bg
	bZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bZ
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bZ
	eB = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eB
	Fn9290(m, b+1184, b+672, b+656)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	goto m
bV:
	f2 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	I = *(*int64)(unsafe.Add(a, uint32(c3+f2+X<<3)))
	if I == 0 {
		bY = 0
		*(*int64)(unsafe.Add(a, uint32(u)+8)) = bY
		*(*int64)(unsafe.Add(a, uint32(u))) = bY
		goto m
	}
	if !(18444492273895866367 < uint64(I)) {
		*(*int64)(unsafe.Add(a, uint32(u)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(u))) = I
		goto m
	}
	if I&4398046511104 != 0 {
		Fn9998(m, u, I)
		a = m.M
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = int64(uint64(I)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(u))) = base.F64_convert_i32_u(base.I32_wrap_i64(I))
	goto m
bJ:
	c4 = -1
	goto bK
bM:
	if !(85 <= uint32(ag)) {
		ah = 2
		goto B
	}
	if !(87 <= uint32(ag)) {
		ah = 4
		goto B
	}
	if ag == 90 {
		goto bX
	}
	c9 = 8
bY:
	if ag == 89 {
		goto bZ
	}
	da = c9
b0:
	ah = da
	goto B
bX:
	c9 = 4
	goto bY
bZ:
	da = 2
	goto b0
U:
	f6 = Fn10005(m, aE)
	a = m.M
	a4 = f6
	goto bO
bN:
	if a3*ah+ay <= az {
		a5 = a3
		goto T
	}
	w = aD
	goto t
V:
	f7 = Fn10005(m, w)
	a = m.M
	db = f7
	goto bP
}
