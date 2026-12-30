package p28

import (
	base "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/p27"
	"unsafe"
)

func Fn101(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Z, K, d, l, bJ, aa, ab, p, ac, L, ad, q, ae, N, af, w float64
	var bK, bL, bM, bN, ag, ah, bO, bP, ai, bQ, aj, ak, bR, O, al, bS float64
	var bT, bU, bV, bW, am, f, an, r, ao, P, ap float64
	var c, aq, bX, bY, e, ar, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8 int64
	var b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, as, cj, ck, cl, Q, at int64
	var cm, cn, R, au, co, cp, av, aw, cq, cr, cs, ct, cu, cv, cw, cx int64
	var cy, x, cz, cA, cB, cC, cD, cE, ax, cF, cG, cH, cI, ay, cJ, cK int64
	var cL, cM, cN, cO, cP, az, cQ, cR, cS, cT, cU, cV, cW, aA, aB, cX int64
	var cY, cZ, c0, c1, c2, c3, S, c4, c5, c6, aC, c7, T, c8, aD, c9 int64
	var da, db, dc, dd, de, aE, df, dg, dh, aF, aG, aH, aI, di, dj, dk int64
	var dl, U, aJ, dm, dn, do, dp, dq, dr, ds, dt, aK, aL, aM, du, dv int64
	var dw, dx, dy, dz, aN, dA, dB, dC, dD, dE, dF, dG, dH, dI, aO, aP int64
	var dJ, dK, dL, dM, aQ, dN, aR, g, dO, dP, aS, aT, dQ, dR, dS, dT int64
	var dU, dV, dW, dX, aU, aV, dY, dZ, d0, d1, d2, aW, d3, d4, d5, aX int64
	var aY, n, aZ, a0, a1, d6, a2, a3, h, d7, d8, a4, a5, o, a6, a7 int64
	var a8, d9, a9, ba, i, ea, eb int64
	var ec, b, k, j, bb, ed, ee, bc, ef, bd, be, bf, eg, eh, ei, bg int32
	var bh, bi, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, y, ev int32
	var z, bj, ew, ex, ey, ez, bk, bl, V, A, eA, eB, eC, eD, s, eE int32
	var bm, B, bn, eF, eG, bo, bp, eH, eI, eJ, eK, eL, eM, bq, br, eN int32
	var eO, eP, eQ, C, eR, D, bs, eS, eT, eU, eV, bt, bu, W, E, eW int32
	var eX, eY, eZ, t, e0, bv, F, bw, e1, e2, bx, e3, e4, e5, e6, by int32
	var bz, bA, e7, bB, bC, bD, X, G, e8, e9, fa, u, H, bE, fb, fc int32
	var fd, fe, bF, bG, bH, Y, I, ff, fg, fh, v, J, bI, fi, fj, fk int32
	var fl, fm int32
	Z = float64(0)
	c = 0
	ec = m.G0
	b = ec - 2016
	m.G0 = b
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
	aq = 7
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(l2))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = c
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = bY
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	j = k + l1
	bb = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	K = base.F64_convert_i32_u(l1)
	d = Z
	e = aq
	l = Z
l:
	ar = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1992)))
	if ar != 7 {
		goto m
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	if base.I32_trunc_sat_f64_u(bJ) == 0 {
		goto g
	}
	aa = float64(0)
	if base.F64_gt(l, aa)|base.F64_lt(l, aa) != 1 {
		goto h
	}
	w = l
d:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ci
	Fn2612(m, b+2000, b+1200, 87784, 1360016)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = as
	cj = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = cj
	if as != 1 {
		goto i
	}
	bK = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	if base.F64_ne(bK, float64(10)) != 0 {
		goto i
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cl
	Fn2612(m, b+2000, b+1184, 87824, 1360088)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = Q
	at = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = at
	if base.I32_wrap_i64(Q) != 7 {
		goto n
	}
	bL = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	if base.I32_trunc_sat_f64_u(bL) == 0 {
		goto o
	}
n:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cn
	Fn2612(m, b+2000, b+1168, 87976, 1360160)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = R
	au = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = au
	if base.I32_wrap_i64(R) != 7 {
		goto p
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	if base.I32_trunc_sat_f64_u(bM) == 0 {
		f = d
		g = e
		goto b
	}
p:
	co = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cp
	Fn2612(m, b+2000, b+1152, 68448, 1360232)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aw
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aw
	bN = *(*float64)(unsafe.Add(a, uint32(j)+1448))
	cq = int64(*(*uint8)(unsafe.Add(a, uint32(j)+1456)))
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = cq
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = bN
	Fn2612(m, b+1888, b+1136, 87904, 1360304)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cu
	Fn2612(m, b+1872, b+1120, 4392, 1360376)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cy
	Fn2612(m, b+1840, b+1104, 4392, 1360448)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = x
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cE
	Fn1689(m, b+1824, b+1088, b+1072, b+1056, b+1040)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	if 1 < uint64(ax+-1) {
		goto q
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	ah = float64(0)
	if base.F64_gt(ag, ah)|base.F64_lt(ag, ah) != 1 {
		goto e
	}
	f = d
	g = e
b:
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dP
	Fn2612(m, b+2000, b+144, 4488, 1361096)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aS
	d = f
	e = g
	l = w
	goto l
r:
	Fn2501(m, 42, 67560)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bF = 72
	bG = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(bG<<1)+uint32(_consts[2]))))
	Y = bG * 12
	I = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[3])))
	ff = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[4])))
	if uint32(ff) <= uint32(I) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[3]))) = I + bH
	fg = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(fg+int32(uint32(I)>>4)))) = uint8(bF)
	v = I
u:
	J = k + v
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = v + 16
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(J))) = bI
	a4 = 4645515792190799872
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = a4
	a5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a4
	Fn2574(m, v, bI, b+304)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = 1
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = o
	a6 = 4645515792190799872
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = a6
	a7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = a7
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = base.F64_convert_i32_u(v)
	a8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d9
	Fn776(m, b+2000, b+288, b+272, b+256, b+240)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ba
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	Fn984(m, b+1440, b+224, b+208, b+192, b+176)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eb
	Fn2499(m, b+160)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bB = 72
	bC = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(bC<<1)+uint32(_consts[2]))))
	X = bC * 12
	G = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[3])))
	e8 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[4])))
	if uint32(e8) <= uint32(G) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[3]))) = G + bD
	e9 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(e9+int32(uint32(G)>>4)))) = uint8(bB)
	u = G
w:
	H = k + u
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = u + 16
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = bE
	aX = 4645515792190799872
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = aX
	aY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aX
	Fn2574(m, u, bE, b+816)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = 1
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = n
	aZ = 4645515792190799872
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = aZ
	a0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = a0
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = base.F64_convert_i32_u(u)
	a1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = a1
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d6
	Fn776(m, b+2000, b+800, b+784, b+768, b+752)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = a3
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = h
	Fn984(m, b+1616, b+736, b+720, b+704, b+688)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d8
	Fn2499(m, b+672)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if e == 7 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = 4607182418800017408
y:
	dQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dX
	Fn449(m, b+2000, l1, b+128, b+112, b+96, b+80)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
z:
	e4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if e4 == 0 {
		goto r
	}
	aU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aU
	aV = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aV
	dY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
	Fn1139(m, b+1744, b+64, b+48, -1554927784)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	if d0 == 1 {
		by = b + 1744
		goto A
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d2
	Fn1001(m, b+1312, b+32)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	by = b + 1312
A:
	r = *(*float64)(unsafe.Add(a, uint32(by)))
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) == 0 {
		goto B
	}
	bA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
C:
	aW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aW
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_s(bA | 262144)
	d3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b))) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	Fn1531(m, b+2000, b+16, 32800, b, 1363976, 1)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.B2i32(e != 7) | base.B2i32(base.I32_trunc_sat_f64_u(d) != 0))
	m.G0 = b + 2016
	return
j:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	if b5 == 1 {
		bd = b + 1968
		goto D
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = b7
	Fn1001(m, b+2000, b+1264)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	bd = b + 2000
D:
	p = *(*float64)(unsafe.Add(a, uint32(bd)))
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) == 0 {
		goto E
	}
	bf = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
F:
	if bf&524288 != 0 {
		w = float64(1)
		goto d
	}
	if bc == 0 {
		goto G
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = b9
	Fn1099(m, b+1952, b+1232)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
H:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	if ce == 1 {
		bg = b + 1952
		goto I
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cg
	Fn1001(m, b+2000, b+1216)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	bg = b + 2000
I:
	q = *(*float64)(unsafe.Add(a, uint32(bg)))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto J
	}
	bi = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
K:
	if bi&262144 != 0 {
		goto g
	}
	w = l
	goto d
h:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = b2
	Fn2612(m, b+2000, b+1280, 32800, 1359872)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = b4
	bc = 0
	goto j
m:
	ab = float64(0)
	if base.F64_gt(l, ab)|base.F64_lt(l, ab) == 1 {
		w = l
		goto d
	}
	if ar != 9 {
		goto h
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = b0
	Fn1099(m, b+1968, b+1296)
	a = m.M
	ed = m.ExcPending
	if ed == 0 {
		bc = 1
		goto j
	}
a:
	return
E:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		be = 0
		goto L
	}
	ac = float64(4.294967296e+09)
	L = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), ac)), p)
	if base.F64_lt(L, float64(0)) != 0 {
		goto M
	}
	ad = L
N:
	be = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ad))
L:
	bf = be
	goto F
M:
	ad = base.F64_add(L, ac)
	goto N
G:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cb
	Fn2612(m, b+2000, b+1248, 32800, 1359944)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = cd
	goto H
J:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		bh = 0
		goto O
	}
	ae = float64(4.294967296e+09)
	N = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), ae)), q)
	if base.F64_lt(N, float64(0)) != 0 {
		goto P
	}
	af = N
Q:
	bh = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(af))
O:
	bi = bh
	goto K
P:
	af = base.F64_add(N, ae)
	goto Q
i:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = c6
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(j)+464)))
	bQ = *(*float64)(unsafe.Add(a, uint32(j)+456))
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aC
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c7
	Fn2612(m, b+2000, b+656, 69792, 1360592)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = T
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = c8
	aj = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	ak = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	if aD != 1 {
		goto R
	}
	if T != 1 {
		f = d
		g = e
		goto b
	}
	if base.F64_eq(aj, ak) != 0 {
		goto f
	}
	f = d
	g = e
	goto b
e:
	if e != 7 {
		goto S
	}
	if base.I32_trunc_sat_f64_u(d) == 0 {
		goto T
	}
S:
	if e != 72 {
		goto U
	}
	es = *(*int32)(unsafe.Add(a, uint32(k+base.I32_trunc_sat_f64_u(d))+12))
	if es == 0 {
		goto V
	}
	cH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cI
	Fn2612(m, b+2000, b+944, 68512, 1360520)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	bO = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = bO
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ay
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cL = *(*int64)(unsafe.Add(a, uint32(l2)))
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cK
	Fn1682(m, b+2000, b+928, b+912, b+896)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
k:
	bP = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = c1
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = bP
	f = d
	g = e
	goto b
q:
	if ax == 0 {
		goto e
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cG
	er = Fn2487(m, b+1024)
	a = m.M
	if er != 0 {
		f = d
		g = e
		goto b
	}
	goto e
T:
	bk = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(bk<<1)+uint32(_consts[2]))))
	V = bk * 12
	A = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[3])))
	eA = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[4])))
	if uint32(eA) <= uint32(A) {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[3]))) = A + bl
	eB = *(*int32)(unsafe.Add(a, _consts[5]))
	eC = 72
	*(*uint8)(unsafe.Add(a, uint32(eB+int32(uint32(A)>>4)))) = uint8(eC)
	s = A
X:
	eE = 0
	bm = *(*int32)(unsafe.Add(a, _consts[0]))
	B = bm + s
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = eE
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 4
	bn = s + 16
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	base.MemoryFill(m, bm+bn, int32(0), int32(32))
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c3
	Fn2575(m, s, 0, b+832)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k+s))) = 1
	ai = base.F64_convert_i32_u(s)
	*(*float64)(unsafe.Add(a, uint32(l2))) = ai
	S = 72
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = S
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = c4
	f = ai
	g = S
	goto b
U:
	cT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cW
	Fn2612(m, b+1776, b+1008, 68512, 1480112)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aA
	cX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cY = *(*int64)(unsafe.Add(a, uint32(l2)))
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cX
	Fn1682(m, b+2000, b+992, b+976, b+960)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	goto k
V:
	y = Fn2481(m, bb, 72)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	z = k + y
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = y + 16
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = bj
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cP
	Fn2575(m, y, bj, b+880)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = 1
	az = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = az
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(y)
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cR = *(*int64)(unsafe.Add(a, uint32(l2)))
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cQ
	Fn1136(m, b+2000, b+864, b+848)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	goto k
W:
	eD = Fn2503(m, bl, 72)
	a = m.M
	s = eD
	goto X
f:
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = de
	Fn2612(m, b+1856, b+608, 87824, 1360664)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aE
	df = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = df
	if base.I32_wrap_i64(aE) != 7 {
		goto Y
	}
	bR = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	if base.I32_trunc_sat_f64_u(bR) == 0 {
		goto s
	}
Y:
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dh
	Fn2612(m, b+2000, b+592, 87936, 1360736)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aF
	Fn2612(m, b+2000, b+576, 87936, 1360808)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = aH
	di = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dj
	Fn2612(m, b+1808, b+560, 87936, 1360880)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dl
	Fn2612(m, b+2000, b+544, 87936, 1360952)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	U = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = O
	al = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	if aJ != 1 {
		goto Z
	}
	if U != 1 {
		goto c
	}
	if base.F64_ne(al, O) != 0 {
		goto c
	}
	f = d
	g = e
	goto b
R:
	bo = base.I32_wrap_i64(T)
	bp = base.I32_wrap_i64(aD)
	if bp&-129 != 67 {
		goto aa
	}
	if bo&-129 == 67 {
		goto ab
	}
aa:
	if bp != bo {
		f = d
		g = e
		goto b
	}
	if base.I32_trunc_sat_f64_u(aj) == base.I32_trunc_sat_f64_u(ak) {
		goto f
	}
	f = d
	g = e
	goto b
ab:
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dc
	eH = Fn2594(m, b+640, b+624)
	a = m.M
	if eH == 0 {
		f = d
		g = e
		goto b
	}
	goto f
c:
	if e != 7 {
		goto ac
	}
	if base.I32_trunc_sat_f64_u(d) == 0 {
		goto ad
	}
ac:
	if e != 72 {
		goto ae
	}
	eO = *(*int32)(unsafe.Add(a, uint32(k+base.I32_trunc_sat_f64_u(d))+12))
	if eO == 0 {
		goto af
	}
	dq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dt
	Fn2612(m, b+1760, b+432, 68512, 1361024)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = aL
	bS = *(*float64)(unsafe.Add(a, uint32(j)+440))
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(j)+448)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aM
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = bS
	du = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aM
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dw
	Fn1682(m, b+1792, b+416, b+400, b+384)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	f = d
	g = e
	goto b
Z:
	bq = base.I32_wrap_i64(U)
	br = base.I32_wrap_i64(aJ)
	if br&-129 != 67 {
		goto ag
	}
	if bq&-129 == 67 {
		goto ah
	}
ag:
	if br != bq {
		goto c
	}
	if base.I32_trunc_sat_f64_u(al) != base.I32_trunc_sat_f64_u(O) {
		goto c
	}
	f = d
	g = e
	goto b
ah:
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dp
	eN = Fn2594(m, b+528, b+512)
	a = m.M
	if eN != 0 {
		f = d
		g = e
		goto b
	}
	goto c
ad:
	bt = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(bt<<1)+uint32(_consts[2]))))
	W = bt * 12
	E = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[3])))
	eW = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[4])))
	if uint32(eW) <= uint32(E) {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[3]))) = E + bu
	eX = *(*int32)(unsafe.Add(a, _consts[5]))
	eY = 72
	*(*uint8)(unsafe.Add(a, uint32(eX+int32(uint32(E)>>4)))) = uint8(eY)
	t = E
aj:
	e0 = 0
	bv = *(*int32)(unsafe.Add(a, _consts[0]))
	F = bv + t
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = e0
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 4
	bw = t + 16
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	base.MemoryFill(m, bv+bw, int32(0), int32(32))
	bW = *(*float64)(unsafe.Add(a, uint32(j)+440))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = bW
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(j)+448)))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aQ
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dN
	Fn2575(m, t, 0, b+320)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	aR = 72
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aR
	am = base.F64_convert_i32_u(t)
	*(*float64)(unsafe.Add(a, uint32(l2))) = am
	*(*int32)(unsafe.Add(a, uint32(k+t))) = 1
	f = am
	g = aR
	goto b
ae:
	dF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dI
	Fn2612(m, b+2000, b+496, 68512, 1480184)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	bU = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = bU
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aO
	bV = *(*float64)(unsafe.Add(a, uint32(j)+440))
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = bV
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(j)+448)))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = aP
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aO
	dK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aP
	Fn1682(m, b+2000, b+480, b+464, b+448)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	f = d
	g = e
	goto b
af:
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = K
	dx = int64(*(*uint8)(unsafe.Add(a, uint32(j)+448)))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = dx
	bT = *(*float64)(unsafe.Add(a, uint32(j)+440))
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = bT
	C = Fn2481(m, bb, 72)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	D = k + C
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = C + 16
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = bs
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dz
	Fn2575(m, C, bs, b+368)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = 1
	aN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aN
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = base.F64_convert_i32_u(C)
	dA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dB = *(*int64)(unsafe.Add(a, uint32(l2)))
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dA
	Fn1136(m, b+2000, b+352, b+336)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = dE
	f = d
	g = e
	goto b
ai:
	eZ = Fn2503(m, bu, 72)
	a = m.M
	t = eZ
	goto aj
x:
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 2
	bx = base.I32_trunc_sat_f64_u(d)
	if bx != 0 {
		goto ak
	}
	an = float64(0)
al:
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = an
	if bx == 0 {
		goto z
	}
	goto y
ak:
	an = float64(1)
	goto al
B:
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		bz = 0
		goto am
	}
	ao = float64(4.294967296e+09)
	P = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), ao)), r)
	if base.F64_lt(P, float64(0)) != 0 {
		goto an
	}
	ap = P
ao:
	bz = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ap))
am:
	bA = bz
	goto C
an:
	ap = base.F64_add(P, ao)
	goto ao
v:
	fa = Fn2503(m, bD, bB)
	a = m.M
	u = fa
	goto w
t:
	fh = Fn2503(m, bH, bF)
	a = m.M
	v = fh
	goto u
}
func Fn212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var B, bT, b, aH, ai, aj, Q, ak, al, am, an, ao, bU, p, aI, E int32
	var aJ, C, w, x, D, bV, aK, bW, aL, aM, ap, R, bX, bY, bZ, b0 int32
	var S, b1, b2, T, aN, aO, aP, I, b3, b4, b5, b6, b7, aQ, aR, b8 int32
	var b9, aS, aq, ar, N, aT, ca, cb, aU, cc, aV, cd, aW, aX, U, V int32
	var W, X, Y, Z, as, ce, at, au, cf, aY, cg, ch, ci, aZ, av, aw int32
	var O, a0, cj, ck, a1, cl, a2, cm, a3, a4, c, aa, ab, g, i, j int32
	var f, a5, a6, n, o, cn, co, a7, cp, ac, J, cq, cr, d, a8, ax int32
	var cs, ct, cu, a9, cv, cw, cx, ba, K, cy, cz, e, bb, ay, cA, cB int32
	var cC, bc, cD, cE, cF, cG, cH, cI, cJ, cK, bd, cL, cM, cN, cO, be int32
	var cP, y, L, bf, z, r, s, q, A, bg, cQ, cR, cS, cT, cU, az int32
	var cV, cW, cX, cY, cZ, c0, bh, aA, c1, c2, c3, bi, bj, aB, bk, bl int32
	var c4, aC, c5, c6, c7, c8, c9, da, db, dc, dd int32
	var bm, aD, P, t, de, F, df, ad, ae, h, k, dg, bn, bo, dh, di float64
	var bp, dj, dk, bq, br, dl, dm, bs, bt, bu, bv, dn, do, dp, dq, dr float64
	var u, v, bw, ds, bx, by, dt, du, dv float64
	var l, bz, dw, dx, dy, dz, dA, bA, bB, dB, dC, bC, bD, dD, dE, dF int64
	var dG, bE, dH, dI, dJ, dK, dL, dM, af, dN, dO, dP, dQ, dR, aE, dS int64
	var ag, dT, dU, dV, dW, dX, dY, bF, dZ, d0, bG, G, bH, bI, d1, d2 int64
	var d3, d4, d5, d6, d7, aF, d8, d9, ea, eb, ec, ed, ee, bJ, H, bK int64
	var bL, ef, eg, eh, ei, ej, aG, ek, el, em, bM, bN, en, eo, ep, eq int64
	var er, es, bO, bP, et, eu, ev, ew, ex, ey, ez, ah, eA, eB, eC, eD int64
	var eE, eF, eG, eH, bQ, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS int64
	var eT, bR, eU, eV, eW, eX, eY, eZ, e0, e1, e2, bS int64
	_, _, _, _, _, _, _, _ = b7, b9, ca, cf, ci, cj, cJ, cP
	B = 0
	bm = float64(0)
	bT = m.G0
	b = bT - 1152
	m.G0 = b
	aH = -1
	aD = bm
	ai = B
	aj = B
	Q = B
	P = bm
	ak = B
	al = B
	am = B
	an = B
	ao = B
s:
	switch aH + -1 {
	case 0:
		ad = aD
		U = ai
		V = Q
		ae = P
		W = ak
		X = al
		Y = am
		Z = an
		as = ao
		goto h
	case 1:
		h = aD
		c = ai
		aa = aj
		ab = Q
		k = P
		g = ak
		i = al
		j = am
		f = an
		a5 = ao
		goto i
	default:
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = l
	t = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 37
	bU = *(*int32)(unsafe.Add(a, _consts[0]))
	p = bU + l1
	de = *(*float64)(unsafe.Add(a, uint32(p)+184))
	bz = int64(*(*uint8)(unsafe.Add(a, uint32(p)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bz
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = de
	aI = 1
	E = aj & aI
	*(*uint8)(unsafe.Add(a, uint32(b)+1110)) = uint8(E)
	aJ = Q & aI
	*(*uint8)(unsafe.Add(a, uint32(b)+1111)) = uint8(aJ)
	*(*float64)(unsafe.Add(a, uint32(b)+1112)) = P
	C = b + 1064
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = C
	w = p + 192
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = w
	x = p + 184
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = p
	D = b + 1080
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+1144)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bz
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dw
	Fn2612(m, b+1040, b+616, 67848, 1080800)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dy
	*(*float64)(unsafe.Add(a, uint32(b)+1112)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+1144)) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+1110)) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(b)+1111)) = uint8(aJ)
	aK = b + 1072
	bW = 2
	aL = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(aL<<1)+uint32(_consts[2]))))
	ap = aL * 12
	R = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[3])))
	bX = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[4])))
	if uint32(bX) <= uint32(R) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[3]))) = R + aM
	bY = *(*int32)(unsafe.Add(a, _consts[5]))
	bZ = 7
	*(*uint8)(unsafe.Add(a, uint32(bY+int32(uint32(R)>>4)))) = uint8(bZ)
	S = R
u:
	*(*int64)(unsafe.Add(a, uint32(aK)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aK))) = base.F64_convert_i32_u(S)
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[0]))
	T = b2 + S
	*(*uint16)(unsafe.Add(a, uint32(T)+2)) = uint16(bW)
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(b1)
	*(*int64)(unsafe.Add(a, uint32(T)+4)) = 65536
	aN = S + 16
	aO = 2147483647
	if uint32(aN) < uint32(aO) {
		goto v
	}
	aP = aO
w:
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = aP
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dA
	bA = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1096)))
	bB = 7
	I = base.B2i32(bA == bB)
	F = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	if bA != bB {
		goto x
	}
	if base.I32_trunc_sat_f64_u(F) == 0 {
		goto y
	}
x:
	*(*uint8)(unsafe.Add(a, uint32(b)+1111)) = uint8(I)
	*(*float64)(unsafe.Add(a, uint32(b)+1112)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+1144)) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+1110)) = uint8(E)
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dC
	Fn2612(m, b+896, b+600, 69320, 1080872)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bC
z:
	*(*uint8)(unsafe.Add(a, uint32(b)+1111)) = uint8(I)
	*(*float64)(unsafe.Add(a, uint32(b)+1112)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+1144)) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+1110)) = uint8(E)
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dG
	Fn1531(m, b+880, b+584, 69320, b+568, 1053080, 1)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = t
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(w))))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bE
	df = *(*float64)(unsafe.Add(a, uint32(x)))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = df
	if bE != 0 {
		goto A
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+1111)) = uint8(I)
	*(*float64)(unsafe.Add(a, uint32(b)+1112)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+1144)) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+1110)) = uint8(E)
	Fn2501(m, 42, 67560)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	dd = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dd == 0 {
		goto C
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e2
D:
	m.G0 = b + 1152
	return
a:
	c3 = int32(m.ExcTag)
	e0 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if c3 == 0 {
		goto E
	}
	m.ExcPending = 1
F:
	return
j:
	A = bf & 1
	if A != 0 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(q))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = 4607182418800017408
H:
	*(*float64)(unsafe.Add(a, uint32(b)+1112)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+1144)) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+1111)) = uint8(A)
	cQ = L & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1110)) = uint8(cQ)
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eH
	Fn2612(m, b+688, b+120, 69320, 1053152)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	ds = *(*float64)(unsafe.Add(a, uint32(b)+688))
	cS = *(*int32)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(q))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(base.B2i32(cS != 7) | base.B2i32(base.I32_trunc_sat_f64_u(ds) != 0))
I:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if 1 < uint64(bQ+-1) {
		goto J
	}
	bx = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	by = float64(0)
	if base.F64_gt(bx, by)|base.F64_lt(bx, by) == 1 {
		goto k
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = u
	bR = int64(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bR
	dt = *(*float64)(unsafe.Add(a, uint32(s)))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = dt
	if bR != 0 {
		goto K
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1112)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+1144)) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+1111)) = uint8(A)
	cZ = L & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1110)) = uint8(cZ)
	Fn2501(m, 42, 67560)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto e
L:
	cP = 0
	*(*int32)(unsafe.Add(a, _consts[8])) = at + -1
	eE = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = eE
	eF = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = eF
	u = ad
	y = U
	L = au
	bf = V
	v = ae
	z = W
	r = X
	s = Y
	q = Z
	goto j
i:
	if a5 != 0 {
		goto M
	}
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+1112)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1144)) = h
	a6 = 1
	n = aa & a6
	*(*uint8)(unsafe.Add(a, uint32(b)+1110)) = uint8(n)
	o = ab & a6
	*(*uint8)(unsafe.Add(a, uint32(b)+1111)) = uint8(o)
	dN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = af
	Fn1693(m, b+992, b+472, b+456)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = h
	dP = int64(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*int64)(unsafe.Add(a, uint32(g))) = dP
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = j
	dg = *(*float64)(unsafe.Add(a, uint32(j)))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = dg
	*(*uint8)(unsafe.Add(a, uint32(b)+1110)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+1111)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1144)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1112)) = k
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dR
	Fn2612(m, b+832, b+440, 67856, 1081016)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aE
	dS = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dS
	bn = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	if base.I32_wrap_i64(aE) == 7 {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = 4607182418800017408
O:
	*(*int64)(unsafe.Add(a, uint32(g))) = aE
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = bn
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1144)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1112)) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+1110)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+1111)) = uint8(o)
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ag
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dY
	Fn1689(m, b+800, b+424, b+408, b+392, b+376)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
P:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	ac = base.I32_wrap_i64(bF)
	if ac != 33 {
		goto Q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1112)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1144)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+1111)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+1110)) = uint8(n)
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d0
	J = b + 784
	cq = 0
	cr = m.G0
	d = cr - 48
	m.G0 = d
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	dh = *(*float64)(unsafe.Add(a, uint32(b+360)))
	ax = a8 + base.I32_trunc_sat_f64_u(dh)
	cs = *(*int32)(unsafe.Add(a, uint32(ax)))
	if cs == cq {
		goto R
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if ct != 0 {
		goto S
	}
R:
	bG = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bG
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bG
b:
	bI = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bI
	d1 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = d1
	a9 = base.I32_wrap_i64(bI)
	if a9 == 33 {
		goto T
	}
	if a9 != 6 {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(J))) = 4665034322607079424
l:
	m.G0 = d + 48
	*(*float64)(unsafe.Add(a, uint32(b)+1112)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1144)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+1111)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+1110)) = uint8(n)
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d5
	cv = Fn2593(m, b+344, 7576, 6)
	a = m.M
	bp = base.F64_convert_i32_s(cv)
V:
	*(*int64)(unsafe.Add(a, uint32(f))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = bp
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = d7
	dj = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	if base.F64_eq(dj, float64(0)) != 0 {
		goto W
	}
	dk = *(*float64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(g))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(base.B2i32(bF&4294967295 != 7) | base.B2i32(base.I32_trunc_sat_f64_u(dk) != 0))
W:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aF
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = d8
	if 1 < uint64(aF+-1) {
		goto X
	}
	bq = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	br = float64(0)
	if base.F64_gt(bq, br)|base.F64_lt(bq, br) == 1 {
		goto m
	}
g:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aG
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ek
	if 1 < uint64(aG+-1) {
		goto Y
	}
	bu = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	bv = float64(0)
	if base.F64_gt(bu, bv)|base.F64_lt(bu, bv) == 1 {
		goto n
	}
c:
	cI = *(*int32)(unsafe.Add(a, _consts[8]))
	be = cI + -1
Z:
	*(*int32)(unsafe.Add(a, _consts[8])) = be + -1
	u = h
	y = c
	L = aa
	bf = ab
	v = k
	z = g
	r = i
	s = j
	q = f
	goto j
h:
	ce = 0
	at = *(*int32)(unsafe.Add(a, _consts[8]))
	au = base.B2i32(as == ce)
	if as != 0 {
		goto L
	}
	cf = 0
	aY = at + 1
	*(*int32)(unsafe.Add(a, _consts[8])) = aY
	cg = *(*int32)(unsafe.Add(a, _consts[11]))
	if at < cg {
		a2 = aY
		goto o
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+1110)) = uint8(au)
	*(*float64)(unsafe.Add(a, uint32(b)+1112)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+1144)) = ad
	ch = V & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1111)) = uint8(ch)
	ci = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[8]))
	av = *(*int32)(unsafe.Add(a, _consts[11]))
	if aZ <= av {
		a0 = av
		goto aa
	}
	aw = av
ab:
	if aw != 0 {
		goto ac
	}
	O = 8
ad:
	if O < aZ {
		aw = O
		goto ab
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = O
	a0 = O
aa:
	cj = 0
	ck = *(*int32)(unsafe.Add(a, _consts[12]))
	a1 = Fn906(m, ck, a0*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[12])) = a1
	if a1 != 0 {
		goto ae
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	b0 = Fn2503(m, aM, 7)
	a = m.M
	S = b0
	goto u
v:
	aP = aN
	goto w
y:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = 0
	goto z
A:
	*(*uint8)(unsafe.Add(a, uint32(b)+1111)) = uint8(I)
	*(*float64)(unsafe.Add(a, uint32(b)+1112)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+1144)) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+1110)) = uint8(E)
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dK
	Fn1531(m, b+864, b+552, 67848, b+536, 1080944, 1)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[8]))
	aR = aQ + 1
	*(*int32)(unsafe.Add(a, _consts[8])) = aR
	dL = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dM
	b8 = *(*int32)(unsafe.Add(a, _consts[11]))
	if aQ < b8 {
		aV = aR
		goto p
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+1111)) = uint8(I)
	*(*float64)(unsafe.Add(a, uint32(b)+1112)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+1144)) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+1110)) = uint8(E)
	b9 = 0
	aS = *(*int32)(unsafe.Add(a, _consts[8]))
	aq = *(*int32)(unsafe.Add(a, _consts[11]))
	if aS <= aq {
		aT = aq
		goto af
	}
	ar = aq
ag:
	if ar != 0 {
		goto ah
	}
	N = 8
ai:
	if N < aS {
		ar = N
		goto ag
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = N
	aT = N
af:
	ca = 0
	cb = *(*int32)(unsafe.Add(a, _consts[12]))
	aU = Fn906(m, cb, aT*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[12])) = aU
	if aU != 0 {
		goto aj
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cd = *(*int32)(unsafe.Add(a, _consts[12]))
	aW = cd + aV*164 + -164
	aX = b + 636
	if aX == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX
	ad = t
	U = p
	V = I
	ae = F
	W = C
	X = w
	Y = x
	Z = D
	as = 0
	goto h
aj:
	cc = *(*int32)(unsafe.Add(a, _consts[8]))
	aV = cc
	goto p
ah:
	N = ar << 1
	goto ai
ak:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cm = *(*int32)(unsafe.Add(a, _consts[12]))
	a3 = cm + a2*164 + -164
	a4 = b + 636
	if a4 == 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(a3))) = a4
	h = ad
	c = U
	aa = au
	ab = V
	k = ae
	g = W
	i = X
	j = Y
	f = Z
	a5 = 0
	goto i
ae:
	cl = *(*int32)(unsafe.Add(a, _consts[8]))
	a2 = cl
	goto o
ac:
	O = aw << 1
	goto ad
al:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	*(*int64)(unsafe.Add(a, uint32(f))) = 37
	ez = int64(*(*uint8)(unsafe.Add(a, uint32(c)+208)))
	*(*int64)(unsafe.Add(a, uint32(g))) = ez
	cJ = 0
	cK = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, _consts[8])) = cK + -1
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = h
	dr = *(*float64)(unsafe.Add(a, uint32(c)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = dr
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = j
	bd = 1
	cL = aa & bd
	*(*uint8)(unsafe.Add(a, uint32(b)+1110)) = uint8(cL)
	cM = ab & bd
	*(*uint8)(unsafe.Add(a, uint32(b)+1111)) = uint8(cM)
	*(*float64)(unsafe.Add(a, uint32(b)+1112)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+1144)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = f
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ah
	eC = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eC
	eD = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eD
	Fn1682(m, b+704, b+520, b+504, b+488)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, _consts[8]))
	be = cO
	goto Z
N:
	*(*int64)(unsafe.Add(a, uint32(f))) = 2
	a7 = base.I32_trunc_sat_f64_u(bn)
	if a7 != 0 {
		goto am
	}
	bo = float64(0)
an:
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = bo
	if a7 == 0 {
		goto P
	}
	goto O
am:
	bo = float64(1)
	goto an
Q:
	bp = base.F64_convert_i32_u(base.B2i32(2 < uint32(ac&-5)) & base.B2i32(ac&-129 != 67))
	goto V
S:
	cu = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	G = *(*int64)(unsafe.Add(a, uint32(a8+cu)))
	if G == 0 {
		bH = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = bH
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = bH
		goto b
	}
	if !(18444492273895866367 < uint64(G)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = G
		goto b
	}
	if G&4398046511104 != 0 {
		Fn2482(m, d+32, G)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(G)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(G))
	goto b
U:
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(J))) = 4665051914793123840
	goto l
T:
	d2 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = d3
	Fn1283(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 195
	di = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(J))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(di))
	goto l
m:
	*(*float64)(unsafe.Add(a, uint32(b)+1112)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1144)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+1111)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+1110)) = uint8(n)
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ec
	Fn2612(m, b+976, b+312, 31232, 1081088)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+984))
	if ba != 33 {
		goto ao
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1112)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1144)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+1111)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+1110)) = uint8(n)
	ed = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ee
	K = b + 768
	cy = 0
	cz = m.G0
	e = cz - 48
	m.G0 = e
	bb = *(*int32)(unsafe.Add(a, _consts[0]))
	dl = *(*float64)(unsafe.Add(a, uint32(b+296)))
	ay = bb + base.I32_trunc_sat_f64_u(dl)
	cA = *(*int32)(unsafe.Add(a, uint32(ay)))
	if cA == cy {
		goto ap
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if cB != 0 {
		goto aq
	}
ap:
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = bJ
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bJ
d:
	bL = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bL
	ef = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ef
	bc = base.I32_wrap_i64(bL)
	if bc == 33 {
		goto ar
	}
	if bc != 6 {
		goto as
	}
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(K))) = 4665034322607079424
q:
	m.G0 = e + 48
	*(*float64)(unsafe.Add(a, uint32(b)+1112)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1144)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+1111)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+1110)) = uint8(n)
	ei = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ej
	cD = Fn2593(m, b+280, 7560, 8)
	a = m.M
	bt = base.F64_convert_i32_s(cD)
at:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = bt
	goto g
X:
	if aF == 0 {
		goto g
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1112)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1144)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+1111)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+1110)) = uint8(n)
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ea
	cw = Fn2487(m, b+328)
	a = m.M
	if cw == 0 {
		goto g
	}
	goto m
ao:
	if ba == 6 {
		goto au
	}
	bs = float64(0)
av:
	bt = bs
	goto at
aq:
	cC = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	H = *(*int64)(unsafe.Add(a, uint32(bb+cC)))
	if H == 0 {
		bK = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = bK
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = bK
		goto d
	}
	if !(18444492273895866367 < uint64(H)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = H
		goto d
	}
	if H&4398046511104 != 0 {
		Fn2482(m, e+32, H)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(H)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(H))
	goto d
as:
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(K))) = 4665051914793123840
	goto q
ar:
	eg = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = eh
	Fn1283(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 195
	dm = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(K))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dm))
	goto q
au:
	bs = float64(1)
	goto av
n:
	if ac != 32 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = c
	bM = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bM
	dn = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = dn
	bN = int64(*(*uint8)(unsafe.Add(a, uint32(c)+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bN
	do = *(*float64)(unsafe.Add(a, uint32(c)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = do
	*(*float64)(unsafe.Add(a, uint32(b)+1112)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+1110)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+1111)) = uint8(o)
	*(*float64)(unsafe.Add(a, uint32(b)+1144)) = h
	en = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bM
	eq = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bN
	Fn1421(m, b+752, b+168, b+152, b+136)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto c
Y:
	if aG == 0 {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1112)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1144)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+1111)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+1110)) = uint8(n)
	el = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = em
	cE = Fn2487(m, b+264)
	a = m.M
	if cE == 0 {
		goto c
	}
	goto n
aw:
	*(*float64)(unsafe.Add(a, uint32(b)+1112)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1144)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+1111)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+1110)) = uint8(n)
	er = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = es
	Fn2612(m, b+960, b+248, 31232, 1467152)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = c
	bO = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bO
	dp = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = dp
	bP = int64(*(*uint8)(unsafe.Add(a, uint32(c)+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bP
	dq = *(*float64)(unsafe.Add(a, uint32(c)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = dq
	*(*float64)(unsafe.Add(a, uint32(b)+1112)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+1110)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+1111)) = uint8(o)
	*(*float64)(unsafe.Add(a, uint32(b)+1144)) = h
	et = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bO
	ey = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bP
	Fn1689(m, b+736, b+232, b+216, b+200, b+184)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto c
G:
	*(*int64)(unsafe.Add(a, uint32(q))) = 2
	bg = base.I32_trunc_sat_f64_u(v)
	if bg != 0 {
		goto ax
	}
	bw = float64(0)
ay:
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = bw
	if bg == 0 {
		goto I
	}
	goto H
ax:
	bw = float64(1)
	goto ay
k:
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = eL
	*(*float64)(unsafe.Add(a, uint32(b)+1112)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+1144)) = u
	az = L & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1110)) = uint8(az)
	*(*uint8)(unsafe.Add(a, uint32(b)+1111)) = uint8(A)
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eN
	Fn2612(m, b+672, b+88, 69320, 1053224)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = eP
	cW = *(*int32)(unsafe.Add(a, uint32(b)+1048))
	if cW != 0 {
		goto az
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1112)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+1144)) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+1111)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(b)+1110)) = uint8(az)
	Fn2501(m, 42, 67560)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto e
J:
	if bQ == 0 {
		goto f
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1112)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+1144)) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+1111)) = uint8(A)
	cT = L & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1110)) = uint8(cT)
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eJ
	cU = Fn2487(m, b+104)
	a = m.M
	if cU == 0 {
		goto f
	}
	goto k
az:
	*(*float64)(unsafe.Add(a, uint32(b)+1112)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+1144)) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+1110)) = uint8(az)
	*(*uint8)(unsafe.Add(a, uint32(b)+1111)) = uint8(A)
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eT
	Fn1531(m, b+656, b+72, 69320, b+56, 1081160, 1)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto f
K:
	*(*float64)(unsafe.Add(a, uint32(b)+1112)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+1144)) = u
	bh = 1
	aA = L & bh
	*(*uint8)(unsafe.Add(a, uint32(b)+1110)) = uint8(aA)
	*(*uint8)(unsafe.Add(a, uint32(b)+1111)) = uint8(A)
	eU = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eX
	Fn1531(m, b+640, b+40, 67848, b+24, 1081232, bh)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if aA != 0 {
		goto B
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1112)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+1144)) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+1111)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(b)+1110)) = uint8(aA)
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eZ
	Fn2499(m, b+8)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto e
E:
	bi = int32(e0)
	m.G0 = b
	bj = *(*int32)(unsafe.Add(a, uint32(bi+4)))
	aB = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = b + 636
	bl = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	if bl == 0 {
		goto r
	}
	if bk == 0 {
		goto r
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if c4 == bk {
		goto aA
	}
	aC = 0
aB:
	if aC != 0 {
		du = *(*float64)(unsafe.Add(a, uint32(b)+1144))
		c5 = *(*int32)(unsafe.Add(a, uint32(b)+1140))
		c6 = *(*int32)(unsafe.Add(a, uint32(b)+1136))
		c7 = *(*int32)(unsafe.Add(a, uint32(b)+1132))
		c8 = *(*int32)(unsafe.Add(a, uint32(b)+1128))
		c9 = *(*int32)(unsafe.Add(a, uint32(b)+1124))
		dv = *(*float64)(unsafe.Add(a, uint32(b)+1112))
		da = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1111)))
		db = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1110)))
		aH = aC
		aD = du
		ai = c6
		aj = db
		Q = da
		P = dv
		ak = c9
		al = c8
		am = c7
		an = c5
		ao = bj
		goto s
	}
	Fn20(m, aB, bj)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	aC = bl
	goto aB
C:
	bS = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bS
	*(*int64)(unsafe.Add(a, uint32(l0))) = bS
	goto D
}
func Fn312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, Q, bK, bL, bM, bN, bO, bP, bQ, bR, H, bS, bT, bU, bV, R int64
	var S, T, bW, bX, bY, bZ, b0, b1, U, b2, b3, b4, b5, b6, b7, b8 int64
	var b9, ca, V, W, X, cb, cc, cd, Y, Z, ce, cf, cg, ch, aa, ab int64
	var s, ci, cj, ck, cl, ac, ad, I, J, ae, t, cm, cn, co, cp, cq int64
	var cr, cs, ct, af, cu, ag, cv, cw, cx, cy, cz, cA, ah, ai, u, cB int64
	var cC, aj, cD, cE, cF, cG, cH, ak, al, am, cI, cJ, cK, cL, cM, an int64
	var cN, ao, v, cO, cP, cQ, cR, ap, aq, w, cS, cT, cU, cV, cW, cX int64
	var ar, cY, cZ, as, c0, at, c1, c2, c3, c4, au, av, aw, c5, c6, x int64
	var c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm int64
	var dn, ax, do, ay, az, dp, dq, dr, ds, aA, dt, aB, du, dv, dw, aC int64
	var aD, i, aE, aF, aG, dx, aH, aI, f, dy, dz, aJ, dA, dB, dC, aK int64
	var dD, aL, aM, dE, dF, dG, dH, aN, aO, j, aP, aQ, aR, dI, aS, aT int64
	var g, dJ, dK int64
	var dL, b, h, aU, aV, K, y, dM, dN, dO, dP, e, dQ, aW, dR, aX int32
	var dS, c, dT, aY, dU, aZ, a0, dV, dW, dX, dY, dZ, d0, d1, d2, z int32
	var d3, A, a1, d4, d5, d6, d7, o, a2, d8, a3, a4, a5, a6, d9, ea int32
	var a7, a8, eb, ec, a9, ed, ba, bb, ee, ef, eg, eh, ei, ej, ek, el int32
	var p, l, em, k, bc, bd, en, B, eo, ep, eq, be, bf, er, es, bg int32
	var bh, et, bi, bj, eu, ev, ew, ex, bk, ey, ez, eA, eB, eC, eD, eE int32
	var eF, eG, eH, n, L, bl, eI, bm, eJ, bn, bo, eK, eL, bp, bq, eM int32
	var eN, br, bs, bt, N, C, eO, eP, eQ, q, D, bu, eR, eS, eT, eU int32
	var eV, eW, eX, eY, eZ, e0, e1, O, bv, bw, bx, P, E, e2, e3, e4 int32
	var r, F, by, e5, e6, e7, e8 int32
	var e9, bz, fa, fb, fc, fd, G, bA, fe, bB, bC, bD, bE, bF, ff, fg float64
	var fh, fi, fj, fk, fl, fm, fn, fo, bG, bH, bI, fp, fq, fr, fs, bJ float64
	var ft, fu, fv, fw float64
	d = 0
	dL = m.G0
	b = dL - 1952
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = d
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	aU = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(aU<<1)+uint32(_consts[2]))))
	K = aU * 12
	y = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[3])))
	dM = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[4])))
	if uint32(dM) <= uint32(y) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[3]))) = y + aV
	dN = *(*int32)(unsafe.Add(a, _consts[5]))
	dO = 37
	*(*uint8)(unsafe.Add(a, uint32(dN+int32(uint32(y)>>4)))) = uint8(dO)
	e = y
p:
	dQ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(dQ+e))) = l1
	aW = 0
	dR = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = dR + e + aW
	*(*int64)(unsafe.Add(a, uint32(aX)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aX)+16)) = uint8(aW)
	dS = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(dS+e)+4)) = 1
	c = h + e
	e9 = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = e9
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(Q)
	if uint32(base.I32_wrap_i64(Q)) < 3 {
		goto d
	}
	dT = 0
	aY = *(*int32)(unsafe.Add(a, _consts[14]))
	if aY == dT {
		goto d
	}
	if uint32(e) < uint32(aY) {
		goto q
	}
	dU = *(*int32)(unsafe.Add(a, _consts[16]))
	aZ = int32(uint32(e) >> 5)
	a0 = dU + aZ&134217472 + aZ&224
	bK = *(*int64)(unsafe.Add(a, uint32(a0)))
	bL = *(*int64)(unsafe.Add(a, uint32(a0)+16))
	if bK&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&(bL^-1) == 0 {
		goto d
	}
q:
	dV = *(*int32)(unsafe.Add(a, _consts[15]))
	dW = 1
	*(*uint8)(unsafe.Add(a, uint32(dV+int32(uint32(e)>>9)))) = uint8(dW)
d:
	bM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bP
	Fn1683(m, b+1936, b+1328, b+1312)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(l4))) = bR
	bz = *(*float64)(unsafe.Add(a, uint32(l4)))
	H = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if H != 0 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(bz) != 0 {
		goto i
	}
	dY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dY != 72 {
		goto r
	}
	fa = *(*float64)(unsafe.Add(a, uint32(l2)))
	dZ = *(*int32)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(fa))+12))
	if dZ == 0 {
		goto s
	}
	bS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bV
	Fn2612(m, b+1872, b+1072, 68512, 1127744)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = S
	fb = *(*float64)(unsafe.Add(a, uint32(c)+8))
	T = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = fb
	bW = *(*int64)(unsafe.Add(a, uint32(l2)))
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = T
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bW
	Fn1682(m, b+1904, b+1056, b+1040, b+1024)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
b:
	ff = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = ff
	af = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = af
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cu
	Fn2612(m, b+1936, b+960, 68536, 1127816)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	fg = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = fg
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ag
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cv
	eh = Fn2593(m, b+944, 68552, 9)
	a = m.M
	if eh != 0 {
		goto t
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cx
	ei = Fn2593(m, b+912, 68568, 8)
	a = m.M
	cy = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = cy
	fh = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = fh
	if ei == 0 {
		goto u
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cA
	Fn2612(m, b+1936, b+896, 68584, 1127960)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ai
	ek = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ah
	Fn313(m, b+1936, ek, b+880)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = u
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cC
	p = b + 864
	l = b + 848
	em = m.G0
	k = em - 32
	m.G0 = k
	aj = *(*int64)(unsafe.Add(a, uint32(p)+8))
	if aj != 1 {
		goto v
	}
	cD = *(*int64)(unsafe.Add(a, uint32(l)+8))
	fi = *(*float64)(unsafe.Add(a, uint32(p)))
	fj = *(*float64)(unsafe.Add(a, uint32(l)))
	B = base.B2i32(cD == 1) & base.F64_eq(fi, fj)
e:
	m.G0 = k + 32
	if B == 0 {
		goto w
	}
	fm = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = fm
	ak = 4679449469803036672
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ak
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = al
	am = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = al
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cI
	Fn1090(m, b+1936, b+832, b+816)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	fn = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	if base.F64_eq(fn, float64(0)) != 0 {
		goto x
	}
w:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cK
	Fn2499(m, b+640)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	dP = Fn2503(m, aV, 37)
	a = m.M
	e = dP
	goto p
a:
	return
i:
	G = *(*float64)(unsafe.Add(a, uint32(c)+8))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	Y = base.I64_extend_i32_u(o)
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = G
	bA = *(*float64)(unsafe.Add(a, uint32(l4)))
	Z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if Z != 1 {
		goto y
	}
	if o != 1 {
		goto c
	}
	if base.F64_ne(bA, G) != 0 {
		goto c
	}
	goto b
r:
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ca
	Fn2612(m, b+1840, b+1136, 68512, 1468448)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = W
	fd = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = fd
	X = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = V
	cb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = X
	Fn1682(m, b+1936, b+1120, b+1104, b+1088)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	goto b
s:
	bZ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bZ
	fc = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = fc
	d2 = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	z = Fn2481(m, d2, 72)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	A = h + z
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = z + 16
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = a1
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = b1
	Fn2575(m, z, a1, b+1008)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = 1
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(z)
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = b2
	Fn1136(m, b+1936, b+992, b+976)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = b6
	goto b
j:
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = bB
	if a4&255 != 32 {
		goto z
	}
	ab = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ab
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	bC = base.F64_convert_i32_u(a5)
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = bC
	a6 = h + a5
	s = int64(*(*uint8)(unsafe.Add(a, uint32(a6)+1984)))
	bD = *(*float64)(unsafe.Add(a, uint32(a6)+1976))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = bD
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = bC
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ab
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cl
	Fn1421(m, b+1888, b+1184, b+1168, b+1152)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
A:
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(H)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = bz
	if uint32(base.I32_wrap_i64(H)) < 3 {
		goto b
	}
	ec = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[14]))
	if a9 == ec {
		goto k
	}
	if uint32(e) < uint32(a9) {
		goto B
	}
	ed = *(*int32)(unsafe.Add(a, _consts[16]))
	ba = int32(uint32(e) >> 5)
	bb = ed + ba&134217472 + ba&224
	cs = *(*int64)(unsafe.Add(a, uint32(bb)))
	ct = *(*int64)(unsafe.Add(a, uint32(bb)+16))
	if cs&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&(ct^-1) == 0 {
		goto k
	}
B:
	ee = *(*int32)(unsafe.Add(a, _consts[15]))
	ef = 1
	*(*uint8)(unsafe.Add(a, uint32(ee+int32(uint32(e)>>9)))) = uint8(ef)
k:
	goto b
c:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	fe = *(*float64)(unsafe.Add(a, uint32(c)+8))
	a4 = a3
	aa = base.I64_extend_i32_u(a3) & 255
	bB = fe
	goto j
y:
	a2 = base.I32_wrap_i64(Z)
	if a2&-129 != 67 {
		goto C
	}
	if o&127 == 67 {
		goto D
	}
C:
	if a2 != o {
		a4 = o
		aa = Y
		bB = G
		goto j
	}
	if base.I32_trunc_sat_f64_u(bA) != base.I32_trunc_sat_f64_u(G) {
		goto c
	}
	goto b
D:
	ce = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ch
	d8 = Fn2594(m, b+1296, b+1280)
	a = m.M
	if d8 != 0 {
		goto b
	}
	goto c
z:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ac
	Fn2612(m, b+1936, b+1264, 31232, 1468520)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = I
	ae = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ae
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	bE = base.F64_convert_i32_u(a7)
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = bE
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = bE
	a8 = h + a7
	t = int64(*(*uint8)(unsafe.Add(a, uint32(a8)+1984)))
	bF = *(*float64)(unsafe.Add(a, uint32(a8)+1976))
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = t
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = t
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cp
	Fn1689(m, b+1936, b+1248, b+1232, b+1216, b+1200)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = cr
	goto A
l:
	bv = 72
	bw = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(bw<<1)+uint32(_consts[2]))))
	P = bw * 12
	E = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[3])))
	e2 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[4])))
	if uint32(e2) <= uint32(E) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[3]))) = E + bx
	e3 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(e3+int32(uint32(E)>>4)))) = uint8(bv)
	r = E
F:
	F = h + r
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = r + 16
	by = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = by
	aN = 4647187049865019392
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = aN
	aO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aN
	Fn2574(m, r, by, b+560)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = 1
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = j
	aP = 4647187049865019392
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = aP
	aQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aQ
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(r)
	aR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aR
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dI
	Fn776(m, b+1936, b+544, b+528, b+512, b+496)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = aT
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = g
	Fn984(m, b+1424, b+480, b+464, b+448, b+432)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dK
	Fn2499(m, b+416)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dG = *(*int64)(unsafe.Add(a, uint32(O)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dH
	m.G0 = b + 1952
	return
G:
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	fw = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dD
	Fn2612(m, b+1936, b+48, 68584, 1128824)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = aM
	eZ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aL
	Fn313(m, b+1936, eZ, b+32)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dF
	Fn2499(m, b+16)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	fv = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aJ
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dA
	Fn2612(m, b+1936, b+80, 4392, 1128752)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = dC
	O = b + 1856
	goto m
n:
	Fn2501(m, 42, 68376)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn2501(m, 42, 67560)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	br = 72
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(bs<<1)+uint32(_consts[2]))))
	N = bs * 12
	C = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[3])))
	eO = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[4])))
	if uint32(eO) <= uint32(C) {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[3]))) = C + bt
	eP = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(eP+int32(uint32(C)>>4)))) = uint8(br)
	q = C
K:
	D = h + q
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = q + 16
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = bu
	aC = 4648488871632306176
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = aC
	aD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aC
	Fn2574(m, q, bu, b+800)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = 1
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = i
	aE = 4648488871632306176
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = aE
	aF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aF
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_u(q)
	aG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aG
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dx
	Fn776(m, b+1936, b+784, b+768, b+752, b+736)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = aI
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = f
	Fn984(m, b+1568, b+720, b+704, b+688, b+672)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dz
	Fn2499(m, b+656)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	fu = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aB
	du = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = du
	Fn2612(m, b+1936, b+928, 4392, 1127888)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = dw
	O = b + 1888
	goto m
u:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cM
	Fn2612(m, b+1936, b+624, 68536, 1128032)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = an
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = cN
	if an&4294967167 != 67 {
		goto L
	}
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ao
	fo = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = fo
	if ao != 32 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = 37
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = base.F64_convert_i32_u(be)
	bf = h + be
	v = int64(*(*uint8)(unsafe.Add(a, uint32(bf)+1984)))
	bG = *(*float64)(unsafe.Add(a, uint32(bf)+1976))
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = bG
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cR
	Fn1421(m, b+1856, b+160, b+144, b+128)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
f:
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	fs = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ax
	do = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = do
	Fn2612(m, b+1936, b+112, 68536, 1128680)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	eG = Fn2593(m, b+96, 68552, 9)
	a = m.M
	if eG != 0 {
		goto H
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dq
	eH = Fn2593(m, b+64, 68568, 8)
	a = m.M
	if eH != 0 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = 37
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_u(n)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	bJ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = bJ
	bl = h + n
	*(*float64)(unsafe.Add(a, uint32(bl)+2424)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = base.I64_extend_i32_u(L)
	*(*uint8)(unsafe.Add(a, uint32(bl)+2432)) = uint8(L)
	if uint32(L) < 3 {
		goto g
	}
	eI = 0
	bm = *(*int32)(unsafe.Add(a, _consts[14]))
	if bm == eI {
		goto g
	}
	if uint32(n) < uint32(bm) {
		goto N
	}
	eJ = *(*int32)(unsafe.Add(a, _consts[16]))
	bn = int32(uint32(n) >> 5)
	bo = eJ + bn&134217472 + bn&224
	dr = *(*int64)(unsafe.Add(a, uint32(bo)))
	ds = *(*int64)(unsafe.Add(a, uint32(bo)+16))
	if dr&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(n)>>4)))%64))&(ds^-1) == 0 {
		goto g
	}
N:
	eK = *(*int32)(unsafe.Add(a, _consts[15]))
	eL = 1
	*(*uint8)(unsafe.Add(a, uint32(eK+int32(uint32(n)>>9)))) = uint8(eL)
g:
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_u(bp)
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = 37
	bq = h + bp
	ft = *(*float64)(unsafe.Add(a, uint32(bq)+2440))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = ft
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(bq)+2448)))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aA
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b))) = dt
	Fn2499(m, b)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	bc = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bd = base.I32_wrap_i64(aj)
	if bd&-129 != 67 {
		goto O
	}
	if bc&-129 == 67 {
		cE = *(*int64)(unsafe.Add(a, uint32(p)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+24)) = cE
		cF = *(*int64)(unsafe.Add(a, uint32(p)))
		*(*int64)(unsafe.Add(a, uint32(k)+16)) = cF
		cG = *(*int64)(unsafe.Add(a, uint32(l)))
		*(*int64)(unsafe.Add(a, uint32(k))) = cG
		cH = *(*int64)(unsafe.Add(a, uint32(l)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = cH
		en = Fn2594(m, k+16, k)
		a = m.M
		B = en
		goto e
	}
O:
	if bd != bc {
		B = 0
		goto e
	}
	fk = *(*float64)(unsafe.Add(a, uint32(p)))
	fl = *(*float64)(unsafe.Add(a, uint32(l)))
	B = base.B2i32(base.I32_trunc_sat_f64_u(fk) == base.I32_trunc_sat_f64_u(fl))
	goto e
L:
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = 37
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = base.F64_convert_i32_u(bi)
	bj = h + bi
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(bj)+2400)))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ar
	bI = *(*float64)(unsafe.Add(a, uint32(bj)+2392))
	*(*float64)(unsafe.Add(a, uint32(l2))) = bI
	if ar != 7 {
		goto P
	}
	if base.I32_trunc_sat_f64_u(bI) == 0 {
		goto h
	}
P:
	cY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cZ
	Fn2612(m, b+1936, b+608, 88440, 1128104)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = as
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = 4636737291354636288
	at = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = at
	if as != at {
		goto Q
	}
	fp = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	if base.F64_gt(fp, float64(100)) == 0 {
		goto h
	}
	goto l
M:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ap
	Fn2612(m, b+1824, b+240, 31232, 1468592)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = base.F64_convert_i32_u(bg)
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = 37
	bh = h + bg
	bH = *(*float64)(unsafe.Add(a, uint32(bh)+1976))
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = bH
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = bH
	w = int64(*(*uint8)(unsafe.Add(a, uint32(bh)+1984)))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = w
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cX
	Fn1689(m, b+1856, b+224, b+208, b+192, b+176)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	goto f
h:
	au = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = au
	fq = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(l2))) = fq
	if au == 0 {
		goto I
	}
	av = 4679450569314664448
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = av
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aw
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aw
	Fn1531(m, b+1936, b+400, 68536, b+384, 1128176, 1)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = x
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = c7
	if x == 0 {
		goto n
	}
	if x != 7 {
		goto R
	}
	fr = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	if base.I32_trunc_sat_f64_u(fr) == 0 {
		goto n
	}
R:
	bk = *(*int32)(unsafe.Add(a, _consts[17]))
	ey = Fn2579(m, bk+340, e)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_convert_i32_u(ey)
	eA = Fn2579(m, bk+341, e)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = base.F64_convert_i32_u(eA)
	if base.I32_wrap_i64(x) != 32 {
		goto S
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dd
	Fn1421(m, b+1824, b+288, b+272, b+256)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	goto f
Q:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c4
	ev = Fn2606(m, b+592, b+576)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	if ev == -1 {
		goto l
	}
	goto h
S:
	de = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = df
	Fn2612(m, b+1776, b+368, 31232, 1468664)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dj = *(*int64)(unsafe.Add(a, uint32(l2)))
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = di
	Fn1689(m, b+1824, b+352, b+336, b+320, b+304)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	goto f
J:
	eQ = Fn2503(m, bt, br)
	a = m.M
	q = eQ
	goto K
E:
	e4 = Fn2503(m, bx, bv)
	a = m.M
	r = e4
	goto F
}
func Fn333(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, aN, aO, aP, aQ, aR, aS, d, s, t, u, v, w, x, y, aT int64
	var aU, z, aV, aW, aX, aY, aZ, a0, a1, a2, A, B, C, D, a3, a4 int64
	var p, a5, a6, a7, a8, a9, E, F, G, H, h, ba, bb, bc, I, bd int64
	var be, J, bf, bg, K, L, bh, bi, N, O, bj, bk, bl, bm, bn, bo int64
	var bp, bq, br, bs, bt, bu, P, Q, bv, bw, bx, by, q, bz, bA, bB int64
	var bC, bD, bE, bF, bG, bH, bI, bJ, R, S, T, U, bK, bL, r, bM int64
	var bN, bO, bP, bQ, V, W, X, Y, i, bR, bS, bT, Z, aa, bU, bV int64
	var bW, bX, bY, bZ, ab, ac, b0, b1, ad, ae, b2, b3, b4, b5, b6, b7 int64
	var b8, b9, ca, cb, af, ag, cc, cd, ah, ai, ce, cf, cg, ch, ci, cj int64
	var ck, cl, e, aj, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, j, ak int64
	var cw, cx, cy, cz, cA, cB, al, am, an, ao, cC, cD, ap, cE, cF, cG int64
	var cH, cI, cJ, cK, cL, cM, cN, f, aq, cO, cP, cQ, cR, cS, cT, cU int64
	var cV, cW, cX, ar, as, at, au, cY, cZ, av, c0, c1, c2, c3, c4, c5 int64
	var c6, c7, c8, c9, aw, g, da, db, dc, dd, de, df, dg, dh, ax int64
	var di, b, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, k, ay, l int32
	var du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, n, az int32
	var o, dI, dJ, dK, dL, dM, dN, aA, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb int32
	var ec, ed, ee, ef, eg, eh, ei int32
	var ej, aB, aC, aD, aE, ek, el, aF, aG, aH, aI, em, en, eo, ep, aJ float64
	var aK, eq, aL, aM, er float64
	_ = dl
	c = 0
	di = m.G0
	b = di - 1600
	m.G0 = b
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
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = c
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aO
	Fn2612(m, b+1584, b+1104, 72952, 1251008)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aS
	Fn2612(m, b+1296, b+1088, 72952, 1251080)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = d
	s = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = s
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l2))) = s
	dl = base.B2i32(d == 0)
	if d == 0 {
		goto f
	}
	if d != 7 {
		goto B
	}
	ej = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(ej) == 0 {
		goto f
	}
B:
	t = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = t
	Fn2612(m, b+1520, b+1072, 67016, 1474712)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	v = 4681579223826038784
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = v
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = x
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aU
	Fn1682(m, b+1552, b+1056, b+1040, b+1024)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	if 1 < uint64(z+-1) {
		goto C
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	aC = float64(0)
	if base.F64_gt(aB, aC)|base.F64_lt(aB, aC) == 1 {
		goto g
	}
h:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = a2
	Fn2612(m, b+1488, b+976, 67016, 1474784)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = B
	C = 4681580873093480448
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = A
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = a4
	Fn1682(m, b+1296, b+960, b+944, b+928)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = p
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = a5
	if 1 < uint64(p+-1) {
		goto D
	}
	aD = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	aE = float64(0)
	if base.F64_gt(aD, aE)|base.F64_lt(aD, aE) == 1 {
		goto i
	}
j:
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = 0
	k = b + 1504
k:
	G = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = G
	H = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = G
E:
	h = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = h
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bc
	if h == 0 {
		goto l
	}
	ek = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	ay = base.I32_trunc_sat_f64_u(ek)
	if h != 7 {
		goto F
	}
	if ay == 0 {
		goto l
	}
F:
	l = base.I32_wrap_i64(h)
	if l != 2 {
		goto G
	}
l:
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = 0
H:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+1592))
	if dx == 0 {
		goto I
	}
	bl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bo
	Fn1531(m, b+1296, b+800, 99576, b+784, 1251296, 1)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = bq
	if d == 0 {
		goto m
	}
	if d != 7 {
		goto J
	}
	el = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(el) == 0 {
		goto m
	}
J:
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bu
	Fn2612(m, b+1456, b+768, 67016, 1474856)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = P
	Q = 4681582522360922112
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = Q
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	by = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bx
	Fn1682(m, b+1296, b+752, b+736, b+720)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = q
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bz
	if 1 < uint64(q+-1) {
		goto K
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	aG = float64(0)
	if base.F64_gt(aF, aG)|base.F64_lt(aF, aG) == 1 {
		goto n
	}
o:
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bJ
	Fn2612(m, b+1296, b+672, 67016, 1474928)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = S
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = T
	U = 4681584171628363776
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = R
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bK
	Fn1682(m, b+1296, b+656, b+640, b+624)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = r
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bM
	if 1 < uint64(r+-1) {
		goto L
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	aI = float64(0)
	if base.F64_gt(aH, aI)|base.F64_lt(aH, aI) == 1 {
		goto p
	}
q:
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = 0
	n = b + 1504
r:
	X = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = X
M:
	i = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = i
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bT
	if i == 0 {
		goto s
	}
	em = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	az = base.I32_trunc_sat_f64_u(em)
	if i != 7 {
		goto N
	}
	if az == 0 {
		goto s
	}
N:
	o = base.I32_wrap_i64(i)
	if o != 2 {
		goto O
	}
s:
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = 0
P:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+1592))
	if dL == 0 {
		goto Q
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b7
	Fn1531(m, b+1296, b+496, 99624, b+480, 1251512, 1)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cb
	Fn2612(m, b+1296, b+464, 98424, 1251584)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = af
	aA = Fn2593(m, b+448, 99680, 12)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_s(aA)
	if aA == 0 {
		goto b
	}
	if d == 0 {
		goto R
	}
	if d != 7 {
		goto t
	}
	en = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(en) != 0 {
		goto t
	}
R:
	cc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = cd
	dO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if dO == 0 {
		goto S
	}
	ah = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ah
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ai
	ce = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	Fn1531(m, b+1504, b+48, 99696, b+32, 1251656, 1)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+1528))
	if dQ == 0 {
		goto T
	}
	cg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b))) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cj
	Fn1531(m, b+1296, b+16, 98424, b, 1251728, 1)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
b:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ax
	*(*int64)(unsafe.Add(a, uint32(l0))) = ax
	m.G0 = b + 1600
	return
a:
	return
f:
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = 0
	goto E
g:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aY
	Fn2612(m, b+1296, b+992, 99576, 1251152)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = a0
	k = b + 1520
	goto k
C:
	if z == 0 {
		goto h
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aW
	do = Fn2487(m, b+1008)
	a = m.M
	if do == 0 {
		goto h
	}
	goto g
i:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = a9
	Fn2612(m, b+1296, b+896, 99600, 1251224)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = E
	k = b + 1504
	goto k
D:
	if p == 0 {
		goto j
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = a7
	ds = Fn2487(m, b+912)
	a = m.M
	if ds == 0 {
		goto j
	}
	goto i
G:
	if l < 6 {
		goto c
	}
	if base.B2i32(ay == 0)&base.B2i32(l == 7) != 0 {
		goto c
	}
	if l|128 == 195 {
		goto c
	}
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = I
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = be
	J = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = I
	Fn1127(m, b+1536, b+880, b+864)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
U:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = K
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = L
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bi
	Fn1168(m, b+1296, b+848, b+832)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = N
	Fn1703(m, b+1296, b+816)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bk
	goto H
c:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = bg
	goto U
I:
	Fn2501(m, 42, 67560)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = 0
	goto M
n:
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bD
	Fn2612(m, b+1296, b+688, 99624, 1251368)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bF
	n = b + 1520
	goto r
K:
	if q == 0 {
		goto o
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bB
	dB = Fn2487(m, b+704)
	a = m.M
	if dB == 0 {
		goto o
	}
	goto n
p:
	bP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bQ
	Fn2612(m, b+1296, b+592, 99648, 1251440)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = V
	n = b + 1504
	goto r
L:
	if r == 0 {
		goto q
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bO
	dG = Fn2487(m, b+608)
	a = m.M
	if dG == 0 {
		goto q
	}
	goto p
O:
	if o < 6 {
		goto d
	}
	if base.B2i32(az == 0)&base.B2i32(o == 7) != 0 {
		goto d
	}
	if o|128 == 195 {
		goto d
	}
	Z = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = Z
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aa
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aa
	Fn1127(m, b+1296, b+576, b+560)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = bX
V:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ab
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ac
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b1
	Fn1168(m, b+1296, b+544, b+528)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ad
	Fn1703(m, b+1296, b+512)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = b3
	goto P
d:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = bZ
	goto V
W:
	Fn2501(m, 42, 67560)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	f = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = f
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = f
	cO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cP
	if f == 0 {
		goto v
	}
	if base.I32_wrap_i64(f) == 2 {
		goto v
	}
	eq = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(eq) != 0) != 0 {
		goto X
	}
v:
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = 0
Y:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+1416))
	if d8 == 0 {
		goto Z
	}
	cS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cV
	Fn1531(m, b+1296, b+224, 99712, b+208, 1252232, 1)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cX
	Fn2612(m, b+1344, b+192, 67016, 1475072)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	ar = 4681590768698130432
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ar
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = au
	cY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cY
	Fn1682(m, b+1376, b+176, b+160, b+144)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	if 1 < uint64(av+-1) {
		goto aa
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	aM = float64(0)
	if base.F64_gt(aL, aM)|base.F64_lt(aL, aM) == 1 {
		goto w
	}
x:
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c7
	Fn2612(m, b+1296, b+96, 99760, 1252376)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = c9
ab:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aw
	g = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aw
	da = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = db
	if g == 0 {
		goto y
	}
	if base.I32_wrap_i64(g) == 2 {
		goto y
	}
	er = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(er) != 0) != 0 {
		goto ac
	}
y:
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = 0
ad:
	eg = *(*int32)(unsafe.Add(a, uint32(b)+1352))
	if eg == 0 {
		goto W
	}
	de = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dh
	Fn1531(m, b+1312, b+80, 99744, b+64, 1252448, 1)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	goto b
e:
	cK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cL
	Fn2612(m, b+1296, b+240, 99728, 1252160)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cN
	goto u
ae:
	Fn2501(m, 42, 67560)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	Fn2501(m, 42, 67560)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn2501(m, 42, 67560)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn2501(m, 42, 67560)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn2501(m, 42, 67560)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ck = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cl
	Fn2612(m, b+1296, b+432, 98424, 1251800)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = e
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = aj
	cm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = cn
	if e == 0 {
		goto z
	}
	if base.I32_wrap_i64(e) == 2 {
		goto z
	}
	eo = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(eo) != 0) != 0 {
		goto ag
	}
z:
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = 0
ah:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+1512))
	if dT == 0 {
		goto af
	}
	cq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ct
	Fn1531(m, b+1472, b+416, 98424, b+400, 1251872, 1)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cv
	Fn2612(m, b+1296, b+384, 99696, 1251944)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = j
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ak
	if j == 0 {
		goto A
	}
	if j != 7 {
		goto ai
	}
	ep = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	if base.I32_trunc_sat_f64_u(ep) == 0 {
		goto A
	}
ai:
	dW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if dW == 0 {
		goto ae
	}
	cw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cz
	Fn1531(m, b+1440, b+368, 99696, b+352, 1252016, 1)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	goto b
ag:
	co = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = cp
	goto ah
A:
	cA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cB
	Fn2612(m, b+1408, b+336, 67016, 1475000)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	al = 4681588569674874880
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = al
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ao
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cC
	Fn1682(m, b+1440, b+320, b+304, b+288)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	if 1 < uint64(ap+-1) {
		goto aj
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	aK = float64(0)
	if base.F64_gt(aJ, aK)|base.F64_lt(aJ, aK) != 1 {
		goto e
	}
ak:
	cG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cH
	Fn2612(m, b+1296, b+256, 99712, 1252088)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cJ
	goto u
aj:
	if ap == 0 {
		goto e
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cF
	d0 = Fn2487(m, b+272)
	a = m.M
	if d0 == 0 {
		goto e
	}
	goto ak
X:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cR
	goto Y
Z:
	Fn2501(m, 42, 67560)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c3
	Fn2612(m, b+1296, b+112, 99744, 1252304)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = c5
	goto ab
aa:
	if av == 0 {
		goto x
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c1
	ec = Fn2487(m, b+128)
	a = m.M
	if ec == 0 {
		goto x
	}
	goto w
ac:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dd
	goto ad
}
func Fn415(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var e, bb, bc, bd, be, j, bf, C, W, bg, bh, bi, bj, bk, bl, bm int64
	var bn, bo, bp, bq, br, bs, bt, D, X, Y, Z, aa, bu, bv, bw, bx int64
	var ab, ac, by, bz, bA, bB, k, bC, E, ad, bD, bE, bF, bG, bH, bI int64
	var bJ, bK, bL, bM, bN, bO, bP, bQ, s, ae, af, ag, ah, bR, bS, bT int64
	var bU, ai, aj, bV, bW, bX, bY, l, bZ, F, ak, b0, b1, b2, b3, b4 int64
	var b5, b6, b7, b8, b9, ca, cb, cc, cd, t, al, am, an, ao, ce, cf int64
	var cg, ch, ap, aq, ci, cj, ck, cl, n, cm, G, ar, cn, co, cp, cq int64
	var cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, u, as, at, au, av, cB int64
	var cC, cD, cE, aw, ax, cF, cG, cH, cI, ay, az, cJ, cK, aA, aB, aC int64
	var aD, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ int64
	var c0, c1, c2, c3, c4, c5, c6, aE int64
	var c7, a, i, c, aF, H, c8, c9, I, aG, o, aH, J, da, db, dc int32
	var aI, dd, de, df, dg, K, dh, aJ, v, di, dj, dk, L, aK, p, aL int32
	var N, dl, dm, dn, aM, do, dp, dq, dr, O, ds, aN, w, dt, du, dv int32
	var P, aO, q, aP, Q, dw, dx, dy, aQ, dz, dA, dB, dC, R, dD, aR int32
	var x, dE, dF, dG, S, aS, r, aT, T, dH, dI, dJ, aU, dK, dL, dM int32
	var dN, U, dO, aV, y, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ int32
	var d0, d1, d2, d3 int32
	var aW, d, aX, d4, aY, d5, V, aZ, a0, f, d6, a1, d7, z, a2, a3 float64
	var g, d8, a4, d9, A, a5, a6, h, ea, a7, eb, B, a8, a9, ba float64
	e = 0
	c7 = m.G0
	a = c7 - 1536
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = e
	i = *(*int32)(unsafe.Add(b, _consts[0]))
	c = i + l1
	aW = *(*float64)(unsafe.Add(b, uint32(c)+1672))
	aF = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1680)))
	*(*float64)(unsafe.Add(b, uint32(a)+1488)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(b, uint32(c)+1688)) = e
	*(*int64)(unsafe.Add(b, uint32(c)+1672)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = 37
	H = 1
	*(*uint8)(unsafe.Add(b, uint32(c)+1696)) = uint8(H)
	*(*uint8)(unsafe.Add(b, uint32(c)+1680)) = uint8(H)
	d = float64(0)
n:
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1504)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = base.I64_extend_i32_u(aF) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1520)) = aW
	if aF&255 != H {
		goto M
	}
	if base.F64_lt(d, aW) != 0 {
		goto o
	}
N:
	aE = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aE
	*(*int64)(unsafe.Add(b, uint32(l0))) = aE
	m.G0 = a + 1536
	return
O:
	Fn2501(m, 42, 67560)
	b = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn2501(m, 42, 67560)
	b = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn2501(m, 42, 67560)
	b = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn2501(m, 42, 67560)
	b = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	I = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1712)))
	aX = *(*float64)(unsafe.Add(b, uint32(c)+1704))
	*(*float64)(unsafe.Add(b, uint32(a)+1488)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = base.I64_extend_i32_u(I)
	if I != 72 {
		goto S
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto p
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto p
	}
	o = base.I32_trunc_sat_f64_u(d)
T:
	if 2147483646 < uint32(o) {
		goto q
	}
	if base.F64_ne(d, base.F64_convert_i32_u(o)) != 0 {
		goto q
	}
	aH = base.I32_trunc_sat_f64_u(aX)
	J = i + aH
	da = *(*int32)(unsafe.Add(b, uint32(J)))
	if uint32(da) <= uint32(o) {
		goto b
	}
	db = *(*int32)(unsafe.Add(b, uint32(J)+8))
	if uint32(db) <= uint32(o) {
		goto b
	}
	dc = *(*int32)(unsafe.Add(b, uint32(J)+4))
	j = *(*int64)(unsafe.Add(b, uint32(i+dc+o<<3)))
	if j == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(j) {
		goto U
	}
	V = base.F64_reinterpret_i64(j)
	D = 1
r:
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = D
	*(*float64)(unsafe.Add(b, uint32(a)+1472)) = V
	K = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1712)))
	aZ = *(*float64)(unsafe.Add(b, uint32(c)+1704))
	*(*float64)(unsafe.Add(b, uint32(a)+1488)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = base.I64_extend_i32_u(K)
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = d
	if K == 72 {
		goto V
	}
	if K != 0 {
		goto W
	}
	Fn2501(m, 42, 67560)
	b = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = be
	c8 = Fn2606(m, a+1120, a+1104)
	b = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if c8 != -1 {
		goto N
	}
	goto o
a:
	return
c:
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	d5 = *(*float64)(unsafe.Add(b, uint32(a)+1520))
	V = d5
	D = bt
	goto r
S:
	if I&127 != 67 {
		goto X
	}
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = bo
	Fn1086(m, a+1520, a+1056, a+1040)
	b = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto c
p:
	if base.F64_gt(d, float64(0)) != 0 {
		goto Y
	}
	aG = 0
Z:
	o = aG
	goto T
Y:
	aG = -1
	goto Z
q:
	bh = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = bk
	Fn1683(m, a+1520, a+1024, a+1008)
	b = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto c
b:
	*(*float64)(unsafe.Add(b, uint32(a)+1376)) = base.F64_convert_i32_u(aH)
	W = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = W
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = bg
	Fn1583(m, a+1520, a+992, o)
	b = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto c
U:
	if j&4398046511104 == 0 {
		goto aa
	}
	aI = a + 1520
	*(*int64)(unsafe.Add(b, uint32(aI)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(aI))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	d4 = *(*float64)(unsafe.Add(b, uint32(a)+1520))
	aY = d4
	C = bf
ab:
	if base.I32_wrap_i64(C) != 0 {
		V = aY
		D = C
		goto r
	}
	goto b
aa:
	aY = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	C = int64(uint64(j)>>43) & 255
	goto ab
X:
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = bs
	Fn1683(m, a+1520, a+1088, a+1072)
	b = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto c
j:
	L = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1712)))
	a0 = *(*float64)(unsafe.Add(b, uint32(c)+1704))
	*(*float64)(unsafe.Add(b, uint32(a)+1488)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = 1
	f = base.F64_add(d, float64(1))
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = base.I64_extend_i32_u(L)
	if L != 72 {
		goto ac
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto s
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto s
	}
	p = base.I32_trunc_sat_f64_u(f)
ad:
	if 2147483646 < uint32(p) {
		goto t
	}
	if base.F64_ne(f, base.F64_convert_i32_u(p)) != 0 {
		goto t
	}
	aL = base.I32_trunc_sat_f64_u(a0)
	N = i + aL
	dl = *(*int32)(unsafe.Add(b, uint32(N)))
	if uint32(dl) <= uint32(p) {
		goto d
	}
	dm = *(*int32)(unsafe.Add(b, uint32(N)+8))
	if uint32(dm) <= uint32(p) {
		goto d
	}
	dn = *(*int32)(unsafe.Add(b, uint32(N)+4))
	k = *(*int64)(unsafe.Add(b, uint32(i+dn+p<<3)))
	if k == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(k) {
		goto ae
	}
	z = base.F64_reinterpret_i64(k)
	s = 1
u:
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = s
	*(*float64)(unsafe.Add(b, uint32(a)+1440)) = z
	O = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1712)))
	a2 = *(*float64)(unsafe.Add(b, uint32(c)+1704))
	*(*float64)(unsafe.Add(b, uint32(a)+1488)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = base.I64_extend_i32_u(O)
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = f
	if O == 72 {
		goto af
	}
	if O != 0 {
		goto ag
	}
	Fn2501(m, 42, 67560)
	b = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	ab = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = ab
	ac = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = ac
	by = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = ac
	Fn1126(m, a+1520, a+912, a+896, a+880)
	b = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto j
V:
	if base.F64_gt(d, float64(-1)) == 0 {
		goto v
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto v
	}
	v = base.I32_trunc_sat_f64_u(d)
ah:
	if 2147483646 < uint32(v) {
		goto w
	}
	if base.F64_ne(d, base.F64_convert_i32_u(v)) != 0 {
		goto w
	}
	X = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = X
	Y = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = X
	Fn2578(m, base.I32_trunc_sat_f64_u(aZ), v, a+928)
	b = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto j
v:
	if base.F64_gt(d, float64(0)) != 0 {
		goto ai
	}
	aJ = 0
aj:
	v = aJ
	goto ah
ai:
	aJ = -1
	goto aj
w:
	Z = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = Z
	aa = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = aa
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = aa
	Fn1126(m, a+1520, a+976, a+960, a+944)
	b = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto j
e:
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	d7 = *(*float64)(unsafe.Add(b, uint32(a)+1520))
	z = d7
	s = bQ
	goto u
ac:
	if L&127 != 67 {
		goto ak
	}
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = bL
	Fn1086(m, a+1520, a+832, a+816)
	b = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto e
s:
	if base.F64_gt(f, float64(0)) != 0 {
		goto al
	}
	aK = 0
am:
	p = aK
	goto ad
al:
	aK = -1
	goto am
t:
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = bH
	Fn1683(m, a+1520, a+800, a+784)
	b = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto e
d:
	*(*float64)(unsafe.Add(b, uint32(a)+1312)) = base.F64_convert_i32_u(aL)
	ad = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = ad
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = bD
	Fn1583(m, a+1520, a+768, p)
	b = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto e
ae:
	if k&4398046511104 == 0 {
		goto an
	}
	aM = a + 1520
	*(*int64)(unsafe.Add(b, uint32(aM)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(aM))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	d6 = *(*float64)(unsafe.Add(b, uint32(a)+1520))
	a1 = d6
	E = bC
ao:
	if base.I32_wrap_i64(E) != 0 {
		z = a1
		s = E
		goto u
	}
	goto d
an:
	a1 = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	E = int64(uint64(k)>>43) & 255
	goto ao
ak:
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = bP
	Fn1683(m, a+1520, a+864, a+848)
	b = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto e
k:
	P = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1712)))
	a3 = *(*float64)(unsafe.Add(b, uint32(c)+1704))
	*(*float64)(unsafe.Add(b, uint32(a)+1488)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = 1
	g = base.F64_add(f, float64(1))
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = base.I64_extend_i32_u(P)
	if P != 72 {
		goto ap
	}
	if base.F64_gt(g, float64(-1)) == 0 {
		goto x
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto x
	}
	q = base.I32_trunc_sat_f64_u(g)
aq:
	if 2147483646 < uint32(q) {
		goto y
	}
	if base.F64_ne(g, base.F64_convert_i32_u(q)) != 0 {
		goto y
	}
	aP = base.I32_trunc_sat_f64_u(a3)
	Q = i + aP
	dw = *(*int32)(unsafe.Add(b, uint32(Q)))
	if uint32(dw) <= uint32(q) {
		goto f
	}
	dx = *(*int32)(unsafe.Add(b, uint32(Q)+8))
	if uint32(dx) <= uint32(q) {
		goto f
	}
	dy = *(*int32)(unsafe.Add(b, uint32(Q)+4))
	l = *(*int64)(unsafe.Add(b, uint32(i+dy+q<<3)))
	if l == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(l) {
		goto ar
	}
	A = base.F64_reinterpret_i64(l)
	t = 1
z:
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = t
	*(*float64)(unsafe.Add(b, uint32(a)+1424)) = A
	R = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1712)))
	a5 = *(*float64)(unsafe.Add(b, uint32(c)+1704))
	*(*float64)(unsafe.Add(b, uint32(a)+1488)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = base.I64_extend_i32_u(R)
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = g
	if R == 72 {
		goto as
	}
	if R != 0 {
		goto at
	}
	Fn2501(m, 42, 67560)
	b = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	ai = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = ai
	aj = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = aj
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = aj
	Fn1126(m, a+1520, a+688, a+672, a+656)
	b = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto k
af:
	if base.F64_gt(f, float64(-1)) == 0 {
		goto A
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto A
	}
	w = base.I32_trunc_sat_f64_u(f)
au:
	if 2147483646 < uint32(w) {
		goto B
	}
	if base.F64_ne(f, base.F64_convert_i32_u(w)) != 0 {
		goto B
	}
	ae = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = ae
	af = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = ae
	Fn2578(m, base.I32_trunc_sat_f64_u(a2), w, a+704)
	b = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto k
A:
	if base.F64_gt(f, float64(0)) != 0 {
		goto av
	}
	aN = 0
aw:
	w = aN
	goto au
av:
	aN = -1
	goto aw
B:
	ag = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = ag
	ah = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = ah
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = ah
	Fn1126(m, a+1520, a+752, a+736, a+720)
	b = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto k
g:
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	d9 = *(*float64)(unsafe.Add(b, uint32(a)+1520))
	A = d9
	t = cd
	goto z
ap:
	if P&127 != 67 {
		goto ax
	}
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = b8
	Fn1086(m, a+1520, a+608, a+592)
	b = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto g
x:
	if base.F64_gt(g, float64(0)) != 0 {
		goto ay
	}
	aO = 0
az:
	q = aO
	goto aq
ay:
	aO = -1
	goto az
y:
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = b4
	Fn1683(m, a+1520, a+576, a+560)
	b = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto g
f:
	*(*float64)(unsafe.Add(b, uint32(a)+1248)) = base.F64_convert_i32_u(aP)
	ak = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = ak
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = b0
	Fn1583(m, a+1520, a+544, q)
	b = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto g
ar:
	if l&4398046511104 == 0 {
		goto aA
	}
	aQ = a + 1520
	*(*int64)(unsafe.Add(b, uint32(aQ)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(aQ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	d8 = *(*float64)(unsafe.Add(b, uint32(a)+1520))
	a4 = d8
	F = bZ
aB:
	if base.I32_wrap_i64(F) != 0 {
		A = a4
		t = F
		goto z
	}
	goto f
aA:
	a4 = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	F = int64(uint64(l)>>43) & 255
	goto aB
ax:
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = cc
	Fn1683(m, a+1520, a+640, a+624)
	b = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto g
l:
	S = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1712)))
	a6 = *(*float64)(unsafe.Add(b, uint32(c)+1704))
	*(*float64)(unsafe.Add(b, uint32(a)+1488)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = 1
	h = base.F64_add(g, float64(1))
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = base.I64_extend_i32_u(S)
	if S != 72 {
		goto aC
	}
	if base.F64_gt(h, float64(-1)) == 0 {
		goto C
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto C
	}
	r = base.I32_trunc_sat_f64_u(h)
aD:
	if 2147483646 < uint32(r) {
		goto D
	}
	if base.F64_ne(h, base.F64_convert_i32_u(r)) != 0 {
		goto D
	}
	aT = base.I32_trunc_sat_f64_u(a6)
	T = i + aT
	dH = *(*int32)(unsafe.Add(b, uint32(T)))
	if uint32(dH) <= uint32(r) {
		goto h
	}
	dI = *(*int32)(unsafe.Add(b, uint32(T)+8))
	if uint32(dI) <= uint32(r) {
		goto h
	}
	dJ = *(*int32)(unsafe.Add(b, uint32(T)+4))
	n = *(*int64)(unsafe.Add(b, uint32(i+dJ+r<<3)))
	if n == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(n) {
		goto aE
	}
	u = 1
	B = base.F64_reinterpret_i64(n)
E:
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = u
	*(*float64)(unsafe.Add(b, uint32(a)+1408)) = B
	U = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1712)))
	a8 = *(*float64)(unsafe.Add(b, uint32(c)+1704))
	*(*float64)(unsafe.Add(b, uint32(a)+1488)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = base.I64_extend_i32_u(U)
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = h
	if U == 72 {
		goto aF
	}
	if U != 0 {
		goto aG
	}
	Fn2501(m, 42, 67560)
	b = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
at:
	ap = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = ap
	aq = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = aq
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = cl
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aq
	Fn1126(m, a+1520, a+464, a+448, a+432)
	b = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto l
as:
	if base.F64_gt(g, float64(-1)) == 0 {
		goto F
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto F
	}
	x = base.I32_trunc_sat_f64_u(g)
aH:
	if 2147483646 < uint32(x) {
		goto G
	}
	if base.F64_ne(g, base.F64_convert_i32_u(x)) != 0 {
		goto G
	}
	al = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = al
	am = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = al
	Fn2578(m, base.I32_trunc_sat_f64_u(a5), x, a+480)
	b = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto l
F:
	if base.F64_gt(g, float64(0)) != 0 {
		goto aI
	}
	aR = 0
aJ:
	x = aR
	goto aH
aI:
	aR = -1
	goto aJ
G:
	an = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = an
	ao = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = ao
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = ch
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ao
	Fn1126(m, a+1520, a+528, a+512, a+496)
	b = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto l
i:
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	eb = *(*float64)(unsafe.Add(b, uint32(a)+1520))
	u = cA
	B = eb
	goto E
aC:
	if S&127 != 67 {
		goto aK
	}
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = cv
	Fn1086(m, a+1520, a+384, a+368)
	b = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto i
C:
	if base.F64_gt(h, float64(0)) != 0 {
		goto aL
	}
	aS = 0
aM:
	r = aS
	goto aD
aL:
	aS = -1
	goto aM
D:
	co = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = cr
	Fn1683(m, a+1520, a+352, a+336)
	b = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto i
h:
	*(*float64)(unsafe.Add(b, uint32(a)+1184)) = base.F64_convert_i32_u(aT)
	ar = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = ar
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = cn
	Fn1583(m, a+1520, a+320, r)
	b = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto i
aE:
	if n&4398046511104 == 0 {
		goto aN
	}
	aU = a + 1520
	*(*int64)(unsafe.Add(b, uint32(aU)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(aU))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	ea = *(*float64)(unsafe.Add(b, uint32(a)+1520))
	G = cm
	a7 = ea
aO:
	if base.I32_wrap_i64(G) != 0 {
		u = G
		B = a7
		goto E
	}
	goto h
aN:
	G = int64(uint64(n)>>43) & 255
	a7 = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto aO
aK:
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = cz
	Fn1683(m, a+1520, a+416, a+400)
	b = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto i
m:
	ay = s & 4294967295
	if ay != 7 {
		goto aP
	}
	if base.I32_trunc_sat_f64_u(z) == 0 {
		goto H
	}
aP:
	az = t & 4294967295
	if az != 7 {
		goto aQ
	}
	if base.I32_trunc_sat_f64_u(A) == 0 {
		goto H
	}
aQ:
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = cK
	Fn2612(m, a+1520, a+192, 68600, 1139624)
	b = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = aA
	a9 = *(*float64)(unsafe.Add(b, uint32(a)+1520))
	*(*float64)(unsafe.Add(b, uint32(a)+1392)) = a9
	aB = aA & 4294967295
	if aB != 7 {
		goto I
	}
	if base.I32_trunc_sat_f64_u(a9) != 0 {
		goto I
	}
	if az == 0 {
		goto R
	}
	aC = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aC
	Fn1531(m, a+1488, a+96, 4208, a+80, 1139696, 1)
	b = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
J:
	if ay == 0 {
		goto O
	}
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c0
	Fn1531(m, a+1520, a+64, 68600, a+48, 1139984, 1)
	b = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
H:
	ba = base.F64_add(h, float64(1))
	if u != 1 {
		goto aR
	}
	if base.F64_eq(B, float64(0)) != 0 {
		d = ba
		goto n
	}
aR:
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a))) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = c6
	Fn416(m, a+1520, l1, a+32, a+16, a)
	b = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	d = ba
	goto n
aG:
	aw = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = aw
	ax = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = ax
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = cI
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ax
	Fn1126(m, a+1520, a+240, a+224, a+208)
	b = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto m
aF:
	if base.F64_gt(h, float64(-1)) == 0 {
		goto K
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto K
	}
	y = base.I32_trunc_sat_f64_u(h)
aS:
	if 2147483646 < uint32(y) {
		goto L
	}
	if base.F64_ne(h, base.F64_convert_i32_u(y)) != 0 {
		goto L
	}
	as = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = as
	at = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = as
	Fn2578(m, base.I32_trunc_sat_f64_u(a8), y, a+256)
	b = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto m
K:
	if base.F64_gt(h, float64(0)) != 0 {
		goto aT
	}
	aV = 0
aU:
	y = aV
	goto aS
aT:
	aV = -1
	goto aU
L:
	au = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = au
	av = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = av
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = cE
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = av
	Fn1126(m, a+1520, a+304, a+288, a+272)
	b = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto m
I:
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = cO
	Fn2612(m, a+1456, a+176, 4208, 1139768)
	b = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	dV = *(*int32)(unsafe.Add(b, uint32(a)+1496))
	if dV == 0 {
		goto Q
	}
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = cS
	Fn1531(m, a+1520, a+160, 4208, a+144, 1139840, 1)
	b = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if aB == 0 {
		goto P
	}
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = cW
	Fn1531(m, a+1520, a+128, 4208, a+112, 1139912, 1)
	b = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	goto J
	goto J
}
func Fn553(m *base.Module, l0 int32) {
	b := m.M
	var d, a, e int32
	var c int64
	d = m.G0
	a = d - 16
	m.G0 = a
	Fn554(m, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	c = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
	m.G0 = a + 16
	return
}
func Fn640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var B, bJ, b, al, am, an, h, L, ao, ap, o, l, q, bK, bL, r int32
	var bM, bN, X, C, bO, bP, i, aq, Y, bQ, bR, bS, ar, bT, bU, bV int32
	var as, D, bW, bX, j, at, Z, bY, bZ, b0, au, b1, b2, av, aw, b3 int32
	var b4, ax, aa, ab, H, ay, b5, b6, az, b7, aA, b8, aB, aC, E, s int32
	var v, w, aD, b9, ca, cb, cc, cd, ce, I, F, cf, t, aE, aF, cg int32
	var N, ch, ci, e, c, d, f, cj, ck, cl, cm, aG, aH, aI, cn, aJ int32
	var co, cp, cq, aK, ac, aL, n, cr, aM, cs, aN, aO, ad, O, ct, cu int32
	var cv, cw, P, cx, cy, Q, aP, aQ, aR, R, cz, cA, aS, cB, cC, cD int32
	var cE, cF, cG, cH, cI, cJ, J, cK, S, aT, cL, cM, cN, cO, x, cP int32
	var aU, aV, ae, T, cQ, cR, cS, cT, y, aW, cU, U, cV, cW, cX, cY int32
	var aX, aY, af, aZ, a0, cZ, ag, c0, c1, c2, c3, c4, c5 int32
	var a1, c6, p, c7, c8, c9, da, a2, db, dc, dd, a3, ah, u, de, df float64
	var dg, dh, di, dj, g, dk, dl, K, V, a4, a5, dm, G, a6, ai, a7 float64
	var dn, do, a8, a9, dp float64
	var k, ba, dq, dr, ds, dt, du, bb, bc, dv, dw, bd, W, be, dx, dy int64
	var bf, bg, dz, dA, dB, dC, bh, z, bi, bj, dD, dE, dF, dG, dH, dI int64
	var dJ, dK, dL, bk, A, bl, bm, dM, dN, dO, dP, dQ, dR, dS, dT, dU int64
	var dV, dW, bn, dX, dY, dZ, bo, d0, d1, d2, d3, d4, bp, d5, d6, d7 int64
	var d8, d9, ea, eb, ec, ed, bq, ee, ef, aj, eg, eh, ak, ei, ej, ek int64
	var el, em, br, bs, bt, en, eo, ep, eq, er, bu, es, et, eu, ev, ew int64
	var bv, ex, ey, ez, bw, eA, eB, bx, eC, eD, eE, eF, by, bz, eG, eH int64
	var eI, eJ, eK, eL, eM, eN, eO, eP, bA, bB, eQ, eR, eS, eT, eU, eV int64
	var eW, eX, eY, eZ, e0, e1, bC, bD, bE, e2, e3, e4, e5, e6, bF, bG int64
	var bH, bI, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh int64
	_, _, _, _, _, _, _ = b2, b4, b5, ca, cc, cd, cn
	B = 0
	bJ = m.G0
	b = bJ - 1648
	m.G0 = b
	al = -1
	am = B
	an = B
	a1 = float64(0)
	h = B
	L = B
	ao = B
	ap = B
q:
	if al == 1 {
		E = am
		s = an
		u = a1
		v = L
		w = ao
		aD = ap
		goto i
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = k
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	l = o + l1
	c6 = *(*float64)(unsafe.Add(a, uint32(l)+3080))
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(l)+3088)))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ba
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = c6
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = L
	q = b + 1592
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = o
	p = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1640)) = p
	dq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ds
	du = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = du
	Fn323(m, b+1568, l1, b+920, b+904, b+888)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bb
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+1640)) = p
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bb
	Fn1683(m, l3, b+872, b+856)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = l
	bd = int64(*(*uint8)(unsafe.Add(a, uint32(l)+3152)))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bd
	c7 = *(*float64)(unsafe.Add(a, uint32(l)+3144))
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = c7
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = p
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = o
	r = b + 1576
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = r
	be = int64(*(*uint8)(unsafe.Add(a, uint32(l)+3072)))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = be
	c8 = *(*float64)(unsafe.Add(a, uint32(l)+3064))
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = c8
	*(*float64)(unsafe.Add(a, uint32(b)+1640)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bd
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = W
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = be
	Fn1682(m, b+1536, b+840, b+824, b+808)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bf = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bf
	bg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+1640)) = p
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bf
	Fn1683(m, l2, b+792, b+776)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if X != 33 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+1640)) = p
	dB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dC
	C = b + 1312
	bO = 0
	bP = m.G0
	i = bP - 48
	m.G0 = i
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	c9 = *(*float64)(unsafe.Add(a, uint32(b+760)))
	Y = aq + base.I32_trunc_sat_f64_u(c9)
	bQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bQ == bO {
		goto s
	}
	bR = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if bR != 0 {
		goto t
	}
s:
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = bh
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = bh
b:
	bj = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bj
	dD = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = dD
	ar = base.I32_wrap_i64(bj)
	if ar == 33 {
		goto u
	}
	if ar != 6 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(C))) = 4665034322607079424
j:
	m.G0 = i + 48
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+1640)) = p
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dH
	bT = Fn2593(m, b+744, 7576, 6)
	a = m.M
	a2 = base.F64_convert_i32_s(bT)
w:
	if base.F64_eq(a2, float64(0)) != 0 {
		goto e
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bU != 7 {
		goto x
	}
	db = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(db) == 0 {
		goto e
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+1640)) = p
	dI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dJ
	Fn2612(m, b+1584, b+728, 31232, 1278368)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+1592))
	if as != 33 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+1640)) = p
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dL
	D = b + 1296
	bW = 0
	bX = m.G0
	j = bX - 48
	m.G0 = j
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	dc = *(*float64)(unsafe.Add(a, uint32(b+712)))
	Z = at + base.I32_trunc_sat_f64_u(dc)
	bY = *(*int32)(unsafe.Add(a, uint32(Z)))
	if bY == bW {
		goto z
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if bZ != 0 {
		goto A
	}
z:
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = bk
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = bk
c:
	bm = *(*int64)(unsafe.Add(a, uint32(j)+40))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = bm
	dM = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = dM
	au = base.I32_wrap_i64(bm)
	if au == 33 {
		goto B
	}
	if au != 6 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(D))) = 4665034322607079424
k:
	m.G0 = j + 48
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+1640)) = p
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dQ
	b1 = Fn2593(m, b+696, 7560, 8)
	a = m.M
	ah = base.F64_convert_i32_s(b1)
D:
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = ah
	if base.F64_eq(ah, float64(0)) != 0 {
		goto e
	}
	b2 = 0
	av = *(*int32)(unsafe.Add(a, _consts[8]))
	aw = av + 1
	*(*int32)(unsafe.Add(a, _consts[8])) = aw
	b3 = *(*int32)(unsafe.Add(a, _consts[11]))
	if av < b3 {
		aA = aw
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+1640)) = p
	b4 = 0
	ax = *(*int32)(unsafe.Add(a, _consts[8]))
	aa = *(*int32)(unsafe.Add(a, _consts[11]))
	if ax <= aa {
		ay = aa
		goto E
	}
	ab = aa
F:
	if ab != 0 {
		goto G
	}
	H = 8
H:
	if H < ax {
		ab = H
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = H
	ay = H
E:
	b5 = 0
	b6 = *(*int32)(unsafe.Add(a, _consts[12]))
	az = Fn906(m, b6, ay*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[12])) = az
	if az != 0 {
		goto I
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(y)
	m.G0 = b + 1648
	return
a:
	cY = int32(m.ExcTag)
	fh = int64(m.ExcVals[0])
	m.ExcPending = 0
	if cY == 0 {
		goto K
	}
	m.ExcPending = 1
L:
	return
m:
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1640)) = g
	Fn319(m, b+1232, l1)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(l3))) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1640)) = g
	ec = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ed
	Fn2612(m, b+1216, b+600, 88816, 1278440)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bq
	dk = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = dk
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1640)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bq
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ee
	Fn2612(m, b+1200, b+584, 89152, 1278512)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ef
	dl = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1640)) = g
	K = *(*float64)(unsafe.Add(a, uint32(l4)))
	aj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	eg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = eh
	Fn2612(m, b+1184, b+568, 87936, 1278584)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ak
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ei
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aj
	V = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	if aj != 1 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 2
	aG = base.B2i32(ak != 1) | base.F64_ne(K, V)
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_u(aG)
	if aG != 0 {
		goto d
	}
	x = h
g:
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1640)) = g
	cP = 3
	aU = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(aU<<1)+uint32(_consts[2]))))
	ae = aU * 12
	T = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[3])))
	cQ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[4])))
	if uint32(cQ) <= uint32(T) {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[3]))) = T + aV
	cR = *(*int32)(unsafe.Add(a, _consts[5]))
	cS = 72
	*(*uint8)(unsafe.Add(a, uint32(cR+int32(uint32(T)>>4)))) = uint8(cS)
	y = T
O:
	aW = 0
	cU = *(*int32)(unsafe.Add(a, _consts[0]))
	U = cU + y
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = cP
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = y + 16
	*(*int32)(unsafe.Add(a, uint32(U))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1640)) = g
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fc
	Fn2575(m, y, 0, b+40)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1640)) = g
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fe
	Fn2575(m, y, 1, b+24)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1640)) = g
	ff = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fg
	Fn2575(m, y, 2, b+8)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto J
e:
	d8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = d9
	e = o
	c = l
	g = p
	d = r
	f = q
	goto m
i:
	if aD != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+1640)) = u
	dR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dS
	Fn317(m, b+1280, l1, b+616)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = 0
	cb = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, _consts[8])) = cb + -1
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dU
	e = E
	c = s
	g = u
	d = v
	f = w
	goto m
r:
	a2 = base.F64_convert_i32_u(base.B2i32(2 < uint32(X&-5)) & base.B2i32(X&-129 != 67))
	goto w
t:
	bS = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	z = *(*int64)(unsafe.Add(a, uint32(aq+bS)))
	if z == 0 {
		bi = 0
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = bi
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = bi
		goto b
	}
	if !(18444492273895866367 < uint64(z)) {
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = z
		goto b
	}
	if z&4398046511104 != 0 {
		Fn2482(m, i+32, z)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto b
v:
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(C))) = 4665051914793123840
	goto j
u:
	dE = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(i))) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = dF
	Fn1283(m, i+32, i)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 195
	da = *(*float64)(unsafe.Add(a, uint32(i)+32))
	*(*float64)(unsafe.Add(a, uint32(C))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(da))
	goto j
y:
	if as == 6 {
		goto Q
	}
	a3 = float64(0)
R:
	ah = a3
	goto D
A:
	b0 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	A = *(*int64)(unsafe.Add(a, uint32(at+b0)))
	if A == 0 {
		bl = 0
		*(*int64)(unsafe.Add(a, uint32(j)+40)) = bl
		*(*int64)(unsafe.Add(a, uint32(j)+32)) = bl
		goto c
	}
	if !(18444492273895866367 < uint64(A)) {
		*(*int64)(unsafe.Add(a, uint32(j)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(j)+32)) = A
		goto c
	}
	if A&4398046511104 != 0 {
		Fn2482(m, j+32, A)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = int64(uint64(A)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	goto c
C:
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(D))) = 4665051914793123840
	goto k
B:
	dN = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(j))) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = dO
	Fn1283(m, j+32, j)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 195
	dd = *(*float64)(unsafe.Add(a, uint32(j)+32))
	*(*float64)(unsafe.Add(a, uint32(D))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dd))
	goto k
Q:
	a3 = float64(1)
	goto R
l:
	b8 = *(*int32)(unsafe.Add(a, _consts[12]))
	aB = b8 + aA*164 + -164
	aC = b + 940
	if aC == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	E = o
	s = l
	u = p
	v = r
	w = q
	aD = 0
	goto i
I:
	b7 = *(*int32)(unsafe.Add(a, _consts[8]))
	aA = b7
	goto l
G:
	H = ab << 1
	goto H
S:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	cc = 0
	dV = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = dV
	cd = 8
	dW = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = dW
	*(*int64)(unsafe.Add(a, uint32(w))) = 37
	ce = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, _consts[8])) = ce + -1
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = s
	de = *(*float64)(unsafe.Add(a, uint32(s)+2440))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = de
	*(*float64)(unsafe.Add(a, uint32(b)+1640)) = u
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(s)+2448)))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bn
	dX = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dX
	dY = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bn
	I = b + 680
	F = b + 664
	cf = m.G0
	t = cf - 32
	m.G0 = t
	bo = *(*int64)(unsafe.Add(a, uint32(I)+8))
	if bo != 1 {
		goto T
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(F)+8))
	df = *(*float64)(unsafe.Add(a, uint32(I)))
	dg = *(*float64)(unsafe.Add(a, uint32(F)))
	N = base.B2i32(d0 == 1) & base.F64_eq(df, dg)
h:
	m.G0 = t + 32
	if N == 0 {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(v))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+1640)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = s
	bp = int64(*(*uint8)(unsafe.Add(a, uint32(s)+2464)))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bp
	dj = *(*float64)(unsafe.Add(a, uint32(s)+2456))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bp
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d5
	Fn2499(m, b+648)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto f
T:
	aE = *(*int32)(unsafe.Add(a, uint32(F)+8))
	aF = base.I32_wrap_i64(bo)
	if aF&-129 != 67 {
		goto V
	}
	if aE&-129 == 67 {
		d1 = *(*int64)(unsafe.Add(a, uint32(I)+8))
		*(*int64)(unsafe.Add(a, uint32(t)+24)) = d1
		d2 = *(*int64)(unsafe.Add(a, uint32(I)))
		*(*int64)(unsafe.Add(a, uint32(t)+16)) = d2
		d3 = *(*int64)(unsafe.Add(a, uint32(F)))
		*(*int64)(unsafe.Add(a, uint32(t))) = d3
		d4 = *(*int64)(unsafe.Add(a, uint32(F)+8))
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = d4
		cg = Fn2594(m, t+16, t)
		a = m.M
		N = cg
		goto h
	}
V:
	if aF != aE {
		N = 0
		goto h
	}
	dh = *(*float64)(unsafe.Add(a, uint32(I)))
	di = *(*float64)(unsafe.Add(a, uint32(F)))
	N = base.B2i32(base.I32_trunc_sat_f64_u(dh) == base.I32_trunc_sat_f64_u(di))
	goto h
U:
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+1640)) = u
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d7
	Fn2499(m, b+632)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto f
d:
	br = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = br
	dm = *(*float64)(unsafe.Add(a, uint32(c)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = dm
	if br != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1640)) = g
	Fn2501(m, 42, 67560)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto f
M:
	aH = base.I32_wrap_i64(ak)
	aI = base.I32_wrap_i64(aj)
	if aI&-129 != 67 {
		goto X
	}
	if aH&-129 == 67 {
		goto Y
	}
X:
	if aI == aH {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = 4607182418800017408
	goto d
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1640)) = g
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = em
	aJ = Fn2594(m, b+552, b+536)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(d))) = 2
	if aJ != 0 {
		goto aa
	}
	a5 = float64(1)
ab:
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = a5
	if aJ != 0 {
		x = h
		goto g
	}
	goto d
Z:
	*(*int64)(unsafe.Add(a, uint32(d))) = 2
	cn = base.B2i32(base.I32_trunc_sat_f64_u(K) != base.I32_trunc_sat_f64_u(V))
	if base.I32_trunc_sat_f64_u(K) != base.I32_trunc_sat_f64_u(V) {
		goto ac
	}
	a4 = float64(0)
ad:
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = a4
	if base.I32_trunc_sat_f64_u(K) != base.I32_trunc_sat_f64_u(V) {
		goto d
	}
	x = h
	goto g
ac:
	a4 = float64(1)
	goto ad
aa:
	a5 = float64(0)
	goto ab
W:
	bs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bs
	bt = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1640)) = g
	en = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bs
	Fn1139(m, b+1456, b+520, b+504, -1554927784)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	if ep != 1 {
		goto ae
	}
	aK = b + 1456
af:
	G = *(*float64)(unsafe.Add(a, uint32(aK)))
	if base.F64_lt(base.F64_abs(G), float64(9.223372036854776e+18)) == 0 {
		goto ag
	}
	aL = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(G))
	n = h
ah:
	bu = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1640)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_s(aL | 2048)
	es = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bu
	Fn1531(m, b+1152, b+472, 32800, b+456, 1278656, 1)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1640)) = g
	aM = b + 1104
	cs = 2
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(aN<<1)+uint32(_consts[2]))))
	ad = aN * 12
	O = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[3])))
	ct = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[4])))
	if uint32(ct) <= uint32(O) {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[3]))) = O + aO
	cu = *(*int32)(unsafe.Add(a, _consts[5]))
	cv = 7
	*(*uint8)(unsafe.Add(a, uint32(cu+int32(uint32(O)>>4)))) = uint8(cv)
	P = O
aj:
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aM))) = base.F64_convert_i32_u(P)
	cx = 0
	cy = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = cy + P
	*(*uint16)(unsafe.Add(a, uint32(Q)+2)) = uint16(cs)
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(cx)
	*(*int64)(unsafe.Add(a, uint32(Q)+4)) = 65536
	aP = P + 16
	aQ = 2147483647
	if uint32(aP) < uint32(aQ) {
		goto ak
	}
	aR = aQ
al:
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = aR
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ew
	dn = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	R = e + base.I32_trunc_sat_f64_u(dn)
	cz = 0
	*(*uint8)(unsafe.Add(a, uint32(R)+16)) = uint8(cz)
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = 0
	cA = 1
	*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(cA)
	aS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[18])))
	if aS != 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1640)) = g
	cB = Fn2581(m, 101184)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	bv = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bv
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(cB)
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1640)) = g
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bv
	Fn1456(m, b+1072, b+440, 1066040, b+424)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
an:
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3168)))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bw
	do = *(*float64)(unsafe.Add(a, uint32(c)+3160))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = do
	if bw != 6 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1640)) = g
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eB
	Fn1507(m, b+1056, b+312)
	a = m.M
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if 1 < uint64(bx+-1) {
		goto ap
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	a9 = float64(0)
	if base.F64_gt(a8, a9)|base.F64_lt(a8, a9) == 1 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1640)) = g
	cJ = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	J = Fn2481(m, cJ, 72)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	S = e + J
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = J + 16
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(S))) = aT
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+1640)) = g
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eZ
	Fn2575(m, J, aT, b+184)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1640)) = g
	e0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e1
	Fn2575(m, J, 1, b+168)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = 2
	bC = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bC
	bD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bD
	bE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bE
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(J)
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1640)) = g
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bC
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bE
	Fn1138(m, b+1408, b+152, b+136, b+120)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
aq:
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = e6
ar:
	bF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bF
	bG = 4621256167635550208
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bG
	bH = 7
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bH
	bI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1640)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bG
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bH
	Fn634(m, b+944, l1, b+104, b+88, b+72, b+56)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	x = n
	goto g
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1640)) = g
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = er
	Fn1001(m, b+1120, b+488)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	aK = b + 1120
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1640)) = g
	if 9218868437227405311 < base.I64_reinterpret_f64(G)&9223372036854775807 {
		ac = 0
		goto as
	}
	a6 = float64(4.294967296e+09)
	ai = base.F64_copysign(base.F64_sub(G, base.F64_mul(base.F64_trunc(base.F64_mul(G, float64(2.3283064365386963e-10))), a6)), G)
	if base.F64_lt(ai, float64(0)) != 0 {
		goto at
	}
	a7 = ai
au:
	ac = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a7))
as:
	aL = ac
	n = ac
	goto ah
at:
	a7 = base.F64_add(ai, a6)
	goto au
ai:
	cw = Fn2503(m, aO, 7)
	a = m.M
	P = cw
	goto aj
ak:
	aR = aP
	goto al
am:
	*(*uint16)(unsafe.Add(a, uint32(R)+6)) = uint16(aS)
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1640)) = g
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eP
	Fn2612(m, b+1376, b+408, 69336, 1476800)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	bA = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bA
	bB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1640)) = g
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bA
	eW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eX
	Fn2439(m, b+1424, b+392, b+376, b+360, b+344, b+328)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto ar
n:
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1640)) = g
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eF
	Fn2612(m, b+1392, b+280, 69336, 1278800)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	by = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = by
	bz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1640)) = g
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = by
	eM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eN
	Fn2439(m, b+1408, b+264, b+248, b+232, b+216, b+200)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto aq
ap:
	if bx == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1620)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1628)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1636)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1640)) = g
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eD
	cE = Fn2487(m, b+296)
	a = m.M
	if cE == 0 {
		goto o
	}
	goto n
N:
	cT = Fn2503(m, aV, 72)
	a = m.M
	y = cT
	goto O
K:
	aX = int32(fh)
	m.G0 = b
	aY = *(*int32)(unsafe.Add(a, uint32(aX+4)))
	af = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = b + 940
	a0 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if a0 == 0 {
		goto p
	}
	if aZ == 0 {
		goto p
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if cZ == aZ {
		goto av
	}
	ag = 0
aw:
	if ag != 0 {
		dp = *(*float64)(unsafe.Add(a, uint32(b)+1640))
		c0 = *(*int32)(unsafe.Add(a, uint32(b)+1636))
		c1 = *(*int32)(unsafe.Add(a, uint32(b)+1632))
		c2 = *(*int32)(unsafe.Add(a, uint32(b)+1628))
		c3 = *(*int32)(unsafe.Add(a, uint32(b)+1624))
		c4 = *(*int32)(unsafe.Add(a, uint32(b)+1620))
		al = ag
		am = c0
		an = c1
		a1 = dp
		h = c4
		L = c3
		ao = c2
		ap = aY
		goto q
	}
	Fn20(m, af, aY)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	ag = a0
	goto aw
}
func Fn844(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, cX, cY, cZ, c0, c1, B, e, h, i, k, C, G, S, ac, c2 int64
	var c3, c4, c5, c6, c7, f, c8, am, c9, da, aM, aN, db, dc, dd, de int64
	var df, an, dg, dh, aO, aP, di, dj, dk, dl, dm, ao, dn, do, aQ, aR int64
	var dp, dq, dr, ds, dt, ap, du, dv, aS, aT, dw, dx, dy, dz, dA, dB int64
	var dC, aU, aV, dD, dE, ad, aW, aX, aY, aZ, l, dF, dG, dH, dI, dJ int64
	var dK, dL, dM, dN, dO, dP, dQ, a0, n, dR, dS, dT, dU, dV, dW, dX int64
	var dY, a1, a2, dZ, d0, d1, d2, aq, ar, a3, d3, d4, d5, a4, D, a5 int64
	var a6, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, a7, a8 int64
	var a9, o, ej, ek, el, em, en, eo, ba, bb, ep, eq, er, es, et, eu int64
	var ev, ew, bc, bd, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, be, bf int64
	var eH, eI, eJ, eK, bg, eL, eM, eN, eO, eP, eQ, as, bh, bi, bj, p int64
	var eR, eS, eT, eU, eV, eW, eX, eY, bk, bl, eZ, e0, e1, e2, bm, bn int64
	var e3, e4, bo, bp, bq, br, bs, e5, e6, e7, e8, e9, bt, bu, fa, fb int64
	var bv, fc, fd, fe, ff, fg, fh, at, fi, fj, fk, fl, fm, bw, bx, fn int64
	var fo, fp, fq, fr, fs, E, by, bz, bA, bB, bC, bD, bE, q, ft, fu int64
	var fv, fw, fx, fy, fz, fA, bF, bG, bH, bI, bJ, fB, fC, fD, fE, fF int64
	var H, bK, bL, bM, bN, bO, bP, r, fG, fH, fI, fJ, fK, fL, fM, fN int64
	var bQ, bR, fO, fP, T, bS, bT, bU, bV, bW, s, fQ, fR, fS, fT, fU int64
	var fV, fW, fX, bX, bY, bZ, b0, b1, au, av, aw, ax, ay, b2, b3, b4 int64
	var b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, fY, fZ, az, aA, aB, aC int64
	var aD, aE, aF, aG, f0, f1, cf, cg int64
	var f2, b, f3, f4, f5, F, f6, ch, f7, f8, t, f9, U, I, ga, u int32
	var ci, cj, gb, ae, V, J, gc, v, ck, cl, gd, af, W, K, ge, w int32
	var cm, cn, gf, ag, X, L, gg, x, co, cp, gh, ah, gi, gj, gk, gl int32
	var gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, cq, N, gx, gy, c, cr int32
	var aH, gz, gA, gB, cs, gC, gD, gE, gF, gG, gH, gI, ct, cu, cv, cw int32
	var cx, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX int32
	var gY, Y, O, gZ, y, cy, cz, g0, Z, aa, P, g1, z, cA, cB, g2 int32
	var ai, g3, g4, g5, g6, g7, g8, g9, ha, ab, Q, hb, A, cC, cD, hc int32
	var aj, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn int32
	var ho, g, hp, j, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB float64
	var hC, hD, hE, hF, cE, cF, hG, hH, cG, aI, cH, cI, R, cJ, aJ, cK float64
	var hI, hJ, hK, ak, cL, cM, hL, hM, hN, hO, cN, hP, hQ, hR, hS, al float64
	var cO, hT, cP, cQ, cR, hU, hV, hW, hX, cS, cT, cU, aK, cV, cW, aL float64
	_, _ = f4, f9
	d = 0
	f2 = m.G0
	b = f2 - 2112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = d
	cX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cY
	Fn2612(m, b+2096, b+1552, 87840, 1219256)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(l5))) = c0
	f4 = 0
	f5 = *(*int32)(unsafe.Add(a, _consts[17]))
	F = f5 + 612
	f6 = *(*int32)(unsafe.Add(a, _consts[0]))
	ch = f6 + l2
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	ho = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	B = 0
	e = c1
	g = ho
	h = B
	i = B
	k = B
	C = B
	G = B
	S = B
	ac = B
x:
	f7 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if f7 != 7 {
		goto y
	}
	hp = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(hp) == 0 {
		goto z
	}
y:
	c2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = c7
	Fn2612(m, b+1920, b+1536, 87784, 1219328)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = f
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = c8
	j = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	if f != 1 {
		goto A
	}
	if base.F64_eq(j, float64(0)) != 0 {
		goto b
	}
	if base.F64_eq(j, float64(11)) != 0 {
		goto b
	}
	if base.F64_eq(j, float64(14)) != 0 {
		goto b
	}
	if base.F64_eq(j, float64(15)) != 0 {
		goto b
	}
	if base.F64_eq(j, float64(1)) != 0 {
		goto o
	}
	if base.F64_eq(j, float64(27)) != 0 {
		goto p
	}
	if base.F64_eq(j, float64(5)) != 0 {
		goto c
	}
	if base.F64_ne(j, float64(6)) != 0 {
		goto e
	}
B:
	fY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fZ
	Fn834(m, b+1920, l2, b+688)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	az = e
	aL = g
	aA = h
	aB = i
	aC = k
	aD = C
	aE = G
	aF = S
	aG = ac
q:
	f0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f1
	Fn2612(m, b+1920, b, 87808, 1220768)
	a = m.M
	hn = m.ExcPending
	if hn == 0 {
		cf = *(*int64)(unsafe.Add(a, uint32(b)+1928))
		*(*int64)(unsafe.Add(a, uint32(b)+2104)) = cf
		cg = *(*int64)(unsafe.Add(a, uint32(b)+1920))
		*(*int64)(unsafe.Add(a, uint32(b)+2096)) = cg
		*(*int64)(unsafe.Add(a, uint32(l5)+8)) = cf
		*(*int64)(unsafe.Add(a, uint32(l5))) = cg
		e = az
		g = aL
		h = aA
		i = aB
		k = aC
		C = aD
		G = aE
		S = aF
		ac = aG
		goto x
	}
a:
	return
r:
	az = b8
	aL = cW
	aA = b9
	aB = ca
	aC = cb
	aD = cc
	aE = cd
	aF = ce
	aG = 6
	goto q
s:
	b8 = b2
	cW = cV
	b9 = b3
	ca = b4
	cb = b5
	cc = b6
	cd = b7
	ce = 6
	goto r
f:
	b2 = au
	cV = aK
	b3 = av
	b4 = aw
	b5 = ax
	b6 = ay
	b7 = 6
	goto s
t:
	b1 = 6
	au = bY
	aK = cU
	av = bZ
	aw = b0
	ax = b1
	ay = b1
	goto f
z:
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = g
	hl = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if hl == 0 {
		goto C
	}
	fW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fX
D:
	m.G0 = b + 2112
	return
E:
	fM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fN
	Fn2612(m, b+1920, b+976, 4488, 1220624)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bR
	fO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = fP
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bQ
	Fn196(m, b+1920, l2, b+960, b+944)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	if G == 6 {
		bS = e
		cT = g
		bT = h
		bU = i
		bV = k
		bW = C
		goto F
	}
	hi = Fn2579(m, F, l2)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	T = 6
	bS = T
	cT = base.F64_convert_i32_u(hi)
	bT = T
	bU = T
	bV = T
	bW = T
F:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = s
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fR
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = s
	fS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fV
	Fn844(m, b+1920, b+928, l2, b+912, b+896, b+880, b+864)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	au = bS
	aK = cT
	av = bT
	aw = bU
	ax = bV
	ay = bW
	goto f
G:
	fz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fA
	Fn2612(m, b+1920, b+1136, 87936, 1220552)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bG
	bH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = bH
	bI = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bF
	ab = b + 1120
	Q = b + 1104
	hb = m.G0
	A = hb - 32
	m.G0 = A
	bJ = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	if bJ != 1 {
		goto H
	}
	fB = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	hU = *(*float64)(unsafe.Add(a, uint32(ab)))
	hV = *(*float64)(unsafe.Add(a, uint32(Q)))
	aj = base.B2i32(fB == 1) & base.F64_eq(hU, hV)
g:
	m.G0 = A + 32
	if aj == 0 {
		az = e
		aL = g
		aA = h
		aB = i
		aC = k
		aD = C
		aE = G
		aF = S
		aG = ac
		goto q
	}
	if S == 6 {
		bK = e
		cS = g
		bL = h
		bM = i
		bN = k
		bO = C
		bP = G
		goto I
	}
	hd = Fn2579(m, F, l2)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	H = 6
	bK = H
	cS = base.F64_convert_i32_u(hd)
	bL = H
	bM = H
	bN = H
	bO = H
	bP = H
I:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = r
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = fH
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = r
	fI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fL
	Fn844(m, b+1920, b+1088, l2, b+1072, b+1056, b+1040, b+1024)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	b2 = bK
	cV = cS
	b3 = bL
	b4 = bM
	b5 = bN
	b6 = bO
	b7 = bP
	goto s
J:
	eX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = eY
	Fn2612(m, b+1920, b+1488, 4488, 1220192)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bl
	eZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bk
	Fn196(m, b+1920, l2, b+1472, b+1456)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = e2
	Fn2612(m, b+1920, b+1440, 87856, 1220264)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bm
	e3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = e4
	Fn2612(m, b+1920, b+1424, 87936, 1220336)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bp
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = bq
	br = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bo
	Y = b + 1408
	O = b + 1392
	gZ = m.G0
	y = gZ - 32
	m.G0 = y
	bs = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	if bs != 1 {
		goto K
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(O)+8))
	hL = *(*float64)(unsafe.Add(a, uint32(Y)))
	hM = *(*float64)(unsafe.Add(a, uint32(O)))
	Z = base.B2i32(e5 == 1) & base.F64_eq(hL, hM)
h:
	m.G0 = y + 32
	if Z != 0 {
		goto L
	}
	if Z != 0 {
		goto M
	}
	cN = float64(1)
N:
	al = cN
O:
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = al
	cO = float64(0)
	if base.F64_gt(al, cO)|base.F64_lt(al, cO) != 0 {
		goto P
	}
	fh = int64(*(*uint8)(unsafe.Add(a, uint32(ch)+4016)))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = fh
	hT = *(*float64)(unsafe.Add(a, uint32(ch)+4008))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = hT
P:
	at = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = at
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = fi
	if 1 < uint64(at+-1) {
		goto Q
	}
	cP = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	cQ = float64(0)
	if base.F64_gt(cP, cQ)|base.F64_lt(cP, cQ) != 1 {
		goto i
	}
u:
	if ac == 6 {
		by = e
		cR = g
		bz = h
		bA = i
		bB = k
		bC = C
		bD = G
		bE = S
		goto R
	}
	g7 = Fn2579(m, F, l2)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	E = 6
	by = E
	cR = base.F64_convert_i32_u(g7)
	bz = E
	bA = E
	bB = E
	bC = E
	bD = E
	bE = E
R:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = q
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = q
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fy
	Fn844(m, b+1920, b+1248, l2, b+1232, b+1216, b+1200, b+1184)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	b8 = by
	cW = cR
	b9 = bz
	ca = bA
	cb = bB
	cc = bC
	cd = bD
	ce = bE
	goto r
c:
	eF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = eG
	Fn2612(m, b+1920, b+560, 4488, 1219976)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bf
	eH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = be
	Fn196(m, b+1920, l2, b+544, b+528)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eK
	Fn2612(m, b+1920, b+512, 87784, 1220048)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bg
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = eL
	if bg != 1 {
		goto S
	}
	hJ = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	if base.F64_eq(hJ, float64(5)) != 0 {
		ak = float64(0)
		goto T
	}
S:
	eM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eN
	Fn2612(m, b+2000, b+496, 87784, 1220120)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	hK = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	ak = base.F64_convert_i32_u(base.B2i32(eO != 1) | base.F64_ne(hK, float64(27)))
T:
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = ak
	cL = float64(0)
	if base.F64_gt(ak, cL)|base.F64_lt(ak, cL) != 0 {
		goto U
	}
	eP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eQ
	Fn834(m, b+1920, l2, b+480)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
U:
	if k == 6 {
		bh = e
		cM = g
		bi = h
		bj = i
		goto V
	}
	gS = Fn2579(m, F, l2)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	as = 6
	bh = as
	cM = base.F64_convert_i32_u(gS)
	bi = as
	bj = as
V:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = p
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = p
	eT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eW
	Fn844(m, b+1920, b+464, l2, b+448, b+432, b+416, b+400)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	bY = bh
	cU = cM
	bZ = bi
	b0 = bj
	goto t
p:
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	if ep == 1 {
		ct = b + 2064
		goto W
	}
	eq = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = er
	Fn1001(m, b+1920, b+672)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	ct = b + 1920
W:
	R = *(*float64)(unsafe.Add(a, uint32(ct)))
	if base.F64_lt(base.F64_abs(R), float64(9.223372036854776e+18)) == 0 {
		goto X
	}
	cv = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(R))
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = 2
	cw = 1
	cx = int32(uint32(cv)>>(uint(cw)%32)) & cw
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = base.F64_convert_i32_u(cx)
	if cx == 0 {
		goto c
	}
	es = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = et
	Fn2612(m, b+1920, b+656, 87856, 1219760)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = eu
	hI = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = hI
	ev = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ew
	Fn2612(m, b+1920, b+640, 68448, 1219832)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bc
	ex = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ey
	Fn2612(m, b+1952, b+624, 87976, 1219904)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eE
	Fn876(m, b+1920, l2, b+608, b+592, b+576)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	goto c
v:
	bY = ba
	cU = cI
	bZ = bb
	b0 = 6
	goto t
o:
	dX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dY
	Fn2612(m, b+1920, b+384, 4488, 1219472)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = a2
	dZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a1
	Fn196(m, b+1920, l2, b+368, b+352)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d2
	Fn2612(m, b+1920, b+336, 87856, 1219544)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aq
	Fn2612(m, b+1920, b+320, 97232, 1219616)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = a3
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = d3
	cq = base.I32_wrap_i64(a3)
	if cq != 33 {
		goto Z
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d5
	N = b + 1808
	gx = 0
	gy = m.G0
	c = gy - 48
	m.G0 = c
	cr = *(*int32)(unsafe.Add(a, _consts[0]))
	hG = *(*float64)(unsafe.Add(a, uint32(b+304)))
	aH = cr + base.I32_trunc_sat_f64_u(hG)
	gz = *(*int32)(unsafe.Add(a, uint32(aH)))
	if gz == gx {
		goto aa
	}
	gA = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if gA != 0 {
		goto ab
	}
aa:
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = a4
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = a4
d:
	a6 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a6
	d6 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d6
	cs = base.I32_wrap_i64(a6)
	if cs == 33 {
		goto ac
	}
	if cs != 6 {
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(N))) = 4665034322607079424
w:
	m.G0 = c + 48
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ea
	gC = Fn2593(m, b+288, 7560, 8)
	a = m.M
	aI = base.F64_convert_i32_s(gC)
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = aI
	if base.F64_eq(aI, float64(0)) != 0 {
		goto af
	}
	eb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ec
	Fn2612(m, b+1984, b+272, 4488, 1219688)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ei
	Fn830(m, b+1920, l2, b+256, b+240, b+224)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
af:
	if i == 6 {
		a8 = e
		cH = g
		a9 = h
		goto ag
	}
	gF = Fn2579(m, F, l2)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	a7 = 6
	a8 = a7
	cH = base.F64_convert_i32_u(gF)
	a9 = a7
ag:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = o
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = o
	el = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eo
	Fn844(m, b+1920, b+208, l2, b+192, b+176, b+160, b+144)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	ba = a8
	cI = cH
	bb = a9
	goto v
b:
	dL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dM
	Fn2612(m, b+2048, b+128, 4488, 1219400)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dQ
	Fn506(m, b+1920, l2, float64(4), b+112, b+96)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	if h == 6 {
		a0 = e
		cF = g
		goto ah
	}
	gq = Fn2579(m, F, l2)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	a0 = 6
	cF = base.F64_convert_i32_u(gq)
ah:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = n
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	dT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dW
	Fn844(m, b+1920, b+80, l2, b+64, b+48, b+32, b+16)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	ba = a0
	cI = cF
	bb = 6
	goto v
e:
	am = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = am
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = da
	aM = 4628011567076605952
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = am
	U = b + 1520
	I = b + 1504
	ga = m.G0
	u = ga - 32
	m.G0 = u
	aN = *(*int64)(unsafe.Add(a, uint32(U)+8))
	if aN != am {
		goto ai
	}
	db = *(*int64)(unsafe.Add(a, uint32(I)+8))
	hq = *(*float64)(unsafe.Add(a, uint32(U)))
	hr = *(*float64)(unsafe.Add(a, uint32(I)))
	ae = base.B2i32(db == 1) & base.F64_eq(hq, hr)
j:
	m.G0 = u + 32
	if ae != 0 {
		goto J
	}
	an = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = an
	dg = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dh
	aO = 4626885667169763328
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = an
	V = b + 1168
	J = b + 1152
	gc = m.G0
	v = gc - 32
	m.G0 = v
	aP = *(*int64)(unsafe.Add(a, uint32(V)+8))
	if aP != an {
		goto aj
	}
	di = *(*int64)(unsafe.Add(a, uint32(J)+8))
	hu = *(*float64)(unsafe.Add(a, uint32(V)))
	hv = *(*float64)(unsafe.Add(a, uint32(J)))
	af = base.B2i32(di == 1) & base.F64_eq(hu, hv)
k:
	m.G0 = v + 32
	if af != 0 {
		goto G
	}
	ao = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ao
	dn = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = do
	aQ = 4629137466983448576
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ao
	W = b + 1008
	K = b + 992
	ge = m.G0
	w = ge - 32
	m.G0 = w
	aR = *(*int64)(unsafe.Add(a, uint32(W)+8))
	if aR != ao {
		goto ak
	}
	dp = *(*int64)(unsafe.Add(a, uint32(K)+8))
	hy = *(*float64)(unsafe.Add(a, uint32(W)))
	hz = *(*float64)(unsafe.Add(a, uint32(K)))
	ag = base.B2i32(dp == 1) & base.F64_eq(hy, hz)
l:
	m.G0 = w + 32
	if ag != 0 {
		goto E
	}
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ap
	du = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dv
	aS = 4619567317775286272
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ap
	X = b + 848
	L = b + 832
	gg = m.G0
	x = gg - 32
	m.G0 = x
	aT = *(*int64)(unsafe.Add(a, uint32(X)+8))
	if aT != ap {
		goto al
	}
	dw = *(*int64)(unsafe.Add(a, uint32(L)+8))
	hC = *(*float64)(unsafe.Add(a, uint32(X)))
	hD = *(*float64)(unsafe.Add(a, uint32(L)))
	ah = base.B2i32(dw == 1) & base.F64_eq(hC, hD)
m:
	m.G0 = x + 32
	if ah == 0 {
		goto am
	}
	dB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dC
	Fn2612(m, b+1920, b+816, 4488, 1220696)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = aV
	dD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aU
	Fn196(m, b+1920, l2, b+800, b+784)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
am:
	if C == 6 {
		aW = e
		cE = g
		aX = h
		aY = i
		aZ = k
		goto an
	}
	gk = Fn2579(m, F, l2)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	ad = 6
	aW = ad
	cE = base.F64_convert_i32_u(gk)
	aX = ad
	aY = ad
	aZ = ad
an:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = l
	dF = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = l
	dH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dK
	Fn844(m, b+1920, b+768, l2, b+752, b+736, b+720, b+704)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	au = aW
	aK = cE
	av = aX
	aw = aY
	ax = aZ
	ay = 6
	goto f
A:
	t = base.I32_trunc_sat_f64_u(j)
	f9 = base.B2i32(base.I32_wrap_i64(f) != 1)
	if base.I32_wrap_i64(f) != 1 {
		goto ao
	}
	if t == 0 {
		goto b
	}
ao:
	if base.I32_wrap_i64(f) != 1 {
		goto ap
	}
	if t == 11 {
		goto b
	}
ap:
	if base.I32_wrap_i64(f) != 1 {
		goto aq
	}
	if t == 14 {
		goto b
	}
aq:
	if base.I32_wrap_i64(f) != 1 {
		goto ar
	}
	if t == 15 {
		goto b
	}
ar:
	if base.I32_wrap_i64(f) != 1 {
		goto as
	}
	if t == 1 {
		goto o
	}
as:
	if base.I32_wrap_i64(f) != 1 {
		goto at
	}
	if t == 27 {
		goto p
	}
at:
	if base.I32_wrap_i64(f) != 1 {
		goto au
	}
	if t == 5 {
		goto c
	}
au:
	if base.I32_wrap_i64(f) != 1 {
		goto e
	}
	if t == 6 {
		goto B
	}
	goto e
ai:
	ci = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cj = base.I32_wrap_i64(aN)
	if cj&-129 != 67 {
		goto av
	}
	if ci&-129 == 67 {
		dc = *(*int64)(unsafe.Add(a, uint32(U)+8))
		*(*int64)(unsafe.Add(a, uint32(u)+24)) = dc
		dd = *(*int64)(unsafe.Add(a, uint32(U)))
		*(*int64)(unsafe.Add(a, uint32(u)+16)) = dd
		de = *(*int64)(unsafe.Add(a, uint32(I)))
		*(*int64)(unsafe.Add(a, uint32(u))) = de
		df = *(*int64)(unsafe.Add(a, uint32(I)+8))
		*(*int64)(unsafe.Add(a, uint32(u)+8)) = df
		gb = Fn2594(m, u+16, u)
		a = m.M
		ae = gb
		goto j
	}
av:
	if cj != ci {
		ae = 0
		goto j
	}
	hs = *(*float64)(unsafe.Add(a, uint32(U)))
	ht = *(*float64)(unsafe.Add(a, uint32(I)))
	ae = base.B2i32(base.I32_trunc_sat_f64_u(hs) == base.I32_trunc_sat_f64_u(ht))
	goto j
aj:
	ck = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cl = base.I32_wrap_i64(aP)
	if cl&-129 != 67 {
		goto aw
	}
	if ck&-129 == 67 {
		dj = *(*int64)(unsafe.Add(a, uint32(V)+8))
		*(*int64)(unsafe.Add(a, uint32(v)+24)) = dj
		dk = *(*int64)(unsafe.Add(a, uint32(V)))
		*(*int64)(unsafe.Add(a, uint32(v)+16)) = dk
		dl = *(*int64)(unsafe.Add(a, uint32(J)))
		*(*int64)(unsafe.Add(a, uint32(v))) = dl
		dm = *(*int64)(unsafe.Add(a, uint32(J)+8))
		*(*int64)(unsafe.Add(a, uint32(v)+8)) = dm
		gd = Fn2594(m, v+16, v)
		a = m.M
		af = gd
		goto k
	}
aw:
	if cl != ck {
		af = 0
		goto k
	}
	hw = *(*float64)(unsafe.Add(a, uint32(V)))
	hx = *(*float64)(unsafe.Add(a, uint32(J)))
	af = base.B2i32(base.I32_trunc_sat_f64_u(hw) == base.I32_trunc_sat_f64_u(hx))
	goto k
ak:
	cm = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cn = base.I32_wrap_i64(aR)
	if cn&-129 != 67 {
		goto ax
	}
	if cm&-129 == 67 {
		dq = *(*int64)(unsafe.Add(a, uint32(W)+8))
		*(*int64)(unsafe.Add(a, uint32(w)+24)) = dq
		dr = *(*int64)(unsafe.Add(a, uint32(W)))
		*(*int64)(unsafe.Add(a, uint32(w)+16)) = dr
		ds = *(*int64)(unsafe.Add(a, uint32(K)))
		*(*int64)(unsafe.Add(a, uint32(w))) = ds
		dt = *(*int64)(unsafe.Add(a, uint32(K)+8))
		*(*int64)(unsafe.Add(a, uint32(w)+8)) = dt
		gf = Fn2594(m, w+16, w)
		a = m.M
		ag = gf
		goto l
	}
ax:
	if cn != cm {
		ag = 0
		goto l
	}
	hA = *(*float64)(unsafe.Add(a, uint32(W)))
	hB = *(*float64)(unsafe.Add(a, uint32(K)))
	ag = base.B2i32(base.I32_trunc_sat_f64_u(hA) == base.I32_trunc_sat_f64_u(hB))
	goto l
al:
	co = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cp = base.I32_wrap_i64(aT)
	if cp&-129 != 67 {
		goto ay
	}
	if co&-129 == 67 {
		dx = *(*int64)(unsafe.Add(a, uint32(X)+8))
		*(*int64)(unsafe.Add(a, uint32(x)+24)) = dx
		dy = *(*int64)(unsafe.Add(a, uint32(X)))
		*(*int64)(unsafe.Add(a, uint32(x)+16)) = dy
		dz = *(*int64)(unsafe.Add(a, uint32(L)))
		*(*int64)(unsafe.Add(a, uint32(x))) = dz
		dA = *(*int64)(unsafe.Add(a, uint32(L)+8))
		*(*int64)(unsafe.Add(a, uint32(x)+8)) = dA
		gh = Fn2594(m, x+16, x)
		a = m.M
		ah = gh
		goto m
	}
ay:
	if cp != co {
		ah = 0
		goto m
	}
	hE = *(*float64)(unsafe.Add(a, uint32(X)))
	hF = *(*float64)(unsafe.Add(a, uint32(L)))
	ah = base.B2i32(base.I32_trunc_sat_f64_u(hE) == base.I32_trunc_sat_f64_u(hF))
	goto m
Z:
	if cq == 6 {
		goto az
	}
	cG = float64(0)
aA:
	aI = cG
	goto ae
ab:
	gB = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	D = *(*int64)(unsafe.Add(a, uint32(cr+gB)))
	if D == 0 {
		a5 = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = a5
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = a5
		goto d
	}
	if !(18444492273895866367 < uint64(D)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = D
		goto d
	}
	if D&4398046511104 != 0 {
		Fn2482(m, c+32, D)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto d
ad:
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(N))) = 4665051914793123840
	goto w
ac:
	d7 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d8
	Fn1283(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 195
	hH = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(N))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(hH))
	goto w
az:
	cG = float64(1)
	goto aA
X:
	if 9218868437227405311 < base.I64_reinterpret_f64(R)&9223372036854775807 {
		cu = 0
		goto aB
	}
	cJ = float64(4.294967296e+09)
	aJ = base.F64_copysign(base.F64_sub(R, base.F64_mul(base.F64_trunc(base.F64_mul(R, float64(2.3283064365386963e-10))), cJ)), R)
	if base.F64_lt(aJ, float64(0)) != 0 {
		goto aC
	}
	cK = aJ
aD:
	cu = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cK))
aB:
	cv = cu
	goto Y
aC:
	cK = base.F64_add(aJ, cJ)
	goto aD
L:
	bt = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bt
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bt
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fb
	aa = b + 1376
	P = b + 1360
	g1 = m.G0
	z = g1 - 32
	m.G0 = z
	bv = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	if bv != 1 {
		goto aE
	}
	fc = *(*int64)(unsafe.Add(a, uint32(P)+8))
	hP = *(*float64)(unsafe.Add(a, uint32(aa)))
	hQ = *(*float64)(unsafe.Add(a, uint32(P)))
	ai = base.B2i32(fc == 1) & base.F64_eq(hP, hQ)
n:
	m.G0 = z + 32
	al = base.F64_convert_i32_s(ai)
	goto O
K:
	cy = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cz = base.I32_wrap_i64(bs)
	if cz&-129 != 67 {
		goto aF
	}
	if cy&-129 == 67 {
		e6 = *(*int64)(unsafe.Add(a, uint32(Y)+8))
		*(*int64)(unsafe.Add(a, uint32(y)+24)) = e6
		e7 = *(*int64)(unsafe.Add(a, uint32(Y)))
		*(*int64)(unsafe.Add(a, uint32(y)+16)) = e7
		e8 = *(*int64)(unsafe.Add(a, uint32(O)))
		*(*int64)(unsafe.Add(a, uint32(y))) = e8
		e9 = *(*int64)(unsafe.Add(a, uint32(O)+8))
		*(*int64)(unsafe.Add(a, uint32(y)+8)) = e9
		g0 = Fn2594(m, y+16, y)
		a = m.M
		Z = g0
		goto h
	}
aF:
	if cz != cy {
		Z = 0
		goto h
	}
	hN = *(*float64)(unsafe.Add(a, uint32(Y)))
	hO = *(*float64)(unsafe.Add(a, uint32(O)))
	Z = base.B2i32(base.I32_trunc_sat_f64_u(hN) == base.I32_trunc_sat_f64_u(hO))
	goto h
M:
	cN = float64(0)
	goto N
aE:
	cA = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cB = base.I32_wrap_i64(bv)
	if cB&-129 != 67 {
		goto aG
	}
	if cA&-129 == 67 {
		fd = *(*int64)(unsafe.Add(a, uint32(aa)+8))
		*(*int64)(unsafe.Add(a, uint32(z)+24)) = fd
		fe = *(*int64)(unsafe.Add(a, uint32(aa)))
		*(*int64)(unsafe.Add(a, uint32(z)+16)) = fe
		ff = *(*int64)(unsafe.Add(a, uint32(P)))
		*(*int64)(unsafe.Add(a, uint32(z))) = ff
		fg = *(*int64)(unsafe.Add(a, uint32(P)+8))
		*(*int64)(unsafe.Add(a, uint32(z)+8)) = fg
		g2 = Fn2594(m, z+16, z)
		a = m.M
		ai = g2
		goto n
	}
aG:
	if cB != cA {
		ai = 0
		goto n
	}
	hR = *(*float64)(unsafe.Add(a, uint32(aa)))
	hS = *(*float64)(unsafe.Add(a, uint32(P)))
	ai = base.B2i32(base.I32_trunc_sat_f64_u(hR) == base.I32_trunc_sat_f64_u(hS))
	goto n
i:
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fm
	Fn2612(m, b+1968, b+1328, 91752, 1220408)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bw
	Fn2612(m, b+1936, b+1312, 91768, 1220480)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fs
	Fn1682(m, b+1920, b+1296, b+1280, b+1264)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	goto u
Q:
	if at == 0 {
		goto i
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fk
	g3 = Fn2487(m, b+1344)
	a = m.M
	if g3 != 0 {
		goto u
	}
	goto i
H:
	cC = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	cD = base.I32_wrap_i64(bJ)
	if cD&-129 != 67 {
		goto aH
	}
	if cC&-129 == 67 {
		fC = *(*int64)(unsafe.Add(a, uint32(ab)+8))
		*(*int64)(unsafe.Add(a, uint32(A)+24)) = fC
		fD = *(*int64)(unsafe.Add(a, uint32(ab)))
		*(*int64)(unsafe.Add(a, uint32(A)+16)) = fD
		fE = *(*int64)(unsafe.Add(a, uint32(Q)))
		*(*int64)(unsafe.Add(a, uint32(A))) = fE
		fF = *(*int64)(unsafe.Add(a, uint32(Q)+8))
		*(*int64)(unsafe.Add(a, uint32(A)+8)) = fF
		hc = Fn2594(m, A+16, A)
		a = m.M
		aj = hc
		goto g
	}
aH:
	if cD != cC {
		aj = 0
		goto g
	}
	hW = *(*float64)(unsafe.Add(a, uint32(ab)))
	hX = *(*float64)(unsafe.Add(a, uint32(Q)))
	aj = base.B2i32(base.I32_trunc_sat_f64_u(hW) == base.I32_trunc_sat_f64_u(hX))
	goto g
C:
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bX
	*(*int64)(unsafe.Add(a, uint32(l0))) = bX
	goto D
}
func Fn945(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bh, bi, b, f, O, P, E, u, bj, bk, bl, bm, t, bn, Q, v int32
	var R, e, S, j, bo, bp, bq, br, bs, bt, bu, bv, T, k, U, F int32
	var bw, bx, by, V, bz, bA, bB, W, l, X, G, bC, bD, bE, Y, bF int32
	var bG, bH, bI, bJ, w, bK, x, Z, bL, bM, bN, bO, bP, bQ, bR, bS int32
	var bT, bU, y, bV, z, aa, bW, bX, ab, bY, bZ, ac, ad, n, b0, b1 int32
	var b2, ae, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, af, ag, cd, A int32
	var ce, cf, ah, ai, cg, B, aj, ak, ch, C, ci, al, cj, am, ck, an int32
	var o, cl, cm, cn, ao, co, cp, cq, cr, cs, ct, H, cu int32
	var c, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, ap, aq, cF, cG, p int64
	var cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW int64
	var q, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db int64
	var dc, dd, de, ar, as, df, at, dg, dh, di, dj, dk, dl, dm, au, dn int64
	var do, dp, dq, dr, av, aw, ds, ax, dt, du, dv, dw, dx, dy, dz, dA int64
	var dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, i, ay, dM, dN, dO int64
	var r, dP, dQ, dR, dS, dT, dU, az, aA, dV, aB, dW, dX, dY, dZ, d0 int64
	var aC, aD, d1, d2, aE, aF, d3, d4, d5, d6, aG, aH, D, aI, aJ, d7 int64
	var d8, aK, aL, d9, ea, eb, ec, aM, aN, aO, ed, aP, aQ, ee, ef, aR int64
	var aS, eg, eh, ei, ej, aT, aU, ek, el, em, en, I, eo, ep, eq, aV int64
	var s, er, es, et, eu, ev, ew, aW, aX, ex, aY, ey, ez, eA, eB, eC int64
	var eD, eE, aZ, eF, eG, eH, eI, a0, a1 int64
	var J, d, eJ, eK, eL, eM, eN, eO, eP, K, eQ, g, eR, eS, L, a2 float64
	var eT, eU, a3, a4, eV, eW, a5, a6, N, a7, a8, a9, ba, bb, bc, h float64
	var bd, be, bf, bg, eX float64
	_, _, _, _ = bo, bp, b8, b9
	bh = 0
	c = 0
	bi = m.G0
	b = bi - 1488
	m.G0 = b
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
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	O = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[2]))))
	E = O * 12
	u = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[3])))
	bj = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[4])))
	if uint32(bj) <= uint32(u) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[3]))) = u + P
	bk = *(*int32)(unsafe.Add(a, _consts[5]))
	bl = 72
	*(*uint8)(unsafe.Add(a, uint32(bk+int32(uint32(u)>>4)))) = uint8(bl)
	t = u
E:
	bn = 0
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	v = Q + t
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = bn
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 4
	R = t + 16
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(v))) = bh
	base.MemoryFill(m, Q+R, int32(0), int32(32))
	e = f + t
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 72
	J = base.F64_convert_i32_u(t)
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = J
	S = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	j = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	bo = base.B2i32(j != 72)
	bp = base.B2i32(j&-129 != 67)
	d = float64(0)
r:
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = d
	if j != 72 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 1
	eJ = *(*float64)(unsafe.Add(a, uint32(l4)))
	bq = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(eJ))))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(bq)
G:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	if cx != 1 {
		goto s
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	if cy != 1 {
		goto s
	}
	eK = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	eL = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	if base.F64_lt(eK, eL) != 0 {
		goto t
	}
H:
	dE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dF
	Fn914(m, b+1280, b+944)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(l3))) = dH
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(bR) < 29 {
		goto I
	}
	bS = 0
	eP = *(*float64)(unsafe.Add(a, _consts[19]))
	m.Host.Op(m, base.I32_trunc_sat_f64_u(eP), bS)
	a = m.M
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dJ
	K = *(*float64)(unsafe.Add(a, _consts[20]))
	eQ = *(*float64)(unsafe.Add(a, _consts[21]))
	Fn2629(m, base.I32_trunc_sat_f64_u(K), b+720, base.I32_trunc_sat_f64_u(eQ))
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	if bU != 0 {
		goto J
	}
	a2 = float64(0)
K:
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = a2
	b8 = 0
	d3 = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d3
	b9 = 8
	d4 = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d4
	d5 = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d5
	d6 = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d6
	Fn1680(m, b+1456, b+528, b+512)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[26])) = 6
	eT = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	*(*float64)(unsafe.Add(a, _consts[20])) = eT
	aG = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = aG
	aH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aH
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = D
	Fn910(m, b+1280, b+496, b+480)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[27])) = 6
	eU = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, _consts[28])) = eU
	aI = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aI
	aJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aJ
	d7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d8
	Fn915(m, b+1280, b+464, b+448)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, _consts[29])) = K
	*(*int64)(unsafe.Add(a, _consts[30])) = 6
	aK = *(*int64)(unsafe.Add(a, _consts[31]))
	a3 = *(*float64)(unsafe.Add(a, _consts[32]))
	a4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aL != 1 {
		goto L
	}
	A = base.B2i32(aK == 1) & base.F64_eq(a4, a3)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = base.F64_convert_i32_s(A)
	aM = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aM
	aN = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aN
	aO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aM
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ed
	Fn910(m, b+1280, b+400, b+384)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	eV = *(*float64)(unsafe.Add(a, _consts[33]))
	m.Host.Op(m, base.I32_trunc_sat_f64_u(eV), int32(6))
	a = m.M
	H = b + 1056
M:
	a0 = 1
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = a0
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(H))) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a1
	Fn916(m, l0, b+368)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	m.G0 = b + 1488
	return
D:
	bm = Fn2503(m, P, 72)
	a = m.M
	t = bm
	goto E
F:
	cv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cw
	Fn1690(m, b+1440, b+992)
	a = m.M
	br = m.ExcPending
	if br == 0 {
		goto G
	}
a:
	return
t:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cE
	eM = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	bu = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(eM))+12))
	if bu == 0 {
		goto N
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ap
	Fn2612(m, b+1376, b+352, 64064, 1051200)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = d
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cG
	if j != 72 {
		goto O
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto u
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto u
	}
	k = base.I32_trunc_sat_f64_u(d)
P:
	if 2147483646 < uint32(k) {
		goto v
	}
	if base.F64_ne(d, base.F64_convert_i32_u(k)) != 0 {
		goto v
	}
	eN = *(*float64)(unsafe.Add(a, uint32(l4)))
	U = base.I32_trunc_sat_f64_u(eN)
	F = f + U
	bw = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(bw) <= uint32(k) {
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(bx) <= uint32(k) {
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(F)+4))
	p = *(*int64)(unsafe.Add(a, uint32(f+by+k<<3)))
	if p == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(p) {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = p
d:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aw
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ds
	if base.I32_wrap_i64(aw) != 0 {
		goto R
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(U)
	ax = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ax
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dt
	Fn1583(m, b+1312, b+240, k)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
R:
	du = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dv
e:
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dx
	Fn914(m, b+1312, b+224)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dD
	Fn1682(m, b+1408, b+208, b+192, b+176)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	d = base.F64_add(d, float64(1))
	goto r
s:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cC
	bs = Fn2606(m, b+976, b+960)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs != -1 {
		goto H
	}
	goto t
c:
	av = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = av
	goto d
N:
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = d
	if j != 72 {
		goto S
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto w
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto w
	}
	l = base.I32_trunc_sat_f64_u(d)
T:
	if 2147483646 < uint32(l) {
		goto x
	}
	if base.F64_ne(d, base.F64_convert_i32_u(l)) != 0 {
		goto x
	}
	eO = *(*float64)(unsafe.Add(a, uint32(l4)))
	X = base.I32_trunc_sat_f64_u(eO)
	G = f + X
	bC = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(bC) <= uint32(l) {
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if uint32(bD) <= uint32(l) {
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(G)+4))
	q = *(*int64)(unsafe.Add(a, uint32(f+bE+l<<3)))
	if q == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(q) {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = q
g:
	as = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = as
	df = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = df
	if base.I32_wrap_i64(as) != 0 {
		goto V
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(X)
	at = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = at
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dg
	Fn1583(m, b+1360, b+64, l)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
V:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = di
h:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dk
	Fn914(m, b+1360, b+48)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	w = Fn2481(m, S, 72)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	x = f + w
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = w + 16
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = Z
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dm
	Fn2575(m, w, Z, b+32)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(w)
	au = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = au
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b))) = dp
	Fn1136(m, b+1280, b+16, b)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dr
	d = base.F64_add(d, float64(1))
	goto r
O:
	if j&-129 != 67 {
		goto W
	}
	cL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cO
	Fn1086(m, b+1280, b+304, b+288)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cQ
	goto e
u:
	if base.F64_gt(d, float64(0)) != 0 {
		goto X
	}
	T = 0
Y:
	k = T
	goto P
X:
	T = -1
	goto Y
v:
	cH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cK
	Fn1683(m, b+1328, b+272, b+256)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto e
Q:
	if p&4398046511104 != 0 {
		V = b + 1280
		*(*int64)(unsafe.Add(a, uint32(V)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(V))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto d
W:
	cR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cU
	Fn1683(m, b+1280, b+336, b+320)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cW
	goto e
f:
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ar
	goto g
S:
	if j&-129 != 67 {
		goto Z
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c6
	Fn1086(m, b+1280, b+128, b+112)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = c8
	goto h
w:
	if base.F64_gt(d, float64(0)) != 0 {
		goto aa
	}
	W = 0
ab:
	l = W
	goto T
aa:
	W = -1
	goto ab
x:
	cX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c0
	Fn1683(m, b+1280, b+96, b+80)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = c2
	goto h
U:
	if q&4398046511104 != 0 {
		Y = b + 1280
		*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto g
Z:
	c9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dc
	Fn1683(m, b+1280, b+160, b+144)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = de
	goto h
I:
	*(*int64)(unsafe.Add(a, _consts[26])) = 6
	eW = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, _consts[20])) = eW
	aP = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aP
	aQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aQ
	ee = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ef
	Fn915(m, b+1280, b+928, b+912)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, _consts[34]))
	a5 = *(*float64)(unsafe.Add(a, _consts[35]))
	a6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aS != 1 {
		goto ac
	}
	B = base.B2i32(aR == 1) & base.F64_eq(a6, a5)
i:
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 2
	N = base.F64_convert_i32_s(B)
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = N
	a7 = float64(0)
	if base.F64_gt(N, a7)|base.F64_lt(N, a7) != 0 {
		goto ad
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aT = *(*int64)(unsafe.Add(a, _consts[36]))
	a9 = *(*float64)(unsafe.Add(a, _consts[37]))
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aU != 1 {
		goto ae
	}
	C = base.B2i32(aT == 1) & base.F64_eq(a8, a9)
j:
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = base.F64_convert_i32_s(C)
ad:
	I = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = I
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eo
	if 1 < uint64(I+-1) {
		goto af
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	bb = float64(0)
	if base.F64_gt(ba, bb)|base.F64_lt(ba, bb) == 1 {
		goto y
	}
k:
	ck = *(*int32)(unsafe.Add(a, uint32(e)))
	if ck == 0 {
		goto ag
	}
	h = float64(0)
ah:
	aV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aV
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_add(h, float64(2))
	if base.F64_gt(h, float64(-1)) == 0 {
		goto z
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto z
	}
	o = base.I32_trunc_sat_f64_u(h)
ai:
	if 2147483646 < uint32(o) {
		goto A
	}
	if base.F64_ne(h, base.F64_convert_i32_u(o)) != 0 {
		goto A
	}
	cl = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(cl) <= uint32(o) {
		goto l
	}
	cm = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(cm) <= uint32(o) {
		goto l
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	s = *(*int64)(unsafe.Add(a, uint32(f+cn+o<<3)))
	if s == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(s) {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = s
m:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aX
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ex
	if base.I32_wrap_i64(aX) != 0 {
		goto ak
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = J
	aY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aY
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ey
	Fn1583(m, b+1392, b+784, o)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
ak:
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = eA
al:
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = eE
	Fn915(m, b+1280, b+768, b+752)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	bd = base.F64_add(h, float64(1))
	cr = *(*int32)(unsafe.Add(a, uint32(e)))
	if base.F64_lt(bd, base.F64_convert_i32_u(cr)) != 0 {
		h = bd
		goto ah
	}
ag:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	if 1 < uint64(aZ+-1) {
		goto am
	}
	be = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	bf = float64(0)
	if base.F64_gt(be, bf)|base.F64_lt(be, bf) == 1 {
		goto n
	}
o:
	eH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 1
	ct = *(*int32)(unsafe.Add(a, uint32(e)))
	bg = base.F64_add(base.F64_convert_i32_u(ct), float64(2))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = bg
	eX = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	m.Host.Op(m, base.I32_trunc_sat_f64_u(eX), base.I32_trunc_sat_f64_u(bg))
	a = m.M
	H = b + 1008
	goto M
J:
	g = float64(0)
an:
	*(*float64)(unsafe.Add(a, _consts[20])) = K
	*(*int64)(unsafe.Add(a, _consts[26])) = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = g
	y = Fn2481(m, S, 72)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	z = f + y
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = y + 16
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = aa
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dL
	Fn2575(m, y, aa, b+704)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = 1
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(y)
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = i
	ay = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = i
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dO
	Fn1066(m, b+1424, b+688, b+672, b+656, b+640)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	eR = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	ab = f + base.I32_trunc_sat_f64_u(eR)
	bY = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, _consts[38])) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+1432))
	if bZ == 195 {
		goto ao
	}
	ac = 5
ap:
	*(*int32)(unsafe.Add(a, _consts[39])) = ac
	*(*float64)(unsafe.Add(a, _consts[40])) = base.F64_convert_i32_u(ab + 4)
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = g
	if base.F64_gt(g, float64(-1)) == 0 {
		goto B
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto B
	}
	n = base.I32_trunc_sat_f64_u(g)
aq:
	if 2147483646 < uint32(n) {
		goto C
	}
	if base.F64_ne(g, base.F64_convert_i32_u(n)) != 0 {
		goto C
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(b0) <= uint32(n) {
		goto p
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(b1) <= uint32(n) {
		goto p
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	r = *(*int64)(unsafe.Add(a, uint32(f+b2+n<<3)))
	if r == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(r) {
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = r
q:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aA
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dV
	if base.I32_wrap_i64(aA) != 0 {
		goto as
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = J
	aB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aB
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dW
	Fn1583(m, b+1280, b+592, n)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dY
as:
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = d0
at:
	aC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aC
	aD = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aC
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d2
	Fn915(m, b+1280, b+576, b+560)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	eS = *(*float64)(unsafe.Add(a, _consts[41]))
	m.Host.Op(m, base.I32_trunc_sat_f64_u(eS), int32(3))
	a = m.M
	aE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aE
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aE
	Fn916(m, b+1280, b+544)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	L = base.F64_add(g, float64(1))
	b7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if base.F64_lt(L, base.F64_convert_i32_u(b7)) != 0 {
		g = L
		goto an
	}
	a2 = L
	goto K
ao:
	ac = 4
	goto ap
B:
	if base.F64_gt(g, float64(0)) != 0 {
		goto au
	}
	ad = 0
av:
	n = ad
	goto aq
au:
	ad = -1
	goto av
p:
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = az
	goto q
C:
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dS
	Fn1121(m, b+1280, b+624, b+608)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dU
	goto at
ar:
	if r&4398046511104 != 0 {
		ae = b + 1280
		*(*int64)(unsafe.Add(a, uint32(ae)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ae))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto q
L:
	af = base.I32_wrap_i64(aK)
	ag = base.I32_wrap_i64(aL)
	if ag&-129 != 67 {
		goto aw
	}
	if af&-129 == 67 {
		d9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+440)) = d9
		ea = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(b)+432)) = ea
		eb = *(*int64)(unsafe.Add(a, _consts[32]))
		*(*int64)(unsafe.Add(a, uint32(b)+416)) = eb
		ec = *(*int64)(unsafe.Add(a, _consts[31]))
		*(*int64)(unsafe.Add(a, uint32(b)+424)) = ec
		cd = Fn2594(m, b+432, b+416)
		a = m.M
		A = cd
		goto b
	}
aw:
	if ag != af {
		A = 0
		goto b
	}
	A = base.B2i32(base.I32_trunc_sat_f64_u(a4) == base.I32_trunc_sat_f64_u(a3))
	goto b
ac:
	ah = base.I32_wrap_i64(aR)
	ai = base.I32_wrap_i64(aS)
	if ai&-129 != 67 {
		goto ax
	}
	if ah&-129 == 67 {
		eg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+904)) = eg
		eh = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b)+896)) = eh
		ei = *(*int64)(unsafe.Add(a, _consts[35]))
		*(*int64)(unsafe.Add(a, uint32(b)+880)) = ei
		ej = *(*int64)(unsafe.Add(a, _consts[34]))
		*(*int64)(unsafe.Add(a, uint32(b)+888)) = ej
		cg = Fn2594(m, b+896, b+880)
		a = m.M
		B = cg
		goto i
	}
ax:
	if ai != ah {
		B = 0
		goto i
	}
	B = base.B2i32(base.I32_trunc_sat_f64_u(a6) == base.I32_trunc_sat_f64_u(a5))
	goto i
ae:
	aj = base.I32_wrap_i64(aT)
	ak = base.I32_wrap_i64(aU)
	if ak&-129 != 67 {
		goto ay
	}
	if aj&-129 == 67 {
		ek = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+872)) = ek
		el = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b)+864)) = el
		em = *(*int64)(unsafe.Add(a, _consts[37]))
		*(*int64)(unsafe.Add(a, uint32(b)+848)) = em
		en = *(*int64)(unsafe.Add(a, _consts[36]))
		*(*int64)(unsafe.Add(a, uint32(b)+856)) = en
		ch = Fn2594(m, b+864, b+848)
		a = m.M
		C = ch
		goto j
	}
ay:
	if ak != aj {
		C = 0
		goto j
	}
	C = base.B2i32(base.I32_trunc_sat_f64_u(a8) == base.I32_trunc_sat_f64_u(a9))
	goto j
y:
	bc = *(*float64)(unsafe.Add(a, _consts[40]))
	if base.F64_ne(bc, float64(0)) != 0 {
		goto az
	}
	al = -1
aA:
	cj = *(*int32)(unsafe.Add(a, _consts[39]))
	if cj == 6 {
		goto aB
	}
	am = -1
aC:
	*(*int32)(unsafe.Add(a, _consts[42])) = am
	goto k
af:
	if I == 0 {
		goto k
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = eq
	ci = Fn2487(m, b+832)
	a = m.M
	if ci == 0 {
		goto k
	}
	goto y
az:
	al = base.I32_trunc_sat_f64_s(bc)
	goto aA
aB:
	am = al
	goto aC
z:
	if base.F64_gt(h, float64(0)) != 0 {
		goto aD
	}
	an = 0
aE:
	o = an
	goto ai
aD:
	an = -1
	goto aE
l:
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aW
	goto m
A:
	er = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = eu
	Fn1121(m, b+1280, b+816, b+800)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ew
	goto al
aj:
	if s&4398046511104 != 0 {
		ao = b + 1280
		*(*int64)(unsafe.Add(a, uint32(ao)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ao))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto m
n:
	*(*int32)(unsafe.Add(a, _consts[42])) = -1
	goto o
am:
	if aZ == 0 {
		goto o
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = eG
	cs = Fn2487(m, b+736)
	a = m.M
	if cs == 0 {
		goto o
	}
	goto n
	goto n
}
func Fn1204(m *base.Module) int32 {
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
	var bc, K, bd, de, be, bf, ag, L, df, dg, dh, di, N, dj, bg, O int32
	var bh, dk, bi, dl, dm, dn, do, dp, bj, dq, dr, bk, ds, dt, du, dv int32
	var dw, dx, dy, dz, o, dA int32
	var ah, bl, bm, bn, dB, u, bo, dC, v, bp, dD, bq, dE, dF, P, dG float64
	var e, dH, d, w, br, dI, dJ, dK, bs, bt, bu float64
	var bv, bw, p, q, bx, by, bz, bA, bB, bC, dL, dM, dN, dO, dP, dQ int64
	var bD, dR, bE, bF, bG, bH int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bI, bK, bM, bR, b4, b5, b7, ca, cn, co, cq, cC, cE, cN, c0, c1
	_, _, _, _, _, _ = c3, c5, c6, dk, dp, du
	bI = 0
	bJ = m.G0
	b = bJ - 224
	m.G0 = b
	*(*int64)(unsafe.Add(a, _consts[43])) = 1
	*(*int64)(unsafe.Add(a, _consts[44])) = 0
	f = *(*int32)(unsafe.Add(a, _consts[45]))
	Q = *(*int32)(unsafe.Add(a, _consts[46]))
	if Q <= f {
		goto v
	}
	ah = *(*float64)(unsafe.Add(a, _consts[47]))
	if base.F64_eq(ah, float64(0)) != 0 {
		goto w
	}
	bK = 0
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	bl = *(*float64)(unsafe.Add(a, _consts[48]))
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
	dy = Fn1203(m)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	o = dy
b:
	m.G0 = b + 224
	return o
i:
	bG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bG
	bH = 4677968977396236288
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bG
	Fn1174(m, b, b+112)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bM = 0
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	bm = *(*float64)(unsafe.Add(a, _consts[48]))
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
	*(*int32)(unsafe.Add(a, _consts[45])) = B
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
	*(*int32)(unsafe.Add(a, _consts[45])) = f + 3
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<1)+uint32(_consts[2]))))
	aa = aG * 12
	C = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[3])))
	cx = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[4])))
	if uint32(cx) <= uint32(C) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[3]))) = C + aH
	cy = *(*int32)(unsafe.Add(a, _consts[5]))
	cz = 72
	*(*uint8)(unsafe.Add(a, uint32(cy+int32(uint32(C)>>4)))) = uint8(cz)
	D = C
F:
	cB = 0
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	E = aI + D
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = cB
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 4
	aJ = D + 16
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(E))) = cw
	base.MemoryFill(m, aI+aJ, int32(0), int32(32))
	cC = 0
	aK = *(*int32)(unsafe.Add(a, _consts[45]))
	cD = *(*int32)(unsafe.Add(a, _consts[46]))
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
	dE = *(*float64)(unsafe.Add(a, _consts[48]))
	aM = c + base.I32_trunc_sat_f64_u(dE)
	dF = *(*float64)(unsafe.Add(a, _consts[47]))
	if base.F64_eq(dF, float64(0)) != 0 {
		goto I
	}
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(aM+G<<1)+4)))
	ab = cF
J:
	if ab&65534 != 124 {
		goto K
	}
	aN = 1
	*(*int32)(unsafe.Add(a, _consts[45])) = G + aN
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
	cO = *(*int32)(unsafe.Add(a, _consts[49]))
	aX = (cO + 1) << 3
	ac = *(*int32)(unsafe.Add(a, _consts[50]))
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
	cQ = Fn2503(m, i, 0)
	a = m.M
	t = cQ
f:
	a0 = 2147483647
	if uint32(t) < uint32(a0) {
		goto W
	}
	ae = a0
X:
	br = *(*float64)(unsafe.Add(a, _consts[51]))
	if base.F64_eq(br, float64(0)) != 0 {
		goto n
	}
	cY = 0
	cZ = *(*int32)(unsafe.Add(a, _consts[49]))
	a1 = cZ << 3
	if a1 == cY {
		goto n
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, a2+ae, a2+base.I32_trunc_sat_f64_u(br), a1)
n:
	*(*int64)(unsafe.Add(a, _consts[52])) = 195
	c0 = 0
	*(*float64)(unsafe.Add(a, _consts[51])) = base.F64_convert_i32_u(ae)
	*(*int32)(unsafe.Add(a, _consts[50])) = i
Q:
	bx = 0
	*(*int64)(unsafe.Add(a, uint32(aW)+8)) = bx
	*(*int64)(unsafe.Add(a, uint32(aW))) = bx
	c1 = 0
	c2 = *(*int32)(unsafe.Add(a, _consts[49]))
	dI = *(*float64)(unsafe.Add(a, _consts[51]))
	a3 = c2<<3 + base.I32_trunc_sat_f64_u(dI)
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
	c4 = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = c4 + 1
o:
	if ab != 125 {
		goto aa
	}
	o = -2
	goto b
y:
	*(*int32)(unsafe.Add(a, _consts[45])) = f + 1
	bO = Fn1205(m)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	dB = *(*float64)(unsafe.Add(a, _consts[53]))
	R = c + bO*24 + base.I32_trunc_sat_f64_u(dB)
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bQ != 3 {
		goto ab
	}
	al = b + 208
	bR = 0
	bS = *(*int32)(unsafe.Add(a, _consts[49]))
	am = (bS + 1) << 3
	S = *(*int32)(unsafe.Add(a, _consts[50]))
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
	bU = Fn2503(m, g, 0)
	a = m.M
	r = bU
g:
	ap = 2147483647
	if uint32(r) < uint32(ap) {
		goto ai
	}
	U = ap
aj:
	bo = *(*float64)(unsafe.Add(a, _consts[51]))
	if base.F64_eq(bo, float64(0)) != 0 {
		goto q
	}
	b2 = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[49]))
	aq = b3 << 3
	if aq == b2 {
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, ar+U, ar+base.I32_trunc_sat_f64_u(bo), aq)
q:
	*(*int64)(unsafe.Add(a, _consts[52])) = 195
	b4 = 0
	*(*float64)(unsafe.Add(a, _consts[51])) = base.F64_convert_i32_u(U)
	*(*int32)(unsafe.Add(a, _consts[50])) = g
ac:
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = bv
	*(*int64)(unsafe.Add(a, uint32(al))) = bv
	b5 = 0
	b6 = *(*int32)(unsafe.Add(a, _consts[49]))
	dC = *(*float64)(unsafe.Add(a, _consts[51]))
	as = b6<<3 + base.I32_trunc_sat_f64_u(dC)
	at = 2147483647
	if uint32(as) < uint32(at) {
		goto ak
	}
	au = at
al:
	*(*int64)(unsafe.Add(a, uint32(c+au))) = 4785070309113856
	b7 = 0
	b8 = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = b8 + 1
	o = -2
	goto b
ab:
	b9 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	av = b + 208
	V = *(*int32)(unsafe.Add(a, uint32(R)+8))
	ca = 0
	cb = *(*int32)(unsafe.Add(a, _consts[49]))
	aw = (cb + V) << 3
	W = *(*int32)(unsafe.Add(a, _consts[50]))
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
	cd = Fn2503(m, h, 0)
	a = m.M
	s = cd
h:
	az = 2147483647
	if uint32(s) < uint32(az) {
		goto as
	}
	Y = az
at:
	bp = *(*float64)(unsafe.Add(a, _consts[51]))
	if base.F64_eq(bp, float64(0)) != 0 {
		goto s
	}
	cl = 0
	cm = *(*int32)(unsafe.Add(a, _consts[49]))
	aA = cm << 3
	if aA == cl {
		goto s
	}
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, aB+Y, aB+base.I32_trunc_sat_f64_u(bp), aA)
s:
	*(*int64)(unsafe.Add(a, _consts[52])) = 195
	cn = 0
	*(*float64)(unsafe.Add(a, _consts[51])) = base.F64_convert_i32_u(Y)
	*(*int32)(unsafe.Add(a, _consts[50])) = h
am:
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = bw
	*(*int64)(unsafe.Add(a, uint32(av))) = bw
	aC = V << 3
	if aC == 0 {
		goto au
	}
	co = 0
	dD = *(*float64)(unsafe.Add(a, _consts[51]))
	aD = c + base.I32_trunc_sat_f64_u(dD)
	cp = *(*int32)(unsafe.Add(a, _consts[49]))
	aE = 3
	base.MemoryCopy(m, aD+cp<<(uint(aE)%32), aD+b9<<(uint(aE)%32), aC)
au:
	cq = 0
	cr = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = cr + V
	o = -2
	goto b
a:
	return 0
p:
	bT = Fn2490(m, u)
	a = m.M
	an = bT
	goto af
ad:
	u = base.F64_convert_i32_s(S)
	goto ae
ah:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+7)>>3))+uint32(_consts[54]))))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(ao<<1)+uint32(_consts[2]))))
	T = ao * 12
	j = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[3])))
	bV = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[4])))
	if uint32(bV) <= uint32(j) {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[3]))) = j + x
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[5]))
	bY = 254
	*(*uint8)(unsafe.Add(a, uint32(bX+int32(uint32(j)>>4)))) = uint8(bY)
	if x == bW {
		r = j
		goto g
	}
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, b0+j, bZ, x)
	r = j
	goto g
av:
	b1 = Fn2503(m, x, 0)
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
	cc = Fn2490(m, v)
	a = m.M
	ax = cc
	goto ap
an:
	v = base.F64_convert_i32_s(W)
	goto ao
ar:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[54]))))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(ay<<1)+uint32(_consts[2]))))
	X = ay * 12
	k = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[3])))
	ce = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[4])))
	if uint32(ce) <= uint32(k) {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[3]))) = k + y
	cf = 0
	cg = *(*int32)(unsafe.Add(a, _consts[5]))
	ch = 254
	*(*uint8)(unsafe.Add(a, uint32(cg+int32(uint32(k)>>4)))) = uint8(ch)
	if y == cf {
		s = k
		goto h
	}
	ci = 0
	cj = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, cj+k, ci, y)
	s = k
	goto h
aw:
	ck = Fn2503(m, y, 0)
	a = m.M
	s = ck
	goto h
as:
	Y = s
	goto at
j:
	*(*int32)(unsafe.Add(a, _consts[45])) = z
	ds = Fn1600(m, bk)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	if ds <= -1 {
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
	cA = Fn2503(m, aH, 72)
	a = m.M
	D = cA
	goto F
e:
	bE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bE
	bF = 4677974474954375168
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bF
	*(*int64)(unsafe.Add(a, uint32(b))) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bE
	Fn1174(m, b, b)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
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
	dm = Fn1203(m)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_s(dm)
	bD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bD
	dR = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dR
	Fn2586(m, b+208, F, b+96)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	dp = 0
	bj = *(*int32)(unsafe.Add(a, _consts[45]))
	dq = *(*int32)(unsafe.Add(a, _consts[46]))
	if bj < dq {
		G = bj
		goto H
	}
	goto ay
L:
	c5 = 0
	by = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = by
	c6 = 8
	bz = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bz
	dJ = *(*float64)(unsafe.Add(a, _consts[44]))
	bA = int64(*(*uint32)(unsafe.Add(a, _consts[43])))
	bB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bB
	bC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bB
	a7 = Fn2607(m, b+80, b+64)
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
	a8 = base.I32_trunc_sat_f64_u(dJ)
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
	dL = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dO
	Fn1601(m, b+128, b+48, b+32)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	dK = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if base.F64_ne(dK, float64(0)) != 0 {
		goto o
	}
u:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = bq
	bs = *(*float64)(unsafe.Add(a, _consts[44]))
	if base.F64_ne(bs, float64(0)) != 0 {
		bu = bs
		goto aA
	}
	ba = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(ba<<1)+uint32(_consts[2]))))
	af = ba * 12
	I = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[3])))
	c9 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[4])))
	if uint32(c9) <= uint32(I) {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[3]))) = I + bb
	da = *(*int32)(unsafe.Add(a, _consts[5]))
	db = 72
	*(*uint8)(unsafe.Add(a, uint32(da+int32(uint32(I)>>4)))) = uint8(db)
	J = I
aC:
	dd = 0
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	K = bc + J
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = dd
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 4
	bd = J + 16
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	base.MemoryFill(m, bc+bd, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, _consts[43])) = 72
	bt = base.F64_convert_i32_u(J)
	*(*float64)(unsafe.Add(a, _consts[44])) = bt
	bu = bt
aA:
	dP = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dQ
	Fn2586(m, b+208, base.I32_trunc_sat_f64_u(bu), b+16)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto o
M:
	if p&4398046511104 != 0 {
		aO = b + 208
		*(*int64)(unsafe.Add(a, uint32(aO)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aO))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		dG = *(*float64)(unsafe.Add(a, uint32(b)+208))
		e = dG
		goto d
	}
	e = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto d
N:
	if q&4398046511104 != 0 {
		aP = b + 208
		*(*int64)(unsafe.Add(a, uint32(aP)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aP))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		dH = *(*float64)(unsafe.Add(a, uint32(b)+208))
		d = dH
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
	cP = Fn2490(m, w)
	a = m.M
	aY = cP
	goto T
R:
	w = base.F64_convert_i32_s(ac)
	goto S
V:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[54]))))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(aZ<<1)+uint32(_consts[2]))))
	ad = aZ * 12
	n = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[3])))
	cR = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[4])))
	if uint32(cR) <= uint32(n) {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[3]))) = n + H
	cS = 0
	cT = *(*int32)(unsafe.Add(a, _consts[5]))
	cU = 254
	*(*uint8)(unsafe.Add(a, uint32(cT+int32(uint32(n)>>4)))) = uint8(cU)
	if H == cS {
		t = n
		goto f
	}
	cV = 0
	cW = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, cW+n, cV, H)
	t = n
	goto f
aL:
	cX = Fn2503(m, H, 0)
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
	dc = Fn2503(m, bb, 72)
	a = m.M
	J = dc
	goto aC
aa:
	be = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(be<<1)+uint32(_consts[2]))))
	ag = be * 12
	L = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[3])))
	df = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[4])))
	if uint32(df) <= uint32(L) {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[3]))) = L + bf
	dg = *(*int32)(unsafe.Add(a, _consts[5]))
	dh = 72
	*(*uint8)(unsafe.Add(a, uint32(dg+int32(uint32(L)>>4)))) = uint8(dh)
	N = L
aN:
	dj = 0
	bg = *(*int32)(unsafe.Add(a, _consts[0]))
	O = bg + N
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = dj
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = 4
	bh = N + 16
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	base.MemoryFill(m, bg+bh, int32(0), int32(32))
	dk = 0
	bi = *(*int32)(unsafe.Add(a, _consts[45]))
	dl = *(*int32)(unsafe.Add(a, _consts[46]))
	if bi < dl {
		aL = bi
		F = N
		goto G
	}
	goto e
aM:
	di = Fn2503(m, bf, 72)
	a = m.M
	N = di
	goto aN
ax:
	du = 0
	dv = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = dv + -1
	dw = Fn1202(m)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	o = dw
	goto b
}
func Fn1205(m *base.Module) int32 {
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
	r = *(*int32)(unsafe.Add(a, _consts[45]))
	bZ = *(*int32)(unsafe.Add(a, _consts[46]))
	if r < bZ {
		goto M
	}
	s = r
	aJ = 0
n:
	c = *(*int32)(unsafe.Add(a, _consts[49]))
	if bZ <= s {
		goto o
	}
	ju = *(*float64)(unsafe.Add(a, _consts[47]))
	if base.F64_eq(ju, float64(0)) != 0 {
		goto N
	}
	gS = 0
	gT = *(*int32)(unsafe.Add(a, _consts[0]))
	jv = *(*float64)(unsafe.Add(a, _consts[48]))
	gU = int32(*(*uint16)(unsafe.Add(a, uint32(gT+base.I32_trunc_sat_f64_u(jv)+s<<1)+4)))
	b3 = gU
O:
	if b3 != 93 {
		goto o
	}
	*(*int64)(unsafe.Add(a, _consts[43])) = 1
	b4 = 0
	*(*int64)(unsafe.Add(a, _consts[44])) = 0
	*(*int32)(unsafe.Add(a, _consts[45])) = s + 1
	ke = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b))) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = kf
	S = Fn1179(m, c, b4)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, _consts[55]))
	if b5&2 == b4 {
		T = S
		goto p
	}
	if S < 1 {
		T = S
		goto p
	}
	gY = Fn1178(m, c, S, base.B2i32(b5&144 == 0))
	a = m.M
	T = gY
p:
	jx = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(jx, float64(0)) != 0 {
		goto P
	}
	gZ = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = T
	aM = gZ
Q:
	if aL != 1 {
		goto c
	}
	jz = *(*float64)(unsafe.Add(a, _consts[51]))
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
	*(*int32)(unsafe.Add(a, _consts[49])) = c
	g4 = Fn1018(m, 3, g3)
	a = m.M
	ce = g4
R:
	gf = ce
S:
	m.G0 = b + 496
	return gf
M:
	jr = *(*float64)(unsafe.Add(a, _consts[47]))
	if base.F64_eq(jr, float64(0)) != 0 {
		goto T
	}
	gM = 0
	gN = *(*int32)(unsafe.Add(a, _consts[0]))
	js = *(*float64)(unsafe.Add(a, _consts[48]))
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
	*(*int32)(unsafe.Add(a, _consts[45])) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = 4607182418800017408
	s = b2
	aJ = b1
	goto n
T:
	gP = 0
	gQ = *(*int32)(unsafe.Add(a, _consts[0]))
	jt = *(*float64)(unsafe.Add(a, _consts[48]))
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(gQ+base.I32_trunc_sat_f64_u(jt)+r)+4)))
	b0 = gR
	goto U
q:
	gI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gI
	gJ = 4673804027350220800
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gI
	Fn1174(m, b, b+96)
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
	gH = 4678003062256697344
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gH
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gH
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gG
	Fn1174(m, b, b+48)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	F = Fn1206(m)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	kg = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = kg
	g7 = 0
	kh = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = kh
	f = *(*int32)(unsafe.Add(a, _consts[45]))
	h = *(*int32)(unsafe.Add(a, _consts[46]))
	g8 = base.B2i32(h <= f)
	if h <= f {
		U = -1
		goto r
	}
	jB = *(*float64)(unsafe.Add(a, _consts[47]))
	if base.F64_eq(jB, float64(0)) != 0 {
		goto V
	}
	g9 = 0
	ha = *(*int32)(unsafe.Add(a, _consts[0]))
	jC = *(*float64)(unsafe.Add(a, _consts[48]))
	hb = int32(*(*uint16)(unsafe.Add(a, uint32(ha+base.I32_trunc_sat_f64_u(jC)+f<<1)+4)))
	U = hb
r:
	aN = f + 1
	if h <= aN {
		goto e
	}
	jE = *(*float64)(unsafe.Add(a, _consts[47]))
	if base.F64_eq(jE, float64(0)) != 0 {
		goto W
	}
	hf = 0
	hg = *(*int32)(unsafe.Add(a, _consts[0]))
	jF = *(*float64)(unsafe.Add(a, _consts[48]))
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
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	k = f
	n = F
	t = h
Y:
	hl = 0
	jH = *(*float64)(unsafe.Add(a, _consts[48]))
	u = V + base.I32_trunc_sat_f64_u(jH)
	jI = *(*float64)(unsafe.Add(a, _consts[47]))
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
	*(*int32)(unsafe.Add(a, _consts[45])) = W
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
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	jJ = *(*float64)(unsafe.Add(a, _consts[51]))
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
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	jK = *(*float64)(unsafe.Add(a, _consts[51]))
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
	*(*int32)(unsafe.Add(a, _consts[49])) = aY
	cO = aY - c
	g = *(*int32)(unsafe.Add(a, _consts[49]))
	aZ = Fn1204(m)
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
	hz = *(*int32)(unsafe.Add(a, _consts[49]))
	cQ = (hz + 1) << 3
	a0 = *(*int32)(unsafe.Add(a, _consts[50]))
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
	hB = Fn2503(m, o, 0)
	a = m.M
	H = hB
f:
	cT = 2147483647
	if uint32(H) < uint32(cT) {
		goto aB
	}
	a2 = cT
aC:
	gg = *(*float64)(unsafe.Add(a, _consts[51]))
	if base.F64_eq(gg, float64(0)) != 0 {
		goto x
	}
	hJ = 0
	hK = *(*int32)(unsafe.Add(a, _consts[49]))
	cU = hK << 3
	if cU == hJ {
		goto x
	}
	cV = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, cV+a2, cV+base.I32_trunc_sat_f64_u(gg), cU)
x:
	*(*int64)(unsafe.Add(a, _consts[52])) = 195
	hL = 0
	*(*float64)(unsafe.Add(a, _consts[51])) = base.F64_convert_i32_u(a2)
	*(*int32)(unsafe.Add(a, _consts[50])) = o
av:
	gp = 0
	*(*int64)(unsafe.Add(a, uint32(cP)+8)) = gp
	*(*int64)(unsafe.Add(a, uint32(cP))) = gp
	hM = 0
	hN = *(*int32)(unsafe.Add(a, _consts[49]))
	jL = *(*float64)(unsafe.Add(a, _consts[51]))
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
	hP = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = hP + 1
au:
	ki = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ki
	kj = *(*int64)(unsafe.Add(a, _consts[43]))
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
	c0 = Fn2607(m, b+176, b+160)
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
	hS = *(*int32)(unsafe.Add(a, _consts[49]))
	a3 = hS - g
	c3 = a3 + g
	if a3 < 2 {
		goto aI
	}
	hT = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	jN = *(*float64)(unsafe.Add(a, _consts[51]))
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
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	jO = *(*float64)(unsafe.Add(a, _consts[51]))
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
	*(*int32)(unsafe.Add(a, _consts[49])) = bb
	dz = bb - g
	J = *(*int32)(unsafe.Add(a, _consts[49]))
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
	jP = *(*float64)(unsafe.Add(a, _consts[51]))
	dB = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn1020(m, bc, 1)
	a = m.M
	h0 = 0
	h1 = *(*int32)(unsafe.Add(a, _consts[49]))
	gh = *(*float64)(unsafe.Add(a, _consts[51]))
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
	h3 = *(*int32)(unsafe.Add(a, _consts[49]))
	dN = h3 + 1
	*(*int32)(unsafe.Add(a, _consts[49])) = dN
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
	jQ = *(*float64)(unsafe.Add(a, _consts[51]))
	dR = V + base.I32_trunc_sat_f64_u(jQ)
	base.MemoryCopy(m, dR+c<<3, dR+J<<3, dQ)
a3:
	h4 = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = ak + c
	bh = *(*int32)(unsafe.Add(a, _consts[45]))
	bi = *(*int32)(unsafe.Add(a, _consts[46]))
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
	j6 = *(*float64)(unsafe.Add(a, _consts[47]))
	if base.F64_eq(j6, float64(0)) != 0 {
		goto a4
	}
	ja = 0
	fY = *(*int32)(unsafe.Add(a, _consts[0]))
	j7 = *(*float64)(unsafe.Add(a, _consts[48]))
	jb = int32(*(*uint16)(unsafe.Add(a, uint32(fY+base.I32_trunc_sat_f64_u(j7)+e<<1)+4)))
	f0 = jb
	f1 = fY
a5:
	if f0 != 93 {
		goto q
	}
	je = 0
	*(*int32)(unsafe.Add(a, _consts[45])) = e + 1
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
	f2 = Fn2607(m, b+80, b+64)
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
	aH = Fn1179(m, c, i)
	a = m.M
	f5 = *(*int32)(unsafe.Add(a, _consts[55]))
	if f5&2 == jg {
		aI = aH
		goto C
	}
	if aH < 1 {
		aI = aH
		goto C
	}
	jh = Fn1178(m, c, aH, base.B2i32(f5&144 == 0))
	a = m.M
	aI = jh
C:
	ka = *(*float64)(unsafe.Add(a, uint32(b+32)))
	if base.F64_ne(ka, float64(0)) != 0 {
		goto a7
	}
	ji = *(*int32)(unsafe.Add(a, _consts[0]))
	bT = aI
	bU = ji
a8:
	if bT != 1 {
		goto i
	}
	kc = *(*float64)(unsafe.Add(a, _consts[51]))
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
	*(*int32)(unsafe.Add(a, _consts[49])) = c
	jn = Fn1018(m, 3, jm)
	a = m.M
	ge = jn
a9:
	kW = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, _consts[43])) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, _consts[44])) = kX
	gf = ge
	goto S
N:
	gV = 0
	gW = *(*int32)(unsafe.Add(a, _consts[0]))
	jw = *(*float64)(unsafe.Add(a, _consts[48]))
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(gW+base.I32_trunc_sat_f64_u(jw)+s)+4)))
	b3 = gX
	goto O
P:
	g0 = 0
	b6 = *(*int32)(unsafe.Add(a, _consts[0]))
	b7 = Fn1179(m, c, T)
	a = m.M
	aK = Fn1181(m, c, b7, 1114111)
	a = m.M
	b8 = aK << 3
	if b8 == g0 {
		goto ba
	}
	jy = *(*float64)(unsafe.Add(a, _consts[51]))
	b9 = b6 + base.I32_trunc_sat_f64_u(jy)
	ca = 3
	base.MemoryCopy(m, b9+c<<(uint(ca)%32), b9+(b7+c)<<(uint(ca)%32), b8)
ba:
	*(*int32)(unsafe.Add(a, _consts[49])) = aK + c
	aL = aK
	aM = b6
	goto Q
c:
	g5 = 0
	cc = Fn1018(m, 2, g5)
	a = m.M
	jA = *(*float64)(unsafe.Add(a, _consts[53]))
	cd = aM + cc*24 + base.I32_trunc_sat_f64_u(jA)
	*(*int32)(unsafe.Add(a, uint32(cd)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = c
	ce = cc
	goto R
a:
	return 0
V:
	hc = 0
	hd = *(*int32)(unsafe.Add(a, _consts[0]))
	jD = *(*float64)(unsafe.Add(a, _consts[48]))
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
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	l = f
	p = F
	K = h
bc:
	ig = 0
	jU = *(*float64)(unsafe.Add(a, _consts[48]))
	an = am + base.I32_trunc_sat_f64_u(jU)
	jV = *(*float64)(unsafe.Add(a, _consts[47]))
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
	*(*int32)(unsafe.Add(a, _consts[45])) = l + d4
	d5 = p + c
	if p < d4 {
		goto bh
	}
	il = 0
	bl = *(*int32)(unsafe.Add(a, _consts[0]))
	jW = *(*float64)(unsafe.Add(a, _consts[51]))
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
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	jX = *(*float64)(unsafe.Add(a, _consts[51]))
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
	*(*int32)(unsafe.Add(a, _consts[49])) = bs
	eB = bs - c
	d = *(*int32)(unsafe.Add(a, _consts[49]))
	bt = Fn1204(m)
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
	is = *(*int32)(unsafe.Add(a, _consts[49]))
	eD = (is + 1) << 3
	bu = *(*int32)(unsafe.Add(a, _consts[50]))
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
	iu = Fn2503(m, q, 0)
	a = m.M
	N = iu
j:
	eG = 2147483647
	if uint32(N) < uint32(eG) {
		goto bB
	}
	bw = eG
bC:
	gj = *(*float64)(unsafe.Add(a, _consts[51]))
	if base.F64_eq(gj, float64(0)) != 0 {
		goto H
	}
	iC = 0
	iD = *(*int32)(unsafe.Add(a, _consts[49]))
	eH = iD << 3
	if eH == iC {
		goto H
	}
	eI = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, eI+bw, eI+base.I32_trunc_sat_f64_u(gj), eH)
H:
	*(*int64)(unsafe.Add(a, _consts[52])) = 195
	iE = 0
	*(*float64)(unsafe.Add(a, _consts[51])) = base.F64_convert_i32_u(bw)
	*(*int32)(unsafe.Add(a, _consts[50])) = q
bv:
	gA = 0
	*(*int64)(unsafe.Add(a, uint32(eC)+8)) = gA
	*(*int64)(unsafe.Add(a, uint32(eC))) = gA
	iF = 0
	iG = *(*int32)(unsafe.Add(a, _consts[49]))
	jY = *(*float64)(unsafe.Add(a, _consts[51]))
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
	iI = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = iI + 1
bu:
	kG = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = kG
	kH = *(*int64)(unsafe.Add(a, _consts[43]))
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
	eN = Fn2607(m, b+256, b+240)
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
	iL = *(*int32)(unsafe.Add(a, _consts[49]))
	bx = iL - d
	eQ = bx + d
	if bx < 2 {
		goto bI
	}
	iM = 0
	by = *(*int32)(unsafe.Add(a, _consts[0]))
	j0 = *(*float64)(unsafe.Add(a, _consts[51]))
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
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	j1 = *(*float64)(unsafe.Add(a, _consts[51]))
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
	*(*int32)(unsafe.Add(a, _consts[49])) = bF
	fm = bF - d
	iR = 0
	ax = *(*int32)(unsafe.Add(a, _consts[49]))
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
	fn = *(*int32)(unsafe.Add(a, _consts[0]))
	j2 = *(*float64)(unsafe.Add(a, _consts[51]))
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
	Fn1020(m, ay, 1)
	a = m.M
	iU = 0
	iV = *(*int32)(unsafe.Add(a, _consts[49]))
	gk = *(*float64)(unsafe.Add(a, _consts[51]))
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
	iX = *(*int32)(unsafe.Add(a, _consts[49]))
	fw = iX + 1
	*(*int32)(unsafe.Add(a, _consts[49])) = fw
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
	Fn1020(m, ay, 1)
	a = m.M
	iY = 0
	iZ = *(*int32)(unsafe.Add(a, _consts[0]))
	i0 = *(*int32)(unsafe.Add(a, _consts[49]))
	j3 = *(*float64)(unsafe.Add(a, _consts[51]))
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
	i2 = *(*int32)(unsafe.Add(a, _consts[49]))
	fD = i2 + 1
	*(*int32)(unsafe.Add(a, _consts[49])) = fD
	fE = fD
bZ:
	m.G0 = ay + 16
	fF = fE - ax
	P = *(*int32)(unsafe.Add(a, _consts[49]))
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
	j4 = *(*float64)(unsafe.Add(a, _consts[51]))
	fH = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn1020(m, bL, 1)
	a = m.M
	i5 = 0
	i6 = *(*int32)(unsafe.Add(a, _consts[49]))
	gm = *(*float64)(unsafe.Add(a, _consts[51]))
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
	i8 = *(*int32)(unsafe.Add(a, _consts[49]))
	fT = i8 + 1
	*(*int32)(unsafe.Add(a, _consts[49])) = fT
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
	j5 = *(*float64)(unsafe.Add(a, _consts[51]))
	fX = am + base.I32_trunc_sat_f64_u(j5)
	base.MemoryCopy(m, fX+c<<3, fX+P<<3, fW)
ca:
	i9 = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = aG + c
	bQ = *(*int32)(unsafe.Add(a, _consts[45]))
	bR = *(*int32)(unsafe.Add(a, _consts[46]))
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
	gz = 4677998664210186240
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gy
	Fn1174(m, b, b+16)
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
	dS = *(*int32)(unsafe.Add(a, _consts[0]))
	al = f
	bj = F
	dT = h
cc:
	h5 = 0
	jR = *(*float64)(unsafe.Add(a, _consts[48]))
	dU = dS + base.I32_trunc_sat_f64_u(jR)
	jS = *(*float64)(unsafe.Add(a, _consts[47]))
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
	h8 = Fn1206(m)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	ku = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ku
	kv = *(*int64)(unsafe.Add(a, _consts[44]))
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
	dW = Fn2607(m, b+336, b+320)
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
	dZ = *(*int32)(unsafe.Add(a, _consts[45]))
	d0 = *(*int32)(unsafe.Add(a, _consts[46]))
	if dZ < d0 {
		al = dZ
		bj = h8 + bj
		dT = d0
		goto cc
	}
cb:
	gw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gw
	gx = 4673804027350220800
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gw
	Fn1174(m, b, b+272)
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
	hj = *(*int32)(unsafe.Add(a, _consts[0]))
	jG = *(*float64)(unsafe.Add(a, _consts[48]))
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
	hA = Fn2490(m, Q)
	a = m.M
	cR = hA
	goto ay
aw:
	Q = base.F64_convert_i32_s(a0)
	goto ax
aA:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[54]))))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(cS<<1)+uint32(_consts[2]))))
	a1 = cS * 12
	x = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[3])))
	hC = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[4])))
	if uint32(hC) <= uint32(x) {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[3]))) = x + ab
	hD = 0
	hE = *(*int32)(unsafe.Add(a, _consts[5]))
	hF = 254
	*(*uint8)(unsafe.Add(a, uint32(hE+int32(uint32(x)>>4)))) = uint8(hF)
	if ab == hD {
		H = x
		goto f
	}
	hG = 0
	hH = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, hH+x, hG, ab)
	H = x
	goto f
ck:
	hI = Fn2503(m, ab, 0)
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
	Fn1024(m, b+480, b+144, b+128, b+112)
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
	Fn1023(m, b+480, b+304, b+288)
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
	it = Fn2490(m, R)
	a = m.M
	eE = it
	goto by
bw:
	R = base.F64_convert_i32_s(bu)
	goto bx
bA:
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q+7)>>3))+uint32(_consts[54]))))
	as = int32(*(*uint16)(unsafe.Add(a, uint32(eF<<1)+uint32(_consts[2]))))
	bv = eF * 12
	C = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[3])))
	iv = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[4])))
	if uint32(iv) <= uint32(C) {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[3]))) = C + as
	iw = 0
	ix = *(*int32)(unsafe.Add(a, _consts[5]))
	iy = 254
	*(*uint8)(unsafe.Add(a, uint32(ix+int32(uint32(C)>>4)))) = uint8(iy)
	if as == iw {
		N = C
		goto j
	}
	iz = 0
	iA = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, iA+C, iz, as)
	N = C
	goto j
cp:
	iB = Fn2503(m, as, 0)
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
	Fn1024(m, b+480, b+224, b+208, b+192)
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
	fZ = *(*int32)(unsafe.Add(a, _consts[0]))
	j8 = *(*float64)(unsafe.Add(a, _consts[48]))
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(fZ+base.I32_trunc_sat_f64_u(j8)+e)+4)))
	f0 = jd
	f1 = fZ
	goto a5
a7:
	jj = 0
	f6 = *(*int32)(unsafe.Add(a, _consts[0]))
	f7 = Fn1179(m, c, aI)
	a = m.M
	bS = Fn1181(m, c, f7, 1114111)
	a = m.M
	f8 = bS << 3
	if f8 == jj {
		goto cs
	}
	kb = *(*float64)(unsafe.Add(a, _consts[51]))
	f9 = f6 + base.I32_trunc_sat_f64_u(kb)
	ga = 3
	base.MemoryCopy(m, f9+c<<(uint(ga)%32), f9+(f7+c)<<(uint(ga)%32), f8)
cs:
	*(*int32)(unsafe.Add(a, _consts[49])) = bS + c
	bT = bS
	bU = f6
	goto a8
i:
	jo = 0
	gc = Fn1018(m, 2, jo)
	a = m.M
	kd = *(*float64)(unsafe.Add(a, _consts[53]))
	gd = bU + gc*24 + base.I32_trunc_sat_f64_u(kd)
	*(*int32)(unsafe.Add(a, uint32(gd)+8)) = bT
	*(*int32)(unsafe.Add(a, uint32(gd)+4)) = c
	ge = gc
	goto a9
}
func Fn1206(m *base.Module) int32 {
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
	au = *(*int32)(unsafe.Add(a, _consts[49]))
	h = Fn1204(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if -1 < h {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, _consts[49]))
	z = aw
e:
	m.G0 = b + 80
	return z - au
j:
	ax = 0
	o = *(*int32)(unsafe.Add(a, _consts[45]))
	A = *(*int32)(unsafe.Add(a, _consts[46]))
	if o < A {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	j = ay
b:
	V = b + 64
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[49]))
	W = (a3 + 1) << 3
	w = *(*int32)(unsafe.Add(a, _consts[50]))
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
	a5 = Fn2503(m, e, 0)
	a = m.M
	k = a5
c:
	Z = 2147483647
	if uint32(k) < uint32(Z) {
		goto r
	}
	y = Z
s:
	am = *(*float64)(unsafe.Add(a, _consts[51]))
	if base.F64_eq(am, float64(0)) != 0 {
		goto g
	}
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[49]))
	aa = be << 3
	if aa == bd {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, ab+y, ab+base.I32_trunc_sat_f64_u(am), aa)
g:
	*(*int64)(unsafe.Add(a, _consts[52])) = 195
	bf = 0
	*(*float64)(unsafe.Add(a, _consts[51])) = base.F64_convert_i32_u(y)
	*(*int32)(unsafe.Add(a, _consts[50])) = e
l:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(V))) = as
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[49]))
	bl = *(*float64)(unsafe.Add(a, _consts[51]))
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
	bj = *(*int32)(unsafe.Add(a, _consts[49]))
	ag = bj + 1
	*(*int32)(unsafe.Add(a, _consts[49])) = ag
	z = ag
	goto e
a:
	return 0
k:
	ah = *(*float64)(unsafe.Add(a, _consts[47]))
	if base.F64_eq(ah, float64(0)) != 0 {
		goto v
	}
	az = 0
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = *(*float64)(unsafe.Add(a, _consts[48]))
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
	*(*int32)(unsafe.Add(a, _consts[45])) = p
	s = Fn1204(m)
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
	aJ = *(*int32)(unsafe.Add(a, _consts[49]))
	J = (aJ + 1) << 3
	t = *(*int32)(unsafe.Add(a, _consts[50]))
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
	aL = Fn2503(m, d, 0)
	a = m.M
	i = aL
d:
	N = 2147483647
	if uint32(i) < uint32(N) {
		goto I
	}
	v = N
J:
	al = *(*float64)(unsafe.Add(a, _consts[51]))
	if base.F64_eq(al, float64(0)) != 0 {
		goto i
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[49]))
	O = aU << 3
	if O == aT {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, P+v, P+base.I32_trunc_sat_f64_u(al), O)
i:
	*(*int64)(unsafe.Add(a, _consts[52])) = 195
	aV = 0
	*(*float64)(unsafe.Add(a, _consts[51])) = base.F64_convert_i32_u(v)
	*(*int32)(unsafe.Add(a, _consts[50])) = d
C:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(I))) = an
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[49]))
	bk = *(*float64)(unsafe.Add(a, _consts[51]))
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
	aZ = *(*int32)(unsafe.Add(a, _consts[49]))
	U = aZ + 1
	*(*int32)(unsafe.Add(a, _consts[49])) = U
	z = U
	goto e
v:
	aB = 0
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = *(*float64)(unsafe.Add(a, _consts[48]))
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
	ar = 4673837012699054080
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	Fn1174(m, b, b+16)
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
	ap = 4673826017582776320
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ap
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	Fn1174(m, b, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aK = Fn2490(m, l)
	a = m.M
	K = aK
	goto F
D:
	l = base.F64_convert_i32_s(t)
	goto E
H:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d+7)>>3))+uint32(_consts[54]))))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1)+uint32(_consts[2]))))
	u = L * 12
	f = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[3])))
	aM = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[4])))
	if uint32(aM) <= uint32(f) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[3]))) = f + q
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[5]))
	aP = 254
	*(*uint8)(unsafe.Add(a, uint32(aO+int32(uint32(f)>>4)))) = uint8(aP)
	if q == aN {
		i = f
		goto d
	}
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, aR+f, aQ, q)
	i = f
	goto d
M:
	aS = Fn2503(m, q, 0)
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
	a4 = Fn2490(m, n)
	a = m.M
	X = a4
	goto o
m:
	n = base.F64_convert_i32_s(w)
	goto n
q:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[54]))))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(Y<<1)+uint32(_consts[2]))))
	x = Y * 12
	g = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[3])))
	a6 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4])))
	if uint32(a6) <= uint32(g) {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[3]))) = g + r
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[5]))
	a9 = 254
	*(*uint8)(unsafe.Add(a, uint32(a8+int32(uint32(g)>>4)))) = uint8(a9)
	if r == a7 {
		k = g
		goto c
	}
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, bb+g, ba, r)
	k = g
	goto c
N:
	bc = Fn2503(m, r, 0)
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
func Fn1281(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, g, bT, r, C, O, h, P, bU, bV, Q, R, bW, bX, D, S int64
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, T, v, ca, cb int64
	var cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, U, V, W, cm, cn, X int64
	var co, cp, cq, Y, Z, aa, ab, cr, cs, ac, ad, ct, cu, ae, af, cv int64
	var cw, ag, ah, cx, cy, cz, cA, ai, aj, cB, cC, ak, al, cD, cE, cF int64
	var cG, cH, cI, am, an, cJ, cK, ao, ap, aq, ar, cL, cM, as, at, cN int64
	var cO, au, cP, cQ, av, aw, cR, cS, ax, ay, cT, cU, az, cV, cW, aA int64
	var aB, cX, cY, aC, aD, aE, aF, cZ, c0, c1, c2, aG, aH, c3, c4, E int64
	var c5, c6, c7, aI, aJ, aK, c8, c9, da, db, dc, aL, aM, dd, de, F int64
	var df, dg, dh, aN, aO, aP, di, dj, dk, dl, dm, aQ, aR, dn, do, G int64
	var dp, dq, dr, aS, aT, aU, ds, dt, du, dv, dw, aV, dx, dy, aW, aX int64
	var dz, dA, aY, dB, dC, aZ, a0, dD, dE, a1, a2, dF, dG, a3, a4, a5 int64
	var a6, a7, dH, dI, dJ, dK, dL, a8, a9, dM, dN, dO, dP, ba, bb, dQ int64
	var dR, bc, bd, dS, dT, be, dU, dV, dW, dX, dY, bf, bg, dZ, d0, bh int64
	var d1, d2, d3, d4, d5, d6, d7 int64
	var d8, b, w, i, d9, ea, eb, bi, ec, ed, ee, bj, ef, eg, eh, x int32
	var ei, ej, bk, ek, el, em, en, eo, ep, eq, er, es, H, et, I, bl int32
	var bm, bn, eu, bo, bp, bq, ev, br, bs, bt, bu, ew, bv, bw, bx, ex int32
	var by, bz, bA, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK int32
	var eL, eM, eN, eO, J, eP, eQ, eR, K, eS, eT, eU, L, eV, eW, eX int32
	var eY, eZ, e0, e1, e2, e3, s, j, e4, d, bB, bC, e5, y, e6, e7 int32
	var t, k, e8, e, bD, bE, e9, z, u, l, fa, f, bF, bG, fb, A int32
	var fc, fd, fe, ff, fg int32
	var fh, fi, B, N, bH, fj, fk, fl, fm, bI, n, o, p, q, fn, fo float64
	var bJ, bK, bL, bM, bN, bO, fp, fq, bP, bQ, bR, bS, fr, fs, ft, fu float64
	var fv, fw, fx, fy, fz, fA, fB, fC float64
	c = 0
	d8 = m.G0
	b = d8 - 2080
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = c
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
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	fh = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = w + base.I32_trunc_sat_f64_u(fh)
	d9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(d9) < 2 {
		goto c
	}
	ea = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(ea) < 2 {
		goto c
	}
	eb = *(*int32)(unsafe.Add(a, uint32(i)+4))
	g = *(*int64)(unsafe.Add(a, uint32(w+eb)+8))
	if g == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(g) {
		goto z
	}
	N = base.F64_reinterpret_i64(g)
	C = 1
n:
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = N
	ec = *(*int32)(unsafe.Add(a, uint32(i)))
	if ec == 0 {
		goto A
	}
	ed = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ed != 0 {
		goto B
	}
A:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = O
d:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = bV
	Q = 4675418110419795968
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = Q
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = R
	bW = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = R
	Fn1271(m, b+2064, b+1312, b+1296)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	bH = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	D = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	S = D & 4294967295
	if S != 0 {
		goto o
	}
	if base.I32_trunc_sat_f64_u(bH) != 0 {
		goto o
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b1
	Fn1141(m, l0, b+16, b)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
e:
	m.G0 = b + 2080
	return
C:
	Fn2501(m, 42, 47912)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn2501(m, 42, 47808)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn2501(m, 42, 47600)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn2501(m, 42, 47536)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn2501(m, 42, 47440)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	es = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	H = Fn2481(m, es, 7)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	I = w + H
	*(*int64)(unsafe.Add(a, uint32(I))) = 281474976841728
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = 0
	bl = H + 16
	bm = 2147483647
	if uint32(bl) < uint32(bm) {
		goto H
	}
	bn = bm
I:
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = bn
	Z = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = Z
	aa = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aa
	bI = base.F64_convert_i32_u(H)
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = bI
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ab
	cr = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = Z
	Fn1090(m, b+2064, b+1152, b+1136)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto p
	}
	bq = base.I32_trunc_sat_f64_s(n)
J:
	ac = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ac
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ad
	ct = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ad
	Fn1090(m, b+1872, b+1120, b+1104)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	if base.F64_gt(o, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(o, float64(2.147483648e+09)) == 0 {
		goto q
	}
	bt = base.I32_trunc_sat_f64_s(o)
K:
	bu = bt | bq
	if bu == 0 {
		goto L
	}
	ae = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ae
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = af
	cv = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = af
	Fn1090(m, b+2064, b+1088, b+1072)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	if base.F64_gt(p, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(p, float64(2.147483648e+09)) == 0 {
		goto r
	}
	bx = base.I32_trunc_sat_f64_s(p)
M:
	ag = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ag
	ah = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ah
	cx = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ah
	Fn1090(m, b+1872, b+1056, b+1040)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	if base.F64_gt(q, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(q, float64(2.147483648e+09)) == 0 {
		goto s
	}
	bA = base.I32_trunc_sat_f64_s(q)
N:
	if bA|bx != 0 {
		goto G
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = cA
	ai = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = ai
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = aj
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aj
	Fn1139(m, b+1984, b+1024, b+1008, -1892672149)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ak
	al = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ak
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cG
	Fn1142(m, b+2064, b+992, b+976, b+960, -1892672149)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = cI
	am = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = am
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = an
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cK
	Fn1139(m, b+2064, b+944, b+928, 1512546099)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ap
	aq = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = aq
	ar = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ar
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ao
	Fn1142(m, b+2064, b+912, b+896, b+880, 1512546099)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	as = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = as
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = at
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cO
	Fn1139(m, b+1744, b+864, b+848, -1892672149)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	eD = *(*int32)(unsafe.Add(a, uint32(b)+1752))
	if eD != 0 {
		goto O
	}
	fn = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	if base.I32_trunc_sat_f64_u(fn) == 0 {
		goto P
	}
O:
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = au
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cQ
	av = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = au
	Fn1139(m, b+1712, b+832, b+816, -1892672149)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	eF = *(*int32)(unsafe.Add(a, uint32(b)+1720))
	if eF != 6 {
		goto F
	}
P:
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = aw
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cS
	ax = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aw
	Fn1139(m, b+1680, b+800, b+784, 1512546099)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	eH = *(*int32)(unsafe.Add(a, uint32(b)+1688))
	if eH != 0 {
		goto Q
	}
	fo = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	if base.I32_trunc_sat_f64_u(fo) == 0 {
		goto g
	}
Q:
	ay = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ay
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cU
	az = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ay
	Fn1139(m, b+1648, b+768, b+752, 1512546099)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+1656))
	if eJ == 6 {
		goto g
	}
	Fn2501(m, 42, 47568)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn2501(m, 42, 47352)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn2501(m, 42, 47272)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn2501(m, 42, 47192)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn2501(m, 42, 7248)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if g&4398046511104 == 0 {
		goto T
	}
	bi = b + 2064
	*(*int64)(unsafe.Add(a, uint32(bi)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(bi))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	fi = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	B = fi
	r = bT
U:
	if r == 0 {
		goto c
	}
	if r != 7 {
		N = B
		C = r
		goto n
	}
	if base.I32_trunc_sat_f64_u(B) == 0 {
		goto c
	}
	N = B
	C = r
	goto n
T:
	B = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	r = int64(uint64(g)>>43) & 255
	goto U
B:
	ee = *(*int32)(unsafe.Add(a, uint32(i)+4))
	h = *(*int64)(unsafe.Add(a, uint32(w+ee)))
	if h == 0 {
		P = 0
		*(*int64)(unsafe.Add(a, uint32(b)+2072)) = P
		*(*int64)(unsafe.Add(a, uint32(b)+2064)) = P
		goto d
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(b)+2072)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+2064)) = h
		goto d
	}
	if h&4398046511104 != 0 {
		bj = b + 2064
		*(*int64)(unsafe.Add(a, uint32(bj)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bj))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto d
a:
	return
o:
	if S != 6 {
		goto V
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = D
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = b8
	Fn1689(m, b+2000, b+1280, b+1264, b+1248, b+1232)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = b9
	T = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = T
	fj = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	x = base.I32_trunc_sat_f64_u(fj)
	v = T & 4294967295
	if v != 0 {
		goto t
	}
	if x != 0 {
		goto t
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cd
	Fn1141(m, b+2064, b+1184, b+1168)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = cf
	if x != 0 {
		goto f
	}
W:
	el = *(*int32)(unsafe.Add(a, uint32(b)+1976))
	if el != 0 {
		goto u
	}
	fk = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	if base.I32_trunc_sat_f64_u(fk) != 0 {
		goto u
	}
	U = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	goto e
t:
	bk = base.I32_wrap_i64(v)
	if bk&-129 == 67 {
		goto h
	}
	if bk < 6 {
		goto h
	}
	if base.B2i32(v == 7)&base.B2i32(x == 0) != 0 {
		goto h
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cj
	Fn1141(m, b+2064, b+1216, b+1200)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = cl
	if v != 0 {
		goto f
	}
	if x != 0 {
		goto f
	}
	goto W
V:
	Fn2501(m, 42, 47120)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	V = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = V
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = W
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	Fn1139(m, b+2064, b+64, b+48, 378559351)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = X
	co = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = co
	if base.I32_wrap_i64(X) != 2 {
		goto X
	}
	fl = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	if base.I32_trunc_sat_f64_u(fl) == 0 {
		goto S
	}
X:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cq
	Fn1241(m, b+2064, b+32)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	fm = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	if base.F64_eq(fm, float64(0)) != 0 {
		goto R
	}
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	goto e
H:
	bn = bl
	goto I
p:
	if base.F64_lt(n, float64(0)) != 0 {
		goto Y
	}
	bo = 2147483647
Z:
	if base.F64_ne(n, n) != 0 {
		goto aa
	}
	bp = bo
ab:
	bq = bp
	goto J
Y:
	bo = -2147483648
	goto Z
aa:
	bp = 0
	goto ab
q:
	if base.F64_lt(o, float64(0)) != 0 {
		goto ac
	}
	br = 2147483647
ad:
	if base.F64_ne(o, o) != 0 {
		goto ae
	}
	bs = br
af:
	bt = bs
	goto K
ac:
	br = -2147483648
	goto ad
ae:
	bs = 0
	goto af
g:
	db = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = dc
	aL = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = aL
	aM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aM
	dd = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aM
	Fn1139(m, b+2064, b+560, b+544, -2091850227)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = F
	df = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = df
	if 1 < uint64(F+-1) {
		goto ag
	}
	bL = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	bM = float64(0)
	K = base.F64_gt(bL, bM) | base.F64_lt(bL, bM)
v:
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_s(K)
	aN = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aN
	aO = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = aO
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aP
	di = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aN
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dk
	Fn1142(m, b+2064, b+512, b+496, b+480, -2091850227)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = dm
	aQ = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aQ
	aR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aR
	dn = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = do
	Fn1139(m, b+2064, b+464, b+448, 378559351)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = G
	dp = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = dp
	if 1 < uint64(G+-1) {
		goto ah
	}
	bN = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	bO = float64(0)
	L = base.F64_gt(bN, bO) | base.F64_lt(bN, bO)
w:
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_s(L)
	aS = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aS
	aT = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = aT
	aU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aU
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aS
	du = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = du
	Fn1142(m, b+2064, b+416, b+400, b+384, 378559351)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dw
	Fn1241(m, b+2064, b+368)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	eX = *(*int32)(unsafe.Add(a, uint32(b)+1976))
	if eX != 0 {
		goto x
	}
	fp = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	if base.I32_trunc_sat_f64_u(fp) != 0 {
		goto x
	}
	fq = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	if base.F64_eq(fq, float64(0)) != 0 {
		goto E
	}
	aV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aV
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dy
	aW = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aV
	Fn1139(m, b+1488, b+112, b+96, 378559351)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	if 1 < uint64(aX+-1) {
		goto ai
	}
	bP = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	bQ = float64(0)
	if base.F64_gt(bP, bQ)|base.F64_lt(bP, bQ) != 1 {
		goto i
	}
b:
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d7
	goto e
L:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = cW
	aA = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = aA
	aB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aB
	cX = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aB
	Fn1139(m, b+2064, b+736, b+720, 344506837)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aD
	aE = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = aE
	aF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aF
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aC
	Fn1142(m, b+2064, b+704, b+688, b+672, 344506837)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = c2
	aG = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aG
	aH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aH
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c4
	Fn1139(m, b+2064, b+656, b+640, 1217607948)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = E
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = c5
	if 1 < uint64(E+-1) {
		goto aj
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	bK = float64(0)
	J = base.F64_gt(bJ, bK) | base.F64_lt(bJ, bK)
y:
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_s(J)
	aI = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aI
	aJ = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = aJ
	aK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aK
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aI
	da = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = da
	Fn1142(m, b+2064, b+608, b+592, b+576, 1217607948)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	goto g
r:
	if base.F64_lt(p, float64(0)) != 0 {
		goto ak
	}
	bv = 2147483647
al:
	if base.F64_ne(p, p) != 0 {
		goto am
	}
	bw = bv
an:
	bx = bw
	goto M
ak:
	bv = -2147483648
	goto al
am:
	bw = 0
	goto an
s:
	if base.F64_lt(q, float64(0)) != 0 {
		goto ao
	}
	by = 2147483647
ap:
	if base.F64_ne(q, q) != 0 {
		goto aq
	}
	bz = by
ar:
	bA = bz
	goto N
ao:
	by = -2147483648
	goto ap
aq:
	bz = 0
	goto ar
aj:
	if base.B2i32(E == 0) != 0 {
		J = 0
		goto y
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c7
	eO = Fn2487(m, b+624)
	a = m.M
	J = eO
	goto y
ag:
	if base.B2i32(F == 0) != 0 {
		K = 0
		goto v
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dh
	eR = Fn2487(m, b+528)
	a = m.M
	K = eR
	goto v
ah:
	if base.B2i32(G == 0) != 0 {
		L = 0
		goto w
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dr
	eU = Fn2487(m, b+432)
	a = m.M
	L = eU
	goto w
x:
	aY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aY
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dC
	aZ = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aY
	Fn1139(m, b+1456, b+352, b+336, 378559351)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	if 1 < uint64(a0+-1) {
		goto as
	}
	bR = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	bS = float64(0)
	if base.F64_gt(bR, bS)|base.F64_lt(bR, bS) != 1 {
		goto j
	}
	goto b
i:
	Fn2501(m, 42, 47696)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	if aX == 0 {
		goto i
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dA
	eZ = Fn2487(m, b+80)
	a = m.M
	if eZ != 0 {
		goto b
	}
	goto i
j:
	a1 = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = a1
	a2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = a2
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a2
	Fn1139(m, b+2064, b+304, b+288, 378559351)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = a4
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = a5
	a6 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a3
	s = b + 272
	j = b + 256
	e4 = m.G0
	d = e4 - 32
	m.G0 = d
	a7 = *(*int64)(unsafe.Add(a, uint32(s)+8))
	if a7 != 1 {
		goto at
	}
	dH = *(*int64)(unsafe.Add(a, uint32(j)+8))
	fr = *(*float64)(unsafe.Add(a, uint32(s)))
	fs = *(*float64)(unsafe.Add(a, uint32(j)))
	y = base.B2i32(dH == 1) & base.F64_eq(fr, fs)
k:
	m.G0 = d + 32
	if y == 0 {
		goto D
	}
	a8 = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = a8
	a9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = a9
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a9
	Fn1139(m, b+2064, b+240, b+224, 1217607948)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = dP
	ba = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ba
	bb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bb
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dR
	Fn1139(m, b+1376, b+208, b+192, 1217607948)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	bc = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bc
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bc
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dT
	t = b + 176
	k = b + 160
	e8 = m.G0
	e = e8 - 32
	m.G0 = e
	be = *(*int64)(unsafe.Add(a, uint32(t)+8))
	if be != 1 {
		goto au
	}
	dU = *(*int64)(unsafe.Add(a, uint32(k)+8))
	fv = *(*float64)(unsafe.Add(a, uint32(t)))
	fw = *(*float64)(unsafe.Add(a, uint32(k)))
	z = base.B2i32(dU == 1) & base.F64_eq(fv, fw)
l:
	m.G0 = e + 32
	bf = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bf
	bg = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bf
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d0
	u = b + 144
	l = b + 128
	fa = m.G0
	f = fa - 32
	m.G0 = f
	bh = *(*int64)(unsafe.Add(a, uint32(u)+8))
	if bh != 1 {
		goto av
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(l)+8))
	fz = *(*float64)(unsafe.Add(a, uint32(u)))
	fA = *(*float64)(unsafe.Add(a, uint32(l)))
	A = base.B2i32(d1 == 1) & base.F64_eq(fz, fA)
m:
	m.G0 = f + 32
	if z == 0 {
		goto b
	}
	if A == 0 {
		goto b
	}
	if bu == 0 {
		goto C
	}
	goto b
as:
	if a0 == 0 {
		goto j
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dE
	e2 = Fn2487(m, b+320)
	a = m.M
	if e2 != 0 {
		goto b
	}
	goto j
at:
	bB = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bC = base.I32_wrap_i64(a7)
	if bC&-129 != 67 {
		goto aw
	}
	if bB&-129 == 67 {
		dI = *(*int64)(unsafe.Add(a, uint32(s)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = dI
		dJ = *(*int64)(unsafe.Add(a, uint32(s)))
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = dJ
		dK = *(*int64)(unsafe.Add(a, uint32(j)))
		*(*int64)(unsafe.Add(a, uint32(d))) = dK
		dL = *(*int64)(unsafe.Add(a, uint32(j)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = dL
		e5 = Fn2594(m, d+16, d)
		a = m.M
		y = e5
		goto k
	}
aw:
	if bC != bB {
		y = 0
		goto k
	}
	ft = *(*float64)(unsafe.Add(a, uint32(s)))
	fu = *(*float64)(unsafe.Add(a, uint32(j)))
	y = base.B2i32(base.I32_trunc_sat_f64_u(ft) == base.I32_trunc_sat_f64_u(fu))
	goto k
au:
	bD = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bE = base.I32_wrap_i64(be)
	if bE&-129 != 67 {
		goto ax
	}
	if bD&-129 == 67 {
		dV = *(*int64)(unsafe.Add(a, uint32(t)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+24)) = dV
		dW = *(*int64)(unsafe.Add(a, uint32(t)))
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = dW
		dX = *(*int64)(unsafe.Add(a, uint32(k)))
		*(*int64)(unsafe.Add(a, uint32(e))) = dX
		dY = *(*int64)(unsafe.Add(a, uint32(k)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = dY
		e9 = Fn2594(m, e+16, e)
		a = m.M
		z = e9
		goto l
	}
ax:
	if bE != bD {
		z = 0
		goto l
	}
	fx = *(*float64)(unsafe.Add(a, uint32(t)))
	fy = *(*float64)(unsafe.Add(a, uint32(k)))
	z = base.B2i32(base.I32_trunc_sat_f64_u(fx) == base.I32_trunc_sat_f64_u(fy))
	goto l
av:
	bF = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bG = base.I32_wrap_i64(bh)
	if bG&-129 != 67 {
		goto ay
	}
	if bF&-129 == 67 {
		d2 = *(*int64)(unsafe.Add(a, uint32(u)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+24)) = d2
		d3 = *(*int64)(unsafe.Add(a, uint32(u)))
		*(*int64)(unsafe.Add(a, uint32(f)+16)) = d3
		d4 = *(*int64)(unsafe.Add(a, uint32(l)))
		*(*int64)(unsafe.Add(a, uint32(f))) = d4
		d5 = *(*int64)(unsafe.Add(a, uint32(l)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = d5
		fb = Fn2594(m, f+16, f)
		a = m.M
		A = fb
		goto m
	}
ay:
	if bG != bF {
		A = 0
		goto m
	}
	fB = *(*float64)(unsafe.Add(a, uint32(u)))
	fC = *(*float64)(unsafe.Add(a, uint32(l)))
	A = base.B2i32(base.I32_trunc_sat_f64_u(fB) == base.I32_trunc_sat_f64_u(fC))
	goto m
}
func Fn1695(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, ag, ah, ai, aj, ak, al, am, an, ao, ap, u, aq, ar, as, at int64
	var au, av, aw, ax, ay, az, d, aA, aB, aC, aD, aE, aF, aG, aH, v int64
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, e, aS, aT, aU, aV, aW int64
	var aX, aY, aZ, a0, a1, w, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int64
	var f, bc, bd, be, bf, bg, bh, bi, bj, x, bk, bl, bm, bn, bo, bp int64
	var bq, br, bs, bt, g, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE int64
	var bF, bG, bH, bI, bJ, y, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT int64
	var h, bU, bV, bW, bX, bY, bZ, b0, b1, z, b2, b3, b4, b5, b6, b7 int64
	var b8, b9, ca, cb, i, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm int64
	var cn, co, cp, cq, cr, cs, ct, cu, cv, j, cw, cx, cy, cz, cA, cB int64
	var cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, k, cO, cP, cQ int64
	var cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6 int64
	var c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm int64
	var dn int64
	var do, b, A, dp, dq, dr, ds, dt, du, dv, dw, B, C, dx, dy, dz int32
	var dA, dB, dC, dD, D, E, dE, dF, dG, dH, dI, dJ, dK, dL, F, G int32
	var dM, dN, dO, dP, dQ, dR, dS, H, I, dT, dU, dV, dW, dX, dY, dZ int32
	var d0, d1, d2, J, K, d3, d4, d5, d6, d7, d8, d9, L, N, ea, eb int32
	var ec, ed, ee, ef, O, eg, eh, ei, ej, P, Q, ek, el, em, en, eo int32
	var ep, eq, R, S, er, es, et, l, eu, ev, ew, n, ex, ey, ez, o int32
	var eA, eB, eC, p, eD, eE, eF, q, eG, eH, eI, r, eJ, eK, eL, s int32
	var eM, eN, eO, t, eP, eQ, T, eR, eS, eT, eU, eV, eW int32
	var U, V, eX, W, X, eY, Y, Z, eZ, aa, ab, e0, ac, ad, e1, ae float64
	var af, e2, e3, e4, e5, e6 float64
	_, _, _, _, _, _, _, _ = ev, ey, eB, eE, eH, eK, eN, eQ
	c = 0
	do = m.G0
	b = do - 1904
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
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
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch A + -1 {
	case 0:
		goto v
	case 1:
		goto w
	case 2, 3, 6, 7, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 32, 35, 36, 37, 38, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 67, 68, 69, 70:
		goto x
	case 4:
		goto y
	case 5:
		goto z
	case 8:
		goto A
	case 9:
		goto B
	case 10:
		goto C
	case 11:
		goto D
	case 27:
		goto E
	case 29:
		goto F
	case 30:
		goto G
	case 31:
		goto H
	case 33:
		goto I
	case 34:
		goto J
	case 39:
		goto K
	case 66:
		goto L
	case 71:
		goto M
	default:
	}
	if A == 195 {
		goto N
	}
x:
	cG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cH
	Fn2612(m, b+1792, b+128, 2424, 1483064)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	eo = *(*int32)(unsafe.Add(a, uint32(b)+1800))
	if eo == 6 {
		goto O
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cN
	Fn1681(m, b+1744, b+112, b+96, b+80)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
i:
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cT
b:
	m.G0 = b + 1904
	return
j:
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dn
	goto b
c:
	dk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dl
	Fn1144(m, b+1840, b+208)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	goto j
k:
	di = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dj
	goto b
d:
	dg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dh
	Fn1213(m, b+1840, b+400)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	goto k
l:
	de = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(l0))) = df
	goto b
e:
	dc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dd
	Fn1622(m, b+1808, b+608)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	goto l
m:
	da = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(l0))) = db
	goto b
f:
	c8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c9
	Fn1473(m, b+1840, b+800)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	goto m
n:
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c7
	goto b
g:
	c4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = c5
	Fn1381(m, b+1840, b+1056)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	goto n
o:
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c3
	goto b
h:
	cY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = c1
	Fn1408(m, b+1840, b+1264, b+1248)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	goto o
N:
	cU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = cV
	T = b + 1648
	cW = *(*int64)(unsafe.Add(a, uint32(T)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cX
	goto b
P:
	eO = m.G0
	t = eO - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 16784208
	*(*int32)(unsafe.Add(a, uint32(t))) = 16784570
	eP = *(*int32)(unsafe.Add(a, _consts[56]))
	eQ = Fn2475(m, eP, 16784588, t)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	eL = m.G0
	s = eL - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 16784208
	*(*int32)(unsafe.Add(a, uint32(s))) = 16784570
	eM = *(*int32)(unsafe.Add(a, _consts[56]))
	eN = Fn2475(m, eM, 16784588, s)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	eI = m.G0
	r = eI - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 16784208
	*(*int32)(unsafe.Add(a, uint32(r))) = 16784570
	eJ = *(*int32)(unsafe.Add(a, _consts[56]))
	eK = Fn2475(m, eJ, 16784588, r)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	eF = m.G0
	q = eF - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 16784208
	*(*int32)(unsafe.Add(a, uint32(q))) = 16784570
	eG = *(*int32)(unsafe.Add(a, _consts[56]))
	eH = Fn2475(m, eG, 16784588, q)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	eC = m.G0
	p = eC - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 16784208
	*(*int32)(unsafe.Add(a, uint32(p))) = 16784570
	eD = *(*int32)(unsafe.Add(a, _consts[56]))
	eE = Fn2475(m, eD, 16784588, p)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	ez = m.G0
	o = ez - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 16784208
	*(*int32)(unsafe.Add(a, uint32(o))) = 16784570
	eA = *(*int32)(unsafe.Add(a, _consts[56]))
	eB = Fn2475(m, eA, 16784588, o)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	ew = m.G0
	n = ew - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 16784208
	*(*int32)(unsafe.Add(a, uint32(n))) = 16784570
	ex = *(*int32)(unsafe.Add(a, _consts[56]))
	ey = Fn2475(m, ex, 16784588, n)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	et = m.G0
	l = et - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 16784208
	*(*int32)(unsafe.Add(a, uint32(l))) = 16784570
	eu = *(*int32)(unsafe.Add(a, _consts[56]))
	ev = Fn2475(m, eu, 16784588, l)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	ef = 0
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	e4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	eg = *(*int32)(unsafe.Add(a, uint32(O+base.I32_trunc_sat_f64_u(e4))+12))
	if eg == ef {
		goto X
	}
	co = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = cp
	Fn2612(m, b+1824, b+1632, 2424, 1481768)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	ei = *(*int32)(unsafe.Add(a, uint32(b)+1832))
	if ei == 6 {
		goto Y
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = cv
	Fn1681(m, b+1744, b+1616, b+1600, b+1584)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
Z:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cB
aa:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cF
	goto b
L:
	ed = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ed != 36 {
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 67
	e3 = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(e3))
ac:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cn
	goto b
K:
	ci = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = cj
	Fn1077(m, l0, b+1456)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	goto b
J:
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = b1
	Fn1507(m, b+1664, b+1440)
	a = m.M
	z = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	if 1 < uint64(z+-1) {
		goto ad
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	af = float64(0)
	if base.F64_gt(ae, af)|base.F64_lt(ae, af) == 1 {
		goto p
	}
	goto h
I:
	bI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bJ
	Fn1507(m, b+1680, b+1232)
	a = m.M
	y = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	if 1 < uint64(y+-1) {
		goto ae
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	ad = float64(0)
	if base.F64_gt(ac, ad)|base.F64_lt(ac, ad) == 1 {
		goto q
	}
	goto g
H:
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bH
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4674766100024524800
	goto b
G:
	bE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bF
	Fn1551(m, l0, b+1024)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	goto b
F:
	bC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bD
	Fn1444(m, l0, b+1008)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	goto b
E:
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bB
	Fn1627(m, l0, b+992)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	goto b
D:
	bi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bj
	Fn1507(m, b+1696, b+976)
	a = m.M
	x = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	if 1 < uint64(x+-1) {
		goto af
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	ab = float64(0)
	if base.F64_gt(aa, ab)|base.F64_lt(aa, ab) == 1 {
		goto r
	}
	goto f
C:
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = a1
	Fn1507(m, b+1712, b+784)
	a = m.M
	w = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	if 1 < uint64(w+-1) {
		goto ag
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) == 1 {
		goto s
	}
	goto e
B:
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aZ
	Fn1075(m, l0, b+592)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto b
A:
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aH
	Fn1507(m, b+1728, b+576)
	a = m.M
	v = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	if 1 < uint64(v+-1) {
		goto ah
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) == 1 {
		goto t
	}
	goto d
z:
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ap
	Fn1507(m, b+1760, b+384)
	a = m.M
	u = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	if 1 < uint64(u+-1) {
		goto ai
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) == 1 {
		goto u
	}
	goto c
y:
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = an
	Fn1214(m, l0, b+192)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto b
w:
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = al
	Fn1381(m, l0, b+176)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto b
v:
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aj
	Fn1408(m, l0, b+160, b+144)
	a = m.M
	dp = m.ExcPending
	if dp == 0 {
		goto b
	}
a:
	return
u:
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = at
	Fn2612(m, b+1824, b+352, 2424, 1481408)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(b)+1832))
	if du == 6 {
		goto aj
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = az
	Fn1681(m, b+1744, b+336, b+320, b+304)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
ak:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aF
	goto j
ai:
	if u == 0 {
		goto c
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ar
	ds = Fn2487(m, b+368)
	a = m.M
	if ds == 0 {
		goto c
	}
	goto u
aj:
	dw = *(*int32)(unsafe.Add(a, _consts[0]))
	eX = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	B = base.I32_trunc_sat_f64_u(eX)
	C = *(*int32)(unsafe.Add(a, uint32(dw+B)))
	if 1843 <= uint32(C) {
		goto W
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = d
	aA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	dx = *(*int32)(unsafe.Add(a, uint32(C<<2)+uint32(_consts[57])))
	m.T0[dx].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+1744, base.I64_extend_i32_u(B)|4294967296, b+288, b+272, b+256, b+240, b+224)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto ak
t:
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aL
	Fn2612(m, b+1824, b+544, 2424, 1481480)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(b)+1832))
	if dB == 6 {
		goto al
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aR
	Fn1681(m, b+1744, b+528, b+512, b+496)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
am:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aX
	goto k
ah:
	if v == 0 {
		goto d
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aJ
	dz = Fn2487(m, b+560)
	a = m.M
	if dz == 0 {
		goto d
	}
	goto t
al:
	dD = *(*int32)(unsafe.Add(a, _consts[0]))
	eY = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	D = base.I32_trunc_sat_f64_u(eY)
	E = *(*int32)(unsafe.Add(a, uint32(dD+D)))
	if 1843 <= uint32(E) {
		goto V
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = e
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	dE = *(*int32)(unsafe.Add(a, uint32(E<<2)+uint32(_consts[57])))
	m.T0[dE].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+1744, base.I64_extend_i32_u(D)|4294967296, b+480, b+464, b+448, b+432, b+416)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto am
s:
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = a5
	Fn2612(m, b+1776, b+752, 2424, 1482992)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+1784))
	if dJ == 6 {
		goto an
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bb
	Fn1681(m, b+1744, b+736, b+720, b+704)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
ao:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = bh
	goto l
ag:
	if w == 0 {
		goto e
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = a3
	dH = Fn2487(m, b+768)
	a = m.M
	if dH == 0 {
		goto e
	}
	goto s
an:
	dL = *(*int32)(unsafe.Add(a, _consts[0]))
	eZ = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	F = base.I32_trunc_sat_f64_u(eZ)
	G = *(*int32)(unsafe.Add(a, uint32(dL+F)))
	if 1843 <= uint32(G) {
		goto U
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = f
	bc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = f
	dM = *(*int32)(unsafe.Add(a, uint32(G<<2)+uint32(_consts[57])))
	m.T0[dM].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+1744, base.I64_extend_i32_u(F)|4294967296, b+688, b+672, b+656, b+640, b+624)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto ao
r:
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bn
	Fn2612(m, b+1824, b+944, 2424, 1481552)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+1832))
	if dQ == 6 {
		goto ap
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bt
	Fn1681(m, b+1744, b+928, b+912, b+896)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
aq:
	by = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bz
	goto m
af:
	if x == 0 {
		goto f
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bl
	dO = Fn2487(m, b+960)
	a = m.M
	if dO == 0 {
		goto f
	}
	goto r
ap:
	dS = *(*int32)(unsafe.Add(a, _consts[0]))
	e0 = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	H = base.I32_trunc_sat_f64_u(e0)
	I = *(*int32)(unsafe.Add(a, uint32(dS+H)))
	if 1843 <= uint32(I) {
		goto T
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = g
	bu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = g
	dT = *(*int32)(unsafe.Add(a, uint32(I<<2)+uint32(_consts[57])))
	m.T0[dT].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+1744, base.I64_extend_i32_u(H)|4294967296, b+880, b+864, b+848, b+832, b+816)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	goto aq
q:
	bM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bN
	Fn2612(m, b+1824, b+1200, 2424, 1481624)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+1832))
	if d0 == 6 {
		goto ar
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bT
	Fn1681(m, b+1744, b+1184, b+1168, b+1152)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
as:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bZ
	goto n
ae:
	if y == 0 {
		goto g
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bL
	dY = Fn2487(m, b+1216)
	a = m.M
	if dY == 0 {
		goto g
	}
	goto q
ar:
	d2 = *(*int32)(unsafe.Add(a, _consts[0]))
	e1 = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	J = base.I32_trunc_sat_f64_u(e1)
	K = *(*int32)(unsafe.Add(a, uint32(d2+J)))
	if 1843 <= uint32(K) {
		goto S
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = h
	bU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = h
	d3 = *(*int32)(unsafe.Add(a, uint32(K<<2)+uint32(_consts[57])))
	m.T0[d3].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+1744, base.I64_extend_i32_u(J)|4294967296, b+1136, b+1120, b+1104, b+1088, b+1072)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	goto as
p:
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = b5
	Fn2612(m, b+1824, b+1408, 2424, 1481696)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+1832))
	if d7 == 6 {
		goto at
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = cb
	Fn1681(m, b+1744, b+1392, b+1376, b+1360)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
au:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ch
	goto o
ad:
	if z == 0 {
		goto h
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = b3
	d5 = Fn2487(m, b+1424)
	a = m.M
	if d5 == 0 {
		goto h
	}
	goto p
at:
	d9 = *(*int32)(unsafe.Add(a, _consts[0]))
	e2 = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	L = base.I32_trunc_sat_f64_u(e2)
	N = *(*int32)(unsafe.Add(a, uint32(d9+L)))
	if 1843 <= uint32(N) {
		goto R
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = i
	cc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = i
	ea = *(*int32)(unsafe.Add(a, uint32(N<<2)+uint32(_consts[57])))
	m.T0[ea].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+1744, base.I64_extend_i32_u(L)|4294967296, b+1344, b+1328, b+1312, b+1296, b+1280)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	goto au
ab:
	ck = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cl
	Fn1625(m, b+1888, b+1472)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	goto ac
X:
	cC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = cD
	Fn1235(m, b+1840, b+1488)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	goto aa
Y:
	e5 = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	P = base.I32_trunc_sat_f64_u(e5)
	Q = *(*int32)(unsafe.Add(a, uint32(O+P)))
	if 1843 <= uint32(Q) {
		goto Q
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = j
	cw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = j
	ek = *(*int32)(unsafe.Add(a, uint32(Q<<2)+uint32(_consts[57])))
	m.T0[ek].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+1744, base.I64_extend_i32_u(P)|4294967296, b+1568, b+1552, b+1536, b+1520, b+1504)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	goto Z
O:
	eq = *(*int32)(unsafe.Add(a, _consts[0]))
	e6 = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	R = base.I32_trunc_sat_f64_u(e6)
	S = *(*int32)(unsafe.Add(a, uint32(eq+R)))
	if 1843 <= uint32(S) {
		goto P
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = k
	cO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	er = *(*int32)(unsafe.Add(a, uint32(S<<2)+uint32(_consts[57])))
	m.T0[er].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+1744, base.I64_extend_i32_u(R)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	goto i
	goto i
}
