package p29

import (
	base "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/p28"
	"math"
	"unsafe"
)

func Fn28(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var c, bK, bL, bM, bN, bO, bP, at, bQ, bR, bS, bT, au, p, av, aw int64
	var bU, bV, bW, bX, bY, bZ, b0, D, ax, ay, b1, b2, b3, b4, az, b5 int64
	var b6, b7, b8, aA, aB, b9, ca, cb, aC, cc, cd, ce, cf, cg, ch, ci int64
	var cj, ck, g, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx int64
	var cy, cz, cA, cB, cC, aD, aE, E, cD, cE, cF, aF, cG, cH, cI, cJ int64
	var aG, cK, cL, aH, aI, cM, cN, aJ, cO, cP, cQ, cR, cS, aK, aL, cT int64
	var cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9 int64
	var da, aM, db, dc, dd, aN, q, aO, aP, de, df, dg, dh, di, dj, dk int64
	var dl, dm, h, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz int64
	var dA, dB, dC, dD, dE, dF, dG, aQ, aR, aS, aT, dH, aU, dI, dJ, dK int64
	var dL, dM, dN, dO, dP, dQ, dR, dS, i, dT, dU, dV, dW, dX, dY, dZ int64
	var d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, aV int64
	var aW, ef, eg, eh, ei, ej, ek, el, em, en, eo, aX, ep, eq, er, es int64
	var et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI int64
	var eJ, eK, eL, aY, aZ, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW int64
	var eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, a0, a1, fa int64
	var fb, fc, fd, a2, a3, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo int64
	var fp, fq, fr, fs, ft, fu, fv int64
	var fw, b, fx, fy, r, a4, a5, fz, t, fA, fB, d, a6, L, fC, fD int32
	var fE, a7, fF, fG, s, f, N, a8, F, a9, fH, ba, O, bb, G, bc int32
	var fI, bd, be, bf, z, u, fJ, j, bg, bh, fK, H, fL, fM, fN, fO int32
	var fP, fQ, fR, P, Q, R, bi, bj, fS, fT, fU, fV, fW, A, v, fX int32
	var k, bk, bl, fY, I, fZ, f0, S, T, U, f1, bm, w, f2, f3, e int32
	var bn, V, f4, f5, f6, bo, f7, f8, f9, ga, gb, gc, gd, ge, W, X int32
	var Y, gf, bp, bq, B, x, gg, l, br, bs, gh, J, Z, bt, gi, gj int32
	var gk, gl, gm, gn, gp, gq, aa, ab, ac, gr, gs, gt, ad, ae, af, gu int32
	var C, y, gv, n, bu, bv, gw, K, gx, gy, ag, ah, ai, gz, bw, bx int32
	var gA, gB, gC, aj, ak, al, gD, gE, gF, gG, gH, am, an, ao int32
	var gI, gJ, gK, ap, gL, o, by, aq, bz, bA, ar, bB, bC, gM, gN, gO float64
	var gP, gQ, gR, gS, bD, bE, bF, bG, gT, gU, gV, gW, gX, gY, gZ, bH float64
	var as, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, bI float64
	var bJ, he, hf, hg, hh float64
	_, _, _ = fO, gb, gm
	c = 0
	fw = m.G0
	b = fw - 2016
	m.G0 = b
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
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = c
	fx = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if fx != 7 {
		goto G
	}
	gI = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(gI) == 0 {
		goto H
	}
G:
	bK = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bL
	Fn2612(m, b+1952, b+1520, 68296, 1124864)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = bN
I:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = bP
	at = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	r = base.I32_wrap_i64(at)
	a4 = r & -129
	if a4 != 67 {
		goto J
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bR
	a5 = 0
	fz = Fn2593(m, b+1472, a5, a5)
	a = m.M
	if fz != 0 {
		goto f
	}
K:
	gD = *(*int32)(unsafe.Add(a, uint32(b)+1992))
	if gD != 7 {
		goto L
	}
	hf = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	if base.I32_trunc_sat_f64_u(hf) == 0 {
		goto M
	}
L:
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = 0
N:
	gH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gH == 0 {
		goto O
	}
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fr
	am = b + 16
	an = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if an < 6 {
		goto t
	}
	if an&2147483519 == 67 {
		goto t
	}
	hh = *(*float64)(unsafe.Add(a, uint32(am)))
	if base.B2i32(an != 7)|base.B2i32(base.I32_trunc_sat_f64_u(hh) != 0) != 0 {
		ao = am
		goto P
	}
t:
	ao = b
P:
	fs = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ft
b:
	m.G0 = b + 2016
	return
H:
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = 0
	goto I
a:
	return
u:
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = ap
	if base.F64_eq(ap, float64(0)) != 0 {
		goto g
	}
	if at&4294967295 != 7 {
		goto Q
	}
	gL = *(*float64)(unsafe.Add(a, uint32(l7)))
	if base.I32_trunc_sat_f64_u(gL) == 0 {
		goto g
	}
Q:
	bZ = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = b0
	Fn2612(m, b+2000, b+1456, 68240, 1125296)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = D
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ax
	o = base.F64_convert_i32_u(l2)
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = o
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	f = s + l2
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	by = base.F64_convert_i32_u(N)
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = by
	ay = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = D
	a8 = s + N
	aq = *(*float64)(unsafe.Add(a, uint32(a8)+2520))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+2528)))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = base.I64_extend_i32_u(F)
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = aq
	bz = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	if D != 1 {
		goto R
	}
	if F != 1 {
		goto h
	}
	if base.F64_eq(bz, aq) != 0 {
		goto i
	}
h:
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	O = ba
	bA = base.F64_convert_i32_u(ba)
S:
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = 37
	bb = s + O
	ar = *(*float64)(unsafe.Add(a, uint32(bb)+248))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = base.I64_extend_i32_u(G)
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = ar
	bB = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	az = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	if az != 1 {
		goto T
	}
	if G != 1 {
		goto j
	}
	if base.F64_eq(bB, ar) != 0 {
		goto k
	}
j:
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	be = bd
	bC = base.F64_convert_i32_u(bd)
U:
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = bC
	aA = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = aA
	bf = s + be
	gM = *(*float64)(unsafe.Add(a, uint32(bf)+344))
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = gM
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(bf)+352)))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aB
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aB
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cb
	z = b + 1088
	u = b + 1072
	fJ = m.G0
	j = fJ - 32
	m.G0 = j
	aC = *(*int64)(unsafe.Add(a, uint32(z)+8))
	if aC != 1 {
		goto V
	}
	cc = *(*int64)(unsafe.Add(a, uint32(u)+8))
	gN = *(*float64)(unsafe.Add(a, uint32(z)))
	gO = *(*float64)(unsafe.Add(a, uint32(u)))
	H = base.B2i32(cc == 1) & base.F64_eq(gN, gO)
l:
	m.G0 = j + 32
	if H == 0 {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = o
	fL = *(*int32)(unsafe.Add(a, uint32(f)))
	ch = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ci
	Fn105(m, b+2000, fL, b+1056)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(l7))) = ck
	fN = *(*int32)(unsafe.Add(a, _consts[1]))
	fO = Fn2579(m, fN+360, l2)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = g
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cu
	Fn28(m, b+1920, b+1040, l2, b+1024, b+1008, b+992, b+976, b+960, b+944)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	fR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fR == 0 {
		goto X
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cy
	P = b + 928
	Q = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if Q < 6 {
		goto v
	}
	if Q&2147483519 == 67 {
		goto v
	}
	gR = *(*float64)(unsafe.Add(a, uint32(P)))
	if base.B2i32(Q != 7)|base.B2i32(base.I32_trunc_sat_f64_u(gR) != 0) != 0 {
		R = P
		goto Y
	}
v:
	R = b + 912
Y:
	cz = *(*int64)(unsafe.Add(a, uint32(R)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cA
	goto b
Z:
	bS = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = bT
	t = b + 1776
	fA = 0
	fB = m.G0
	d = fB - 48
	m.G0 = d
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	gJ = *(*float64)(unsafe.Add(a, uint32(b+1504)))
	L = a6 + base.I32_trunc_sat_f64_u(gJ)
	fC = *(*int32)(unsafe.Add(a, uint32(L)))
	if fC == fA {
		goto aa
	}
	fD = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if fD != 0 {
		goto ab
	}
aa:
	au = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = au
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = au
d:
	aw = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aw
	bU = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bU
	a7 = base.I32_wrap_i64(aw)
	if a7 == 33 {
		goto ac
	}
	if a7 != 6 {
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(t))) = 4665034322607079424
w:
	m.G0 = d + 48
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bY
	fF = Fn2593(m, b+1488, 7576, 6)
	a = m.M
	ap = base.F64_convert_i32_s(fF)
	goto u
f:
	ap = base.F64_convert_i32_u(base.B2i32(2 < uint32(r&-5)) & base.B2i32(a4 != 67))
	goto u
J:
	switch r + -1 {
	case 0, 3:
		goto K
	case 1, 2:
		goto f
	default:
	}
	if r == 33 {
		goto Z
	}
	goto f
ab:
	fE = *(*int32)(unsafe.Add(a, uint32(L)+4))
	p = *(*int64)(unsafe.Add(a, uint32(a6+fE)))
	if p == 0 {
		av = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = av
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = av
		goto d
	}
	if !(18444492273895866367 < uint64(p)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = p
		goto d
	}
	if p&4398046511104 != 0 {
		Fn2482(m, d+32, p)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto d
ad:
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(t))) = 4665051914793123840
	goto w
ac:
	bV = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bW
	Fn1283(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 195
	gK = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(t))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(gK))
	goto w
i:
	eK = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = eL
	Fn2612(m, b+1936, b+1408, 68296, 1125368)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	bI = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	if aZ != 1 {
		goto ae
	}
	if aY != 1 {
		goto c
	}
	if base.F64_ne(bI, bJ) != 0 {
		goto c
	}
x:
	eQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = eX
	Fn107(m, b+1920, l2, b+1360, b+1344, b+1328, b+1312)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
af:
	gC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gC == 0 {
		goto ag
	}
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = e1
	aj = b + 1296
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if ak < 6 {
		goto y
	}
	if ak&2147483519 == 67 {
		goto y
	}
	he = *(*float64)(unsafe.Add(a, uint32(aj)))
	if base.B2i32(ak != 7)|base.B2i32(base.I32_trunc_sat_f64_u(he) != 0) != 0 {
		al = aj
		goto ah
	}
y:
	al = b + 1280
ah:
	e2 = *(*int64)(unsafe.Add(a, uint32(al)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e3
	goto b
k:
	ej = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ek
	Fn2612(m, b+1936, b+1232, 68296, 1126736)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = eo
	C = b + 1216
	y = b + 1200
	gv = m.G0
	n = gv - 32
	m.G0 = n
	aX = *(*int64)(unsafe.Add(a, uint32(C)+8))
	if aX != 1 {
		goto ai
	}
	ep = *(*int64)(unsafe.Add(a, uint32(y)+8))
	g9 = *(*float64)(unsafe.Add(a, uint32(C)))
	ha = *(*float64)(unsafe.Add(a, uint32(y)))
	K = base.B2i32(ep == 1) & base.F64_eq(g9, ha)
m:
	m.G0 = n + 32
	if K == 0 {
		goto aj
	}
	eu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eB
	Fn108(m, b+1920, l2, b+1184, b+1168, b+1152, b+1136)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
ak:
	gy = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gy == 0 {
		goto al
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = eF
	ag = b + 1120
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if ah < 6 {
		goto z
	}
	if ah&2147483519 == 67 {
		goto z
	}
	hd = *(*float64)(unsafe.Add(a, uint32(ag)))
	if base.B2i32(ah != 7)|base.B2i32(base.I32_trunc_sat_f64_u(hd) != 0) != 0 {
		ai = ag
		goto am
	}
z:
	ai = b + 1104
am:
	eG = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eH
	goto b
g:
	gt = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gt == 0 {
		goto an
	}
	aV = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aV
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aV
	ef = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eg
	ad = b + 176
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if ae < 6 {
		goto A
	}
	if ae&2147483519 == 67 {
		goto A
	}
	g8 = *(*float64)(unsafe.Add(a, uint32(ad)))
	if base.B2i32(ae != 7)|base.B2i32(base.I32_trunc_sat_f64_u(g8) != 0) != 0 {
		af = ad
		goto ao
	}
A:
	af = b + 160
ao:
	eh = *(*int64)(unsafe.Add(a, uint32(af)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ei
	goto b
R:
	a9 = base.I32_wrap_i64(D)
	if a9&-129 != 67 {
		goto ap
	}
	if F&127 == 67 {
		goto aq
	}
ap:
	if a9 != F {
		O = N
		bA = by
		goto S
	}
	if base.I32_trunc_sat_f64_u(bz) != base.I32_trunc_sat_f64_u(aq) {
		goto h
	}
	goto i
aq:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = b4
	fH = Fn2594(m, b+1440, b+1424)
	a = m.M
	if fH != 0 {
		goto i
	}
	goto h
T:
	bc = base.I32_wrap_i64(az)
	if bc&-129 != 67 {
		goto ar
	}
	if G&127 == 67 {
		goto as
	}
ar:
	if bc != G {
		be = O
		bC = bA
		goto U
	}
	if base.I32_trunc_sat_f64_u(bB) != base.I32_trunc_sat_f64_u(ar) {
		goto j
	}
	goto k
as:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = b8
	fI = Fn2594(m, b+1264, b+1248)
	a = m.M
	if fI != 0 {
		goto k
	}
	goto j
W:
	aD = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aD
	bi = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_u(bi)
	bj = s + bi
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(bj)+944)))
	gS = *(*float64)(unsafe.Add(a, uint32(bj)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = gS
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = E
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cF
	Fn1682(m, b+1712, b+896, b+880, b+864)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	if 1 < uint64(aF+-1) {
		goto at
	}
	bD = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	bE = float64(0)
	if base.F64_gt(bD, bE)|base.F64_lt(bD, bE) != 1 {
		goto n
	}
o:
	aH = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = aH
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aH
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cN
	A = b + 800
	v = b + 784
	fX = m.G0
	k = fX - 32
	m.G0 = k
	aJ = *(*int64)(unsafe.Add(a, uint32(A)+8))
	if aJ != 1 {
		goto au
	}
	cO = *(*int64)(unsafe.Add(a, uint32(v)+8))
	gT = *(*float64)(unsafe.Add(a, uint32(A)))
	gU = *(*float64)(unsafe.Add(a, uint32(v)))
	I = base.B2i32(cO == 1) & base.F64_eq(gT, gU)
p:
	m.G0 = k + 32
	if I != 0 {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = 0
aw:
	f0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f0 == 0 {
		goto ax
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c4
	S = b + 688
	T = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if T < 6 {
		goto B
	}
	if T&2147483519 == 67 {
		goto B
	}
	gX = *(*float64)(unsafe.Add(a, uint32(S)))
	if base.B2i32(T != 7)|base.B2i32(base.I32_trunc_sat_f64_u(gX) != 0) != 0 {
		U = S
		goto ay
	}
B:
	U = b + 672
ay:
	c5 = *(*int64)(unsafe.Add(a, uint32(U)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c6
	goto b
V:
	bg = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bh = base.I32_wrap_i64(aC)
	if bh&-129 != 67 {
		goto az
	}
	if bg&-129 == 67 {
		cd = *(*int64)(unsafe.Add(a, uint32(z)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+24)) = cd
		ce = *(*int64)(unsafe.Add(a, uint32(z)))
		*(*int64)(unsafe.Add(a, uint32(j)+16)) = ce
		cf = *(*int64)(unsafe.Add(a, uint32(u)))
		*(*int64)(unsafe.Add(a, uint32(j))) = cf
		cg = *(*int64)(unsafe.Add(a, uint32(u)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = cg
		fK = Fn2594(m, j+16, j)
		a = m.M
		H = fK
		goto l
	}
az:
	if bh != bg {
		H = 0
		goto l
	}
	gP = *(*float64)(unsafe.Add(a, uint32(z)))
	gQ = *(*float64)(unsafe.Add(a, uint32(u)))
	H = base.B2i32(base.I32_trunc_sat_f64_u(gP) == base.I32_trunc_sat_f64_u(gQ))
	goto l
X:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cC
	goto b
q:
	c9 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = da
	Fn2612(m, b+2000, b+656, 31232, 1127672)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aM
	db = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = db
	bm = base.I32_wrap_i64(aM)
	if bm != 33 {
		goto aA
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dd
	w = b + 1632
	f2 = 0
	f3 = m.G0
	e = f3 - 48
	m.G0 = e
	bn = *(*int32)(unsafe.Add(a, _consts[0]))
	gY = *(*float64)(unsafe.Add(a, uint32(b+640)))
	V = bn + base.I32_trunc_sat_f64_u(gY)
	f4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if f4 == f2 {
		goto aB
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if f5 != 0 {
		goto aC
	}
aB:
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = aN
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aN
e:
	aP = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aP
	de = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = de
	bo = base.I32_wrap_i64(aP)
	if bo == 33 {
		goto aD
	}
	if bo != 6 {
		goto aE
	}
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(w))) = 4665034322607079424
C:
	m.G0 = e + 48
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = di
	f7 = Fn2593(m, b+624, 7560, 8)
	a = m.M
	as = base.F64_convert_i32_s(f7)
aF:
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = as
	if base.F64_eq(as, float64(0)) != 0 {
		goto aG
	}
	dj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = dk
	f8 = *(*int32)(unsafe.Add(a, uint32(f)))
	dl = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dm
	Fn314(m, b+1872, f8, b+336)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	ga = *(*int32)(unsafe.Add(a, _consts[1]))
	gb = Fn2579(m, ga+360, l2)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dw
	Fn28(m, b+1856, b+320, l2, b+304, b+288, b+272, b+256, b+240, b+224)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	ge = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ge == 0 {
		goto aH
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dA
	W = b + 208
	X = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if X < 6 {
		goto D
	}
	if X&2147483519 == 67 {
		goto D
	}
	g0 = *(*float64)(unsafe.Add(a, uint32(W)))
	if base.B2i32(X != 7)|base.B2i32(base.I32_trunc_sat_f64_u(g0) != 0) != 0 {
		Y = W
		goto aI
	}
D:
	Y = b + 192
aI:
	dB = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dC
	goto b
n:
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = o
	fU = *(*int32)(unsafe.Add(a, uint32(f)))
	cI = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cJ
	Fn359(m, b+1680, fU, b+832)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	if 1 < uint64(aG+-1) {
		goto aJ
	}
	bF = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	bG = float64(0)
	if base.F64_gt(bF, bG)|base.F64_lt(bF, bG) == 1 {
		goto o
	}
	goto q
at:
	if aF == 0 {
		goto n
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cH
	fT = Fn2487(m, b+848)
	a = m.M
	if fT != 0 {
		goto o
	}
	goto n
aJ:
	if aG == 0 {
		goto q
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cL
	fW = Fn2487(m, b+816)
	a = m.M
	if fW == 0 {
		goto q
	}
	goto o
av:
	aK = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aK
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = aL
	cT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aK
	Fn26(m, b+1904, l2, b+768, b+752, b+736, b+720, b+704)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	goto aw
au:
	bk = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bl = base.I32_wrap_i64(aJ)
	if bl&-129 != 67 {
		goto aK
	}
	if bk&-129 == 67 {
		cP = *(*int64)(unsafe.Add(a, uint32(A)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+24)) = cP
		cQ = *(*int64)(unsafe.Add(a, uint32(A)))
		*(*int64)(unsafe.Add(a, uint32(k)+16)) = cQ
		cR = *(*int64)(unsafe.Add(a, uint32(v)))
		*(*int64)(unsafe.Add(a, uint32(k))) = cR
		cS = *(*int64)(unsafe.Add(a, uint32(v)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = cS
		fY = Fn2594(m, k+16, k)
		a = m.M
		I = fY
		goto p
	}
aK:
	if bl != bk {
		I = 0
		goto p
	}
	gV = *(*float64)(unsafe.Add(a, uint32(A)))
	gW = *(*float64)(unsafe.Add(a, uint32(v)))
	I = base.B2i32(base.I32_trunc_sat_f64_u(gV) == base.I32_trunc_sat_f64_u(gW))
	goto p
ax:
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c8
	goto b
aA:
	if bm == 6 {
		goto aL
	}
	bH = float64(0)
aM:
	as = bH
	goto aF
aC:
	f6 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	q = *(*int64)(unsafe.Add(a, uint32(bn+f6)))
	if q == 0 {
		aO = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = aO
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = aO
		goto e
	}
	if !(18444492273895866367 < uint64(q)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = q
		goto e
	}
	if q&4398046511104 != 0 {
		Fn2482(m, e+32, q)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto e
aE:
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(w))) = 4665051914793123840
	goto C
aD:
	df = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = df
	dg = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = dg
	Fn1283(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 195
	gZ = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(w))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(gZ))
	goto C
aL:
	bH = float64(1)
	goto aM
aG:
	dF = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dG
	Fn2612(m, b+2000, b+608, 68240, 1128896)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aR
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = o
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(bp)
	aS = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aS
	bq = s + bp
	g1 = *(*float64)(unsafe.Add(a, uint32(bq)+264))
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = g1
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(bq)+272)))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aT
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dH
	B = b + 592
	x = b + 576
	gg = m.G0
	l = gg - 32
	m.G0 = l
	aU = *(*int64)(unsafe.Add(a, uint32(B)+8))
	if aU != 1 {
		goto aN
	}
	dI = *(*int64)(unsafe.Add(a, uint32(x)+8))
	g2 = *(*float64)(unsafe.Add(a, uint32(B)))
	g3 = *(*float64)(unsafe.Add(a, uint32(x)))
	J = base.B2i32(dI == 1) & base.F64_eq(g2, g3)
r:
	m.G0 = l + 32
	if J == 0 {
		goto aO
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	bt = s + Z
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+2144)))
	if gi != 7 {
		goto E
	}
	g6 = *(*float64)(unsafe.Add(a, uint32(bt)+2136))
	if base.I32_trunc_sat_f64_u(g6) != 0 {
		goto E
	}
	dN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dO
	Fn103(m, b+2000, Z, b+560)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
E:
	dP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dS
	Fn270(m, b+1856, Z, b+544, b+528)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	gl = *(*int32)(unsafe.Add(a, _consts[1]))
	gm = Fn2579(m, gl+360, l2)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = i
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d2
	Fn28(m, b+1824, b+512, l2, b+496, b+480, b+464, b+448, b+432, b+416)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	gq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gq == 0 {
		goto aP
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d6
	aa = b + 400
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if ab < 6 {
		goto F
	}
	if ab&2147483519 == 67 {
		goto F
	}
	g7 = *(*float64)(unsafe.Add(a, uint32(aa)))
	if base.B2i32(ab != 7)|base.B2i32(base.I32_trunc_sat_f64_u(g7) != 0) != 0 {
		ac = aa
		goto aQ
	}
F:
	ac = b + 384
aQ:
	d7 = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d8
	goto b
aH:
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dE
	goto b
aO:
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = o
	gr = *(*int32)(unsafe.Add(a, uint32(f)))
	eb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ee
	Fn315(m, b+2000, gr, b+368, b+352)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	goto g
aN:
	br = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bs = base.I32_wrap_i64(aU)
	if bs&-129 != 67 {
		goto aR
	}
	if br&-129 == 67 {
		dJ = *(*int64)(unsafe.Add(a, uint32(B)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+24)) = dJ
		dK = *(*int64)(unsafe.Add(a, uint32(B)))
		*(*int64)(unsafe.Add(a, uint32(l)+16)) = dK
		dL = *(*int64)(unsafe.Add(a, uint32(x)))
		*(*int64)(unsafe.Add(a, uint32(l))) = dL
		dM = *(*int64)(unsafe.Add(a, uint32(x)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = dM
		gh = Fn2594(m, l+16, l)
		a = m.M
		J = gh
		goto r
	}
aR:
	if bs != br {
		J = 0
		goto r
	}
	g4 = *(*float64)(unsafe.Add(a, uint32(B)))
	g5 = *(*float64)(unsafe.Add(a, uint32(x)))
	J = base.B2i32(base.I32_trunc_sat_f64_u(g4) == base.I32_trunc_sat_f64_u(g5))
	goto r
aP:
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ea
	goto b
an:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
aj:
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = 0
	goto ak
ai:
	bu = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bv = base.I32_wrap_i64(aX)
	if bv&-129 != 67 {
		goto aS
	}
	if bu&-129 == 67 {
		eq = *(*int64)(unsafe.Add(a, uint32(C)+8))
		*(*int64)(unsafe.Add(a, uint32(n)+24)) = eq
		er = *(*int64)(unsafe.Add(a, uint32(C)))
		*(*int64)(unsafe.Add(a, uint32(n)+16)) = er
		es = *(*int64)(unsafe.Add(a, uint32(y)))
		*(*int64)(unsafe.Add(a, uint32(n))) = es
		et = *(*int64)(unsafe.Add(a, uint32(y)+8))
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = et
		gw = Fn2594(m, n+16, n)
		a = m.M
		K = gw
		goto m
	}
aS:
	if bv != bu {
		K = 0
		goto m
	}
	hb = *(*float64)(unsafe.Add(a, uint32(C)))
	hc = *(*float64)(unsafe.Add(a, uint32(y)))
	K = base.B2i32(base.I32_trunc_sat_f64_u(hb) == base.I32_trunc_sat_f64_u(hc))
	goto m
al:
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eJ
	goto b
c:
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = 0
	goto af
ae:
	bw = base.I32_wrap_i64(aY)
	bx = base.I32_wrap_i64(aZ)
	if bx&-129 != 67 {
		goto aT
	}
	if bw&-129 == 67 {
		goto aU
	}
aT:
	if bx != bw {
		goto c
	}
	if base.I32_trunc_sat_f64_u(bI) == base.I32_trunc_sat_f64_u(bJ) {
		goto x
	}
	goto c
aU:
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = eP
	gA = Fn2594(m, b+1392, b+1376)
	a = m.M
	if gA == 0 {
		goto c
	}
	goto x
ag:
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e5
	goto b
M:
	e6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = e9
	if uint32(r) < 6 {
		goto s
	}
	hg = *(*float64)(unsafe.Add(a, uint32(l7)))
	if base.B2i32(r == 7)&base.B2i32(base.I32_trunc_sat_f64_u(hg) == 0) != 0 {
		goto s
	}
	if r|128 == 195 {
		goto s
	}
	a0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = a0
	a1 = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = a1
	fa = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a0
	Fn1127(m, b+1920, b+144, b+128)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
aV:
	a2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = a2
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a2
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ff
	Fn1168(m, b+1904, b+112, b+96)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	fg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fn
	Fn25(m, b+1968, l2, b+80, b+64, b+48, b+32)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	goto N
s:
	fc = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = fd
	goto aV
O:
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fv
	goto b
}
func Fn100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, P, Q, l, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int64
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int64
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int64
	var aJ, n, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int64
	var aY, aZ, a0, a1, a2, a3, o, p, a4, a5, q, r, a6, a7, a8, a9 int64
	var s, t, ba, bb, bc, u, bd, be, bf, bg, bh, bi, bj, bk, bl, bm int64
	var bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC int64
	var bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS int64
	var bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8 int64
	var b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co int64
	var cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE int64
	var cF, i, v, cG, cH, cI, cJ, w, x, cK, cL, y, z, cM, cN, cO int64
	var cP, A, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3 int64
	var c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj int64
	var dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz int64
	var dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK int64
	var dL, b, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ int32
	var d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, B, C int32
	var D, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es int32
	var et, eu, ev, ew, ex, ey, ez, eA, E, eB, F, G, j, f, eC, eD int32
	var eE, eF, g, eG, eH, h, H, I, J, K, d, eI, L, eJ, eK, eL int32
	var eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1 int32
	var e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh int32
	var fi, e, N, k, O, fj, fk, fl, fm float64
	c = 0
	dL = m.G0
	b = dL - 1456
	m.G0 = b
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
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = Q
	Fn2612(m, b+1440, b+1168, 87824, 1113200)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	R = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	switch base.I32_wrap_i64(l) {
	case 0:
		goto c
	default:
	case 7:
		goto d
	}
e:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aR
	Fn1531(m, b+1248, b+832, 87904, b+816, 1115792, 1)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aX
	Fn2612(m, b+1392, b+800, 68448, 1115864)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+1416))
	if d6 == 0 {
		goto f
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a1
	Fn1531(m, b+1248, b+784, 68448, b+768, 1115936, 1)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = a3
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = o
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = p
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = a5
	Fn1531(m, b+1360, b+752, 32800, b+736, 1116008, 1)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = q
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = r
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a7
	Fn1531(m, b+1248, b+720, 88008, b+704, 1116080, 1)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = a9
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = s
	t = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = t
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bb
	Fn1531(m, b+1328, b+688, 87792, b+672, 1116152, 1)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	bc = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	u = bc
g:
	bd = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = be
	if base.I32_wrap_i64(u) != 9 {
		goto h
	}
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bg
	Fn1099(m, b+1248, b+640)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = bi
i:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	if bn == 1 {
		B = b + 1424
		goto j
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bp
	Fn1001(m, b+1248, b+624)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	B = b + 1248
j:
	e = *(*float64)(unsafe.Add(a, uint32(B)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto k
	}
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
l:
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(D & 1206910976)
	ee = *(*int32)(unsafe.Add(a, uint32(b)+1448))
	if ee == 0 {
		goto m
	}
	bq = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bt
	Fn1531(m, b+1248, b+608, 32800, b+592, 1116296, 1)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bz
	Fn2612(m, b+1248, b+576, 88024, 1116368)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = bB
	eh = *(*int32)(unsafe.Add(a, uint32(b)+1448))
	if eh == 0 {
		goto n
	}
	bC = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bF
	Fn1531(m, b+1408, b+560, 88024, b+544, 1116440, 1)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bJ
	Fn2612(m, b+1248, b+528, 88040, 1116512)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = bL
	ek = *(*int32)(unsafe.Add(a, uint32(b)+1448))
	if ek == 0 {
		goto o
	}
	bM = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bP
	Fn1531(m, b+1248, b+512, 88040, b+496, 1116584, 1)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bV
	Fn2612(m, b+1248, b+480, 87840, 1116656)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = bX
	en = *(*int32)(unsafe.Add(a, uint32(b)+1448))
	if en == 0 {
		goto p
	}
	bY = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b1
	Fn1531(m, b+1248, b+464, 87840, b+448, 1116728, 1)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b7
	Fn2612(m, b+1248, b+432, 87976, 1116800)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = b9
	eq = *(*int32)(unsafe.Add(a, uint32(b)+1448))
	if eq == 0 {
		goto q
	}
	ca = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cd
	Fn1531(m, b+1248, b+416, 87976, b+400, 1116872, 1)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cj
	Fn2612(m, b+1248, b+384, 87936, 1116944)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cl
	et = *(*int32)(unsafe.Add(a, uint32(b)+1448))
	if et == 0 {
		goto r
	}
	cm = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cp
	Fn1531(m, b+1248, b+368, 87936, b+352, 1117016, 1)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cv
	Fn2612(m, b+1248, b+336, 87960, 1117088)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cx
	ew = *(*int32)(unsafe.Add(a, uint32(b)+1448))
	if ew == 0 {
		goto s
	}
	cy = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cB
	Fn1531(m, b+1248, b+320, 87960, b+304, 1117160, 1)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cF
	Fn2612(m, b+1248, b+288, 87920, 1117232)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = i
	v = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = v
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l3))) = v
	cG = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cH
	if base.I32_wrap_i64(i) != 7 {
		goto b
	}
	fj = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(fj) != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = 0
t:
	eM = *(*int32)(unsafe.Add(a, uint32(b)+1448))
	if eM == 0 {
		goto u
	}
	cV = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cY
	Fn1531(m, b+1248, b+208, 87920, b+192, 1117448, 1)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c4
	Fn2612(m, b+1248, b+176, 87808, 1117520)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = c6
	eP = *(*int32)(unsafe.Add(a, uint32(b)+1448))
	if eP == 0 {
		goto v
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = da
	Fn1531(m, b+1248, b+160, 87808, b+144, 1117592, 1)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dg
	Fn2612(m, b+1248, b+128, 30856, 1117664)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = di
	eS = *(*int32)(unsafe.Add(a, uint32(b)+1448))
	if eS == 0 {
		goto w
	}
	dj = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dm
	Fn1531(m, b+1248, b+112, 30856, b+96, 1117736, 1)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ds
	Fn2612(m, b+1248, b+80, 68440, 1117808)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = du
	eV = *(*int32)(unsafe.Add(a, uint32(b)+1448))
	if eV == 0 {
		goto x
	}
	dv = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dy
	Fn1531(m, b+1248, b+64, 68440, b+48, 1117880, 1)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dE
	Fn2612(m, b+1248, b+32, 87888, 1117952)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dG
	eY = *(*int32)(unsafe.Add(a, uint32(b)+1448))
	if eY == 0 {
		goto y
	}
	dH = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b))) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dK
	Fn1531(m, b+1248, b+16, 87888, b, 1118024, 1)
	a = m.M
	eZ = m.ExcPending
	if eZ == 0 {
		m.G0 = b + 1456
		return
	}
a:
	return
y:
	Fn2501(m, 42, 67560)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn2501(m, 42, 67560)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn2501(m, 42, 67560)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn2501(m, 42, 67560)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn2501(m, 42, 67560)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn2501(m, 42, 67560)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn2501(m, 42, 67560)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn2501(m, 42, 67560)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn2501(m, 42, 67560)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn2501(m, 42, 67560)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn2501(m, 42, 67560)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn2501(m, 42, 67560)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn2501(m, 42, 67560)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn2501(m, 42, 67560)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn2501(m, 42, 67560)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn2501(m, 42, 67560)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn2501(m, 42, 67560)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn2501(m, 42, 67560)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn2501(m, 42, 67560)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	fi = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(fi) != 0 {
		goto e
	}
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = T
	Fn2612(m, b+1424, b+1152, 87784, 1115000)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = Z
	Fn2612(m, b+1376, b+1136, 68296, 1115072)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ad
	Fn2612(m, b+1344, b+1120, 88000, 1115144)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ag
	Fn755(m, l0, l1, b+1104, b+1088, b+1072, b+1056)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ap
	Fn2612(m, b+1312, b+1040, 87872, 1115216)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(b)+1336))
	if dS == 0 {
		goto D
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = at
	Fn1531(m, b+1248, b+1024, 87872, b+1008, 1115288, 1)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = av
	Fn2612(m, b+1296, b+992, 68448, 1115360)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	if dU == 0 {
		goto C
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = az
	Fn1531(m, b+1248, b+976, 68448, b+960, 1115432, 1)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aB
	Fn2612(m, b+1280, b+944, 87856, 1115504)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	if dX == 0 {
		goto B
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aF
	Fn1531(m, b+1248, b+928, 87856, b+912, 1115576, 1)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d0 == 0 {
		goto A
	}
	aG = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aJ
	Fn1531(m, b+1248, b+896, 87824, b+880, 1115648, 1)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	n = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if n == 0 {
		goto z
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aN
	Fn1531(m, b+1264, b+864, 87824, b+848, 1115720, 1)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	u = n
	goto g
h:
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bk
	Fn2612(m, b+1248, b+656, 32800, 1116224)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = bm
	goto i
k:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		C = 0
		goto E
	}
	N = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), N)), e)
	if base.F64_lt(k, float64(0)) != 0 {
		goto F
	}
	O = k
G:
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(O))
E:
	D = C
	goto l
F:
	O = base.F64_add(k, N)
	goto G
b:
	cI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cJ
	Fn2612(m, b+1248, b+272, 88040, 1117304)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = w
	cK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cL
	Fn2612(m, b+1248, b+256, 88056, 1117376)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = y
	E = b + 1248
	eB = 2
	F = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[3]))))
	j = F * 12
	f = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[4])))
	eC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[5])))
	if uint32(eC) <= uint32(f) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[4]))) = f + G
	eD = *(*int32)(unsafe.Add(a, _consts[6]))
	eE = 7
	*(*uint8)(unsafe.Add(a, uint32(eD+int32(uint32(f)>>4)))) = uint8(eE)
	g = f
I:
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(E))) = base.F64_convert_i32_u(g)
	eG = 0
	eH = *(*int32)(unsafe.Add(a, _consts[0]))
	h = eH + g
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(eB)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(eG)
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = 65536
	H = g + 16
	I = 2147483647
	if uint32(H) < uint32(I) {
		goto J
	}
	J = I
K:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = J
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cN
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	fk = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	d = K + base.I32_trunc_sat_f64_u(fk)
	fl = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = fl
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(cO)
	fm = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = fm
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(cP)
	eI = 2
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(eI)
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[7])))
	if L != 0 {
		goto L
	}
	eJ = Fn2581(m, 88072)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(eJ)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = A
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cS
	Fn1456(m, b+1248, b+240, 1058264, b+224)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
M:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cU
	goto t
H:
	eF = Fn2503(m, G, 7)
	a = m.M
	g = eF
	goto I
J:
	J = H
	goto K
L:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(L)
	goto M
}
func Fn162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L int64
	var N, O, P, Q, h, i, j int64
	var R, b, S, T, k, l, U, n, o, p, V, q, r, W, X, Y int32
	var Z int32
	var s, d, t, e, u, aa, c, v, f, w, ab float64
	g = 0
	R = m.G0
	b = R - 208
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	Fn2612(m, b+192, b+112, 88008, 1320056)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	k = T + l1
	s = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[8])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = s
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[9]))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = base.I64_extend_i32_u(l) & 255
	z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if z == 1 {
		n = b + 192
		goto c
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	Fn1001(m, b+144, b+96)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	n = b + 144
c:
	d = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto d
	}
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
e:
	if l&255 == 1 {
		c = s
		goto f
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	Fn1001(m, b+128, b+80)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+128))
	c = aa
f:
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto g
	}
	r = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
h:
	if r&p == 0 {
		goto b
	}
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	Fn2612(m, b+160, b+64, 87840, 1320128)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l2))) = H
i:
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if X != 7 {
		goto j
	}
	ab = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(ab) == 0 {
		goto b
	}
j:
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	Fn163(m, b+144, l1, b+48, b+32, b+16)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
	Fn2612(m, b+144, b, 87808, 1320200)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		h = *(*int64)(unsafe.Add(a, uint32(b)+152))
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
		i = *(*int64)(unsafe.Add(a, uint32(b)+144))
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = i
		*(*int64)(unsafe.Add(a, uint32(l2)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l2))) = i
		goto i
	}
a:
	return
d:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		o = 0
		goto k
	}
	t = float64(4.294967296e+09)
	e = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), t)), d)
	if base.F64_lt(e, float64(0)) != 0 {
		goto l
	}
	u = e
m:
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
k:
	p = o
	goto e
l:
	u = base.F64_add(e, t)
	goto m
g:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		q = 0
		goto n
	}
	v = float64(4.294967296e+09)
	f = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), v)), c)
	if base.F64_lt(f, float64(0)) != 0 {
		goto o
	}
	w = f
p:
	q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(w))
n:
	r = q
	goto h
o:
	w = base.F64_add(f, v)
	goto p
b:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = b + 208
	return
}
func Fn163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, bY, bZ, ah, T, b0, b1, ai, aj, b2, b3, b4, b5, b6, U, b7 int64
	var b8, ak, al, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl int64
	var cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB int64
	var cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR int64
	var am, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6 int64
	var c7, c8, c9, da, db, dc, dd, de, an, df, dg, dh, di, dj, dk, dl int64
	var dm, ao, ap, dn, do, aq, dp, dq, dr, ds, dt, du, dv, ar, as, dw int64
	var dx, at, dy, dz, dA, dB, dC, dD, dE, au, av, dF, dG, aw, dH, dI int64
	var dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY int64
	var dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, V, ed int64
	var ee, ef, eg, eh, W, ax, ay, az, ei, ej, aA, aB, aC, ek, aD, el int64
	var em, en, eo, ep, aE, o, aF, aG, aH, eq, er, aI, es, et, eu, ev int64
	var ew, ex, ey, ez, eA, eB, eC, aJ, eD, eE, eF, eG, eH, eI, aK, eJ int64
	var eK, eL, eM, eN, eO, eP, eQ, eR, eS, aL int64
	var eT, b, eU, L, p, eV, eW, D, q, eX, d, aM, aN, eY, N, E int32
	var r, eZ, e, aO, aP, e0, O, e1, e2, e3, e4, e5, e6, P, aQ, e7 int32
	var aR, aS, aT, e8, aU, aV, aW, e9, fa, fb, fc, fd, fe, ff, aX, aY int32
	var aZ, fg, fh, fi, fj, fk, fl, a0, a1, fm, a2, a3, a4, fn, a5, a6 int32
	var a7, fo, fp, a8, a9, ba, fq, fr, F, s, fs, f, bb, bc, ft, Q int32
	var fu, G, t, fv, g, bd, be, fw, R, fx, H, u, fy, h, bf, bg int32
	var fz, S, fA, v, X, fB, fC, fD, bh, fE, bi, bj, fF, fG, fH, fI int32
	var fJ, fK, fL, i, bk, fM, bl, bm, bn, fN, bo, bp, fO, fP, fQ, fR int32
	var fS, I, w, fT, j, bq, br, fU, J, fV, fW, bs, fX, bt, bu, fY int32
	var fZ, f0, f1, f2, f3, x, bv, f4, f5, f6, f7, bw, f8, bx, by, f9 int32
	var ga, gb, gc, bz, gd, bA, bB, ge, gf int32
	var K, gg, gh, gi, gj, gk, gl, gm, gn, bC, y, bD, Y, bE, gp, k float64
	var bF, Z, bG, gq, gr, z, bH, aa, bI, gs, bJ, A, bK, ab, bL, gt float64
	var l, bM, ac, bN, B, bO, ad, bP, gu, gv, gw, gx, gy, gz, gA, gB float64
	var gC, gD, gE, gF, gG, bQ, bR, bS, C, bT, ae, bU, gH, n, bV, af float64
	var bW, gI, bX, gJ, gK, gL, gM, gN, gO, gP, ag, gQ, gR float64
	_, _ = eV, eW
	c = 0
	eT = m.G0
	b = eT - 1664
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = c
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
	bY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bZ
	Fn2612(m, b+1648, b+1248, 87784, 1319984)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	if ah != 1 {
		goto r
	}
	if base.F64_eq(K, float64(26)) != 0 {
		goto n
	}
	if base.F64_eq(K, float64(5)) != 0 {
		goto o
	}
	if base.F64_eq(K, float64(3)) != 0 {
		goto e
	}
	if base.F64_ne(K, float64(4)) != 0 {
		goto f
	}
e:
	aJ = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aJ
	ag = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = ag
	f3 = *(*int32)(unsafe.Add(a, _consts[0]))
	x = f3 + l1
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[10]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aJ
	gQ = *(*float64)(unsafe.Add(a, uint32(x)+uint32(_consts[11])))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = ag
	eD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eE
	Fn2612(m, b+1616, b+544, 87856, 1326896)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eG
	Fn2612(m, b+1600, b+528, 72688, 1326968)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eI
	Fn166(m, b+1584, b+512)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	gR = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	*(*float64)(unsafe.Add(a, uint32(x)+uint32(_consts[11]))) = gR
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[10]))) = uint8(aK)
	if uint32(base.I32_wrap_i64(aK)) < 3 {
		goto g
	}
	f7 = 0
	bw = *(*int32)(unsafe.Add(a, _consts[12]))
	if bw == f7 {
		goto g
	}
	if uint32(l1) < uint32(bw) {
		goto s
	}
	f8 = *(*int32)(unsafe.Add(a, _consts[13]))
	bx = int32(uint32(l1) >> 5)
	by = f8 + bx&134217472 + bx&224
	eJ = *(*int64)(unsafe.Add(a, uint32(by)))
	eK = *(*int64)(unsafe.Add(a, uint32(by)+16))
	if eJ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(eK^-1) == 0 {
		goto g
	}
s:
	f9 = *(*int32)(unsafe.Add(a, _consts[14]))
	ga = 1
	*(*uint8)(unsafe.Add(a, uint32(f9+int32(uint32(l1)>>9)))) = uint8(ga)
g:
	eL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eQ
	Fn162(m, b+1424, l1, b+496, b+480, b+464)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = ag
	*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[10]))) = uint8(bv)
	*(*float64)(unsafe.Add(a, uint32(x)+uint32(_consts[11]))) = gQ
	if uint32(bv&255) < 3 {
		goto b
	}
	gc = 0
	bz = *(*int32)(unsafe.Add(a, _consts[12]))
	if bz == gc {
		goto b
	}
	if uint32(l1) < uint32(bz) {
		goto t
	}
	gd = *(*int32)(unsafe.Add(a, _consts[13]))
	bA = int32(uint32(l1) >> 5)
	bB = gd + bA&134217472 + bA&224
	eR = *(*int64)(unsafe.Add(a, uint32(bB)))
	eS = *(*int64)(unsafe.Add(a, uint32(bB)+16))
	if eR&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(eS^-1) == 0 {
		goto b
	}
t:
	ge = *(*int32)(unsafe.Add(a, _consts[14]))
	gf = 1
	*(*uint8)(unsafe.Add(a, uint32(ge+int32(uint32(l1)>>9)))) = uint8(gf)
b:
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
	*(*int64)(unsafe.Add(a, uint32(l0))) = aL
	m.G0 = b + 1664
	return
a:
	return
u:
	fI = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if fI != 9 {
		goto v
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = d1
	Fn1099(m, b+1632, b+912)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
w:
	fL = *(*int32)(unsafe.Add(a, _consts[0]))
	i = fL + l1
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[9]))))
	bS = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[8])))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = base.I64_extend_i32_u(bk) & 255
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	if d4 == 1 {
		bl = b + 1632
		goto x
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = d6
	Fn1001(m, b+1424, b+896)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	bl = b + 1424
x:
	C = *(*float64)(unsafe.Add(a, uint32(bl)))
	if base.F64_lt(base.F64_abs(C), float64(9.223372036854776e+18)) == 0 {
		goto y
	}
	bn = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(C))
z:
	if bk&255 == 1 {
		n = bS
		goto A
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = d8
	Fn1001(m, b+1408, b+880)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	gH = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	n = gH
A:
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto B
	}
	bp = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
C:
	if bp&bn == 0 {
		goto c
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ea
	Fn2612(m, b+1584, b+864, 87976, 1327328)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ec
	Fn2612(m, b+1568, b+848, 320, 1327400)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = V
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ed
	if V == 0 {
		goto c
	}
	if V != 7 {
		goto D
	}
	gI = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	if base.I32_trunc_sat_f64_u(gI) == 0 {
		goto c
	}
D:
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ef
	fQ = Fn2593(m, b+832, 98520, 4)
	a = m.M
	if fQ != 0 {
		goto c
	}
	eg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = eh
	Fn2612(m, b+1424, b+816, 87856, 1327472)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = W
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ax
	if base.I32_wrap_i64(W) == 0 {
		goto E
	}
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ay
	az = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = az
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = az
	Fn1531(m, b+1424, b+800, 88296, b+784, 1327544, 1)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	bX = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 37
	gJ = *(*float64)(unsafe.Add(a, uint32(i)+3736))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = gJ
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aA
	aB = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aB
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(i)+3744)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aC
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ek
	I = b + 768
	w = b + 752
	fT = m.G0
	j = fT - 32
	m.G0 = j
	aD = *(*int64)(unsafe.Add(a, uint32(I)+8))
	if aD != 1 {
		goto F
	}
	el = *(*int64)(unsafe.Add(a, uint32(w)+8))
	gK = *(*float64)(unsafe.Add(a, uint32(I)))
	gL = *(*float64)(unsafe.Add(a, uint32(w)))
	J = base.B2i32(el == 1) & base.F64_eq(gK, gL)
h:
	m.G0 = j + 32
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_s(J)
	if J == 0 {
		goto d
	}
	aE = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aE
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = o
	aF = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = o
	aG = 4678149297303191552
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = o
	Fn986(m, b+1552, b+736, b+720, b+704)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	gO = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	*(*float64)(unsafe.Add(a, uint32(i)+3736)) = gO
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*uint8)(unsafe.Add(a, uint32(i)+3744)) = uint8(aH)
	if uint32(base.I32_wrap_i64(aH)) < 3 {
		goto d
	}
	fW = 0
	bs = *(*int32)(unsafe.Add(a, _consts[12]))
	if bs == fW {
		goto d
	}
	if uint32(l1) < uint32(bs) {
		goto G
	}
	fX = *(*int32)(unsafe.Add(a, _consts[13]))
	bt = int32(uint32(l1) >> 5)
	bu = fX + bt&134217472 + bt&224
	eq = *(*int64)(unsafe.Add(a, uint32(bu)))
	er = *(*int64)(unsafe.Add(a, uint32(bu)+16))
	if eq&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(er^-1) == 0 {
		goto d
	}
G:
	fY = *(*int32)(unsafe.Add(a, _consts[14]))
	fZ = 1
	*(*uint8)(unsafe.Add(a, uint32(fY+int32(uint32(l1)>>9)))) = uint8(fZ)
d:
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = bX
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(i)+3744)))
	gP = *(*float64)(unsafe.Add(a, uint32(i)+3736))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = gP
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aI
	es = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ew
	Fn1687(m, b+1424, b+688, b+672, b+656)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
c:
	ex = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eC
	Fn162(m, b+1424, l1, b+640, b+624, b+608)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	goto b
H:
	dl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dm
	Fn2612(m, b+1632, b+1200, 87936, 1327040)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	ao = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ao
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ao
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = do
	F = b + 1184
	s = b + 1168
	fs = m.G0
	f = fs - 32
	m.G0 = f
	aq = *(*int64)(unsafe.Add(a, uint32(F)+8))
	if aq != 1 {
		goto I
	}
	dp = *(*int64)(unsafe.Add(a, uint32(s)+8))
	gv = *(*float64)(unsafe.Add(a, uint32(F)))
	gw = *(*float64)(unsafe.Add(a, uint32(s)))
	Q = base.B2i32(dp == 1) & base.F64_eq(gv, gw)
i:
	m.G0 = f + 32
	if Q == 0 {
		goto b
	}
	du = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dv
	Fn2612(m, b+1600, b+1152, 87824, 1327112)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	ar = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ar
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ar
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dx
	G = b + 1136
	t = b + 1120
	fv = m.G0
	g = fv - 32
	m.G0 = g
	at = *(*int64)(unsafe.Add(a, uint32(G)+8))
	if at != 1 {
		goto J
	}
	dy = *(*int64)(unsafe.Add(a, uint32(t)+8))
	gz = *(*float64)(unsafe.Add(a, uint32(G)))
	gA = *(*float64)(unsafe.Add(a, uint32(t)))
	R = base.B2i32(dy == 1) & base.F64_eq(gz, gA)
j:
	m.G0 = g + 32
	if R != 0 {
		goto p
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dE
	Fn2612(m, b+1584, b+1104, 87936, 1327184)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	au = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = au
	av = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = au
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dG
	H = b + 1088
	u = b + 1072
	fy = m.G0
	h = fy - 32
	m.G0 = h
	aw = *(*int64)(unsafe.Add(a, uint32(H)+8))
	if aw != 1 {
		goto K
	}
	dH = *(*int64)(unsafe.Add(a, uint32(u)+8))
	gD = *(*float64)(unsafe.Add(a, uint32(H)))
	gE = *(*float64)(unsafe.Add(a, uint32(u)))
	S = base.B2i32(dH == 1) & base.F64_eq(gD, gE)
k:
	m.G0 = h + 32
	if S != 0 {
		goto p
	}
	bQ = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = bQ
	fA = *(*int32)(unsafe.Add(a, _consts[0]))
	v = fA + l1
	bR = *(*float64)(unsafe.Add(a, uint32(v)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[8]))) = 4715268809856909312
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 37
	X = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[9]))))
	fB = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[9]))) = uint8(fB)
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = base.I64_extend_i32_u(X)
	dM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dR
	Fn162(m, b+1424, l1, b+1008, b+992, b+976)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = bQ
	*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[9]))) = uint8(X)
	*(*float64)(unsafe.Add(a, uint32(v)+uint32(_consts[8]))) = bR
	if uint32(X) < 3 {
		goto b
	}
	fD = 0
	bh = *(*int32)(unsafe.Add(a, _consts[12]))
	if bh == fD {
		goto q
	}
	if uint32(l1) < uint32(bh) {
		goto L
	}
	fE = *(*int32)(unsafe.Add(a, _consts[13]))
	bi = int32(uint32(l1) >> 5)
	bj = fE + bi&134217472 + bi&224
	dS = *(*int64)(unsafe.Add(a, uint32(bj)))
	dT = *(*int64)(unsafe.Add(a, uint32(bj)+16))
	if dS&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(dT^-1) == 0 {
		goto q
	}
L:
	fF = *(*int32)(unsafe.Add(a, _consts[14]))
	fG = 1
	*(*uint8)(unsafe.Add(a, uint32(fF+int32(uint32(l1)>>9)))) = uint8(fG)
q:
	goto b
o:
	cY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c3
	Fn162(m, b+1424, l1, b+448, b+432, b+416)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	fi = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if fi != 9 {
		goto M
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c5
	Fn1099(m, b+1632, b+384)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
N:
	fl = *(*int32)(unsafe.Add(a, _consts[0]))
	a0 = fl + l1
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+uint32(_consts[9]))))
	bJ = *(*float64)(unsafe.Add(a, uint32(a0)+uint32(_consts[8])))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = base.I64_extend_i32_u(a1) & 255
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	if c8 == 1 {
		a2 = b + 1632
		goto O
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = da
	Fn1001(m, b+1424, b+368)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	a2 = b + 1424
O:
	A = *(*float64)(unsafe.Add(a, uint32(a2)))
	if base.F64_lt(base.F64_abs(A), float64(9.223372036854776e+18)) == 0 {
		goto P
	}
	a4 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(A))
Q:
	if a1&255 == 1 {
		l = bJ
		goto R
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dc
	Fn1001(m, b+1408, b+352)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	gt = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	l = gt
R:
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto S
	}
	a6 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
T:
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 1
	a7 = a6 & a4
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_s(a7)
	if a7 == 0 {
		goto b
	}
	dd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = de
	Fn2612(m, b+1568, b+336, 87856, 1326824)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if an == 1 {
		a8 = l3
		goto U
	}
	df = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dg
	Fn1001(m, b+1424, b+320)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	a8 = b + 1424
U:
	B = *(*float64)(unsafe.Add(a, uint32(a8)))
	if base.F64_lt(base.F64_abs(B), float64(9.223372036854776e+18)) == 0 {
		goto V
	}
	ba = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(B))
W:
	if an != 1 {
		goto b
	}
	gu = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_ne(gu, base.F64_convert_i32_u(ba&335544128)) != 0 {
		goto b
	}
	dh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dk
	Fn165(m, b+1424, l1, b+304, b+288)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	goto b
n:
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cp
	Fn162(m, b+1424, l1, b+272, b+256, b+240)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if e3 != 9 {
		goto X
	}
	cq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cr
	Fn1099(m, b+1632, b+208)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
Y:
	e6 = *(*int32)(unsafe.Add(a, _consts[0]))
	P = e6 + l1
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[9]))))
	bC = *(*float64)(unsafe.Add(a, uint32(P)+uint32(_consts[8])))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = base.I64_extend_i32_u(aQ) & 255
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	if cu == 1 {
		aR = b + 1632
		goto Z
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cw
	Fn1001(m, b+1424, b+192)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	aR = b + 1424
Z:
	y = *(*float64)(unsafe.Add(a, uint32(aR)))
	if base.F64_lt(base.F64_abs(y), float64(9.223372036854776e+18)) == 0 {
		goto aa
	}
	aT = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(y))
ab:
	if aQ&255 == 1 {
		k = bC
		goto ac
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cy
	Fn1001(m, b+1408, b+176)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	gp = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	k = gp
ac:
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto ad
	}
	aV = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 1
	aW = aV & aT
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_s(aW)
	if aW == 0 {
		goto b
	}
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cA
	Fn2612(m, b+1568, b+160, 87936, 1320344)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b)+1576))
	if fa != 7 {
		goto af
	}
	gq = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	if base.I32_trunc_sat_f64_u(gq) == 0 {
		goto ag
	}
af:
	cB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cC
	cD = int64(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[10]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = cD
	gr = *(*float64)(unsafe.Add(a, uint32(P)+uint32(_consts[11])))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = gr
	cE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cF
	Fn2612(m, b+1520, b+144, 87936, 1325672)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cH
	Fn2612(m, b+1504, b+128, 87976, 1325744)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cP
	Fn164(m, b+1424, l1, b+112, b+96, b+80, b+64)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	goto b
f:
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = T
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = b1
	ai = 4626885667169763328
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = T
	D = b + 1232
	q = b + 1216
	eX = m.G0
	d = eX - 32
	m.G0 = d
	aj = *(*int64)(unsafe.Add(a, uint32(D)+8))
	if aj != T {
		goto ah
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(q)+8))
	gg = *(*float64)(unsafe.Add(a, uint32(D)))
	gh = *(*float64)(unsafe.Add(a, uint32(q)))
	N = base.B2i32(b2 == 1) & base.F64_eq(gg, gh)
l:
	m.G0 = d + 32
	if N != 0 {
		goto H
	}
	U = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = U
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = b8
	ak = 4629137466983448576
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = U
	E = b + 960
	r = b + 944
	eZ = m.G0
	e = eZ - 32
	m.G0 = e
	al = *(*int64)(unsafe.Add(a, uint32(E)+8))
	if al != U {
		goto ai
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(r)+8))
	gk = *(*float64)(unsafe.Add(a, uint32(E)))
	gl = *(*float64)(unsafe.Add(a, uint32(r)))
	O = base.B2i32(b9 == 1) & base.F64_eq(gk, gl)
m:
	m.G0 = e + 32
	if O != 0 {
		goto u
	}
	ce = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cj
	Fn162(m, b+1424, l1, b+592, b+576, b+560)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	goto b
r:
	L = base.I32_trunc_sat_f64_u(K)
	p = base.I32_wrap_i64(ah)
	eV = base.B2i32(p != 1)
	if p != 1 {
		goto aj
	}
	if L == 26 {
		goto n
	}
aj:
	if p != 1 {
		goto ak
	}
	if L == 5 {
		goto o
	}
ak:
	eW = base.B2i32(p != 1)
	if p != 1 {
		goto al
	}
	if L == 3 {
		goto e
	}
al:
	if p != 1 {
		goto f
	}
	if L == 4 {
		goto e
	}
	goto f
ah:
	aM = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aN = base.I32_wrap_i64(aj)
	if aN&-129 != 67 {
		goto am
	}
	if aM&-129 == 67 {
		b3 = *(*int64)(unsafe.Add(a, uint32(D)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = b3
		b4 = *(*int64)(unsafe.Add(a, uint32(D)))
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = b4
		b5 = *(*int64)(unsafe.Add(a, uint32(q)))
		*(*int64)(unsafe.Add(a, uint32(d))) = b5
		b6 = *(*int64)(unsafe.Add(a, uint32(q)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = b6
		eY = Fn2594(m, d+16, d)
		a = m.M
		N = eY
		goto l
	}
am:
	if aN != aM {
		N = 0
		goto l
	}
	gi = *(*float64)(unsafe.Add(a, uint32(D)))
	gj = *(*float64)(unsafe.Add(a, uint32(q)))
	N = base.B2i32(base.I32_trunc_sat_f64_u(gi) == base.I32_trunc_sat_f64_u(gj))
	goto l
ai:
	aO = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aP = base.I32_wrap_i64(al)
	if aP&-129 != 67 {
		goto an
	}
	if aO&-129 == 67 {
		ca = *(*int64)(unsafe.Add(a, uint32(E)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+24)) = ca
		cb = *(*int64)(unsafe.Add(a, uint32(E)))
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = cb
		cc = *(*int64)(unsafe.Add(a, uint32(r)))
		*(*int64)(unsafe.Add(a, uint32(e))) = cc
		cd = *(*int64)(unsafe.Add(a, uint32(r)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = cd
		e0 = Fn2594(m, e+16, e)
		a = m.M
		O = e0
		goto m
	}
an:
	if aP != aO {
		O = 0
		goto m
	}
	gm = *(*float64)(unsafe.Add(a, uint32(E)))
	gn = *(*float64)(unsafe.Add(a, uint32(r)))
	O = base.B2i32(base.I32_trunc_sat_f64_u(gm) == base.I32_trunc_sat_f64_u(gn))
	goto m
X:
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ct
	Fn2612(m, b+1632, b+224, 32800, 1320272)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	goto Y
aa:
	if 9218868437227405311 < base.I64_reinterpret_f64(y)&9223372036854775807 {
		aS = 0
		goto ao
	}
	bD = float64(4.294967296e+09)
	Y = base.F64_copysign(base.F64_sub(y, base.F64_mul(base.F64_trunc(base.F64_mul(y, float64(2.3283064365386963e-10))), bD)), y)
	if base.F64_lt(Y, float64(0)) != 0 {
		goto ap
	}
	bE = Y
aq:
	aS = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bE))
ao:
	aT = aS
	goto ab
ap:
	bE = base.F64_add(Y, bD)
	goto aq
ad:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		aU = 0
		goto ar
	}
	bF = float64(4.294967296e+09)
	Z = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), bF)), k)
	if base.F64_lt(Z, float64(0)) != 0 {
		goto as
	}
	bG = Z
at:
	aU = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bG))
ar:
	aV = aU
	goto ae
as:
	bG = base.F64_add(Z, bF)
	goto at
ag:
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cR
	Fn2612(m, b+1552, b+48, 87856, 1325816)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if am == 1 {
		aX = l3
		goto au
	}
	cS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cT
	Fn1001(m, b+1424, b+32)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	aX = b + 1424
au:
	z = *(*float64)(unsafe.Add(a, uint32(aX)))
	if base.F64_lt(base.F64_abs(z), float64(9.223372036854776e+18)) == 0 {
		goto av
	}
	aZ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(z))
aw:
	if am != 1 {
		goto b
	}
	gs = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_ne(gs, base.F64_convert_i32_u(aZ&335544128)) != 0 {
		goto b
	}
	cU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b))) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cX
	Fn165(m, b+1424, l1, b+16, b)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	goto b
av:
	if 9218868437227405311 < base.I64_reinterpret_f64(z)&9223372036854775807 {
		aY = 0
		goto ax
	}
	bH = float64(4.294967296e+09)
	aa = base.F64_copysign(base.F64_sub(z, base.F64_mul(base.F64_trunc(base.F64_mul(z, float64(2.3283064365386963e-10))), bH)), z)
	if base.F64_lt(aa, float64(0)) != 0 {
		goto ay
	}
	bI = aa
az:
	aY = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bI))
ax:
	aZ = aY
	goto aw
ay:
	bI = base.F64_add(aa, bH)
	goto az
M:
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c7
	Fn2612(m, b+1632, b+400, 32800, 1326752)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	goto N
P:
	if 9218868437227405311 < base.I64_reinterpret_f64(A)&9223372036854775807 {
		a3 = 0
		goto aA
	}
	bK = float64(4.294967296e+09)
	ab = base.F64_copysign(base.F64_sub(A, base.F64_mul(base.F64_trunc(base.F64_mul(A, float64(2.3283064365386963e-10))), bK)), A)
	if base.F64_lt(ab, float64(0)) != 0 {
		goto aB
	}
	bL = ab
aC:
	a3 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bL))
aA:
	a4 = a3
	goto Q
aB:
	bL = base.F64_add(ab, bK)
	goto aC
S:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		a5 = 0
		goto aD
	}
	bM = float64(4.294967296e+09)
	ac = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), bM)), l)
	if base.F64_lt(ac, float64(0)) != 0 {
		goto aE
	}
	bN = ac
aF:
	a5 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bN))
aD:
	a6 = a5
	goto T
aE:
	bN = base.F64_add(ac, bM)
	goto aF
V:
	if 9218868437227405311 < base.I64_reinterpret_f64(B)&9223372036854775807 {
		a9 = 0
		goto aG
	}
	bO = float64(4.294967296e+09)
	ad = base.F64_copysign(base.F64_sub(B, base.F64_mul(base.F64_trunc(base.F64_mul(B, float64(2.3283064365386963e-10))), bO)), B)
	if base.F64_lt(ad, float64(0)) != 0 {
		goto aH
	}
	bP = ad
aI:
	a9 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bP))
aG:
	ba = a9
	goto W
aH:
	bP = base.F64_add(ad, bO)
	goto aI
I:
	bb = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bc = base.I32_wrap_i64(aq)
	if bc&-129 != 67 {
		goto aJ
	}
	if bb&-129 == 67 {
		dq = *(*int64)(unsafe.Add(a, uint32(F)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+24)) = dq
		dr = *(*int64)(unsafe.Add(a, uint32(F)))
		*(*int64)(unsafe.Add(a, uint32(f)+16)) = dr
		ds = *(*int64)(unsafe.Add(a, uint32(s)))
		*(*int64)(unsafe.Add(a, uint32(f))) = ds
		dt = *(*int64)(unsafe.Add(a, uint32(s)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = dt
		ft = Fn2594(m, f+16, f)
		a = m.M
		Q = ft
		goto i
	}
aJ:
	if bc != bb {
		Q = 0
		goto i
	}
	gx = *(*float64)(unsafe.Add(a, uint32(F)))
	gy = *(*float64)(unsafe.Add(a, uint32(s)))
	Q = base.B2i32(base.I32_trunc_sat_f64_u(gx) == base.I32_trunc_sat_f64_u(gy))
	goto i
p:
	dU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dZ
	Fn162(m, b+1584, l1, b+1056, b+1040, b+1024)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	goto b
J:
	bd = *(*int32)(unsafe.Add(a, uint32(t)+8))
	be = base.I32_wrap_i64(at)
	if be&-129 != 67 {
		goto aK
	}
	if bd&-129 == 67 {
		dz = *(*int64)(unsafe.Add(a, uint32(G)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+24)) = dz
		dA = *(*int64)(unsafe.Add(a, uint32(G)))
		*(*int64)(unsafe.Add(a, uint32(g)+16)) = dA
		dB = *(*int64)(unsafe.Add(a, uint32(t)))
		*(*int64)(unsafe.Add(a, uint32(g))) = dB
		dC = *(*int64)(unsafe.Add(a, uint32(t)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = dC
		fw = Fn2594(m, g+16, g)
		a = m.M
		R = fw
		goto j
	}
aK:
	if be != bd {
		R = 0
		goto j
	}
	gB = *(*float64)(unsafe.Add(a, uint32(G)))
	gC = *(*float64)(unsafe.Add(a, uint32(t)))
	R = base.B2i32(base.I32_trunc_sat_f64_u(gB) == base.I32_trunc_sat_f64_u(gC))
	goto j
K:
	bf = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bg = base.I32_wrap_i64(aw)
	if bg&-129 != 67 {
		goto aL
	}
	if bf&-129 == 67 {
		dI = *(*int64)(unsafe.Add(a, uint32(H)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+24)) = dI
		dJ = *(*int64)(unsafe.Add(a, uint32(H)))
		*(*int64)(unsafe.Add(a, uint32(h)+16)) = dJ
		dK = *(*int64)(unsafe.Add(a, uint32(u)))
		*(*int64)(unsafe.Add(a, uint32(h))) = dK
		dL = *(*int64)(unsafe.Add(a, uint32(u)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = dL
		fz = Fn2594(m, h+16, h)
		a = m.M
		S = fz
		goto k
	}
aL:
	if bg != bf {
		S = 0
		goto k
	}
	gF = *(*float64)(unsafe.Add(a, uint32(H)))
	gG = *(*float64)(unsafe.Add(a, uint32(u)))
	S = base.B2i32(base.I32_trunc_sat_f64_u(gF) == base.I32_trunc_sat_f64_u(gG))
	goto k
v:
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = d3
	Fn2612(m, b+1632, b+928, 32800, 1327256)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	goto w
y:
	if 9218868437227405311 < base.I64_reinterpret_f64(C)&9223372036854775807 {
		bm = 0
		goto aM
	}
	bT = float64(4.294967296e+09)
	ae = base.F64_copysign(base.F64_sub(C, base.F64_mul(base.F64_trunc(base.F64_mul(C, float64(2.3283064365386963e-10))), bT)), C)
	if base.F64_lt(ae, float64(0)) != 0 {
		goto aN
	}
	bU = ae
aO:
	bm = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bU))
aM:
	bn = bm
	goto z
aN:
	bU = base.F64_add(ae, bT)
	goto aO
B:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		bo = 0
		goto aP
	}
	bV = float64(4.294967296e+09)
	af = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), bV)), n)
	if base.F64_lt(af, float64(0)) != 0 {
		goto aQ
	}
	bW = af
aR:
	bo = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bW))
aP:
	bp = bo
	goto C
aQ:
	bW = base.F64_add(af, bV)
	goto aR
E:
	Fn2501(m, 42, 67560)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bq = *(*int32)(unsafe.Add(a, uint32(w)+8))
	br = base.I32_wrap_i64(aD)
	if br&-129 != 67 {
		goto aS
	}
	if bq&-129 == 67 {
		em = *(*int64)(unsafe.Add(a, uint32(I)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+24)) = em
		en = *(*int64)(unsafe.Add(a, uint32(I)))
		*(*int64)(unsafe.Add(a, uint32(j)+16)) = en
		eo = *(*int64)(unsafe.Add(a, uint32(w)))
		*(*int64)(unsafe.Add(a, uint32(j))) = eo
		ep = *(*int64)(unsafe.Add(a, uint32(w)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = ep
		fU = Fn2594(m, j+16, j)
		a = m.M
		J = fU
		goto h
	}
aS:
	if br != bq {
		J = 0
		goto h
	}
	gM = *(*float64)(unsafe.Add(a, uint32(I)))
	gN = *(*float64)(unsafe.Add(a, uint32(w)))
	J = base.B2i32(base.I32_trunc_sat_f64_u(gM) == base.I32_trunc_sat_f64_u(gN))
	goto h
}
func Fn462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, u, v, aV, aW, w, x, aX, aY, aZ, a0, y, z, a1, a2, a3 int64
	var a4, a5, a6, h, A, B, a7, a8, i, C, D, E, F, a9, ba, bb int64
	var bc, G, bd, be, H, bf, bg, I, J, bh, bi, bj, bk, bl, bm, bn int64
	var bo, K, bp, bq, br, bs, bt, bu, bv, L, bw, bx, N, by, bz, bA int64
	var bB, bC, O, P, Q, R, j, bD, bE, bF, bG, S, T, bH, bI, U int64
	var V, bJ, bK, n, bL, bM, W, bN, bO, bP, bQ, bR, bS, bT, bU, bV int64
	var bW, bX, e, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca int64
	var cb, cc, cd, X, Y, ce, Z, cf, cg, ch, ci, cj, aa, ab, ac, ck int64
	var ad, cl, cm, cn, co, cp, cq, ae, cr, af, cs, ct, cu, cv, o, cw int64
	var cx, cy, cz, cA, ag, ah, cB, cC, ai, cD, cE, cF, cG, cH, cI, cJ int64
	var cK, cL, cM, cN, aj, cO, ak, al, cP, cQ, cR, cS, cT, cU, am, an int64
	var cV, cW, cX, cY, cZ, c0, c1, c2, c3, ao, c4, c5, ap, c6, c7, aq int64
	var ar, c8, c9, da, db, dc, dd, as int64
	var de, b, df, dg, dh, at, au, di, dj, dk, dl, dm, p, dn, do, dp int32
	var dq, av, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, aw, q int32
	var k, dD, dE, dF, dG, dH, ax, f, ay, r, dI, dJ, dK, az, dL, dM int32
	var dN, dO, dP, aA, aB, dQ, dR, dS, dT, aC, dU, dV, dW, dX, dY, dZ int32
	var d0, d1, aD, d2, d3, d4, s, d5, d6, d7, d8, d9, t, ea, eb, ec int32
	var ed, ee, ef int32
	var aE, aF, eg, eh, ei, aG, ej, aH, aI, d, g, ek, el, em, en, eo float64
	var aJ, aK, aL, ep, aM, aN, l, aO, aP, eq, aQ, er, aR, aS, aT, aU float64
	var es, et float64
	_ = dD
	c = 0
	de = m.G0
	b = de - 1632
	m.G0 = b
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
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = u
	v = 4682144372802715648
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = v
	Fn1510(m, b+1600, b+1120, 231454210)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aW
	Fn2612(m, b+1584, b+1104, 107808, 1337120)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = x
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = a0
	Fn1682(m, b+1344, b+1088, b+1072, b+1056)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aE = *(*float64)(unsafe.Add(a, uint32(l2)))
	aF = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	z = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	if z != 1 {
		goto t
	}
	if y != 1 {
		goto b
	}
	if base.F64_eq(aF, aE) != 0 {
		goto c
	}
b:
	a5 = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = a5
	a6 = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = a6
	Fn2612(m, b+1536, b+1008, 107832, 1337192)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = h
	A = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = B
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = a8
	Fn1682(m, b+1504, b+992, b+976, b+960)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = i
	C = 4679403840070483968
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = i
	D = 4679431327861178368
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = i
	Fn1163(m, b+1488, b+944, b+928)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = E
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = E
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bc
	Fn1694(m, b+1472, b+912, b+896, b+880)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+1480))
	if p < 6 {
		goto d
	}
	eg = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	if base.B2i32(p == 7)&base.B2i32(base.I32_trunc_sat_f64_u(eg) == 0) != 0 {
		goto d
	}
	if p|128 == 195 {
		goto d
	}
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = G
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = be
	H = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = G
	Fn1127(m, b+1456, b+864, b+848)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
u:
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = I
	J = 4682146022070157312
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = I
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bi
	Fn1168(m, b+1552, b+832, b+816)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
v:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bo
	Fn2612(m, b+1616, b+800, 72952, 1337264)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = K
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = bp
	if base.I32_wrap_i64(K) == 0 {
		goto w
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bt
	Fn1531(m, b+1616, b+784, 99576, b+768, 1337336, 1)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bv
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if L != 0 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = 0
k:
	O = 4681826064186474496
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = O
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = P
	Fn1510(m, b+1616, b+704, -1907177079)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = R
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = Q
	bD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bE
	Fn1682(m, l3, b+688, b+672, b+656)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bG
	Fn2612(m, b+1616, b+640, 98424, 1337552)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = S
	dw = Fn2593(m, b+624, 107840, 6)
	a = m.M
	if dw == 0 {
		goto l
	}
	bH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bI
	Fn2612(m, b+1616, b+608, 103504, 1337624)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = U
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bK
	Fn1693(m, l2, b+592, b+576)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	n = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if n != 72 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 1
	dz = 0
	dA = *(*int32)(unsafe.Add(a, _consts[0]))
	ei = *(*float64)(unsafe.Add(a, uint32(l2)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA+base.I32_trunc_sat_f64_u(ei))))
	aG = base.F64_convert_i32_u(dB)
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = aG
	aH = aG
	aw = dz
z:
	if aw != 0 {
		goto A
	}
	if base.F64_eq(aH, float64(1)) != 0 {
		goto B
	}
A:
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	k = base.I32_wrap_i64(n)
	dD = base.B2i32(k != 72)
	aI = float64(0)
	d = aI
	g = aI
C:
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = d
	if k != 72 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 1
	ek = *(*float64)(unsafe.Add(a, uint32(l2)))
	dE = *(*int32)(unsafe.Add(a, uint32(q+base.I32_trunc_sat_f64_u(ek))))
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u(dE)
E:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	if bS != 1 {
		goto m
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	if bT != 1 {
		goto m
	}
	el = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	em = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	if base.F64_lt(el, em) != 0 {
		goto n
	}
F:
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 2
	aO = float64(1)
	if base.F64_eq(g, aO) != 0 {
		goto G
	}
	aP = float64(0)
H:
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = aP
	if base.F64_ne(g, float64(1)) != 0 {
		goto l
	}
I:
	cz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cA
	Fn2612(m, b+1616, b+496, 72952, 1337840)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ag
	if n != 72 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = 1
	dY = 0
	dZ = *(*int32)(unsafe.Add(a, _consts[0]))
	eq = *(*float64)(unsafe.Add(a, uint32(l2)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ+base.I32_trunc_sat_f64_u(eq))))
	aQ = base.F64_convert_i32_u(d0)
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = aQ
	aR = aQ
	aD = dY
K:
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = 195
	aS = float64(107856)
	if base.F64_ne(aR, float64(1)) != 0 {
		goto L
	}
	aT = float64(99680)
M:
	if aD != 0 {
		goto N
	}
	aU = aT
O:
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = aU
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+1560))
	if d2 == 0 {
		goto P
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cH
	Fn1531(m, b+1616, b+464, 98424, b+448, 1337912, 1)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cN
	Fn2612(m, b+1616, b+432, 107872, 1337984)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aj
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cO
	s = base.I32_wrap_i64(aj)
	if s < 6 {
		goto e
	}
	es = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	if base.B2i32(s == 7)&base.B2i32(base.I32_trunc_sat_f64_u(es) == 0) != 0 {
		goto e
	}
	if s|128 == 195 {
		goto e
	}
	ak = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ak
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = al
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = al
	Fn1127(m, b+1616, b+416, b+400)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = cS
Q:
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = am
	an = 4681279057151655936
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = am
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cW
	Fn1168(m, b+1424, b+384, b+368)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+1496))
	if d7 == 0 {
		goto R
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c0
	Fn1531(m, b+1616, b+352, 99712, b+336, 1338056, 1)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c2
	c3 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1576)))
	Fn2612(m, b+1408, b+320, 107888, 1338128)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+1416))
	if t < 6 {
		goto f
	}
	et = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	if base.B2i32(t == 7)&base.B2i32(base.I32_trunc_sat_f64_u(et) == 0) != 0 {
		goto f
	}
	if t|128 == 195 {
		goto f
	}
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ao
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c5
	ap = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ao
	Fn1127(m, b+1392, b+304, b+288)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
S:
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aq
	ar = 4681279057151655936
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aq
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c9
	Fn1168(m, b+1376, b+272, b+256)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if c3 == 0 {
		goto T
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dd
	Fn1531(m, b+1616, b+240, 99744, b+224, 1338200, 1)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
l:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	m.G0 = b + 1632
	return
a:
	return
c:
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bk
	goto v
t:
	at = base.I32_wrap_i64(y)
	au = base.I32_wrap_i64(z)
	if au&-129 != 67 {
		goto U
	}
	if at&-129 == 67 {
		goto V
	}
U:
	if au != at {
		goto b
	}
	if base.I32_trunc_sat_f64_u(aF) != base.I32_trunc_sat_f64_u(aE) {
		goto b
	}
	goto c
V:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = a4
	di = Fn2594(m, b+1040, b+1024)
	a = m.M
	if di != 0 {
		goto c
	}
	goto b
d:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = bg
	goto u
T:
	Fn2501(m, 42, 67560)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn2501(m, 42, 67560)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn2501(m, 42, 67560)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = 4607182418800017408
	goto I
w:
	Fn2501(m, 42, 67560)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn2501(m, 42, 67560)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = 2
	eh = *(*float64)(unsafe.Add(a, uint32(l3)))
	av = base.B2i32(L != 7) | base.B2i32(base.I32_trunc_sat_f64_u(eh) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_u(av)
	if av != 1 {
		goto k
	}
	bw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bx
	Fn2612(m, b+1616, b+752, 72952, 1337408)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = N
	by = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = by
	if base.I32_wrap_i64(N) == 0 {
		goto W
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bC
	Fn1531(m, b+1568, b+736, 99624, b+720, 1337480, 1)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto k
y:
	bL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bM
	Fn1690(m, b+1616, b+560)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = W
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bN
	ej = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	aH = ej
	aw = base.B2i32(W != 1)
	goto z
D:
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bP
	Fn1690(m, b+1616, b+544)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bR
	goto E
n:
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = d
	if k != 72 {
		goto X
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto o
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto o
	}
	f = base.I32_trunc_sat_f64_u(d)
Y:
	if 2147483646 < uint32(f) {
		goto p
	}
	if base.F64_ne(d, base.F64_convert_i32_u(f)) != 0 {
		goto p
	}
	en = *(*float64)(unsafe.Add(a, uint32(l2)))
	ay = base.I32_trunc_sat_f64_u(en)
	r = q + ay
	dI = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(dI) <= uint32(f) {
		goto g
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(dJ) <= uint32(f) {
		goto g
	}
	dK = *(*int32)(unsafe.Add(a, uint32(r)+4))
	e = *(*int64)(unsafe.Add(a, uint32(q+dK+f<<3)))
	if e == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(e) {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = e
h:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = Y
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ce
	if base.I32_wrap_i64(Y) != 0 {
		goto aa
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(ay)
	Z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Z
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cf
	Fn1583(m, b+1616, b+112, f)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ch
aa:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = cj
i:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	Fn2612(m, b+1616, b+96, 85032, 1337696)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ac
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = 0
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ad
	if ac != ad {
		goto ab
	}
	eo = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = 2
	aJ = float64(0)
	aA = base.F64_gt(eo, aJ)
	if aA != 0 {
		goto ac
	}
	aK = aJ
ad:
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = aK
	if aA != 0 {
		goto q
	}
r:
	o = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = o
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = cw
	if 1 < uint64(o+-1) {
		goto ae
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	aN = float64(0)
	if base.F64_gt(aM, aN)|base.F64_lt(aM, aN) == 1 {
		goto s
	}
	l = g
j:
	d = base.F64_add(d, float64(1))
	g = l
	goto C
m:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bX
	dG = Fn2606(m, b+528, b+512)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	if dG != -1 {
		goto F
	}
	goto n
g:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = X
	goto h
X:
	if k&-129 != 67 {
		goto af
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b5
	Fn1086(m, b+1616, b+176, b+160)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = b7
	goto i
o:
	if base.F64_gt(d, float64(0)) != 0 {
		goto ag
	}
	ax = 0
ah:
	f = ax
	goto Y
ag:
	ax = -1
	goto ah
p:
	bY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b1
	Fn1683(m, b+1520, b+144, b+128)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto i
Z:
	if e&4398046511104 != 0 {
		az = b + 1616
		*(*int64)(unsafe.Add(a, uint32(az)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(az))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto h
af:
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cb
	Fn1683(m, b+1616, b+208, b+192)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = cd
	goto i
q:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cq
	Fn2612(m, b+1616, b+48, 85048, 1337768)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ae
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = 0
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = af
	if ae != af {
		goto ai
	}
	ep = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	aC = base.F64_gt(ep, float64(0))
aj:
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(aC)
	goto r
ab:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = co
	aB = Fn2606(m, b+80, b+64)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = 2
	if aB == -1 {
		goto ak
	}
	aL = float64(0)
al:
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = aL
	if aB != -1 {
		goto r
	}
	goto q
ac:
	aK = float64(1)
	goto ad
ak:
	aL = float64(1)
	goto al
ai:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cv
	dS = Fn2606(m, b+32, b+16)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	aC = base.B2i32(dS == -1)
	goto aj
s:
	l = base.F64_add(g, float64(1))
	goto j
ae:
	if o == 0 {
		l = g
		goto j
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b))) = cy
	dU = Fn2487(m, b)
	a = m.M
	if dU == 0 {
		l = g
		goto j
	}
	goto s
G:
	aP = aO
	goto H
J:
	cB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cC
	Fn1690(m, b+1616, b+480)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ai
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = cD
	er = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	aR = er
	aD = base.B2i32(ai != 1)
	goto K
L:
	aT = aS
	goto M
N:
	aU = aS
	goto O
e:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = cU
	goto Q
f:
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = c7
	goto S
}
func Fn509(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int64
	var r, ak, al, s, t, am, an, ao, ap, aq, ar, as, at, au, av, aw int64
	var ax, d, ay, l, u, az, aA, aB, aC, aD, aE, h, aF, aG, aH, aI int64
	var aJ, aK, aL, aM, aN, aO, v, aP, aQ, aR, aS, aT, w, aU, aV, aW int64
	var aX, x, y int64
	var aY, b, aZ, a0, a1, a2, a3, z, A, B, n, o, C, j, D, a4 int32
	var a5, a6, a7, a8, a9, E, e, ba, bb, bc, F, bd, be, bf, G, bg int32
	var H, I, bh, bi, bj, bk, bl, bm, J, K, L, bn, bo, bp int32
	var f, N, p, O, bq, c, P, br, Q, bs, k, g, R, q, S, T float64
	var U float64
	i = 0
	aY = m.G0
	b = aY - 464
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = i
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = W
	Fn2612(m, b+400, b+336, 87792, 1246112)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Y
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a0 != 9 {
		goto l
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aa
	Fn1099(m, b+448, b+304)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ac
m:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if ah == 1 {
		z = b + 400
		goto n
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aj
	Fn1001(m, b+448, b+288)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	z = b + 448
n:
	f = *(*float64)(unsafe.Add(a, uint32(z)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto o
	}
	B = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
p:
	if B&16 == 0 {
		goto q
	}
	bq = *(*float64)(unsafe.Add(a, uint32(b)+416))
	n = base.I32_trunc_sat_f64_u(bq)
	r = int64(*(*uint32)(unsafe.Add(a, uint32(b)+424)))
	if r != 7 {
		goto r
	}
	if n == 0 {
		goto d
	}
r:
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	C = o + l1
	j = o + n
	D = base.I32_wrap_i64(r)
	c = float64(0)
s:
	if D == 72 {
		goto t
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = al
	Fn1690(m, b+448, b+272)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+448))
	s = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = P
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = t
	if s != t {
		goto u
	}
	if base.F64_lt(c, P) != 0 {
		goto h
	}
d:
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aM
	Fn508(m, b+448, b+80)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
q:
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aO
	Fn2612(m, b+448, b+64, 88008, 1248848)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = v
	aP = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aP
	if v == 1 {
		J = b + 400
		goto v
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aR
	Fn1001(m, b+448, b+48)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	J = b + 448
v:
	g = *(*float64)(unsafe.Add(a, uint32(J)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto w
	}
	L = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
x:
	if L&10256 == 0 {
		goto i
	}
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aT
	Fn2612(m, b+448, b+32, 87840, 1248920)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+448))
	w = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = w
	*(*float64)(unsafe.Add(a, uint32(l2))) = T
	if base.I32_wrap_i64(w) != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(T) == 0 {
		goto i
	}
e:
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aV
	Fn510(m, b+448, l1, b+16)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aX
	Fn2612(m, b+448, b, 87808, 1248992)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+448))
	x = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = x
	*(*float64)(unsafe.Add(a, uint32(l2))) = U
	if base.I32_wrap_i64(x) != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(U) != 0 {
		goto e
	}
i:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	m.G0 = b + 464
	return
a:
	return
l:
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ae
	Fn2612(m, b+448, b+320, 32800, 1246184)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ag
	goto m
o:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		A = 0
		goto y
	}
	N = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), N)), f)
	if base.F64_lt(p, float64(0)) != 0 {
		goto z
	}
	O = p
A:
	A = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(O))
y:
	B = A
	goto p
z:
	O = base.F64_add(p, N)
	goto A
f:
	*(*uint8)(unsafe.Add(a, uint32(C)+3952)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(C)+3944)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(l1)
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto g
	}
	bf = 0
	G = *(*int32)(unsafe.Add(a, _consts[12]))
	if G == bf {
		goto g
	}
	if uint32(l1) < uint32(G) {
		goto B
	}
	bg = *(*int32)(unsafe.Add(a, _consts[13]))
	H = int32(uint32(l1) >> 5)
	I = bg + H&134217472 + H&224
	aF = *(*int64)(unsafe.Add(a, uint32(I)))
	aG = *(*int64)(unsafe.Add(a, uint32(I)+16))
	if aF&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aG^-1) == 0 {
		goto g
	}
B:
	bh = *(*int32)(unsafe.Add(a, _consts[14]))
	bi = 1
	*(*uint8)(unsafe.Add(a, uint32(bh+int32(uint32(l1)>>9)))) = uint8(bi)
g:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aK
	Fn872(m, b+448, l1, b+112, b+96)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	c = base.F64_add(c, float64(1))
	goto s
b:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+456))
	bs = *(*float64)(unsafe.Add(a, uint32(b)+448))
	h = aE
	k = bs
	goto f
t:
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if base.F64_lt(c, base.F64_convert_i32_u(a9)) == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = c
	if base.F64_gt(c, float64(-1)) == 0 {
		goto j
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto j
	}
	e = base.I32_trunc_sat_f64_u(c)
C:
	if 2147483646 < uint32(e) {
		goto k
	}
	if base.F64_ne(c, base.F64_convert_i32_u(e)) != 0 {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(ba) <= uint32(e) {
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(bb) <= uint32(e) {
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d = *(*int64)(unsafe.Add(a, uint32(o+bc+e<<3)))
	if d == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(d) {
		goto D
	}
	h = 1
	k = base.F64_reinterpret_i64(d)
	goto f
h:
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = c
	if D&-129 != 67 {
		goto E
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = at
	Fn1086(m, b+448, b+192, b+176)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
u:
	am = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ap
	a5 = Fn2606(m, b+256, b+240)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 != -1 {
		goto d
	}
	goto h
E:
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ax
	Fn1683(m, b+448, b+224, b+208)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
j:
	if base.F64_gt(c, float64(0)) != 0 {
		goto F
	}
	E = 0
G:
	e = E
	goto C
F:
	E = -1
	goto G
k:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aD
	Fn1683(m, b+448, b+160, b+144)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto b
c:
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(n)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	az = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = az
	Fn1583(m, b+448, b+128, e)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
D:
	if d&4398046511104 == 0 {
		goto H
	}
	F = b + 448
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(F))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	ay = *(*int64)(unsafe.Add(a, uint32(b)+456))
	br = *(*float64)(unsafe.Add(a, uint32(b)+448))
	l = ay
	Q = br
I:
	if base.I32_wrap_i64(l) != 0 {
		h = l
		k = Q
		goto f
	}
	goto c
H:
	l = int64(uint64(d)>>43) & 255
	Q = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto I
w:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		K = 0
		goto J
	}
	R = float64(4.294967296e+09)
	q = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), R)), g)
	if base.F64_lt(q, float64(0)) != 0 {
		goto K
	}
	S = q
L:
	K = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(S))
J:
	L = K
	goto x
K:
	S = base.F64_add(q, R)
	goto L
}
func Fn510(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, aG, aH, L, F, aI, aJ, N, O, aK, aL, aM, aN, aO, G, aP int64
	var aQ, P, Q, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, R, S int64
	var T, U, V, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be int64
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int64
	var W, X, Y, Z, aa, bv, bw, bx, by, bz, bA, bB, bC, bD, H, ab int64
	var bE, bF, ac, bG, bH, bI, bJ, bK, ad, bL, bM, ae, bN, bO, bP, af int64
	var bQ, bR, bS, bT, bU, d, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int64
	var ag int64
	var b5, b, b6, z, j, b7, b8, t, k, b9, e, ah, ai, ca, A, u int32
	var l, cb, f, aj, ak, cc, B, cd, ce, v, n, cf, g, al, am, cg int32
	var C, ch, ci, an, cj, ck, cl, cm, cn, ao, ap, aq, co, cp, cq, ar int32
	var as, cr, w, o, cs, h, at, au, ct, D, cu, cv, x, p, cw, i int32
	var av, aw, cx, E, cy, cz, cA, ax, ay, az, cB, cC, cD, cE, cF, cG int32
	var cH, cI, cJ int32
	var y, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, q, r, aA float64
	var I, aB, aC, J, aD, cW, cX, cY, cZ, c0, c1, c2, c3, s, aE, K float64
	var aF float64
	_, _, _ = b7, b8, cD
	c = 0
	b5 = m.G0
	b = b5 - 896
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aH
	Fn2612(m, b+880, b+592, 87784, 1246040)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+880))
	L = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if L != 1 {
		goto l
	}
	if base.F64_eq(y, float64(0)) != 0 {
		goto b
	}
	if base.F64_eq(y, float64(11)) != 0 {
		goto b
	}
	if base.F64_eq(y, float64(15)) != 0 {
		goto b
	}
	if base.F64_ne(y, float64(3)) != 0 {
		goto d
	}
m:
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b4
	Fn509(m, b+800, l1, b+112)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
c:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
	m.G0 = b + 896
	return
a:
	return
n:
	Fn2501(m, 42, 67560)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b2
	Fn509(m, b+800, l1, b+128)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto c
e:
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b0
	Fn509(m, b+848, l1, b+144)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto c
k:
	if as&2 == 0 {
		goto e
	}
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bu
	Fn2612(m, b+784, b+400, 4488, 1249424)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = X
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = Y
	Z = 7
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = W
	w = b + 384
	o = b + 368
	cs = m.G0
	h = cs - 32
	m.G0 = h
	aa = *(*int64)(unsafe.Add(a, uint32(w)+8))
	if aa != 1 {
		goto p
	}
	bv = *(*int64)(unsafe.Add(a, uint32(o)+8))
	cW = *(*float64)(unsafe.Add(a, uint32(w)))
	cX = *(*float64)(unsafe.Add(a, uint32(o)))
	D = base.B2i32(bv == 1) & base.F64_eq(cW, cX)
f:
	m.G0 = h + 32
	if D != 0 {
		goto q
	}
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bB
	Fn2612(m, b+832, b+352, 4488, 1249496)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bD
	Fn2612(m, b+816, b+336, 87784, 1249568)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = H
	ab = 4623507967449235456
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = H
	bE = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bF
	x = b + 320
	p = b + 304
	cw = m.G0
	i = cw - 32
	m.G0 = i
	ac = *(*int64)(unsafe.Add(a, uint32(x)+8))
	if ac != H {
		goto r
	}
	bG = *(*int64)(unsafe.Add(a, uint32(p)+8))
	c0 = *(*float64)(unsafe.Add(a, uint32(x)))
	c1 = *(*float64)(unsafe.Add(a, uint32(p)))
	E = base.B2i32(bG == 1) & base.F64_eq(c0, c1)
g:
	m.G0 = i + 32
	if E != 0 {
		goto e
	}
q:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+808))
	if cy == 0 {
		goto n
	}
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ad
	bL = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bM
	ae = 4680966246093553664
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ad
	Fn1139(m, b+768, b+288, b+272, 1683317157)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if bN == 1 {
		ax = b + 768
		goto s
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bP
	Fn1001(m, b+640, b+256)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	ax = b + 640
s:
	s = *(*float64)(unsafe.Add(a, uint32(ax)))
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) == 0 {
		goto t
	}
	az = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
u:
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_s(az & -3)
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = af
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = af
	bS = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bS
	Fn1531(m, b+784, b+240, 90656, b+224, 1249640, 1)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bU
	cC = *(*int32)(unsafe.Add(a, _consts[1]))
	cD = Fn2579(m, cC+625, l1)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	bV = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bY
	Fn511(m, b+848, b+208, l1, b+192, b+176, b+160)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto c
v:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		ar = 0
		goto w
	}
	aC = float64(4.294967296e+09)
	J = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), aC)), q)
	if base.F64_lt(J, float64(0)) != 0 {
		goto x
	}
	aD = J
y:
	ar = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aD))
w:
	as = ar
	goto k
z:
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bs
	Fn509(m, b+800, l1, b+544)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto c
b:
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bd
	Fn509(m, b+800, l1, b+96)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ck != 9 {
		goto A
	}
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bf
	Fn1099(m, b+864, b+64)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
B:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if bi == 1 {
		ao = b + 864
		goto C
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bk
	Fn1001(m, b+800, b+48)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	ao = b + 800
C:
	r = *(*float64)(unsafe.Add(a, uint32(ao)))
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) == 0 {
		goto D
	}
	aq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
E:
	if aq&2048 == 0 {
		goto c
	}
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bm
	Fn2612(m, b+816, b+32, 4488, 1249136)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b))) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bq
	Fn506(m, b+800, l1, float64(9), b+16, b)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto c
d:
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = F
	aI = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aJ
	N = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = F
	t = b + 576
	k = b + 560
	b9 = m.G0
	e = b9 - 32
	m.G0 = e
	O = *(*int64)(unsafe.Add(a, uint32(t)+8))
	if O != F {
		goto F
	}
	aK = *(*int64)(unsafe.Add(a, uint32(k)+8))
	cK = *(*float64)(unsafe.Add(a, uint32(t)))
	cL = *(*float64)(unsafe.Add(a, uint32(k)))
	A = base.B2i32(aK == 1) & base.F64_eq(cK, cL)
h:
	m.G0 = e + 32
	if A != 0 {
		goto z
	}
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = G
	aP = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aQ
	P = 4626885667169763328
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = G
	u = b + 528
	l = b + 512
	cb = m.G0
	f = cb - 32
	m.G0 = f
	Q = *(*int64)(unsafe.Add(a, uint32(u)+8))
	if Q != G {
		goto G
	}
	aR = *(*int64)(unsafe.Add(a, uint32(l)+8))
	cO = *(*float64)(unsafe.Add(a, uint32(u)))
	cP = *(*float64)(unsafe.Add(a, uint32(l)))
	B = base.B2i32(aR == 1) & base.F64_eq(cO, cP)
i:
	m.G0 = f + 32
	if B == 0 {
		goto o
	}
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aX
	Fn2612(m, b+864, b+496, 87856, 1249208)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a1
	Fn2612(m, b+784, b+480, 87936, 1249280)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = S
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = T
	U = 7
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = R
	v = b + 464
	n = b + 448
	cf = m.G0
	g = cf - 32
	m.G0 = g
	V = *(*int64)(unsafe.Add(a, uint32(v)+8))
	if V != 1 {
		goto H
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(n)+8))
	cS = *(*float64)(unsafe.Add(a, uint32(v)))
	cT = *(*float64)(unsafe.Add(a, uint32(n)))
	C = base.B2i32(a2 == 1) & base.F64_eq(cS, cT)
j:
	m.G0 = g + 32
	if C != 0 {
		goto e
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a8
	Fn2612(m, b+848, b+432, 90656, 1249352)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if a9 == 1 {
		an = b + 848
		goto I
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bb
	Fn1001(m, b+784, b+416)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	an = b + 784
I:
	q = *(*float64)(unsafe.Add(a, uint32(an)))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto v
	}
	as = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
	goto k
l:
	z = base.I32_trunc_sat_f64_u(y)
	j = base.I32_wrap_i64(L)
	b7 = base.B2i32(j != 1)
	if j != 1 {
		goto J
	}
	if z == 0 {
		goto b
	}
J:
	if j != 1 {
		goto K
	}
	if z == 11 {
		goto b
	}
K:
	b8 = base.B2i32(j != 1)
	if j != 1 {
		goto L
	}
	if z == 15 {
		goto b
	}
L:
	if j != 1 {
		goto d
	}
	if z == 3 {
		goto m
	}
	goto d
F:
	ah = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ai = base.I32_wrap_i64(O)
	if ai&-129 != 67 {
		goto M
	}
	if ah&-129 == 67 {
		aL = *(*int64)(unsafe.Add(a, uint32(t)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+24)) = aL
		aM = *(*int64)(unsafe.Add(a, uint32(t)))
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = aM
		aN = *(*int64)(unsafe.Add(a, uint32(k)))
		*(*int64)(unsafe.Add(a, uint32(e))) = aN
		aO = *(*int64)(unsafe.Add(a, uint32(k)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = aO
		ca = Fn2594(m, e+16, e)
		a = m.M
		A = ca
		goto h
	}
M:
	if ai != ah {
		A = 0
		goto h
	}
	cM = *(*float64)(unsafe.Add(a, uint32(t)))
	cN = *(*float64)(unsafe.Add(a, uint32(k)))
	A = base.B2i32(base.I32_trunc_sat_f64_u(cM) == base.I32_trunc_sat_f64_u(cN))
	goto h
G:
	aj = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ak = base.I32_wrap_i64(Q)
	if ak&-129 != 67 {
		goto N
	}
	if aj&-129 == 67 {
		aS = *(*int64)(unsafe.Add(a, uint32(u)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+24)) = aS
		aT = *(*int64)(unsafe.Add(a, uint32(u)))
		*(*int64)(unsafe.Add(a, uint32(f)+16)) = aT
		aU = *(*int64)(unsafe.Add(a, uint32(l)))
		*(*int64)(unsafe.Add(a, uint32(f))) = aU
		aV = *(*int64)(unsafe.Add(a, uint32(l)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = aV
		cc = Fn2594(m, f+16, f)
		a = m.M
		B = cc
		goto i
	}
N:
	if ak != aj {
		B = 0
		goto i
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(u)))
	cR = *(*float64)(unsafe.Add(a, uint32(l)))
	B = base.B2i32(base.I32_trunc_sat_f64_u(cQ) == base.I32_trunc_sat_f64_u(cR))
	goto i
H:
	al = *(*int32)(unsafe.Add(a, uint32(n)+8))
	am = base.I32_wrap_i64(V)
	if am&-129 != 67 {
		goto O
	}
	if al&-129 == 67 {
		a3 = *(*int64)(unsafe.Add(a, uint32(v)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+24)) = a3
		a4 = *(*int64)(unsafe.Add(a, uint32(v)))
		*(*int64)(unsafe.Add(a, uint32(g)+16)) = a4
		a5 = *(*int64)(unsafe.Add(a, uint32(n)))
		*(*int64)(unsafe.Add(a, uint32(g))) = a5
		a6 = *(*int64)(unsafe.Add(a, uint32(n)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = a6
		cg = Fn2594(m, g+16, g)
		a = m.M
		C = cg
		goto j
	}
O:
	if am != al {
		C = 0
		goto j
	}
	cU = *(*float64)(unsafe.Add(a, uint32(v)))
	cV = *(*float64)(unsafe.Add(a, uint32(n)))
	C = base.B2i32(base.I32_trunc_sat_f64_u(cU) == base.I32_trunc_sat_f64_u(cV))
	goto j
A:
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bh
	Fn2612(m, b+864, b+80, 32800, 1249064)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto B
D:
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		ap = 0
		goto P
	}
	aA = float64(4.294967296e+09)
	I = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), aA)), r)
	if base.F64_lt(I, float64(0)) != 0 {
		goto Q
	}
	aB = I
R:
	ap = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aB))
P:
	aq = ap
	goto E
Q:
	aB = base.F64_add(I, aA)
	goto R
x:
	aD = base.F64_add(J, aC)
	goto y
p:
	at = *(*int32)(unsafe.Add(a, uint32(o)+8))
	au = base.I32_wrap_i64(aa)
	if au&-129 != 67 {
		goto S
	}
	if at&-129 == 67 {
		bw = *(*int64)(unsafe.Add(a, uint32(w)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+24)) = bw
		bx = *(*int64)(unsafe.Add(a, uint32(w)))
		*(*int64)(unsafe.Add(a, uint32(h)+16)) = bx
		by = *(*int64)(unsafe.Add(a, uint32(o)))
		*(*int64)(unsafe.Add(a, uint32(h))) = by
		bz = *(*int64)(unsafe.Add(a, uint32(o)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = bz
		ct = Fn2594(m, h+16, h)
		a = m.M
		D = ct
		goto f
	}
S:
	if au != at {
		D = 0
		goto f
	}
	cY = *(*float64)(unsafe.Add(a, uint32(w)))
	cZ = *(*float64)(unsafe.Add(a, uint32(o)))
	D = base.B2i32(base.I32_trunc_sat_f64_u(cY) == base.I32_trunc_sat_f64_u(cZ))
	goto f
r:
	av = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aw = base.I32_wrap_i64(ac)
	if aw&-129 != 67 {
		goto T
	}
	if av&-129 == 67 {
		bH = *(*int64)(unsafe.Add(a, uint32(x)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+24)) = bH
		bI = *(*int64)(unsafe.Add(a, uint32(x)))
		*(*int64)(unsafe.Add(a, uint32(i)+16)) = bI
		bJ = *(*int64)(unsafe.Add(a, uint32(p)))
		*(*int64)(unsafe.Add(a, uint32(i))) = bJ
		bK = *(*int64)(unsafe.Add(a, uint32(p)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = bK
		cx = Fn2594(m, i+16, i)
		a = m.M
		E = cx
		goto g
	}
T:
	if aw != av {
		E = 0
		goto g
	}
	c2 = *(*float64)(unsafe.Add(a, uint32(x)))
	c3 = *(*float64)(unsafe.Add(a, uint32(p)))
	E = base.B2i32(base.I32_trunc_sat_f64_u(c2) == base.I32_trunc_sat_f64_u(c3))
	goto g
t:
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		ay = 0
		goto U
	}
	aE = float64(4.294967296e+09)
	K = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), aE)), s)
	if base.F64_lt(K, float64(0)) != 0 {
		goto V
	}
	aF = K
W:
	ay = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aF))
U:
	az = ay
	goto u
V:
	aF = base.F64_add(K, aE)
	goto W
}
func Fn513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, bg, b, ao, ap, aq, ar, e, h, j, k, l, p, q, K, L int32
	var N, v, T, bh, c, bi, f, g, bj, bk, bl, bm, as, ac, at, o int32
	var au, bn, bo, av, ad, aw, r, s, t, w, bp, bq, br, R, S, bs int32
	var bt, bu, V, Z, aa, bv, ae, ax, af, ay, bw, az, aA, aB, bx, by int32
	var aC, ag, ah, ab, aD, bz, bA, aE, bB, aF, bC, aG, aH, ai, x, y int32
	var O, z, u, A, B, C, D, E, F, G, P, Q, bD, bE, bF, bG int32
	var bH, aI, bI, aJ, aK, bJ, bK, bL, bM, bN, bO, bP, bQ, aL, aM, aj int32
	var aN, aO, bR, ak, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, aP, aQ, b7, b8 int32
	var aR, aS, n, b9, ca, d, cb, W, aT, al, aU, aV, X, aW, am, aX float64
	var cc, cd, ce, cf, Y, cg, U, aY, an, aZ, a0, H, I, ch, ci, cj float64
	var ck float64
	var J, cl, a1, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, a2, cx int64
	var cy, cz, a3, cA, cB, cC, a4, a5, a6, cD, cE, cF, cG, a7, cH, a8 int64
	var a9, ba, bb, bc, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT int64
	var cU, cV, cW, cX, cY, cZ, bd, c0, c1, c2, c3, be, c4, c5, c6, c7 int64
	var c8, c9, da, db, dc, bf int64
	_, _, _, _ = bw, by, bz, bF
	i = 0
	aR = float64(0)
	bg = m.G0
	b = bg - 784
	m.G0 = b
	ao = -1
	ap = i
	aq = i
	ar = i
	aS = aR
	e = i
	h = i
	j = i
	k = i
	n = aR
	l = i
	p = i
	q = i
	K = i
	L = i
	N = i
	v = i
	T = i
i:
	if ao == 1 {
		ai = ap
		x = aq
		y = ar
		H = aS
		O = e
		z = h
		u = j
		A = k
		I = n
		B = l
		C = p
		D = q
		E = K
		F = L
		G = N
		P = v
		Q = T
		goto e
	}
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = J
	bh = *(*int32)(unsafe.Add(a, _consts[0]))
	c = bh + l1
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))))
	if bi != 1 {
		goto c
	}
	b9 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[18])))
	if base.F64_ne(b9, float64(2)) != 0 {
		goto c
	}
	f = c + 4704
	g = c + 4696
	bj = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))) = uint8(bj)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))) = 0
	cl = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1632)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = 37
	ca = *(*float64)(unsafe.Add(a, uint32(c)+1624))
	d = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cl
	*(*float64)(unsafe.Add(a, uint32(b)+680)) = ca
	a1 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a1
	cb = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[20])))
	*(*float64)(unsafe.Add(a, uint32(b)+664)) = cb
	if a1 != 9 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+723)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+728)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+772)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+776)) = d
	cm = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cn
	Fn1099(m, b+696, b+304)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
k:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+704))
	if cs != 1 {
		goto l
	}
	as = b + 696
m:
	W = *(*float64)(unsafe.Add(a, uint32(as)))
	if base.F64_lt(base.F64_abs(W), float64(9.223372036854776e+18)) == 0 {
		goto n
	}
	at = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(W))
	o = T
o:
	au = at & 8772
	if au != 0 {
		goto p
	}
	aV = float64(0)
q:
	*(*float64)(unsafe.Add(a, uint32(b)+648)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+723)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+728)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+772)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+776)) = d
	cv = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cw
	Fn2612(m, b+504, b+272, 88008, 1231640)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a2
	cx = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cx
	if a2 != 1 {
		goto r
	}
	av = b + 696
s:
	X = *(*float64)(unsafe.Add(a, uint32(av)))
	if base.F64_lt(base.F64_abs(X), float64(9.223372036854776e+18)) == 0 {
		goto t
	}
	aw = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(X))
	r = v
u:
	if aw&8772|au == 0 {
		aP = f
		aQ = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+723)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+728)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = f
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2752)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a3
	cc = *(*float64)(unsafe.Add(a, uint32(c)+2744))
	*(*float64)(unsafe.Add(a, uint32(b)+616)) = cc
	s = c + 2752
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = s
	t = c + 2744
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = t
	w = b + 640
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+776)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+772)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a3
	cA = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cA
	Fn2612(m, b+600, b+240, 67848, 1231712)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+632)) = d
	cB = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cC
	a4 = int64(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a4
	cd = *(*float64)(unsafe.Add(a, uint32(t)))
	*(*float64)(unsafe.Add(a, uint32(b)+616)) = cd
	if a4 != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+723)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+728)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+772)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+776)) = d
	Fn2501(m, 42, 67560)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b8 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if b8 == 0 {
		goto w
	}
	db = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dc
x:
	m.G0 = b + 784
	return
y:
	*(*int64)(unsafe.Add(a, uint32(aQ))) = 4613937818241073152
	b7 = 1
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(b7)
	goto c
f:
	goto y
a:
	bQ = int32(m.ExcTag)
	da = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bQ == 0 {
		goto z
	}
	m.ExcPending = 1
A:
	return
e:
	if ai != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+723)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+728)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+772)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+776)) = H
	cO = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cP
	Fn2612(m, b+632, b+128, 87824, 1243520)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = O
	*(*uint8)(unsafe.Add(a, uint32(b)+723)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+728)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+772)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+776)) = H
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cV
	Fn836(m, b+376, l1, b+112, b+96, b+80)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
C:
	bF = 0
	bG = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(G))) = 37
	*(*int32)(unsafe.Add(a, _consts[21])) = bG + -1
	*(*float64)(unsafe.Add(a, uint32(b)+632)) = H
	*(*float64)(unsafe.Add(a, uint32(B))) = I
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(u)
	if uint32(u&255) < 3 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+723)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+728)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+772)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+776)) = H
	bH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[12]))
	if aI == bH {
		goto d
	}
	if uint32(l1) < uint32(aI) {
		goto D
	}
	bI = *(*int32)(unsafe.Add(a, _consts[13]))
	aJ = int32(uint32(l1) >> 5)
	aK = bI + aJ&134217472 + aJ&224
	cY = *(*int64)(unsafe.Add(a, uint32(aK)))
	cZ = *(*int64)(unsafe.Add(a, uint32(aK)+16))
	if cY&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(cZ^-1) == 0 {
		goto d
	}
D:
	bJ = *(*int32)(unsafe.Add(a, _consts[14]))
	bK = 1
	*(*uint8)(unsafe.Add(a, uint32(bJ+int32(uint32(l1)>>9)))) = uint8(bK)
d:
	bd = int64(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*int64)(unsafe.Add(a, uint32(z))) = bd
	ch = *(*float64)(unsafe.Add(a, uint32(D)))
	*(*float64)(unsafe.Add(a, uint32(b)+600)) = ch
	if bd != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+723)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+728)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+772)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+776)) = H
	Fn2501(m, 42, 67560)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+723)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+728)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+772)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+776)) = d
	co = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cp
	Fn2612(m, b+536, b+320, 32800, 1231568)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cr
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+723)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+728)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+772)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+776)) = d
	ct = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cu
	Fn1001(m, b+520, b+288)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	as = b + 520
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+723)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+728)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+772)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+776)) = d
	if 9218868437227405311 < base.I64_reinterpret_f64(W)&9223372036854775807 {
		ac = 0
		goto F
	}
	aT = float64(4.294967296e+09)
	al = base.F64_copysign(base.F64_sub(W, base.F64_mul(base.F64_trunc(base.F64_mul(W, float64(2.3283064365386963e-10))), aT)), W)
	if base.F64_lt(al, float64(0)) != 0 {
		goto G
	}
	aU = al
H:
	ac = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aU))
F:
	at = ac
	o = ac
	goto o
G:
	aU = base.F64_add(al, aT)
	goto H
p:
	aV = float64(1)
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+723)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+728)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+772)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+776)) = d
	cy = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cz
	Fn1001(m, b+488, b+256)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	av = b + 488
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+723)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+728)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+772)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+776)) = d
	if 9218868437227405311 < base.I64_reinterpret_f64(X)&9223372036854775807 {
		ad = 0
		goto I
	}
	aW = float64(4.294967296e+09)
	am = base.F64_copysign(base.F64_sub(X, base.F64_mul(base.F64_trunc(base.F64_mul(X, float64(2.3283064365386963e-10))), aW)), X)
	if base.F64_lt(am, float64(0)) != 0 {
		goto J
	}
	aX = am
K:
	ad = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aX))
I:
	aw = ad
	r = ad
	goto u
J:
	aX = base.F64_add(am, aW)
	goto K
v:
	a5 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a5
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+723)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+728)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+772)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+776)) = d
	cD = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a5
	Fn1531(m, b+472, b+224, 67848, b+208, 1231784, 1)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cG
	a7 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+672)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a7
	ce = *(*float64)(unsafe.Add(a, uint32(c)+664))
	*(*float64)(unsafe.Add(a, uint32(b)+616)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+723)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+728)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = l
	R = c + 672
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = R
	S = c + 664
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+772)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+776)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a7
	cH = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cH
	Fn2612(m, b+440, b+192, 72416, 1231856)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a8
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(R))))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ba
	cf = *(*float64)(unsafe.Add(a, uint32(S)))
	*(*float64)(unsafe.Add(a, uint32(b)+616)) = cf
	if ba != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+723)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+728)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+772)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+776)) = d
	Fn2501(m, 42, 67560)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto b
L:
	bb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bb
	bc = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+723)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+728)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+772)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+776)) = d
	cI = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bb
	Fn1531(m, b+424, b+176, 72416, b+160, 1231928, 1)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cL
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2544)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = 37
	Y = *(*float64)(unsafe.Add(a, uint32(c)+2536))
	*(*float64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+616)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = base.I64_extend_i32_u(V)
	Z = c + 2544
	aa = c + 2536
	if V == 1 {
		U = Y
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+723)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+728)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+772)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+776)) = d
	cM = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cN
	Fn1001(m, b+392, b+144)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	cg = *(*float64)(unsafe.Add(a, uint32(b)+392))
	U = cg
M:
	if base.F64_lt(base.F64_abs(U), float64(9.223372036854776e+18)) == 0 {
		goto N
	}
	ax = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(U))
	af = e
O:
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = 1
	a0 = base.F64_convert_i32_s(ax | 4)
	*(*float64)(unsafe.Add(a, uint32(b)+600)) = a0
	ay = 1
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(ay)
	*(*float64)(unsafe.Add(a, uint32(aa))) = a0
	bw = 0
	az = *(*int32)(unsafe.Add(a, _consts[21]))
	aA = az + ay
	*(*int32)(unsafe.Add(a, _consts[21])) = aA
	aB = b + 608
	bx = *(*int32)(unsafe.Add(a, _consts[22]))
	if az < bx {
		aF = aA
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = aB
	*(*uint8)(unsafe.Add(a, uint32(b)+723)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+728)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+772)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+776)) = d
	by = 0
	aC = *(*int32)(unsafe.Add(a, _consts[21]))
	ag = *(*int32)(unsafe.Add(a, _consts[22]))
	if aC <= ag {
		aD = ag
		goto P
	}
	ah = ag
Q:
	if ah != 0 {
		goto R
	}
	ab = 8
S:
	if ab < aC {
		ah = ab
		goto Q
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = ab
	aD = ab
P:
	bz = 0
	bA = *(*int32)(unsafe.Add(a, _consts[23]))
	aE = Fn906(m, bA, aD*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[23])) = aE
	if aE != 0 {
		goto T
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+723)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+728)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+772)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+776)) = d
	if 9218868437227405311 < base.I64_reinterpret_f64(U)&9223372036854775807 {
		ae = 0
		goto U
	}
	aY = float64(4.294967296e+09)
	an = base.F64_copysign(base.F64_sub(U, base.F64_mul(base.F64_trunc(base.F64_mul(U, float64(2.3283064365386963e-10))), aY)), U)
	if base.F64_lt(an, float64(0)) != 0 {
		goto V
	}
	aZ = an
W:
	ae = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aZ))
U:
	ax = ae
	af = ae
	goto O
V:
	aZ = base.F64_add(an, aY)
	goto W
g:
	bC = *(*int32)(unsafe.Add(a, _consts[23]))
	aG = bC + aF*164 + -164
	aH = b + 340
	if aH == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aG))) = aH
	ai = 0
	x = f
	y = g
	H = d
	O = af
	z = aB
	u = V
	A = Z
	I = Y
	B = aa
	C = R
	D = S
	E = s
	F = t
	G = w
	P = r
	Q = o
	goto e
T:
	bB = *(*int32)(unsafe.Add(a, _consts[21]))
	aF = bB
	goto g
R:
	ab = ah << 1
	goto S
X:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	cW = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cW
	cX = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cX
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = O
	*(*uint8)(unsafe.Add(a, uint32(b)+723)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+728)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+772)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+776)) = H
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c3
	Fn1531(m, b+360, b+64, 72416, b+48, 1243592, 1)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	be = int64(*(*uint8)(unsafe.Add(a, uint32(E))))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = be
	ci = *(*float64)(unsafe.Add(a, uint32(F)))
	*(*float64)(unsafe.Add(a, uint32(b)+552)) = ci
	if be != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+723)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+728)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+772)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+776)) = H
	Fn2501(m, 42, 67560)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto b
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = O
	*(*uint8)(unsafe.Add(a, uint32(b)+723)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+728)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+772)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+776)) = H
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c7
	Fn1531(m, b+344, b+32, 67848, b+16, 1243664, 1)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if ai == 0 {
		aP = x
		aQ = y
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+723)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+728)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+772)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+776)) = H
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b))) = c9
	Fn2499(m, b)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto b
z:
	aL = int32(da)
	m.G0 = b
	aM = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	aj = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = b + 340
	aO = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if aO == 0 {
		goto h
	}
	if aN == 0 {
		goto h
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aj)))
	if bR == aN {
		goto Z
	}
	ak = 0
aa:
	if ak != 0 {
		cj = *(*float64)(unsafe.Add(a, uint32(b)+776))
		bS = *(*int32)(unsafe.Add(a, uint32(b)+772))
		bT = *(*int32)(unsafe.Add(a, uint32(b)+768))
		bU = *(*int32)(unsafe.Add(a, uint32(b)+764))
		bV = *(*int32)(unsafe.Add(a, uint32(b)+760))
		bW = *(*int32)(unsafe.Add(a, uint32(b)+756))
		bX = *(*int32)(unsafe.Add(a, uint32(b)+752))
		bY = *(*int32)(unsafe.Add(a, uint32(b)+748))
		bZ = *(*int32)(unsafe.Add(a, uint32(b)+744))
		b0 = *(*int32)(unsafe.Add(a, uint32(b)+740))
		b1 = *(*int32)(unsafe.Add(a, uint32(b)+736))
		ck = *(*float64)(unsafe.Add(a, uint32(b)+728))
		b2 = *(*int32)(unsafe.Add(a, uint32(b)+724))
		b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+723)))
		b4 = *(*int32)(unsafe.Add(a, uint32(b)+716))
		b5 = *(*int32)(unsafe.Add(a, uint32(b)+712))
		ao = ak
		ap = aM
		aq = bT
		ar = bS
		aS = cj
		e = b4
		h = b5
		j = b3
		k = b2
		n = ck
		l = b1
		p = b0
		q = bZ
		K = bY
		L = bX
		N = bW
		v = bV
		T = bU
		goto i
	}
	Fn20(m, aj, aM)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	ak = aO
	goto aa
w:
	bf = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bf
	*(*int64)(unsafe.Add(a, uint32(l0))) = bf
	goto x
}
func Fn611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aq, e, c2, ar, c3, c4, c5, c6, c7, c8, c9, as, da, db, dc, dd int64
	var de, df, at, dg, dh, di, dj, dk, dl, dm, R, dn, do, dp, dq, dr int64
	var ds, dt, au, du, dv, dw, dx, dy, dz, av, dA, dB, dC, dD, dE, dF int64
	var aw, dG, dH, dI, dJ, dK, dL, ax, dM, dN, dO, dP, dQ, dR, dS, dT int64
	var dU, dV, dW, ay, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8 int64
	var d9, ea, az, eb, ec, ed, ee, ef, eg, aA, eh, ei, ej, ek, el, em int64
	var en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, S, eA, eB int64
	var eC, eD, eE, eF, eG, eH, aB, eI, eJ, eK, eL, eM, eN, eO, eP, eQ int64
	var eR, eS, eT, eU, eV, eW, aC, eX, eY, eZ, e0, e1, e2, e3, e4, e5 int64
	var e6, e7, e8, e9, fa, fb, fc, aD, fd, fe, ff, fg, fh, fi, fj, fk int64
	var fl, aE int64
	var fm, b, aF, c, g, fn, q, T, fo, aG, aH, aI, aJ, fp, aK, fq int32
	var aL, aM, fr, fs, ft, aN, h, fu, r, U, fv, aO, aP, aQ, aR, fw int32
	var aS, fx, aT, aU, fy, fz, fA, aV, aW, i, fB, s, V, fC, aX, aY int32
	var aZ, fD, fE, a0, fF, a1, a2, fG, fH, fI, a3, d, fJ, t, W, fK int32
	var a4, a5, a6, a7, fL, a8, fM, a9, ba, fN, fO, fP, fQ, u, X, fR int32
	var bb, bc, bd, be, fS, bf, fT, bg, bh, fU, fV, fW, fX, v, Y, fY int32
	var bi, bj, bk, bl, fZ, bm, f0, bn, bo, f1, f2, f3, f4, w, Z, f5 int32
	var bp, bq, br, bs, f6, bt, f7, bu, bv, f8, f9, ga, gb, x, aa, gc int32
	var bw, bx, by, bz, gd, bA, ge, bB, bC, gf, gg, gh, bD, y, gi, z int32
	var ab, gj, bE, bF, bG, gk, gl, bH, j, gm, A, ac, gn, bI, bJ, bK int32
	var gp, gq, bL, gr, bM, bN, gs, gt, gu, gv, B, ad, gw, bO, bP, bQ int32
	var gx, gy, bR, gz, bS, bT, gA, gB, gC, bU, k, gD, C, ae, gE, bV int32
	var bW, bX, bY, gF, bZ, gG, b0, b1, gH, gI, gJ, b2, l, gK, D, af int32
	var gL, b3, b4, b5, gM, gN, b6, gO, b7, b8, gP, gQ, gR, gS, E, ag int32
	var gT, b9, ca, cb, gU, gV, cc, gW, cd, ce, gX, gY, gZ, g0, F, ah int32
	var g1, cf, cg, ch, g2, g3, ci, g4, cj, ck, g5, g6, g7, g8, G, ai int32
	var g9, cl, cm, cn, co, ha, cp, hb, cq, cr, hc, hd, he, cs, n, hf int32
	var H, aj, hg, ct, cu, cv, cw, hh, cx, hi, cy, cz, hj, hk, hl, cA int32
	var I, hm, J, ak, hn, cB, cC, cD, ho, hp, hq, K, al, hr, cE, cF int32
	var cG, hs, ht, cH, o, hu, L, am, hv, cI, cJ, cK, hw, hx, cL, hy int32
	var cM, cN, hz, hA, hB, cO, N, hC, O, an, hD, cP, cQ, cR, hE, hF int32
	var hG, P, ao, hH, cS, cT, cU, hI, hJ, cV, p, hK, Q, ap, hL, cW int32
	var cX, cY, hM, hN, cZ, hO, c0, c1, hP, hQ, hR, hS, hT int32
	var hU, hV, hW, hX, f, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8 float64
	var h9, ia, ib, ic, id, ie float64
	aq = 0
	fm = m.G0
	b = fm - 800
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aq
	e = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(e) == 0 {
		goto Q
	}
	aF = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	hU = *(*float64)(unsafe.Add(a, uint32(l2)))
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c2 == 7 {
		goto R
	}
	g = aF
S:
	if g == 0 {
		q = aF
		goto T
	}
	fn = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	q = fn
T:
	if q == 0 {
		goto t
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[26])))
	if int32(uint32(T)>>16) != q {
		goto t
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	fo = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	aG = c + fo
	aH = T & 65535
	aI = 3
	aJ = aH << (uint(aI) % 32)
	hV = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(aG+aJ+T&65528)+8)) = hV
	*(*uint8)(unsafe.Add(a, uint32(aG+aH+aJ&524224))) = uint8(ar)
	if uint32(base.I32_wrap_i64(ar)) < uint32(aI) {
		goto b
	}
	fp = 0
	aK = *(*int32)(unsafe.Add(a, _consts[12]))
	if aK == fp {
		goto b
	}
	if uint32(g) < uint32(aK) {
		goto U
	}
	fq = *(*int32)(unsafe.Add(a, _consts[13]))
	aL = int32(uint32(g) >> 5)
	aM = fq + aL&134217472 + aL&224
	c3 = *(*int64)(unsafe.Add(a, uint32(aM)))
	c4 = *(*int64)(unsafe.Add(a, uint32(aM)+16))
	if c3&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(g)>>4)))%64))&(c4^-1) == 0 {
		goto b
	}
U:
	fr = *(*int32)(unsafe.Add(a, _consts[14]))
	fs = 1
	*(*uint8)(unsafe.Add(a, uint32(fr+int32(uint32(g)>>9)))) = uint8(fs)
b:
	aN = 0
	hW = *(*float64)(unsafe.Add(a, uint32(l2)))
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c9 == 7 {
		goto V
	}
	h = aN
W:
	if h == 0 {
		r = aN
		goto X
	}
	fu = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	r = fu
X:
	if r == 0 {
		goto u
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[27])))
	if int32(uint32(U)>>16) != r {
		goto u
	}
	as = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	fv = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	aO = c + fv
	aP = U & 65535
	aQ = 3
	aR = aP << (uint(aQ) % 32)
	hX = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(aO+aR+U&65528)+8)) = hX
	*(*uint8)(unsafe.Add(a, uint32(aO+aP+aR&524224))) = uint8(as)
	if uint32(base.I32_wrap_i64(as)) < uint32(aQ) {
		goto c
	}
	fw = 0
	aS = *(*int32)(unsafe.Add(a, _consts[12]))
	if aS == fw {
		goto c
	}
	if uint32(h) < uint32(aS) {
		goto Y
	}
	fx = *(*int32)(unsafe.Add(a, _consts[13]))
	aT = int32(uint32(h) >> 5)
	aU = fx + aT&134217472 + aT&224
	da = *(*int64)(unsafe.Add(a, uint32(aU)))
	db = *(*int64)(unsafe.Add(a, uint32(aU)+16))
	if da&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(h)>>4)))%64))&(db^-1) == 0 {
		goto c
	}
Y:
	fy = *(*int32)(unsafe.Add(a, _consts[14]))
	fz = 1
	*(*uint8)(unsafe.Add(a, uint32(fy+int32(uint32(h)>>9)))) = uint8(fz)
c:
	f = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = 0
	at = 7
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = at
	aV = 0
	aW = base.I32_trunc_sat_f64_u(f)
	dg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dg == at {
		goto Z
	}
	i = aV
aa:
	if i == 0 {
		s = aV
		goto ab
	}
	fB = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	s = fB
ab:
	if s == 0 {
		goto v
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[28])))
	if int32(uint32(V)>>16) != s {
		goto v
	}
	fC = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	aX = c + fC
	aY = V & 65535
	aZ = aY << 3
	*(*int64)(unsafe.Add(a, uint32(aX+aZ+V&65528)+8)) = 0
	fD = 7
	*(*uint8)(unsafe.Add(a, uint32(aX+aY+aZ&524224))) = uint8(fD)
	fE = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[12]))
	if a0 == fE {
		goto l
	}
	if uint32(i) < uint32(a0) {
		goto ac
	}
	fF = *(*int32)(unsafe.Add(a, _consts[13]))
	a1 = int32(uint32(i) >> 5)
	a2 = fF + a1&134217472 + a1&224
	dh = *(*int64)(unsafe.Add(a, uint32(a2)))
	di = *(*int64)(unsafe.Add(a, uint32(a2)+16))
	if dh&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(i)>>4)))%64))&(di^-1) == 0 {
		goto l
	}
ac:
	fG = *(*int32)(unsafe.Add(a, _consts[14]))
	fH = 1
	*(*uint8)(unsafe.Add(a, uint32(fG+int32(uint32(i)>>9)))) = uint8(fH)
l:
	R = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = R
	dn = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = f
	a3 = 0
	if e == 7 {
		goto ad
	}
	d = a3
ae:
	if d == 0 {
		t = a3
		goto af
	}
	fJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	t = fJ
af:
	if t == 0 {
		goto w
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[29])))
	if int32(uint32(W)>>16) != t {
		goto w
	}
	fK = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	a4 = c + fK
	a5 = W & 65535
	a6 = 3
	a7 = a5 << (uint(a6) % 32)
	hY = *(*float64)(unsafe.Add(a, uint32(b)+736))
	*(*float64)(unsafe.Add(a, uint32(a4+a7+W&65528)+8)) = hY
	*(*uint8)(unsafe.Add(a, uint32(a4+a5+a7&524224))) = uint8(R)
	if uint32(base.I32_wrap_i64(R)) < uint32(a6) {
		goto d
	}
	fL = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[12]))
	if a8 == fL {
		goto d
	}
	if uint32(d) < uint32(a8) {
		goto ag
	}
	fM = *(*int32)(unsafe.Add(a, _consts[13]))
	a9 = int32(uint32(d) >> 5)
	ba = fM + a9&134217472 + a9&224
	do = *(*int64)(unsafe.Add(a, uint32(ba)))
	dp = *(*int64)(unsafe.Add(a, uint32(ba)+16))
	if do&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(dp^-1) == 0 {
		goto d
	}
ag:
	fN = *(*int32)(unsafe.Add(a, _consts[14]))
	fO = 1
	*(*uint8)(unsafe.Add(a, uint32(fN+int32(uint32(d)>>9)))) = uint8(fO)
d:
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = f
	if d != 0 {
		goto ah
	}
	u = 0
ai:
	if u == 0 {
		goto x
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[30])))
	if int32(uint32(X)>>16) != u {
		goto x
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+744))
	fR = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	bb = c + fR
	bc = X & 65535
	bd = 3
	be = bc << (uint(bd) % 32)
	hZ = *(*float64)(unsafe.Add(a, uint32(b)+736))
	*(*float64)(unsafe.Add(a, uint32(bb+be+X&65528)+8)) = hZ
	*(*uint8)(unsafe.Add(a, uint32(bb+bc+be&524224))) = uint8(au)
	if uint32(base.I32_wrap_i64(au)) < uint32(bd) {
		goto e
	}
	fS = 0
	bf = *(*int32)(unsafe.Add(a, _consts[12]))
	if bf == fS {
		goto e
	}
	if uint32(d) < uint32(bf) {
		goto aj
	}
	fT = *(*int32)(unsafe.Add(a, _consts[13]))
	bg = int32(uint32(d) >> 5)
	bh = fT + bg&134217472 + bg&224
	du = *(*int64)(unsafe.Add(a, uint32(bh)))
	dv = *(*int64)(unsafe.Add(a, uint32(bh)+16))
	if du&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(dv^-1) == 0 {
		goto e
	}
aj:
	fU = *(*int32)(unsafe.Add(a, _consts[14]))
	fV = 1
	*(*uint8)(unsafe.Add(a, uint32(fU+int32(uint32(d)>>9)))) = uint8(fV)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = f
	if d != 0 {
		goto ak
	}
	v = 0
al:
	if v == 0 {
		goto y
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[31])))
	if int32(uint32(Y)>>16) != v {
		goto y
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+744))
	fY = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	bi = c + fY
	bj = Y & 65535
	bk = 3
	bl = bj << (uint(bk) % 32)
	h0 = *(*float64)(unsafe.Add(a, uint32(b)+736))
	*(*float64)(unsafe.Add(a, uint32(bi+bl+Y&65528)+8)) = h0
	*(*uint8)(unsafe.Add(a, uint32(bi+bj+bl&524224))) = uint8(av)
	if uint32(base.I32_wrap_i64(av)) < uint32(bk) {
		goto f
	}
	fZ = 0
	bm = *(*int32)(unsafe.Add(a, _consts[12]))
	if bm == fZ {
		goto f
	}
	if uint32(d) < uint32(bm) {
		goto am
	}
	f0 = *(*int32)(unsafe.Add(a, _consts[13]))
	bn = int32(uint32(d) >> 5)
	bo = f0 + bn&134217472 + bn&224
	dA = *(*int64)(unsafe.Add(a, uint32(bo)))
	dB = *(*int64)(unsafe.Add(a, uint32(bo)+16))
	if dA&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(dB^-1) == 0 {
		goto f
	}
am:
	f1 = *(*int32)(unsafe.Add(a, _consts[14]))
	f2 = 1
	*(*uint8)(unsafe.Add(a, uint32(f1+int32(uint32(d)>>9)))) = uint8(f2)
f:
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = f
	if d != 0 {
		goto an
	}
	w = 0
ao:
	if w == 0 {
		goto z
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[32])))
	if int32(uint32(Z)>>16) != w {
		goto z
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+744))
	f5 = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	bp = c + f5
	bq = Z & 65535
	br = 3
	bs = bq << (uint(br) % 32)
	h1 = *(*float64)(unsafe.Add(a, uint32(b)+736))
	*(*float64)(unsafe.Add(a, uint32(bp+bs+Z&65528)+8)) = h1
	*(*uint8)(unsafe.Add(a, uint32(bp+bq+bs&524224))) = uint8(aw)
	if uint32(base.I32_wrap_i64(aw)) < uint32(br) {
		goto g
	}
	f6 = 0
	bt = *(*int32)(unsafe.Add(a, _consts[12]))
	if bt == f6 {
		goto g
	}
	if uint32(d) < uint32(bt) {
		goto ap
	}
	f7 = *(*int32)(unsafe.Add(a, _consts[13]))
	bu = int32(uint32(d) >> 5)
	bv = f7 + bu&134217472 + bu&224
	dG = *(*int64)(unsafe.Add(a, uint32(bv)))
	dH = *(*int64)(unsafe.Add(a, uint32(bv)+16))
	if dG&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(dH^-1) == 0 {
		goto g
	}
ap:
	f8 = *(*int32)(unsafe.Add(a, _consts[14]))
	f9 = 1
	*(*uint8)(unsafe.Add(a, uint32(f8+int32(uint32(d)>>9)))) = uint8(f9)
g:
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = f
	if d != 0 {
		goto aq
	}
	x = 0
ar:
	if x == 0 {
		goto A
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[33])))
	if int32(uint32(aa)>>16) != x {
		goto A
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+744))
	gc = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	bw = c + gc
	bx = aa & 65535
	by = 3
	bz = bx << (uint(by) % 32)
	h2 = *(*float64)(unsafe.Add(a, uint32(b)+736))
	*(*float64)(unsafe.Add(a, uint32(bw+bz+aa&65528)+8)) = h2
	*(*uint8)(unsafe.Add(a, uint32(bw+bx+bz&524224))) = uint8(ax)
	if uint32(base.I32_wrap_i64(ax)) < uint32(by) {
		goto h
	}
	gd = 0
	bA = *(*int32)(unsafe.Add(a, _consts[12]))
	if bA == gd {
		goto h
	}
	if uint32(d) < uint32(bA) {
		goto as
	}
	ge = *(*int32)(unsafe.Add(a, _consts[13]))
	bB = int32(uint32(d) >> 5)
	bC = ge + bB&134217472 + bB&224
	dM = *(*int64)(unsafe.Add(a, uint32(bC)))
	dN = *(*int64)(unsafe.Add(a, uint32(bC)+16))
	if dM&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(dN^-1) == 0 {
		goto h
	}
as:
	gf = *(*int32)(unsafe.Add(a, _consts[14]))
	gg = 1
	*(*uint8)(unsafe.Add(a, uint32(gf+int32(uint32(d)>>9)))) = uint8(gg)
h:
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = 0
	bD = 0
	h3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	dS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dS == 7 {
		goto at
	}
	y = bD
au:
	if y == 0 {
		z = bD
		goto av
	}
	gi = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = gi
av:
	if z == 0 {
		goto B
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[34])))
	if int32(uint32(ab)>>16) != z {
		goto B
	}
	gj = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	bE = c + gj
	bF = ab & 65535
	bG = bF << 3
	*(*int64)(unsafe.Add(a, uint32(bE+bG+ab&65528)+8)) = 0
	gk = 1
	*(*uint8)(unsafe.Add(a, uint32(bE+bF+bG&524224))) = uint8(gk)
aw:
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = 0
	ay = 7
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ay
	bH = 0
	h4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	dX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dX == ay {
		goto ax
	}
	j = bH
ay:
	if j == 0 {
		A = bH
		goto az
	}
	gm = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	A = gm
az:
	if A == 0 {
		goto C
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[35])))
	if int32(uint32(ac)>>16) != A {
		goto C
	}
	gn = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	bI = c + gn
	bJ = ac & 65535
	bK = bJ << 3
	*(*int64)(unsafe.Add(a, uint32(bI+bK+ac&65528)+8)) = 0
	gp = 7
	*(*uint8)(unsafe.Add(a, uint32(bI+bJ+bK&524224))) = uint8(gp)
	gq = 0
	bL = *(*int32)(unsafe.Add(a, _consts[12]))
	if bL == gq {
		goto m
	}
	if uint32(j) < uint32(bL) {
		goto aA
	}
	gr = *(*int32)(unsafe.Add(a, _consts[13]))
	bM = int32(uint32(j) >> 5)
	bN = gr + bM&134217472 + bM&224
	dY = *(*int64)(unsafe.Add(a, uint32(bN)))
	dZ = *(*int64)(unsafe.Add(a, uint32(bN)+16))
	if dY&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(j)>>4)))%64))&(dZ^-1) == 0 {
		goto m
	}
aA:
	gs = *(*int32)(unsafe.Add(a, _consts[14]))
	gt = 1
	*(*uint8)(unsafe.Add(a, uint32(gs+int32(uint32(j)>>9)))) = uint8(gt)
m:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = 0
	if d != 0 {
		goto aB
	}
	B = 0
aC:
	if B == 0 {
		goto D
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[36])))
	if int32(uint32(ad)>>16) != B {
		goto D
	}
	gw = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	bO = c + gw
	bP = ad & 65535
	bQ = bP << 3
	*(*int64)(unsafe.Add(a, uint32(bO+bQ+ad&65528)+8)) = 0
	gx = 7
	*(*uint8)(unsafe.Add(a, uint32(bO+bP+bQ&524224))) = uint8(gx)
	gy = 0
	bR = *(*int32)(unsafe.Add(a, _consts[12]))
	if bR == gy {
		goto n
	}
	if uint32(d) < uint32(bR) {
		goto aD
	}
	gz = *(*int32)(unsafe.Add(a, _consts[13]))
	bS = int32(uint32(d) >> 5)
	bT = gz + bS&134217472 + bS&224
	d4 = *(*int64)(unsafe.Add(a, uint32(bT)))
	d5 = *(*int64)(unsafe.Add(a, uint32(bT)+16))
	if d4&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(d5^-1) == 0 {
		goto n
	}
aD:
	gA = *(*int32)(unsafe.Add(a, _consts[14]))
	gB = 1
	*(*uint8)(unsafe.Add(a, uint32(gA+int32(uint32(d)>>9)))) = uint8(gB)
n:
	bU = 0
	h5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ea = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ea == 7 {
		goto aE
	}
	k = bU
aF:
	if k == 0 {
		C = bU
		goto aG
	}
	gD = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	C = gD
aG:
	if C == 0 {
		goto E
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[37])))
	if int32(uint32(ae)>>16) != C {
		goto E
	}
	az = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	gE = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	bV = c + gE
	bW = ae & 65535
	bX = 3
	bY = bW << (uint(bX) % 32)
	h6 = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(bV+bY+ae&65528)+8)) = h6
	*(*uint8)(unsafe.Add(a, uint32(bV+bW+bY&524224))) = uint8(az)
	if uint32(base.I32_wrap_i64(az)) < uint32(bX) {
		goto i
	}
	gF = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[12]))
	if bZ == gF {
		goto i
	}
	if uint32(k) < uint32(bZ) {
		goto aH
	}
	gG = *(*int32)(unsafe.Add(a, _consts[13]))
	b0 = int32(uint32(k) >> 5)
	b1 = gG + b0&134217472 + b0&224
	eb = *(*int64)(unsafe.Add(a, uint32(b1)))
	ec = *(*int64)(unsafe.Add(a, uint32(b1)+16))
	if eb&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(k)>>4)))%64))&(ec^-1) == 0 {
		goto i
	}
aH:
	gH = *(*int32)(unsafe.Add(a, _consts[14]))
	gI = 1
	*(*uint8)(unsafe.Add(a, uint32(gH+int32(uint32(k)>>9)))) = uint8(gI)
i:
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = 0
	aA = 7
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aA
	b2 = 0
	h7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	eh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eh == aA {
		goto aI
	}
	l = b2
aJ:
	if l == 0 {
		D = b2
		goto aK
	}
	gK = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	D = gK
aK:
	if D == 0 {
		goto F
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+D<<2&28)+uint32(_consts[38])))
	if int32(uint32(af)>>16) != D {
		goto F
	}
	gL = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	b3 = c + gL
	b4 = af & 65535
	b5 = b4 << 3
	*(*int64)(unsafe.Add(a, uint32(b3+b5+af&65528)+8)) = 0
	gM = 7
	*(*uint8)(unsafe.Add(a, uint32(b3+b4+b5&524224))) = uint8(gM)
	gN = 0
	b6 = *(*int32)(unsafe.Add(a, _consts[12]))
	if b6 == gN {
		goto o
	}
	if uint32(l) < uint32(b6) {
		goto aL
	}
	gO = *(*int32)(unsafe.Add(a, _consts[13]))
	b7 = int32(uint32(l) >> 5)
	b8 = gO + b7&134217472 + b7&224
	ei = *(*int64)(unsafe.Add(a, uint32(b8)))
	ej = *(*int64)(unsafe.Add(a, uint32(b8)+16))
	if ei&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l)>>4)))%64))&(ej^-1) == 0 {
		goto o
	}
aL:
	gP = *(*int32)(unsafe.Add(a, _consts[14]))
	gQ = 1
	*(*uint8)(unsafe.Add(a, uint32(gP+int32(uint32(l)>>9)))) = uint8(gQ)
o:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = 0
	if d != 0 {
		goto aM
	}
	E = 0
aN:
	if E == 0 {
		goto G
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+E<<2&28)+uint32(_consts[39])))
	if int32(uint32(ag)>>16) != E {
		goto G
	}
	gT = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	b9 = c + gT
	ca = ag & 65535
	cb = ca << 3
	*(*int64)(unsafe.Add(a, uint32(b9+cb+ag&65528)+8)) = 0
	gU = 7
	*(*uint8)(unsafe.Add(a, uint32(b9+ca+cb&524224))) = uint8(gU)
	gV = 0
	cc = *(*int32)(unsafe.Add(a, _consts[12]))
	if cc == gV {
		goto p
	}
	if uint32(d) < uint32(cc) {
		goto aO
	}
	gW = *(*int32)(unsafe.Add(a, _consts[13]))
	cd = int32(uint32(d) >> 5)
	ce = gW + cd&134217472 + cd&224
	eo = *(*int64)(unsafe.Add(a, uint32(ce)))
	ep = *(*int64)(unsafe.Add(a, uint32(ce)+16))
	if eo&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(ep^-1) == 0 {
		goto p
	}
aO:
	gX = *(*int32)(unsafe.Add(a, _consts[14]))
	gY = 1
	*(*uint8)(unsafe.Add(a, uint32(gX+int32(uint32(d)>>9)))) = uint8(gY)
p:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = 0
	if d != 0 {
		goto aP
	}
	F = 0
aQ:
	if F == 0 {
		goto H
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+F<<2&28)+uint32(_consts[40])))
	if int32(uint32(ah)>>16) != F {
		goto H
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	cf = c + g1
	cg = ah & 65535
	ch = cg << 3
	*(*int64)(unsafe.Add(a, uint32(cf+ch+ah&65528)+8)) = 0
	g2 = 7
	*(*uint8)(unsafe.Add(a, uint32(cf+cg+ch&524224))) = uint8(g2)
	g3 = 0
	ci = *(*int32)(unsafe.Add(a, _consts[12]))
	if ci == g3 {
		goto q
	}
	if uint32(d) < uint32(ci) {
		goto aR
	}
	g4 = *(*int32)(unsafe.Add(a, _consts[13]))
	cj = int32(uint32(d) >> 5)
	ck = g4 + cj&134217472 + cj&224
	eu = *(*int64)(unsafe.Add(a, uint32(ck)))
	ev = *(*int64)(unsafe.Add(a, uint32(ck)+16))
	if eu&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(ev^-1) == 0 {
		goto q
	}
aR:
	g5 = *(*int32)(unsafe.Add(a, _consts[14]))
	g6 = 1
	*(*uint8)(unsafe.Add(a, uint32(g5+int32(uint32(d)>>9)))) = uint8(g6)
q:
	S = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = S
	eA = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = f
	if d != 0 {
		goto aS
	}
	G = 0
aT:
	if G == 0 {
		goto I
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+G<<2&28)+uint32(_consts[41])))
	if int32(uint32(ai)>>16) != G {
		goto I
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	cl = c + g9
	cm = ai & 65535
	cn = 3
	co = cm << (uint(cn) % 32)
	h8 = *(*float64)(unsafe.Add(a, uint32(b)+736))
	*(*float64)(unsafe.Add(a, uint32(cl+co+ai&65528)+8)) = h8
	*(*uint8)(unsafe.Add(a, uint32(cl+cm+co&524224))) = uint8(S)
	if uint32(base.I32_wrap_i64(S)) < uint32(cn) {
		goto j
	}
	ha = 0
	cp = *(*int32)(unsafe.Add(a, _consts[12]))
	if cp == ha {
		goto j
	}
	if uint32(d) < uint32(cp) {
		goto aU
	}
	hb = *(*int32)(unsafe.Add(a, _consts[13]))
	cq = int32(uint32(d) >> 5)
	cr = hb + cq&134217472 + cq&224
	eB = *(*int64)(unsafe.Add(a, uint32(cr)))
	eC = *(*int64)(unsafe.Add(a, uint32(cr)+16))
	if eB&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(eC^-1) == 0 {
		goto j
	}
aU:
	hc = *(*int32)(unsafe.Add(a, _consts[14]))
	hd = 1
	*(*uint8)(unsafe.Add(a, uint32(hc+int32(uint32(d)>>9)))) = uint8(hd)
j:
	cs = 0
	h9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	eH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eH == 7 {
		goto aV
	}
	n = cs
aW:
	if n == 0 {
		H = cs
		goto aX
	}
	hf = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	H = hf
aX:
	if H == 0 {
		goto J
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+H<<2&28)+uint32(_consts[42])))
	if int32(uint32(aj)>>16) != H {
		goto J
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	hg = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	ct = c + hg
	cu = aj & 65535
	cv = 3
	cw = cu << (uint(cv) % 32)
	ia = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(ct+cw+aj&65528)+8)) = ia
	*(*uint8)(unsafe.Add(a, uint32(ct+cu+cw&524224))) = uint8(aB)
	if uint32(base.I32_wrap_i64(aB)) < uint32(cv) {
		goto k
	}
	hh = 0
	cx = *(*int32)(unsafe.Add(a, _consts[12]))
	if cx == hh {
		goto k
	}
	if uint32(n) < uint32(cx) {
		goto aY
	}
	hi = *(*int32)(unsafe.Add(a, _consts[13]))
	cy = int32(uint32(n) >> 5)
	cz = hi + cy&134217472 + cy&224
	eI = *(*int64)(unsafe.Add(a, uint32(cz)))
	eJ = *(*int64)(unsafe.Add(a, uint32(cz)+16))
	if eI&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(n)>>4)))%64))&(eJ^-1) == 0 {
		goto k
	}
aY:
	hj = *(*int32)(unsafe.Add(a, _consts[14]))
	hk = 1
	*(*uint8)(unsafe.Add(a, uint32(hj+int32(uint32(n)>>9)))) = uint8(hk)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = 0
	cA = 0
	ib = *(*float64)(unsafe.Add(a, uint32(l2)))
	eO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eO == 7 {
		goto aZ
	}
	I = cA
a0:
	if I == 0 {
		J = cA
		goto a1
	}
	hm = int32(*(*uint16)(unsafe.Add(a, uint32(c+I)+6)))
	J = hm
a1:
	if J == 0 {
		goto K
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+J<<2&28)+uint32(_consts[43])))
	if int32(uint32(ak)>>16) != J {
		goto K
	}
	hn = *(*int32)(unsafe.Add(a, uint32(c+I)+12))
	cB = c + hn
	cC = ak & 65535
	cD = cC << 3
	*(*int64)(unsafe.Add(a, uint32(cB+cD+ak&65528)+8)) = 0
	ho = 1
	*(*uint8)(unsafe.Add(a, uint32(cB+cC+cD&524224))) = uint8(ho)
a2:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = 0
	if d != 0 {
		goto a3
	}
	K = 0
a4:
	if K == 0 {
		goto L
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+K<<2&28)+uint32(_consts[44])))
	if int32(uint32(al)>>16) != K {
		goto L
	}
	hr = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	cE = c + hr
	cF = al & 65535
	cG = cF << 3
	*(*int64)(unsafe.Add(a, uint32(cE+cG+al&65528)+8)) = 0
	hs = 1
	*(*uint8)(unsafe.Add(a, uint32(cE+cF+cG&524224))) = uint8(hs)
a5:
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = 0
	aC = 7
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aC
	cH = 0
	ic = *(*float64)(unsafe.Add(a, uint32(l2)))
	eX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eX == aC {
		goto a6
	}
	o = cH
a7:
	if o == 0 {
		L = cH
		goto a8
	}
	hu = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	L = hu
a8:
	if L == 0 {
		goto M
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+L<<2&28)+uint32(_consts[45])))
	if int32(uint32(am)>>16) != L {
		goto M
	}
	hv = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	cI = c + hv
	cJ = am & 65535
	cK = cJ << 3
	*(*int64)(unsafe.Add(a, uint32(cI+cK+am&65528)+8)) = 0
	hw = 7
	*(*uint8)(unsafe.Add(a, uint32(cI+cJ+cK&524224))) = uint8(hw)
	hx = 0
	cL = *(*int32)(unsafe.Add(a, _consts[12]))
	if cL == hx {
		goto r
	}
	if uint32(o) < uint32(cL) {
		goto a9
	}
	hy = *(*int32)(unsafe.Add(a, _consts[13]))
	cM = int32(uint32(o) >> 5)
	cN = hy + cM&134217472 + cM&224
	eY = *(*int64)(unsafe.Add(a, uint32(cN)))
	eZ = *(*int64)(unsafe.Add(a, uint32(cN)+16))
	if eY&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(o)>>4)))%64))&(eZ^-1) == 0 {
		goto r
	}
a9:
	hz = *(*int32)(unsafe.Add(a, _consts[14]))
	hA = 1
	*(*uint8)(unsafe.Add(a, uint32(hz+int32(uint32(o)>>9)))) = uint8(hA)
r:
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = 0
	cO = 0
	id = *(*float64)(unsafe.Add(a, uint32(l2)))
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if e4 == 7 {
		goto ba
	}
	N = cO
bb:
	if N == 0 {
		O = cO
		goto bc
	}
	hC = int32(*(*uint16)(unsafe.Add(a, uint32(c+N)+6)))
	O = hC
bc:
	if O == 0 {
		goto N
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+O<<2&28)+uint32(_consts[46])))
	if int32(uint32(an)>>16) != O {
		goto N
	}
	hD = *(*int32)(unsafe.Add(a, uint32(c+N)+12))
	cP = c + hD
	cQ = an & 65535
	cR = cQ << 3
	*(*int64)(unsafe.Add(a, uint32(cP+cR+an&65528)+8)) = 0
	hE = 1
	*(*uint8)(unsafe.Add(a, uint32(cP+cQ+cR&524224))) = uint8(hE)
bd:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = 0
	if d != 0 {
		goto be
	}
	P = 0
bf:
	if P == 0 {
		goto O
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+P<<2&28)+uint32(_consts[47])))
	if int32(uint32(ao)>>16) != P {
		goto O
	}
	hH = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	cS = c + hH
	cT = ao & 65535
	cU = cT << 3
	*(*int64)(unsafe.Add(a, uint32(cS+cU+ao&65528)+8)) = 0
	hI = 1
	*(*uint8)(unsafe.Add(a, uint32(cS+cT+cU&524224))) = uint8(hI)
bg:
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = 0
	aD = 7
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aD
	cV = 0
	ie = *(*float64)(unsafe.Add(a, uint32(l2)))
	fd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fd == aD {
		goto bh
	}
	p = cV
bi:
	if p == 0 {
		Q = cV
		goto bj
	}
	hK = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	Q = hK
bj:
	if Q == 0 {
		goto P
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+Q<<2&28)+uint32(_consts[48])))
	if int32(uint32(ap)>>16) != Q {
		goto P
	}
	hL = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	cW = c + hL
	cX = ap & 65535
	cY = cX << 3
	*(*int64)(unsafe.Add(a, uint32(cW+cY+ap&65528)+8)) = 0
	hM = 7
	*(*uint8)(unsafe.Add(a, uint32(cW+cX+cY&524224))) = uint8(hM)
	hN = 0
	cZ = *(*int32)(unsafe.Add(a, _consts[12]))
	if cZ == hN {
		goto s
	}
	if uint32(p) < uint32(cZ) {
		goto bk
	}
	hO = *(*int32)(unsafe.Add(a, _consts[13]))
	c0 = int32(uint32(p) >> 5)
	c1 = hO + c0&134217472 + c0&224
	fe = *(*int64)(unsafe.Add(a, uint32(c1)))
	ff = *(*int64)(unsafe.Add(a, uint32(c1)+16))
	if fe&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(p)>>4)))%64))&(ff^-1) == 0 {
		goto s
	}
bk:
	hP = *(*int32)(unsafe.Add(a, _consts[14]))
	hQ = 1
	*(*uint8)(unsafe.Add(a, uint32(hP+int32(uint32(p)>>9)))) = uint8(hQ)
s:
	hS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if hS == 0 {
		goto bl
	}
	fk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fl
bm:
	m.G0 = b + 800
	return
Q:
	Fn2501(m, 42, 67560)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	g = base.I32_trunc_sat_f64_u(hU)
	goto S
t:
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c8
	Fn1531(m, b+784, b+720, 87784, b+704, 1113272, 1)
	a = m.M
	ft = m.ExcPending
	if ft == 0 {
		goto b
	}
a:
	return
V:
	h = base.I32_trunc_sat_f64_u(hW)
	goto W
u:
	dc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = df
	Fn1531(m, b+784, b+688, 68296, b+672, 1113344, 1)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	goto c
Z:
	i = aW
	goto aa
v:
	dj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dm
	Fn1531(m, b+784, b+656, 87872, b+640, 1113416, 1)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	goto l
ad:
	d = aW
	goto ae
w:
	dq = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dt
	Fn1531(m, b+784, b+624, 68448, b+608, 1113488, 1)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	goto d
ah:
	fQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	u = fQ
	goto ai
x:
	dw = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dz
	Fn1531(m, b+784, b+592, 87856, b+576, 1113560, 1)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	goto e
ak:
	fX = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	v = fX
	goto al
y:
	dC = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dF
	Fn1531(m, b+784, b+560, 4488, b+544, 1113632, 1)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	goto f
an:
	f4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	w = f4
	goto ao
z:
	dI = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dL
	Fn1531(m, b+784, b+528, 87840, b+512, 1113704, 1)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	goto g
aq:
	gb = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	x = gb
	goto ar
A:
	dO = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dR
	Fn1531(m, b+784, b+496, 87808, b+480, 1113776, 1)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	goto h
at:
	y = base.I32_trunc_sat_f64_u(h3)
	goto au
B:
	dT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dW
	Fn1531(m, b+784, b+464, 30856, b+448, 1113848, 1)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	goto aw
ax:
	j = base.I32_trunc_sat_f64_u(h4)
	goto ay
C:
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d3
	Fn1531(m, b+784, b+432, 68440, b+416, 1113920, 1)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	goto m
aB:
	gv = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	B = gv
	goto aC
D:
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d9
	Fn1531(m, b+784, b+400, 87888, b+384, 1113992, 1)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	goto n
aE:
	k = base.I32_trunc_sat_f64_u(h5)
	goto aF
E:
	ed = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eg
	Fn1531(m, b+784, b+368, 87904, b+352, 1114064, 1)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	goto i
aI:
	l = base.I32_trunc_sat_f64_u(h7)
	goto aJ
F:
	ek = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = en
	Fn1531(m, b+784, b+336, 87976, b+320, 1114136, 1)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	goto o
aM:
	gS = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	E = gS
	goto aN
G:
	eq = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = et
	Fn1531(m, b+784, b+304, 87960, b+288, 1114208, 1)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	goto p
aP:
	g0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	F = g0
	goto aQ
H:
	ew = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ez
	Fn1531(m, b+784, b+272, 87936, b+256, 1114280, 1)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	goto q
aS:
	g8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	G = g8
	goto aT
I:
	eD = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eG
	Fn1531(m, b+784, b+240, 87920, b+224, 1114352, 1)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	goto j
aV:
	n = base.I32_trunc_sat_f64_u(h9)
	goto aW
J:
	eK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eN
	Fn1531(m, b+784, b+208, 88000, b+192, 1114424, 1)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	goto k
aZ:
	I = base.I32_trunc_sat_f64_u(ib)
	goto a0
K:
	eP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eS
	Fn1531(m, b+784, b+176, 32800, b+160, 1114496, 1)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	goto a2
a3:
	hq = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	K = hq
	goto a4
L:
	eT = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eW
	Fn1531(m, b+784, b+144, 88008, b+128, 1114568, 1)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	goto a5
a6:
	o = base.I32_trunc_sat_f64_u(ic)
	goto a7
M:
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e3
	Fn1531(m, b+784, b+112, 87792, b+96, 1114640, 1)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	goto r
ba:
	N = base.I32_trunc_sat_f64_u(id)
	goto bb
N:
	e5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e8
	Fn1531(m, b+784, b+80, 88040, b+64, 1114712, 1)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	goto bd
be:
	hG = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	P = hG
	goto bf
O:
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fc
	Fn1531(m, b+784, b+48, 88024, b+32, 1114784, 1)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	goto bg
bh:
	p = base.I32_trunc_sat_f64_u(ie)
	goto bi
P:
	fg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b))) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fj
	Fn1531(m, b+784, b+16, 87824, b, 1114856, 1)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	goto s
bl:
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aE
	*(*int64)(unsafe.Add(a, uint32(l0))) = aE
	goto bm
}
func Fn632(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, ab, ac, bl, bm, ad, o, bn, bo, K, bp, p, ae, j, af, bq int64
	var L, ag, br, bs, N, ah, bt, bu, O, bv, bw, bx, q, by, ai, aj int64
	var ak, al, bz, bA, bB, bC, r, bD, bE, bF, bG, am, an, bH, bI, bJ int64
	var bK, bL, bM, bN, ao, bO, bP, bQ, P, ap, Q, bR, bS, s, R, bT int64
	var bU, aq, bV, bW, bX, bY, bZ, t, ar, b0, b1, b2, b3, b4, as, b5 int64
	var b6, b7, b8, b9, ca, cb, S, cc, cd, ce, cf, cg, ch, ci, cj, ck int64
	var cl, at, au, cm, cn, co, cp, av, aw, cq, cr, ax, ay, cs, ct, e int64
	var az, cu, aA, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH int64
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, aB, T, cT, aC, cU int64
	var cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da int64
	var db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq int64
	var aD, dr, ds, dt, du, dv, dw, aE, dx, dy, dz, dA, dB, dC, dD, dE int64
	var dF, dG, dH, dI, dJ, dK int64
	var dL, b, d, f, dM, aF, dN, dO, dP, aG, dQ, aH, dR, aI, dS, dT int32
	var dU, dV, dW, dX, dY, dZ, d0, d1, aJ, d2, aK, aL, U, u, d3, d4 int32
	var d5, d6, v, d7, d8, w, aM, aN, aO, i, d9, ea, aP, eb, ec, ed int32
	var aQ, aR, V, x, ee, ef, eg, eh, k, ei, aS, y, aT, aU, ej, aV int32
	var aW, W, z, ek, el, em, en, A, eo, ep, B, aX, aY, aZ, l, eq int32
	var er, a0, es, et, eu, a1, a2, ev, a3, a4, X, C, ew, ex, ey, ez int32
	var D, eA, eB, E, a5, a6, a7, g, eC, a8, eD, eE, eF, eG, eH, eI int32
	var eJ, eK, eL, eM, eN, eO, F, eP, G, a9, eQ, eR, eS, ba, eT, bb int32
	var H, eU, eV, eW, eX, I, bc, eY, eZ, e0, bd, J, e1, e2, e3, e4 int32
	var e5, e6, e7, e8, e9, fa, fb, Y, Z, aa, fc int32
	var fd, be, bf, fe, ff, fg, fh, bg, fi, fj, fk, fl, fm, bh, fn, bi float64
	var bj, fo, fp, fq, fr, n, fs, ft, h, fu, fv, bk, fw, fx float64
	c = 0
	dL = m.G0
	b = dL - 1376
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = c
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	f = d + l1
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(f)+2736)))
	fd = *(*float64)(unsafe.Add(a, uint32(f)+2728))
	ac = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ab
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bl
	Fn2612(m, b+1264, b+976, 87960, 1269944)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bm
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ad
	be = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	o = ad & 4294967295
	if o == 7 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = 4607182418800017408
t:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bo
	Fn2612(m, b+1280, b+960, 89024, 1270016)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = K
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bp
	if base.B2i32(K == 0) == 0 {
		p = K
		goto e
	}
	j = 0
u:
	af = int64(*(*uint8)(unsafe.Add(a, uint32(f)+2736)))
	ff = *(*float64)(unsafe.Add(a, uint32(f)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = af
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bq
	Fn2612(m, b+1360, b+944, 87824, 1270088)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = L
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ag
	if base.I32_wrap_i64(L) == 7 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = 4607182418800017408
w:
	br = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bs
	Fn2612(m, b+1360, b+928, 87960, 1270160)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = N
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ah
	if base.I32_wrap_i64(N) == 7 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = 4607182418800017408
y:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bu
	Fn2612(m, b+1232, b+912, 89024, 1270232)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = O
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bv
	if O != 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = 0
	Q = j
f:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bS
	s = Q
g:
	if s != 0 {
		R = s
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = 4607182418800017408
A:
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(aQ<<1)+uint32(_consts[3]))))
	V = aQ * 12
	x = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[4])))
	ee = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[5])))
	if uint32(ee) <= uint32(x) {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[4]))) = x + aR
	ef = *(*int32)(unsafe.Add(a, _consts[6]))
	eg = 72
	*(*uint8)(unsafe.Add(a, uint32(ef+int32(uint32(x)>>4)))) = uint8(eg)
	k = x
C:
	ei = 0
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	y = aS + k
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = ei
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 4
	aT = k + 16
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	base.MemoryFill(m, aS+aT, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(d+k))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 72
	bh = base.F64_convert_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = bh
	aU = b + 1360
	ej = 2
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(aV<<1)+uint32(_consts[3]))))
	W = aV * 12
	z = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[4])))
	ek = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[5])))
	if uint32(ek) <= uint32(z) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[4]))) = z + aW
	el = *(*int32)(unsafe.Add(a, _consts[6]))
	em = 7
	*(*uint8)(unsafe.Add(a, uint32(el+int32(uint32(z)>>4)))) = uint8(em)
	A = z
E:
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aU))) = base.F64_convert_i32_u(A)
	eo = 0
	ep = *(*int32)(unsafe.Add(a, _consts[0]))
	B = ep + A
	*(*uint16)(unsafe.Add(a, uint32(B)+2)) = uint16(ej)
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(eo)
	*(*int64)(unsafe.Add(a, uint32(B)+4)) = 65536
	aX = A + 16
	aY = 2147483647
	if uint32(aX) < uint32(aY) {
		goto F
	}
	aZ = aY
G:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aZ
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bU
	fn = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	l = d + base.I32_trunc_sat_f64_u(fn)
	eq = 328
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(eq)
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = bh
	er = 2
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(er)
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	if a0 != 0 {
		goto H
	}
	es = Fn2581(m, 100560)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(es)
	aq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aq
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bX
	Fn1456(m, b+1360, b+672, 1065320, b+656)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
I:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bZ
h:
	bi = base.F64_convert_i32_u(l1)
	if o == 7 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = 0
	S = o
i:
	if base.I32_wrap_i64(S) == 0 {
		goto K
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cf
	Fn1531(m, b+1296, b+576, 89024, b+560, 1270520, 1)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ch
	Fn2612(m, b+1360, b+544, 73896, 1270592)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cl
	Fn2612(m, b+1360, b+528, 30856, 1270664)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = au
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = at
	Fn1683(m, b+1312, b+512, b+496)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	eL = *(*int32)(unsafe.Add(a, uint32(b)+1320))
	if eL != 0 {
		goto b
	}
	fq = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	if base.I32_trunc_sat_f64_u(fq) != 0 {
		goto b
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cp
	Fn2612(m, b+1360, b+480, 73896, 1270736)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = av
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cr
	Fn2612(m, b+1360, b+464, 30856, 1270808)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ax
	eO = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	F = Fn2481(m, eO, 72)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	G = d + F
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = F + 16
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = a9
	cs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ct
	Fn2575(m, F, a9, b+448)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = 1
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(F)
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = e
	az = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	cu = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cu
	Fn1361(m, b+1216, b+432, b+416, b+400)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	aA = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1288)))
	eS = *(*int32)(unsafe.Add(a, uint32(b)+1240))
	if eS != 1 {
		goto L
	}
	ba = base.I32_wrap_i64(aA)
	if ba == 72 {
		goto M
	}
	if ba != 0 {
		goto N
	}
	Fn2501(m, 42, 67560)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dq
	Fn2612(m, b+1360, b+192, 30856, 1270880)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aD
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dr
	if base.I32_wrap_i64(aD) != 1 {
		goto O
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dt
P:
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dw
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 1
	fw = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_add(fw, float64(1))
	if base.I32_wrap_i64(aE) == 0 {
		goto Q
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dA
	Fn1531(m, b+1360, b+160, 30856, b+144, 1270952, 1)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dC
	fb = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if fb == 0 {
		goto R
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dG
	Y = b + 128
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if Z < 6 {
		goto j
	}
	if Z&2147483519 == 67 {
		goto j
	}
	fx = *(*float64)(unsafe.Add(a, uint32(Y)))
	if base.B2i32(Z != 7)|base.B2i32(base.I32_trunc_sat_f64_u(fx) != 0) != 0 {
		aa = Y
		goto S
	}
j:
	aa = b + 112
S:
	dH = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dI
T:
	m.G0 = b + 1376
	return
U:
	Fn2501(m, 42, 67560)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn2501(m, 42, 67560)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn2501(m, 42, 67560)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn2501(m, 42, 68376)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if R != 7 {
		goto h
	}
	fm = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	if base.I32_trunc_sat_f64_u(fm) != 0 {
		goto h
	}
	goto A
e:
	ae = 7
	if p != ae {
		R = p
		goto c
	}
	fe = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	if base.I32_trunc_sat_f64_u(fe) != 0 {
		R = p
		goto c
	}
	j = ae
	goto u
s:
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 2
	aF = base.I32_trunc_sat_f64_u(be)
	if aF != 0 {
		goto W
	}
	bf = float64(0)
X:
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = bf
	if aF == 0 {
		p = ac
		goto e
	}
	goto t
W:
	bf = float64(1)
	goto X
v:
	fg = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	if base.I32_trunc_sat_f64_u(fg) != 0 {
		goto w
	}
	s = j
	goto g
x:
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 2
	fh = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	aG = base.I32_trunc_sat_f64_u(fh)
	if aG != 0 {
		goto Y
	}
	bg = float64(0)
Z:
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = bg
	if aG != 0 {
		goto y
	}
	s = j
	goto g
Y:
	bg = float64(1)
	goto Z
z:
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = 2
	fi = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	aH = base.B2i32(O != 7) | base.B2i32(base.I32_trunc_sat_f64_u(fi) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_u(aH)
	if aH != 1 {
		Q = j
		goto f
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bx
	Fn2612(m, b+1200, b+896, 73896, 1270304)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = q
	by = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = by
	if q == 0 {
		goto k
	}
	fj = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	aI = base.I32_trunc_sat_f64_u(fj)
	if q != 7 {
		goto aa
	}
	if aI == 0 {
		goto k
	}
aa:
	dS = 0
	dT = *(*int32)(unsafe.Add(a, _consts[1]))
	dU = Fn2579(m, dT+404, dS)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(dU)
	if base.I32_wrap_i64(q) != 72 {
		goto ab
	}
	dW = *(*int32)(unsafe.Add(a, uint32(d+aI)+12))
	if dW == 0 {
		goto ac
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ai
	Fn2612(m, b+1136, b+816, 68896, 1270376)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ak
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bC
	Fn1682(m, b+1360, b+800, b+784, b+768)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
l:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	fk = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	aJ = b + 1152
	d2 = 2
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(aK<<1)+uint32(_consts[3]))))
	U = aK * 12
	u = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[4])))
	d3 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[5])))
	if uint32(d3) <= uint32(u) {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[4]))) = u + aL
	d4 = *(*int32)(unsafe.Add(a, _consts[6]))
	d5 = 7
	*(*uint8)(unsafe.Add(a, uint32(d4+int32(uint32(u)>>4)))) = uint8(d5)
	v = u
ae:
	*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aJ))) = base.F64_convert_i32_u(v)
	d7 = 0
	d8 = *(*int32)(unsafe.Add(a, _consts[0]))
	w = d8 + v
	*(*uint16)(unsafe.Add(a, uint32(w)+2)) = uint16(d2)
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(d7)
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = 65536
	aM = v + 16
	aN = 2147483647
	if uint32(aM) < uint32(aN) {
		goto af
	}
	aO = aN
ag:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aO
	fl = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	i = d + base.I32_trunc_sat_f64_u(fl)
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(bN)
	d9 = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(d9)
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = fk
	ea = 2
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(ea)
	aP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	if aP != 0 {
		goto ah
	}
	eb = Fn2581(m, 100528)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(eb)
	ao = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ao
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bQ
	Fn1456(m, b+1360, b+704, 1065248, b+688)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
ai:
	P = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = P
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = P
	Q = P
	goto f
ab:
	am = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = am
	Fn2612(m, b+1104, b+880, 68896, 1476368)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bM
	Fn1682(m, b+1360, b+864, b+848, b+832)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	goto l
ac:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = r
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = r
	Fn1226(m, b+1360, b+752, b+736, b+720)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	goto l
ad:
	d6 = Fn2503(m, aL, 7)
	a = m.M
	v = d6
	goto ae
af:
	aO = aM
	goto ag
ah:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(aP)
	goto ai
B:
	eh = Fn2503(m, aR, 72)
	a = m.M
	k = eh
	goto C
D:
	en = Fn2503(m, aW, 7)
	a = m.M
	A = en
	goto E
F:
	aZ = aX
	goto G
H:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(a0)
	goto I
J:
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 2
	a1 = base.I32_trunc_sat_f64_u(be)
	if a1 != 0 {
		goto aj
	}
	bj = float64(1)
ak:
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = bj
	if a1 != 0 {
		S = o
		goto i
	}
	a2 = b + 1040
	ev = 4
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(a3<<1)+uint32(_consts[3]))))
	X = a3 * 12
	C = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[4])))
	ew = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[5])))
	if uint32(ew) <= uint32(C) {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[4]))) = C + a4
	ex = *(*int32)(unsafe.Add(a, _consts[6]))
	ey = 7
	*(*uint8)(unsafe.Add(a, uint32(ex+int32(uint32(C)>>4)))) = uint8(ey)
	D = C
am:
	*(*int64)(unsafe.Add(a, uint32(a2)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(a2))) = base.F64_convert_i32_u(D)
	eA = 0
	eB = *(*int32)(unsafe.Add(a, _consts[0]))
	E = eB + D
	*(*uint16)(unsafe.Add(a, uint32(E)+2)) = uint16(ev)
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(eA)
	*(*int64)(unsafe.Add(a, uint32(E)+4)) = 65536
	a5 = D + 16
	a6 = 2147483647
	if uint32(a5) < uint32(a6) {
		goto an
	}
	a7 = a6
ao:
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = a7
	fo = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	g = d + base.I32_trunc_sat_f64_u(fo)
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 117901063
	t = 0
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = t
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = t
	eC = 4
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(eC)
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	if a8 != 0 {
		goto ap
	}
	eD = Fn2581(m, 89040)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_u(eD)
	ar = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ar
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b2
	Fn1456(m, b+1344, b+640, 1058840, b+624)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
aq:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = bi
	as = int64(*(*uint8)(unsafe.Add(a, uint32(f)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = as
	fp = *(*float64)(unsafe.Add(a, uint32(f)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = fp
	if as == 0 {
		goto V
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b8
	Fn1531(m, b+1360, b+608, 87960, b+592, 1270448, 1)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ca
	cb = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1320)))
	S = cb
	goto i
aj:
	bj = float64(0)
	goto ak
al:
	ez = Fn2503(m, a4, 7)
	a = m.M
	D = ez
	goto am
an:
	a7 = a5
	goto ao
ap:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(a8)
	goto aq
d:
	aB = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = 0
	T = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = T
	fs = *(*float64)(unsafe.Add(a, uint32(l4)))
	cT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ft = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	bc = base.I32_wrap_i64(T)
	h = float64(0)
ar:
	aC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aC
	if cT != aC {
		goto as
	}
	if base.F64_lt(h, fs) != 0 {
		goto m
	}
	goto b
L:
	if aA == 0 {
		goto U
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cS
	Fn1126(m, b+1120, b+384, b+368, b+352)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	I = b + 1120
	goto d
N:
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cM
	Fn1126(m, b+1184, b+272, b+256, b+240)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	I = b + 1184
	goto d
M:
	fr = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	n = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	if base.F64_gt(n, float64(-1)) == 0 {
		goto n
	}
	if base.F64_lt(n, float64(4.294967296e+09)) == 0 {
		goto n
	}
	H = base.I32_trunc_sat_f64_u(n)
at:
	if 2147483646 < uint32(H) {
		goto o
	}
	if base.F64_ne(n, base.F64_convert_i32_u(H)) != 0 {
		goto o
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cw
	Fn2578(m, base.I32_trunc_sat_f64_u(fr), H, b+288)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cy
au:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cG
	I = b + 1184
	goto d
n:
	if base.F64_gt(n, float64(0)) != 0 {
		goto av
	}
	bb = 0
aw:
	H = bb
	goto at
av:
	bb = -1
	goto aw
o:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cE
	Fn1126(m, b+1168, b+336, b+320, b+304)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	goto au
m:
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = bi
	cY = int64(*(*uint8)(unsafe.Add(a, uint32(f)+3008)))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cY
	fu = *(*float64)(unsafe.Add(a, uint32(f)+3000))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = fu
	if bc == 72 {
		goto ax
	}
	if bc != 0 {
		goto ay
	}
	Fn2501(m, 42, 67560)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
as:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cX
	eY = Fn2606(m, b+224, b+208)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	if eY != -1 {
		goto b
	}
	goto m
p:
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = do
	fv = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	bk = base.F64_add(fv, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = bk
	h = bk
	goto ar
ay:
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b))) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = di
	Fn1126(m, b+1360, b+32, b+16, b)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dk
	goto p
ax:
	if base.F64_gt(h, float64(-1)) == 0 {
		goto q
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto q
	}
	J = base.I32_trunc_sat_f64_u(h)
az:
	if 2147483646 < uint32(J) {
		goto r
	}
	if base.F64_ne(h, base.F64_convert_i32_u(J)) != 0 {
		goto r
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c0
	Fn2578(m, base.I32_trunc_sat_f64_u(ft), J, b+48)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c2
aA:
	db = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dc
	goto p
q:
	if base.F64_gt(h, float64(0)) != 0 {
		goto aB
	}
	bd = 0
aC:
	J = bd
	goto az
aB:
	bd = -1
	goto aC
r:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c8
	Fn1126(m, b+1360, b+96, b+80, b+64)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = da
	goto aA
O:
	du = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dv
	Fn989(m, b+1360, b+176)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	goto P
Q:
	Fn2501(m, 42, 67560)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dK
	goto T
}
func Fn998(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, a2, a3, cY, a4, a5, cZ, c0, c1, c2, v, c3, c4, w, a6, a7 int64
	var c5, c6, c7, a8, x, a9, c8, c9, da, db, ba, y, bb, dc, dd, bc int64
	var de, df, dg, bd, dh, di, dj, dk, ap, be, ac, bf, U, bg, bh, bi int64
	var z, bj, bk, dl, dm, dn, bl, do, dp, bm, bn, ad, bo, V, bp, bq int64
	var br, A, bs, bt, dq, dr, ds, bu, dt, du, bv, bw, dv, dw, dx, dy int64
	var dz, dA, dB, dC, dD, dE, B, dF, dG, dH, dI, dJ, dK, bx, dL, dM int64
	var by, C, bz, bA, bB, bC, bD, bE, D, bF, bG, bH, bI, bJ, bK, dN int64
	var dO, bL, aq, E, bM, dP, dQ, dR, dS, dT, bN, dU, dV, bO, bP, dW int64
	var dX, dY, dZ, d0, d1, d2, d3, bQ, d4 int64
	var d5, b, bR, bS, ar, ae, d6, d7, d8, d9, c, ea, bT, af, bU, eb int32
	var ec, as, bV, r, f, at, au, j, g, bW, ed, ee, bX, ef, eg, eh int32
	var ei, bY, ej, ek, el, e, bZ, av, em, en, eo, ep, eq, er, b0, b1 int32
	var i, es, et, eu, b2, ev, b3, b4, ew, b5, b6, b7, b8, b9, ca, cb int32
	var d, ex, ey, k, cc, aw, ez, eA, eB, eC, eD, eE, eF, l, cd, ax int32
	var eG, eH, eI, eJ, eK, ag, ce, ah, eL, eM, L, s, ay, eN, eO, eP int32
	var cf, eQ, F, n, cg, az, eR, eS, eT, eU, o, ch, aA, eV, eW, eX int32
	var eY, N, aB, ci, cj, ck, cl, G, cm, cn, co, eZ, cp, W, H, cq int32
	var O, e0, e1, e2, cr, e3, cs, ct, cu, cv, ai, cw, e4, e5, aj, cx int32
	var aC, e6, cy, cz, P, ak, aD, aE, aF, cA, cB, e7, e8, aG, cC, e9 int32
	var fa int32
	var fb, fc, h, cD, cE, fd, Q, cF, fe, al, cG, aH, cH, aI, I, cI float64
	var aJ, cJ, aK, J, ff, fg, cK, cL, cM, t, X, cN, R, fh, fi, aL float64
	var fj, fk, aM, aN, Y, aO, aP, u, Z, cO, cP, S, p, cQ, aQ, cR float64
	var cS, aR, K, aS, aa, am, an, ab, cT, aT, T, aU, cU, ao, aV, cV float64
	var cW, aW, aX, aY, aZ, cX, a0, a1 float64
	_, _ = ek, ep
	q = 0
	d5 = m.G0
	b = d5 - 1056
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = q
	bR = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(bR<<1)+uint32(_consts[3]))))
	ar = bR * 12
	ae = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[4])))
	d6 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[5])))
	if uint32(d6) <= uint32(ae) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[4]))) = ae + bS
	d7 = *(*int32)(unsafe.Add(a, _consts[6]))
	d8 = 72
	*(*uint8)(unsafe.Add(a, uint32(d7+int32(uint32(ae)>>4)))) = uint8(d8)
	c = ae
H:
	ea = 0
	bT = *(*int32)(unsafe.Add(a, _consts[0]))
	af = bT + c
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = ea
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = 4
	bU = c + 16
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = bU
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	base.MemoryFill(m, bT+bU, int32(0), int32(32))
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = a2
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(c)
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = a3
	cY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cY
	a4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = a4
	a5 = a3 & 4294967295
	if a5 == a4 {
		as = 0
		goto I
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c0
	Fn1512(m, b+992, b+640)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c2
	Fn2582(m, b+624)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	fb = *(*float64)(unsafe.Add(a, uint32(b)+992))
	as = base.I32_trunc_sat_f64_u(fb)
I:
	bV = 0
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	f = r + c
	at = r + as
	fc = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	au = r + base.I32_trunc_sat_f64_u(fc)
	h = float64(0)
	j = bV
	g = bV
n:
	if a5 != 72 {
		goto J
	}
	bW = *(*int32)(unsafe.Add(a, uint32(au)))
	if bW <= g {
		goto o
	}
	if uint32(bW) <= uint32(g) {
		goto p
	}
	ed = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if uint32(ed) <= uint32(g) {
		goto p
	}
	ee = *(*int32)(unsafe.Add(a, uint32(au)+4))
	v = *(*int64)(unsafe.Add(a, uint32(r+ee+g<<3)))
	if v == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(v) {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = v
q:
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dO
	N = g + 1
r:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bL
	aq = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aq
	if base.I32_wrap_i64(aq) != 1 {
		goto L
	}
	aB = 4
	p = *(*float64)(unsafe.Add(a, uint32(b)+976))
	if base.F64_ne(p, p) != 0 {
		G = aB
		goto c
	}
	if base.F64_ne(p, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto M
	}
	if j == 3 {
		G = aB
		goto c
	}
	ci = 4
	if j == ci {
		goto N
	}
	cj = 2
O:
	G = cj
c:
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 2
	cQ = float64(0)
	if base.F64_eq(p, cQ) != 0 {
		goto P
	}
	aQ = cQ
Q:
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = aQ
	if base.F64_ne(p, float64(0)) != 0 {
		K = aQ
		goto R
	}
	cR = float64(1)
	cS = float64(0)
	if base.F64_lt(base.F64_div(cR, p), cS) != 0 {
		goto S
	}
	aR = cS
T:
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = aR
	K = aR
R:
	if base.F64_gt(K, float64(-2.147483649e+09)) == 0 {
		goto y
	}
	if base.F64_lt(K, float64(2.147483648e+09)) == 0 {
		goto y
	}
	co = base.I32_trunc_sat_f64_s(K)
U:
	if co|base.B2i32(1 < G) != 0 {
		j = G
		g = N
		goto n
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if eZ != 0 {
		goto V
	}
	P = 0
	a0 = h
	a1 = p
W:
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = ak + c
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if uint32(aE) <= uint32(P) {
		aG = ak
		goto z
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if uint32(aF) <= uint32(P) {
		aG = ak
		goto z
	}
	if uint32(aE) < uint32(aF) {
		goto X
	}
	cA = aF
Y:
	cB = (cA - P) << 3
	if cB == 0 {
		goto Z
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	base.MemoryFill(m, ak+e7+P<<3, int32(0), cB)
Z:
	e8 = *(*int32)(unsafe.Add(a, _consts[0]))
	aG = e8
z:
	*(*int32)(unsafe.Add(a, uint32(aG+c))) = P
	cC = 1
	if base.F64_eq(a1, float64(0)) != 0 {
		h = a0
		j = cC
		g = N
		goto n
	}
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = a1
	bQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bQ
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b))) = d4
	Fn2586(m, b+1040, c, b)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	h = a0
	j = cC
	g = N
	goto n
G:
	d9 = Fn2503(m, bS, 72)
	a = m.M
	c = d9
	goto H
a:
	return
L:
	Fn2501(m, 42, 30224)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bK
	goto q
o:
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if c7 != 0 {
		goto aa
	}
	if as == 0 {
		goto ab
	}
aa:
	ek = 0
	el = m.G0
	e = el - 16
	m.G0 = e
	bZ = *(*int32)(unsafe.Add(a, _consts[0]))
	fd = *(*float64)(unsafe.Add(a, _consts[55]))
	av = bZ + base.I32_trunc_sat_f64_u(fd)
	em = *(*int32)(unsafe.Add(a, uint32(av)))
	if uint32(em) < 5 {
		goto ac
	}
	en = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if 4 < uint32(en) {
		goto ad
	}
ac:
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = a8
	*(*int64)(unsafe.Add(a, uint32(e))) = a8
g:
	ep = 0
	c8 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, _consts[56])) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, _consts[55])) = c9
	m.G0 = e + 16
	da = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = db
	Fn983(m, b+1040, b+576)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
ab:
	switch j {
	case 0:
		goto ae
	default:
	case 2:
		goto af
	case 3:
		goto ag
	case 4:
		goto ah
	}
	er = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = base.F64_add(base.F64_convert_i32_u(er), float64(-1))
	if base.F64_gt(Q, float64(-2.147483649e+09)) == 0 {
		goto A
	}
	if base.F64_lt(Q, float64(2.147483648e+09)) == 0 {
		goto A
	}
	i = base.I32_trunc_sat_f64_s(Q)
ai:
	cF = float64(0)
	if base.F64_eq(h, cF) != 0 {
		L = i
		Y = cF
		goto h
	}
	if i < 0 {
		al = float64(0)
		goto aj
	}
	if i == 2147483647 {
		goto ak
	}
	es = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(es) <= uint32(i) {
		goto al
	}
	et = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(i) < uint32(et) {
		goto am
	}
al:
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ba
i:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dd
an:
	fe = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	al = fe
aj:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = h
	cG = float64(0)
	b3 = base.F64_gt(h, cG)
	if b3 != 0 {
		goto ao
	}
	aH = cG
ap:
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = aH
	if b3 == 0 {
		I = aH
		goto aq
	}
	cH = float64(0)
	if base.F64_gt(al, cH) != 0 {
		goto ar
	}
	aI = cH
as:
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = aI
	I = aI
aq:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 2
	cI = float64(0)
	b4 = base.F64_lt(h, cI)
	if b4 != 0 {
		goto at
	}
	aJ = cI
au:
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = aJ
	if b4 == 0 {
		J = aJ
		goto av
	}
	cJ = float64(0)
	if base.F64_lt(al, cJ) != 0 {
		goto aw
	}
	aK = cJ
ax:
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = aK
	J = aK
av:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if bd != 1 {
		goto ay
	}
	ff = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	cK = ff
az:
	if base.F64_gt(I, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(I, float64(2.147483648e+09)) == 0 {
		goto B
	}
	b7 = base.I32_trunc_sat_f64_s(I)
aA:
	if base.F64_gt(J, float64(-2.147483649e+09)) == 0 {
		goto C
	}
	if base.F64_lt(J, float64(2.147483648e+09)) == 0 {
		goto C
	}
	ca = base.I32_trunc_sat_f64_s(J)
aB:
	if b7|base.F64_gt(base.F64_abs(cK), float64(1))|ca == 0 {
		goto aC
	}
	if base.F64_gt(h, float64(0)) == 0 {
		goto aD
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9218868437227405312
b:
	m.G0 = b + 1056
	return
J:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c4
	Fn1088(m, b+944, b+608)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	eg = *(*int32)(unsafe.Add(a, uint32(at)))
	if uint32(eg) < 3 {
		goto s
	}
	eh = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if uint32(eh) <= 2 {
		goto s
	}
	ei = *(*int32)(unsafe.Add(a, uint32(at)+4))
	w = *(*int64)(unsafe.Add(a, uint32(r+ei)+16))
	if w == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(w) {
		goto aE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = w
t:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if 1 < uint64(a7+-1) {
		goto aF
	}
	cD = *(*float64)(unsafe.Add(a, uint32(b)+912))
	cE = float64(0)
	if base.F64_gt(cD, cE)|base.F64_lt(cD, cE) != 1 {
		N = g
		goto r
	}
	goto o
K:
	if v&4398046511104 != 0 {
		bX = b + 1040
		*(*int64)(unsafe.Add(a, uint32(bX)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bX))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto q
s:
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = a6
	goto t
aE:
	if w&4398046511104 != 0 {
		bY = b + 912
		*(*int64)(unsafe.Add(a, uint32(bY)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bY))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto t
aF:
	if a7 == 0 {
		N = g
		goto r
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c6
	ej = Fn2487(m, b+592)
	a = m.M
	if ej == 0 {
		N = g
		goto r
	}
	goto o
ad:
	eo = *(*int32)(unsafe.Add(a, uint32(av)+4))
	x = *(*int64)(unsafe.Add(a, uint32(bZ+eo)+32))
	if x == 0 {
		a9 = 0
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = a9
		*(*int64)(unsafe.Add(a, uint32(e))) = a9
		goto g
	}
	if !(18444492273895866367 < uint64(x)) {
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(e))) = x
		goto g
	}
	if x&4398046511104 != 0 {
		Fn2482(m, e, x)
		a = m.M
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto g
ah:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto b
ag:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4503599627370496
	goto b
af:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9218868437227405312
	goto b
ae:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = int64(-9223372036854775807 - 1)
	goto b
A:
	if base.F64_lt(Q, float64(0)) != 0 {
		goto aG
	}
	b0 = 2147483647
aH:
	if base.F64_ne(Q, Q) != 0 {
		goto aI
	}
	b1 = b0
aJ:
	i = b1
	goto ai
aG:
	b0 = -2147483648
	goto aH
aI:
	b1 = 0
	goto aJ
h:
	if 0 <= L {
		goto aK
	}
	S = Y
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = S
	goto b
ak:
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(i)
	bc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bc
	de = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bc
	dg = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dg
	Fn1121(m, b+1008, b+560, b+544)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	goto an
am:
	eu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	y = *(*int64)(unsafe.Add(a, uint32(r+eu+i<<3)))
	if y == 0 {
		bb = 0
		*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bb
		*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bb
		goto i
	}
	if !(18444492273895866367 < uint64(y)) {
		*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+1040)) = y
		goto i
	}
	if y&4398046511104 != 0 {
		b2 = b + 1040
		*(*int64)(unsafe.Add(a, uint32(b2)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(b2))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto i
ao:
	aH = float64(1)
	goto ap
ar:
	aI = float64(1)
	goto as
at:
	aJ = float64(1)
	goto au
aw:
	aK = float64(1)
	goto ax
ay:
	if base.I32_wrap_i64(bd) != 1 {
		goto aL
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = di
aM:
	fg = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	cK = fg
	goto az
aL:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dk
	Fn989(m, b+1040, b+528)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	goto aM
B:
	if base.F64_lt(I, float64(0)) != 0 {
		goto aN
	}
	b5 = 2147483647
aO:
	if base.F64_ne(I, I) != 0 {
		goto aP
	}
	b6 = b5
aQ:
	b7 = b6
	goto aA
aN:
	b5 = -2147483648
	goto aO
aP:
	b6 = 0
	goto aQ
C:
	if base.F64_lt(J, float64(0)) != 0 {
		goto aR
	}
	b8 = 2147483647
aS:
	if base.F64_ne(J, J) != 0 {
		goto aT
	}
	b9 = b8
aU:
	ca = b9
	goto aB
aR:
	b8 = -2147483648
	goto aS
aT:
	b9 = 0
	goto aU
aC:
	cb = -2147483648
	if i == cb {
		goto aV
	}
	d = i + -1
aW:
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ap
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = h
	cL = base.F64_mul(h, float64(8.98846567431158e+307))
	cM = base.F64_mul(al, float64(0.5))
	t = base.F64_add(cL, cM)
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = t
	X = base.F64_add(t, t)
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = X
	cN = base.F64_sub(cM, base.F64_sub(t, cL))
	R = base.F64_add(cN, cN)
	if base.F64_ne(base.F64_abs(X), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto aX
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = t
	if base.F64_gt(t, float64(0)) == 0 {
		goto aY
	}
	be = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = be
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ac
	bf = 4652209618980700160
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ac
	Fn1404(m, b+1040, b+224, b+208)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	fh = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	if base.F64_ne(t, fh) != 0 {
		goto j
	}
	U = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = U
	bg = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = U
	bh = 4651743426050523136
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = R
	Fn1404(m, b+1040, b+192, b+176)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	fi = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	if base.F64_ne(R, base.F64_neg(fi)) != 0 {
		goto j
	}
	if d < 0 {
		goto j
	}
	aL = base.F64_convert_i32_u(d)
	if base.F64_ne(aL, aL) != 0 {
		goto aZ
	}
	k = b + 976
	cc = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = cc + c
	ez = *(*int32)(unsafe.Add(a, uint32(aw)))
	if uint32(ez) <= uint32(d) {
		goto a0
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if uint32(d) < uint32(eA) {
		goto a1
	}
a0:
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = bi
	*(*int64)(unsafe.Add(a, uint32(k))) = bi
e:
	bl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bl
	do = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dp
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bl
	eD = Fn2605(m, b+128, b+112)
	a = m.M
	if eD != -1 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9218868437227405311
	goto b
aD:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4503599627370496
	goto b
aV:
	d = cb
	goto aW
aX:
	if base.F64_ne(R, float64(0)) != 0 {
		goto a2
	}
	L = d
	Y = X
	goto h
aY:
	bn = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bn
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ad
	bo = 4652209618980700160
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ad
	Fn1404(m, b+1040, b+352, b+336)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	fj = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	if base.F64_ne(t, base.F64_neg(fj)) != 0 {
		goto k
	}
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = V
	bp = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = V
	bq = 4651743426050523136
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = R
	Fn1404(m, b+1040, b+320, b+304)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	fk = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	if base.F64_ne(R, fk) != 0 {
		goto k
	}
	if d < 0 {
		goto k
	}
	aM = base.F64_convert_i32_u(d)
	if base.F64_ne(aM, aM) != 0 {
		goto a3
	}
	l = b + 976
	cd = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = cd + c
	eG = *(*int32)(unsafe.Add(a, uint32(ax)))
	if uint32(eG) <= uint32(d) {
		goto a4
	}
	eH = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if uint32(d) < uint32(eH) {
		goto a5
	}
a4:
	br = 0
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = br
	*(*int64)(unsafe.Add(a, uint32(l))) = br
f:
	bu = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bu
	dt = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = du
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bu
	eK = Fn2605(m, b+256, b+240)
	a = m.M
	if eK != 1 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4503599627370497
	goto b
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9218868437227405312
	goto b
aZ:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = aL
	bk = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bk
	dn = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dn
	Fn1121(m, b+976, b+160, b+144)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	goto e
a1:
	eB = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	z = *(*int64)(unsafe.Add(a, uint32(cc+eB+d<<3)))
	if z == 0 {
		bj = 0
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = bj
		*(*int64)(unsafe.Add(a, uint32(k))) = bj
		goto e
	}
	if !(18444492273895866367 < uint64(z)) {
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(k))) = z
		goto e
	}
	if z&4398046511104 != 0 {
		Fn2482(m, k, z)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto e
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4503599627370496
	goto b
a3:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = aM
	bt = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bt
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bt
	ds = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ds
	Fn1121(m, b+976, b+288, b+272)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	goto f
a5:
	eI = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	A = *(*int64)(unsafe.Add(a, uint32(cd+eI+d<<3)))
	if A == 0 {
		bs = 0
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = bs
		*(*int64)(unsafe.Add(a, uint32(l))) = bs
		goto f
	}
	if !(18444492273895866367 < uint64(A)) {
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l))) = A
		goto f
	}
	if A&4398046511104 != 0 {
		Fn2482(m, l, A)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = int64(uint64(A)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	goto f
a2:
	bw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bw
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = R
	ag = d + 1
	aN = base.F64_convert_i32_s(ag)
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = aN
	if -2 < d {
		ah = ag
		goto a6
	}
	if base.F64_gt(aN, float64(0)) != 0 {
		goto a7
	}
	ce = 0
a8:
	ah = ce
a6:
	if 2147483646 < uint32(ah) {
		goto D
	}
	if base.F64_ne(aN, base.F64_convert_i32_u(ah)) != 0 {
		goto D
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dw
	Fn2578(m, c, ah, b+464)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dy
	L = ag
	Y = X
	goto h
a7:
	ce = -1
	goto a8
D:
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dE
	Fn1126(m, b+976, b+512, b+496, b+480)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	L = ag
	Y = X
	goto h
aK:
	s = L
	ay = r + L<<3
	aO = Y
a9:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(s)
	if 2147483646 < uint32(s) {
		goto ba
	}
	eN = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(eN) <= uint32(s) {
		goto u
	}
	eO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(eO) <= uint32(s) {
		goto u
	}
	eP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	B = *(*int64)(unsafe.Add(a, uint32(ay+eP)))
	if B == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(B) {
		goto bb
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = B
v:
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dM
bc:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 1
	aP = *(*float64)(unsafe.Add(a, uint32(b)+992))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = aP
	F = s + -1
	u = base.F64_add(aO, aP)
	Z = base.F64_sub(aP, base.F64_sub(u, aO))
	if s == 0 {
		goto bd
	}
	if base.F64_eq(Z, float64(0)) != 0 {
		s = F
		ay = ay + -8
		aO = u
		goto a9
	}
bd:
	if s+0 < 1 {
		S = u
		goto d
	}
	if base.F64_lt(Z, float64(0)) == 0 {
		goto be
	}
	n = b + 1040
	cg = *(*int32)(unsafe.Add(a, _consts[0]))
	az = cg + c
	eR = *(*int32)(unsafe.Add(a, uint32(az)))
	if uint32(eR) <= uint32(F) {
		goto bf
	}
	eS = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if uint32(F) < uint32(eS) {
		goto bg
	}
bf:
	by = 0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = by
	*(*int64)(unsafe.Add(a, uint32(n))) = by
l:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bB
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bC
	bD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bA
	eU = Fn2605(m, b+416, b+400)
	a = m.M
	if eU == -1 {
		goto bh
	}
be:
	if base.F64_gt(Z, float64(0)) == 0 {
		S = u
		goto d
	}
	o = b + 1040
	ch = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = ch + c
	eV = *(*int32)(unsafe.Add(a, uint32(aA)))
	if uint32(eV) <= uint32(F) {
		goto bi
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if uint32(F) < uint32(eW) {
		goto bj
	}
bi:
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bE
	*(*int64)(unsafe.Add(a, uint32(o))) = bE
m:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bH
	bI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bI
	bJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bG
	eY = Fn2605(m, b+384, b+368)
	a = m.M
	if eY != 1 {
		S = u
		goto d
	}
bh:
	cO = base.F64_add(Z, Z)
	cP = base.F64_add(u, cO)
	if base.F64_ne(cO, base.F64_sub(cP, u)) != 0 {
		S = u
		goto d
	}
	S = cP
	goto d
u:
	bx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bx
	goto v
ba:
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dI
	Fn1121(m, b+1040, b+448, b+432)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dK
	goto bc
bb:
	if B&4398046511104 != 0 {
		cf = b + 1040
		*(*int64)(unsafe.Add(a, uint32(cf)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cf))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(B)), float64(2.251799813685248e+15))
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = int64(uint64(B)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(base.I32_wrap_i64(B))
	goto v
bg:
	eT = *(*int32)(unsafe.Add(a, uint32(az)+4))
	C = *(*int64)(unsafe.Add(a, uint32(cg+eT+F<<3)))
	if C == 0 {
		bz = 0
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = bz
		*(*int64)(unsafe.Add(a, uint32(n))) = bz
		goto l
	}
	if !(18444492273895866367 < uint64(C)) {
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(n))) = C
		goto l
	}
	if C&4398046511104 != 0 {
		Fn2482(m, n, C)
		a = m.M
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = int64(uint64(C)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto l
bj:
	eX = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	D = *(*int64)(unsafe.Add(a, uint32(ch+eX+F<<3)))
	if D == 0 {
		bF = 0
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = bF
		*(*int64)(unsafe.Add(a, uint32(o))) = bF
		goto m
	}
	if !(18444492273895866367 < uint64(D)) {
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(o))) = D
		goto m
	}
	if D&4398046511104 != 0 {
		Fn2482(m, o, D)
		a = m.M
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto m
M:
	if base.F64_eq(p, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto bk
	}
	G = j
	goto c
N:
	cj = ci
	goto O
bk:
	if j == 2 {
		G = aB
		goto c
	}
	ck = 4
	if j == ck {
		goto bl
	}
	cl = 3
bm:
	G = cl
	goto c
bl:
	cl = ck
	goto bm
P:
	aQ = float64(1)
	goto Q
S:
	aR = cR
	goto T
y:
	if base.F64_lt(K, float64(0)) != 0 {
		goto bn
	}
	cm = 2147483647
bo:
	if base.F64_ne(K, K) != 0 {
		goto bp
	}
	cn = cm
bq:
	co = cn
	goto U
bn:
	cm = -2147483648
	goto bo
bp:
	cn = 0
	goto bq
V:
	cp = 0
	W = cp
	aS = h
	H = cp
	aa = p
	am = float64(0)
br:
	if -1 < W {
		O = W
		goto bs
	}
	if base.F64_gt(am, float64(0)) != 0 {
		goto bt
	}
	cq = 0
bu:
	O = cq
bs:
	if 2147483646 < uint32(O) {
		goto E
	}
	if base.F64_ne(am, base.F64_convert_i32_u(O)) != 0 {
		goto E
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(e0) <= uint32(O) {
		goto w
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(e1) <= uint32(O) {
		goto w
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	E = *(*int64)(unsafe.Add(a, uint32(r+e2+O<<3)))
	if E == 0 {
		goto w
	}
	if 18444492273895866367 < uint64(E) {
		goto bv
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = E
x:
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dV
bw:
	bO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bO
	an = *(*float64)(unsafe.Add(a, uint32(b)+944))
	ab = base.F64_add(aa, an)
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = ab
	cT = base.F64_abs(aa)
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = cT
	cs = base.F64_lt(cT, base.F64_abs(an))
	if cs != 0 {
		goto bx
	}
	aT = aa
by:
	if cs != 0 {
		goto bz
	}
	T = an
bA:
	if base.F64_eq(base.F64_abs(ab), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto bB
	}
	aW = aS
	aX = ab
	aY = base.F64_sub(T, base.F64_sub(ab, aT))
bC:
	if base.F64_eq(aY, float64(0)) != 0 {
		aj = H
		goto bD
	}
	bP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bP
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = aY
	aZ = base.F64_convert_i32_s(H)
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = aZ
	cu = H + 1
	if -1 < H {
		ai = H
		goto bE
	}
	if base.F64_gt(aZ, float64(0)) != 0 {
		goto bF
	}
	cv = 0
bG:
	ai = cv
bE:
	if cu < H {
		goto bH
	}
	cw = cu
bI:
	if 2147483646 < uint32(ai) {
		goto F
	}
	if base.F64_ne(aZ, base.F64_convert_i32_u(ai)) != 0 {
		goto F
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dX
	Fn2578(m, c, ai, b+16)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
bJ:
	aj = cw
bD:
	cx = W + 1
	if cx < W {
		goto bK
	}
	aC = cx
bL:
	cX = base.F64_convert_i32_s(aC)
	e6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if base.F64_lt(cX, base.F64_convert_i32_u(e6)) != 0 {
		W = aC
		aS = aW
		H = aj
		aa = aX
		am = cX
		goto br
	}
	cy = 0
	if cy < aj {
		goto bM
	}
	cz = cy
bN:
	P = cz
	a0 = aW
	a1 = aX
	goto W
bt:
	cq = -1
	goto bu
w:
	bN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bN
	goto x
E:
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = am
	bM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bM
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bM
	dR = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dR
	Fn1121(m, b+1040, b+96, b+80)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dT
	goto bw
bv:
	if E&4398046511104 != 0 {
		cr = b + 1040
		*(*int64)(unsafe.Add(a, uint32(cr)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cr))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(E)), float64(2.251799813685248e+15))
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto x
bx:
	aT = an
	goto by
bz:
	T = aa
	goto bA
bB:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 1
	if base.F64_lt(ab, float64(0)) != 0 {
		goto bO
	}
	aU = float64(1)
bP:
	cU = base.F64_mul(aU, float64(-8.98846567431158e+307))
	ao = base.F64_add(cU, base.F64_add(cU, aT))
	ct = base.F64_lt(base.F64_abs(ao), base.F64_abs(T))
	if ct != 0 {
		goto bQ
	}
	aV = T
bR:
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = aV
	cV = base.F64_add(T, ao)
	if ct != 0 {
		goto bS
	}
	cW = ao
bT:
	aW = base.F64_add(aS, aU)
	aX = cV
	aY = base.F64_sub(aV, base.F64_sub(cV, cW))
	goto bC
bO:
	aU = float64(-1)
	goto bP
bQ:
	aV = ao
	goto bR
bS:
	cW = T
	goto bT
bF:
	cv = -1
	goto bG
bH:
	cw = 2147483647
	goto bI
F:
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d3
	Fn1126(m, b+1040, b+64, b+48, b+32)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	goto bJ
bK:
	aC = 2147483647
	goto bL
bM:
	cz = aj
	goto bN
X:
	cA = aE
	goto Y
}
func Fn1005(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, z, au, dy, dz, dA, dB, dC, dD, dE, dF, l, bj, R, av, dG int64
	var dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, aw, dR, ax, A, dS, dT int64
	var dU, dV, ay, n, bk, dW, dX, dY, dZ, g, o, bl, d0, d1, d2, bm int64
	var d3, d4, bn, d5, d6, d7, d8, bo, d9, ea, bp, eb, ec, bq, ed, ee int64
	var ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, az, es, aA int64
	var et, c, br, bs, aB, S, eu, ev, ew, ex, T, ey, bt, U, bu, ez int32
	var eA, aC, eB, eC, eD, i, eE, V, eF, W, bv, bw, bx, eG, X, by int32
	var bz, B, eH, eI, bA, bB, aD, bC, r, aE, bD, bE, bF, bG, aF, bH int32
	var C, aG, bI, bJ, bK, bL, Y, aH, D, bM, bN, bO, aI, aJ, bP, bQ int32
	var bR, bS, bT, aK, Z, bU, bV, eJ, bW, aa, aL, eK, bX, aM, bY, bZ int32
	var E, b0, b1, aN, eL, eM, b2, b3, aO, eN, eO, eP, b4, eQ, eR, ab int32
	var b, F, e, ac, j, ad, ae, eS, b5, eT, b6, G, eU, af, b7, H int32
	var p, b8, s, eV, eW, eX, b9, eY, eZ, ca, cb, t, e0, e1, e2, cc int32
	var e3, cd, ce, e4, ag, cf, ah, aP, cg, u, aQ, ch, ci, cj, ck, aR int32
	var cl, I, aS, cm, cn, co, cp, ai, aT, J, cq, cr, cs, aU, aV, ct int32
	var cu, cv, cw, cx, aW, aj, cy, cz, e5, cA, ak, aX, e6, cB, aY, cC int32
	var cD, K, cE, cF, k, cG, al, aZ, a0, v, cH, cI, cJ, cK, am, cL int32
	var e7, e8, cM, cN, L, a1, e9, cO, fa, cP, a2, a3, an, cQ, cR, cS int32
	var ao, a4, ap, fb, cT, N, cU, cV, fc, cW, cX, fd, cY, a5, fe, ff int32
	var cZ, a6, c0, c1, O, c2, fg, fh, a7, a8, a9, fi, c3, fj, w, fk int32
	var c4, fl, fm, aq, c5, fn, fo, c6, c7, c8, c9, da, ar, fp, ba, bb int32
	var fq, db, dc, fr, dd, de, fs, df, dg, ft, dh, di, dj, fu, fv, fw int32
	var dk, dl, bc, fx, bd, d, be, bf, dm, dn, do, dp, bg, fy, fz, fA int32
	var dq, fB, fC, x, P, Q, fD int32
	var dr, fE, fF, fG, fH, fI, fJ, ds, dt, fK, fL, as, bh, fM, f, at float64
	var du, dv, bi, q, y, dw, fN, fO, dx float64
	_, _ = eL, fu
	h = 0
	et = m.G0
	c = et - 624
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+568)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+560)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+552)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+544)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+512)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+520)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+536)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+528)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+488)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+480)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+472)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+464)) = h
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if z == h {
		goto E
	}
	dr = *(*float64)(unsafe.Add(a, uint32(l1)))
	if z != 7 {
		goto o
	}
	if base.I32_trunc_sat_f64_u(dr) != 0 {
		goto o
	}
E:
	br = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(br<<1)+uint32(_consts[3]))))
	aB = br * 12
	S = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[4])))
	eu = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[5])))
	if uint32(eu) <= uint32(S) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[4]))) = S + bs
	ev = *(*int32)(unsafe.Add(a, _consts[6]))
	ew = 72
	*(*uint8)(unsafe.Add(a, uint32(ev+int32(uint32(S)>>4)))) = uint8(ew)
	T = S
G:
	ey = 0
	bt = *(*int32)(unsafe.Add(a, _consts[0]))
	U = bt + T
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = ey
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = 4
	bu = T + 16
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
	base.MemoryFill(m, bt+bu, int32(0), int32(32))
	x = l0
	P = c
	Q = T
f:
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_convert_i32_u(Q)
	m.G0 = P + 624
	return
p:
	Fn2501(m, 42, 5760)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if au == 0 {
		goto p
	}
	if au != 7 {
		goto H
	}
	fE = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(fE) == 0 {
		goto p
	}
H:
	if base.I32_wrap_i64(au) != 33 {
		goto I
	}
	dy = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+400)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = dz
	Fn1006(m, c+608, c+400, 0)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
J:
	fF = *(*float64)(unsafe.Add(a, uint32(c)+608))
	dC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+392)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+384)) = dD
	aC = base.I32_trunc_sat_f64_u(fF)
	eB = Fn1158(m, c+384)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	if eB == 0 {
		x = l0
		P = c
		Q = aC
		goto f
	}
	eD = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	eE = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	V = Fn2481(m, eE, 7)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	W = i + V
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(W))) = 281474976841728
	bv = V + 16
	bw = 2147483647
	if uint32(bv) < uint32(bw) {
		goto K
	}
	bx = bw
L:
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bx
	*(*int64)(unsafe.Add(a, uint32(c)+568)) = 7
	*(*float64)(unsafe.Add(a, uint32(c)+560)) = base.F64_convert_i32_u(V)
	dE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+368)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+376)) = dF
	Fn1146(m, c+608, c+368, 1)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	fG = *(*float64)(unsafe.Add(a, uint32(c)+608))
	X = i + base.I32_trunc_sat_f64_u(fG)
	by = *(*int32)(unsafe.Add(a, uint32(X)))
	if by < 1 {
		goto M
	}
	bz = by
	B = eD
N:
	if uint32(bz) <= uint32(B) {
		goto g
	}
	eH = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if uint32(eH) <= uint32(B) {
		goto g
	}
	eI = *(*int32)(unsafe.Add(a, uint32(X)+4))
	l = *(*int64)(unsafe.Add(a, uint32(i+eI+B<<3)))
	if l == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(l) {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(c)+616)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+608)) = l
h:
	R = *(*int64)(unsafe.Add(a, uint32(c)+616))
	*(*int64)(unsafe.Add(a, uint32(c)+536)) = R
	av = *(*int64)(unsafe.Add(a, uint32(c)+608))
	*(*int64)(unsafe.Add(a, uint32(c)+528)) = av
	*(*int64)(unsafe.Add(a, uint32(c)+544)) = av
	*(*int64)(unsafe.Add(a, uint32(c)+552)) = R
	*(*int64)(unsafe.Add(a, uint32(c)+512)) = av
	*(*int64)(unsafe.Add(a, uint32(c)+520)) = R
	bB = base.I32_wrap_i64(R)
	if bB == 5 {
		aN = 0
		goto q
	}
	fH = *(*float64)(unsafe.Add(a, uint32(c)+512))
	aD = base.I32_trunc_sat_f64_u(fH)
	bC = 2147483647
	if uint32(aD) < uint32(bC) {
		goto P
	}
	r = bC
Q:
	aE = *(*int32)(unsafe.Add(a, uint32(i+aD)))
	if bB != 67 {
		goto R
	}
	bD = 1
	bE = aE << (uint(bD) % 32)
	if bD <= bE {
		goto S
	}
	E = 374761393
i:
	b0 = (int32(uint32(E)>>15) ^ E) * -2048144777
	b1 = (int32(uint32(b0)>>13) ^ b0) * -1028477379
	aN = int32(uint32(b1)>>16) ^ b1
q:
	dG = *(*int64)(unsafe.Add(a, uint32(c)+568))
	*(*int64)(unsafe.Add(a, uint32(c)+360)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(c)+560))
	*(*int64)(unsafe.Add(a, uint32(c)+352)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(c)+528))
	*(*int64)(unsafe.Add(a, uint32(c)+336)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(c)+536))
	*(*int64)(unsafe.Add(a, uint32(c)+344)) = dJ
	eL = Fn1514(m, c+352, c+336, aN, 14)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	b2 = B + 1
	b3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if b2 < b3 {
		bz = b3
		B = b2
		goto N
	}
M:
	*(*int64)(unsafe.Add(a, uint32(c)+584)) = z
	*(*float64)(unsafe.Add(a, uint32(c)+576)) = dr
	*(*int64)(unsafe.Add(a, uint32(c)+616)) = z
	dK = *(*int64)(unsafe.Add(a, uint32(c)+576))
	*(*int64)(unsafe.Add(a, uint32(c)+608)) = dK
	aO = base.I32_wrap_i64(z)
	if aO == 7 {
		goto r
	}
	if aO != 33 {
		goto T
	}
	dL = *(*int64)(unsafe.Add(a, uint32(c)+584))
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(c)+576))
	*(*int64)(unsafe.Add(a, uint32(c)+320)) = dM
	Fn1131(m, c+592, c+320)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(a, uint32(c)+600))
	fI = *(*float64)(unsafe.Add(a, uint32(c)+592))
	ds = fI
	aw = dN
U:
	if base.I32_wrap_i64(aw) == 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(c)+616)) = aw
	*(*float64)(unsafe.Add(a, uint32(c)+608)) = ds
V:
	dR = *(*int64)(unsafe.Add(a, uint32(c)+608))
	*(*int64)(unsafe.Add(a, uint32(c)+496)) = dR
	ax = *(*int64)(unsafe.Add(a, uint32(c)+616))
	*(*int64)(unsafe.Add(a, uint32(c)+504)) = ax
	if ax == 0 {
		x = l0
		P = c
		Q = aC
		goto f
	}
	ab = l0
	b = c
	A = ax
	F = aC
	e = i
	ac = V
	j = W
	ad = i + 17
	ae = i + 4
W:
	dt = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if A != 7 {
		goto X
	}
	if base.I32_trunc_sat_f64_u(dt) == 0 {
		x = ab
		P = b
		Q = F
		goto f
	}
X:
	dS = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dT
	Fn1146(m, b+608, b+288, 1)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 72
	fK = *(*float64)(unsafe.Add(a, uint32(b)+608))
	b5 = base.I32_trunc_sat_f64_u(fK)
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(b5)
	dU = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dV
	Fn1146(m, b+608, b+272, 5)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 72
	fL = *(*float64)(unsafe.Add(a, uint32(b)+608))
	b6 = base.I32_trunc_sat_f64_u(fL)
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(b6)
	G = e + b5
	eU = *(*int32)(unsafe.Add(a, uint32(G)))
	if eU == 0 {
		bd = ab
		d = b
		be = F
		bf = e
		dm = ac
		dn = j
		do = ad
		dp = ae
		goto Y
	}
	af = e + b6
	b7 = 0
	as = float64(0)
	H = b7
	p = b7
Z:
	if -1 < H {
		s = H
		goto aa
	}
	if base.F64_gt(as, float64(0)) != 0 {
		goto ab
	}
	b8 = 0
ac:
	s = b8
aa:
	if 2147483646 < uint32(s) {
		goto t
	}
	if base.F64_ne(as, base.F64_convert_i32_u(s)) != 0 {
		goto t
	}
	bh = float64(0)
	ay = 0
	eV = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(eV) <= uint32(s) {
		f = bh
		g = ay
		goto c
	}
	eW = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if uint32(eW) <= uint32(s) {
		f = bh
		g = ay
		goto c
	}
	eX = *(*int32)(unsafe.Add(a, uint32(G)+4))
	n = *(*int64)(unsafe.Add(a, uint32(e+eX+s<<3)))
	if n == 0 {
		f = bh
		g = ay
		goto c
	}
	if 18444492273895866367 < uint64(n) {
		goto ad
	}
	f = base.F64_reinterpret_i64(n)
	g = 1
c:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = f
	at = base.F64_convert_i32_s(p)
	eZ = *(*int32)(unsafe.Add(a, uint32(af)))
	ca = base.F64_lt(at, base.F64_convert_i32_u(eZ))
	if ca != 0 {
		goto ae
	}
	if ca != 0 {
		goto af
	}
	du = float64(0)
ag:
	bi = du
ah:
	cf = p + 1
	ah = base.I32_wrap_i64(g)
	if ah == 5 {
		k = 0
		goto u
	}
	aP = base.I32_trunc_sat_f64_u(f)
	cg = 2147483647
	if uint32(aP) < uint32(cg) {
		goto ai
	}
	u = cg
aj:
	aQ = *(*int32)(unsafe.Add(a, uint32(e+aP)))
	if ah != 67 {
		goto ak
	}
	ch = 1
	ci = aQ << (uint(ch) % 32)
	if ch <= ci {
		goto al
	}
	K = 374761393
j:
	cE = (int32(uint32(K)>>15) ^ K) * -2048144777
	cF = (int32(uint32(cE)>>13) ^ cE) * -1028477379
	k = int32(uint32(cF)>>16) ^ cF
u:
	if cf < p {
		goto am
	}
	cG = cf
an:
	if ac == 0 {
		goto b
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(j)+6)))
	if al != 0 {
		goto ao
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	a0 = aZ * 20
	v = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cH = a0 + v
	if ah != 5 {
		goto ap
	}
	if a0 < 1 {
		goto b
	}
	cI = base.I32_trunc_sat_f64_u(f)
	cJ = 2147483647
	if uint32(cI) < uint32(cJ) {
		goto aq
	}
	cK = cJ
ar:
	am = v
as:
	cL = e + am
	e7 = *(*int32)(unsafe.Add(a, uint32(cL+4)))
	if e7 != cK {
		goto at
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(cL+18))))
	if e8&255 == 5 {
		w = am
		goto d
	}
at:
	cM = am + 20
	if cM < cH {
		am = cM
		goto as
	}
b:
	ef = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ei
	fu = Fn1514(m, b+64, b+48, k, 14)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	if base.F64_eq(bi, float64(0)) != 0 {
		goto e
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ek
	Fn2586(m, b+608, F, b+32)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
e:
	if base.F64_ne(bi, float64(0)) != 0 {
		goto au
	}
	dk = p
av:
	dl = H + 1
	if dl < H {
		goto aw
	}
	bc = dl
ax:
	dw = base.F64_convert_i32_s(bc)
	fx = *(*int32)(unsafe.Add(a, uint32(G)))
	if base.F64_lt(dw, base.F64_convert_i32_u(fx)) != 0 {
		as = dw
		H = bc
		p = dk
		goto Z
	}
	bd = ab
	d = b
	be = F
	bf = e
	dm = ac
	dn = j
	do = ad
	dp = ae
Y:
	*(*int64)(unsafe.Add(a, uint32(d)+584)) = A
	*(*float64)(unsafe.Add(a, uint32(d)+576)) = dt
	*(*int64)(unsafe.Add(a, uint32(d)+616)) = A
	el = *(*int64)(unsafe.Add(a, uint32(d)+576))
	*(*int64)(unsafe.Add(a, uint32(d)+608)) = el
	bg = base.I32_wrap_i64(A)
	if bg == 7 {
		goto k
	}
	if bg != 33 {
		goto ay
	}
	em = *(*int64)(unsafe.Add(a, uint32(d)+584))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = em
	en = *(*int64)(unsafe.Add(a, uint32(d)+576))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = en
	Fn1131(m, d+592, d+16)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	eo = *(*int64)(unsafe.Add(a, uint32(d)+600))
	fN = *(*float64)(unsafe.Add(a, uint32(d)+592))
	dx = fN
	az = eo
az:
	if base.I32_wrap_i64(az) == 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(d)+616)) = az
	*(*float64)(unsafe.Add(a, uint32(d)+608)) = dx
aA:
	es = *(*int64)(unsafe.Add(a, uint32(d)+608))
	*(*int64)(unsafe.Add(a, uint32(d)+496)) = es
	aA = *(*int64)(unsafe.Add(a, uint32(d)+616))
	*(*int64)(unsafe.Add(a, uint32(d)+504)) = aA
	if aA != 0 {
		ab = bd
		b = d
		A = aA
		F = be
		e = bf
		ac = dm
		j = dn
		ad = do
		ae = dp
		goto W
	}
	x = bd
	P = d
	Q = be
	goto f
F:
	ex = Fn2503(m, bs, 72)
	a = m.M
	T = ex
	goto G
I:
	dA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+416)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+424)) = dB
	Fn1146(m, c+608, c+416, 5)
	a = m.M
	eA = m.ExcPending
	if eA == 0 {
		goto J
	}
a:
	return
K:
	bx = bv
	goto L
g:
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(c)+616)) = bj
	*(*int64)(unsafe.Add(a, uint32(c)+608)) = bj
	goto h
O:
	if l&4398046511104 != 0 {
		bA = c + 608
		*(*int64)(unsafe.Add(a, uint32(bA)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bA))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(c)+616)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+608)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto h
P:
	r = aD
	goto Q
R:
	aK = r + aE
	if aE < 4 {
		aa = r
		aL = 374761393
		goto aB
	}
	Z = r
	bU = 374761393
aC:
	bV = Z + 4
	eJ = *(*int32)(unsafe.Add(a, uint32(i+4+Z)))
	bW = base.I32_rotl(eJ*-1028477379+bU, int32(17)) * 668265263
	if Z+8 <= aK {
		Z = bV
		bU = bW
		goto aC
	}
	aa = bV
	aL = bW
aB:
	if aK == aa {
		aM = aL
		goto aD
	}
	eK = *(*int32)(unsafe.Add(a, uint32(i+aa)+4))
	bX = -1
	aM = base.I32_rotl(eK&int32(int64(bX<<(uint((aK-aa)<<3)%32))^int64(bX))*-1028477379+aL, int32(17)) * 668265263
aD:
	bY = (int32(uint32(aM)>>15) ^ aM) * -2048144777
	bZ = (int32(uint32(bY)>>13) ^ bY) * -1028477379
	aN = int32(uint32(bZ)>>16) ^ bZ
	goto q
S:
	bF = r + bE
	bG = 0
	aF = bG
	bH = bG
	C = r + 2
	aG = 374761393
aE:
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(i+C+2))))
	bJ = int32(int64(bI&255<<(uint(aF)%32)) | int64(bH))
	bK = aF + 8
	if bK != 32 {
		Y = bK
		aH = bJ
		D = aG
		goto aF
	}
	bL = 0
	Y = bL
	aH = bL
	D = base.I32_rotl(bJ*-1028477379+aG, int32(17)) * 668265263
aF:
	bM = int32(uint32(bI) >> 8)
	if bM == 0 {
		aI = Y
		aJ = aH
		goto aG
	}
	bN = int32(int64(bM<<(uint(Y)%32)) | int64(aH))
	bO = Y + 8
	if bO == 32 {
		goto aH
	}
	aI = bO
	aJ = bN
aG:
	if bF <= C {
		goto aI
	}
	bR = aI
	bS = aJ
	bT = D
aJ:
	aF = bR
	bH = bS
	C = C + 2
	aG = bT
	goto aE
aI:
	if aI == 0 {
		E = D
		goto i
	}
	E = base.I32_rotl(aJ*-1028477379+D, int32(17)) * 668265263
	goto i
aH:
	bP = base.I32_rotl(bN*-1028477379+D, int32(17)) * 668265263
	bQ = 0
	if C < bF {
		bR = bQ
		bS = bQ
		bT = bP
		goto aJ
	}
	E = bP
	goto i
s:
	Fn1412(m, c+608, aO)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	goto V
r:
	fJ = *(*float64)(unsafe.Add(a, uint32(c)+608))
	b4 = i + base.I32_trunc_sat_f64_u(fJ)
	dQ = int64(*(*uint8)(unsafe.Add(a, uint32(b4)+5)))
	eQ = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	ds = base.F64_convert_i32_s(eQ)
	aw = dQ
	goto U
T:
	dO = *(*int64)(unsafe.Add(a, uint32(c)+584))
	*(*int64)(unsafe.Add(a, uint32(c)+312)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(c)+576))
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = dP
	Fn1129(m, c+608, c+304)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	eP = *(*int32)(unsafe.Add(a, uint32(c)+616))
	if eP != 7 {
		goto s
	}
	goto r
ab:
	b8 = -1
	goto ac
w:
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+616))
	fM = *(*float64)(unsafe.Add(a, uint32(b)+608))
	f = fM
	g = dZ
	goto c
t:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = as
	bk = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bk
	dW = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bk
	dY = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dY
	Fn1121(m, b+608, b+256, b+240)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	goto w
ad:
	if n&4398046511104 != 0 {
		b9 = b + 608
		*(*int64)(unsafe.Add(a, uint32(b9)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(b9))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto w
	}
	f = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	g = int64(uint64(n)>>43) & 255
	goto c
ae:
	if -1 < p {
		t = p
		goto aK
	}
	if base.F64_gt(at, float64(0)) != 0 {
		goto aL
	}
	cb = 0
aM:
	t = cb
aK:
	if 2147483646 < uint32(t) {
		goto x
	}
	if base.F64_ne(at, base.F64_convert_i32_u(t)) != 0 {
		goto x
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(af)))
	if uint32(e0) <= uint32(t) {
		goto l
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if uint32(e1) <= uint32(t) {
		goto l
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	o = *(*int64)(unsafe.Add(a, uint32(e+e2+t<<3)))
	if o == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(o) {
		goto aN
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = o
m:
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d4
aO:
	dv = *(*float64)(unsafe.Add(a, uint32(b)+544))
	bn = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if bn != 1 {
		goto aP
	}
	ag = base.B2i32(g == 1) & base.F64_eq(dv, f)
n:
	bi = base.F64_convert_i32_s(ag)
	goto ah
af:
	du = float64(1)
	goto ag
aL:
	cb = -1
	goto aM
l:
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bm
	goto m
x:
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = at
	bl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bl
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bl
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d2
	Fn1121(m, b+544, b+224, b+208)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	goto aO
aN:
	if o&4398046511104 != 0 {
		cc = b + 608
		*(*int64)(unsafe.Add(a, uint32(cc)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cc))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto m
aP:
	cd = base.I32_wrap_i64(g)
	ce = base.I32_wrap_i64(bn)
	if ce&-129 != 67 {
		goto aQ
	}
	if cd&-129 == 67 {
		d5 = *(*int64)(unsafe.Add(a, uint32(b)+552))
		*(*int64)(unsafe.Add(a, uint32(b)+200)) = d5
		d6 = *(*int64)(unsafe.Add(a, uint32(b)+544))
		*(*int64)(unsafe.Add(a, uint32(b)+192)) = d6
		d7 = *(*int64)(unsafe.Add(a, uint32(b)+512))
		*(*int64)(unsafe.Add(a, uint32(b)+176)) = d7
		d8 = *(*int64)(unsafe.Add(a, uint32(b)+520))
		*(*int64)(unsafe.Add(a, uint32(b)+184)) = d8
		e4 = Fn2594(m, b+192, b+176)
		a = m.M
		ag = e4
		goto n
	}
aQ:
	if ce != cd {
		ag = 0
		goto n
	}
	ag = base.B2i32(base.I32_trunc_sat_f64_u(dv) == base.I32_trunc_sat_f64_u(f))
	goto n
ai:
	u = aP
	goto aj
ak:
	aW = aQ + u
	if aQ < 4 {
		ak = u
		aX = 374761393
		goto aR
	}
	aj = u
	cy = 374761393
aS:
	cz = aj + 4
	e5 = *(*int32)(unsafe.Add(a, uint32(ae+aj)))
	cA = base.I32_rotl(e5*-1028477379+cy, int32(17)) * 668265263
	if aj+8 <= aW {
		aj = cz
		cy = cA
		goto aS
	}
	ak = cz
	aX = cA
aR:
	if aW == ak {
		aY = aX
		goto aT
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(e+ak)+4))
	cB = -1
	aY = base.I32_rotl(e6&int32(int64(cB<<(uint((aW-ak)<<3)%32))^int64(cB))*-1028477379+aX, int32(17)) * 668265263
aT:
	cC = (int32(uint32(aY)>>15) ^ aY) * -2048144777
	cD = (int32(uint32(cC)>>13) ^ cC) * -1028477379
	k = int32(uint32(cD)>>16) ^ cD
	goto u
al:
	cj = ci + u
	ck = 0
	aR = ck
	cl = ck
	I = u + 2
	aS = 374761393
aU:
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(e+I+2))))
	cn = int32(int64(cm&255<<(uint(aR)%32)) | int64(cl))
	co = aR + 8
	if co != 32 {
		ai = co
		aT = cn
		J = aS
		goto aV
	}
	cp = 0
	ai = cp
	aT = cp
	J = base.I32_rotl(cn*-1028477379+aS, int32(17)) * 668265263
aV:
	cq = int32(uint32(cm) >> 8)
	if cq == 0 {
		aU = ai
		aV = aT
		goto aW
	}
	cr = int32(int64(cq<<(uint(ai)%32)) | int64(aT))
	cs = ai + 8
	if cs == 32 {
		goto aX
	}
	aU = cs
	aV = cr
aW:
	if cj <= I {
		goto aY
	}
	cv = aU
	cw = aV
	cx = J
aZ:
	aR = cv
	cl = cw
	I = I + 2
	aS = cx
	goto aU
aY:
	if aU == 0 {
		K = J
		goto j
	}
	K = base.I32_rotl(aV*-1028477379+J, int32(17)) * 668265263
	goto j
aX:
	ct = base.I32_rotl(cr*-1028477379+J, int32(17)) * 668265263
	cu = 0
	if I < cj {
		cv = cu
		cw = cu
		cx = ct
		goto aZ
	}
	K = ct
	goto j
am:
	cG = 2147483647
	goto an
y:
	if dj != 0 {
		goto e
	}
	goto b
z:
	if base.F64_lt(y, float64(0)) != 0 {
		goto a0
	}
	dh = 2147483647
a1:
	if base.F64_ne(y, y) != 0 {
		goto a2
	}
	di = dh
a3:
	dj = di
	goto y
ao:
	if ah != 5 {
		goto a4
	}
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if c4 == 0 {
		goto b
	}
	fl = *(*int32)(unsafe.Add(a, _consts[57]))
	fm = *(*int32)(unsafe.Add(a, uint32(e+fl+al*24)+8))
	aq = ad + fm
	c5 = c4
a5:
	fn = *(*int32)(unsafe.Add(a, uint32(aq+-5)))
	if fn != base.I32_trunc_sat_f64_u(f) {
		goto a6
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if fo&255 == 5 {
		goto e
	}
a6:
	c6 = c5 + -1
	if c6 == 0 {
		goto b
	}
	aq = aq + 12
	c5 = c6
	goto a5
d:
	if w == 0 {
		goto b
	}
	fk = *(*int32)(unsafe.Add(a, uint32(j)+12))
	y = base.F64_add(base.F64_div(base.F64_convert_i32_s(w-fk), float64(20)), float64(1))
	if base.F64_gt(y, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(y, float64(2.147483648e+09)) == 0 {
		goto z
	}
	dj = base.I32_trunc_sat_f64_s(y)
	goto y
ap:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if cN&8 != 0 {
		goto a7
	}
	if a0 < 1 {
		goto b
	}
	L = v
a8:
	a1 = e + L
	e9 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if e9 != k {
		goto a9
	}
	cO = *(*int32)(unsafe.Add(a, uint32(a1+4)))
	if cO == base.I32_trunc_sat_f64_u(f) {
		w = L
		goto d
	}
	bo = int64(*(*uint8)(unsafe.Add(a, uint32(a1+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_s(cO)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bo
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ea
	fa = Fn2594(m, b+96, b+80)
	a = m.M
	if fa != 0 {
		w = L
		goto d
	}
a9:
	cP = L + 20
	if cP < cH {
		L = cP
		goto a8
	}
	goto b
aq:
	cK = cI
	goto ar
a7:
	if cN&32 == 0 {
		goto ba
	}
	a2 = e + v
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+19)))
	an = a3 & 31
	cQ = int32(1) << (uint(a3) % 32)
	if cQ < 16 {
		ao = 0
		goto A
	}
	if 15 < uint32(an) {
		goto bb
	}
	q = base.F64_convert_i32_u(int32(5) << (uint(an) % 32))
bc:
	if base.F64_gt(q, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(q, float64(2.147483648e+09)) == 0 {
		goto B
	}
	ao = base.I32_trunc_sat_f64_s(q)
A:
	a4 = int32(int64(a2) + int64(int32(20)<<(uint(a3)%32)))
	if ao == 0 {
		goto bd
	}
	base.MemoryFill(m, a4, int32(0), ao)
bd:
	if aZ < 1 {
		goto be
	}
	ap = 0
bf:
	fb = *(*int32)(unsafe.Add(a, uint32(a2+ap*20)))
	cT = fb
bg:
	N = cT & int32(int64(int32(2)<<(uint(an)%32))+int64(int32(-1)))
	if cQ < 32769 {
		goto bh
	}
	cU = 2
	cV = a4 + int32(uint32(N)>>(uint(cU)%32))*20 + N<<(uint(cU)%32)&12
	fc = *(*int32)(unsafe.Add(a, uint32(cV)))
	if fc != 0 {
		goto C
	}
	cW = ap + 1
	*(*int32)(unsafe.Add(a, uint32(cV))) = cW
	a5 = cW
bi:
	if a5 != aZ {
		ap = a5
		goto bf
	}
be:
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	ff = fe & 223
	*(*uint8)(unsafe.Add(a, uint32(j)+4)) = uint8(ff)
ba:
	cZ = e + v
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+19)))
	c0 = int32(int64(cZ) + int64(int32(20)<<(uint(a6)%32)))
	c1 = k
bj:
	O = c1 & int32(int64(int32(2)<<(uint(a6)%32))+int64(int32(-1)))
	if int32(1)<<(uint(a6)%32) < 32769 {
		goto bk
	}
	c2 = 2
	fg = *(*int32)(unsafe.Add(a, uint32(c0+int32(uint32(O)>>(uint(c2)%32))*20+O<<(uint(c2)%32)&12)))
	a7 = fg
bl:
	if a7 == 0 {
		goto b
	}
	a8 = v + -20 + a7*20
	a9 = e + a8
	fi = *(*int32)(unsafe.Add(a, uint32(a9)))
	if fi != k {
		goto bm
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if c3 == base.I32_trunc_sat_f64_u(f) {
		w = a8
		goto d
	}
	bp = int64(*(*uint8)(unsafe.Add(a, uint32(a9)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_s(c3)
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bp
	eb = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ec
	fj = Fn2594(m, b+128, b+112)
	a = m.M
	if fj != 0 {
		w = a8
		goto d
	}
bm:
	c1 = O + 1
	goto bj
B:
	if base.F64_lt(q, float64(0)) != 0 {
		goto bn
	}
	cR = 2147483647
bo:
	if base.F64_ne(q, q) != 0 {
		goto bp
	}
	cS = cR
bq:
	ao = cS
	goto A
bb:
	q = base.F64_convert_i32_s(int32(10) << (uint(an) % 32))
	goto bc
bn:
	cR = -2147483648
	goto bo
bp:
	cS = 0
	goto bq
br:
	cY = ap + 1
	*(*uint16)(unsafe.Add(a, uint32(cX))) = uint16(cY)
	a5 = cY
	goto bi
C:
	cT = N + 1
	goto bg
bh:
	cX = a4 + N>>3*20 + N<<1&14
	fd = int32(*(*uint16)(unsafe.Add(a, uint32(cX))))
	if fd == 0 {
		goto br
	}
	goto C
bk:
	fh = int32(*(*uint16)(unsafe.Add(a, uint32(c0+O>>3*20+O<<1&14))))
	a7 = fh
	goto bl
a4:
	if al == 1 {
		goto b
	}
	c7 = *(*int32)(unsafe.Add(a, _consts[57]))
	c8 = al * 24
	c9 = c7 + c8
	da = e + c9
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(da)+6)))
	if 11 < uint32(ar) {
		goto bs
	}
	if ar == 0 {
		goto b
	}
	fp = *(*int32)(unsafe.Add(a, uint32(da)+8))
	ba = e + fp + 8
	bb = 0
bt:
	fq = *(*int32)(unsafe.Add(a, uint32(ba)))
	if fq == k {
		goto bu
	}
	db = bb + 1
	if ar != db {
		ba = ba + 12
		bb = db
		goto bt
	}
	goto b
D:
	fs = *(*int32)(unsafe.Add(a, uint32(e+de+c8)+8))
	df = e + fs + dd*12
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	if dg == base.I32_trunc_sat_f64_u(f) {
		goto e
	}
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(df+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_s(dg)
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bq
	ed = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ee
	ft = Fn2594(m, b+160, b+144)
	a = m.M
	if ft == 0 {
		goto b
	}
	goto e
bu:
	dd = bb + 1
	de = c7
	goto D
bs:
	dc = Fn1585(m, c9, ar, k)
	a = m.M
	if dc == 0 {
		goto b
	}
	fr = *(*int32)(unsafe.Add(a, _consts[57]))
	dd = dc
	de = fr
	goto D
a0:
	dh = -2147483648
	goto a1
a2:
	di = 0
	goto a3
au:
	dk = cG
	goto av
aw:
	bc = 2147483647
	goto ax
v:
	Fn1412(m, d+608, bg)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	goto aA
k:
	fO = *(*float64)(unsafe.Add(a, uint32(d)+608))
	dq = bf + base.I32_trunc_sat_f64_u(fO)
	er = int64(*(*uint8)(unsafe.Add(a, uint32(dq)+5)))
	fB = *(*int32)(unsafe.Add(a, uint32(dq)+8))
	dx = base.F64_convert_i32_s(fB)
	az = er
	goto az
ay:
	ep = *(*int64)(unsafe.Add(a, uint32(d)+584))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(d)+576))
	*(*int64)(unsafe.Add(a, uint32(d))) = eq
	Fn1129(m, d+608, d)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	fA = *(*int32)(unsafe.Add(a, uint32(d)+616))
	if fA != 7 {
		goto v
	}
	goto k
	goto k
}
func Fn1019(m *base.Module) int32 {
	a := m.M
	var aE, aF, b, R, c, aG, aH, aI, e, d, S, aJ, i, aK, k, aL int32
	var aM, T, U, y, aN, V, l, aO, aP, aQ, W, aR, aS, aT, X, aU int32
	var j, n, z, A, B, Y, Z, aV, aW, C, f, o, D, E, F, aa int32
	var ab, aX, aY, G, aZ, H, ac, ad, p, a0, a1, a2, ae, a3, q, af int32
	var a4, ag, a5, a6, ah, a7, a8, ai, r, I, a9, ba, bb, s, aj, bc int32
	var J, bd, ak, be, bf, al, am, K, bg, an, t, bh, bi, bj, ao, bk int32
	var ap, u, bl, bm, bn, aq, bo, bp, ar, g, v, L, N, O, as, at int32
	var bq, br, P, au, av, Q int32
	var aw, ax, bs, ay, az, aA, bt, aB, bu, bv, bw, bx, by int64
	var bz, bA, aC, bB, w, bC, bD, bE, aD, h, bF, bG, bH, bI, x float64
	_, _, _, _, _, _, _, _ = aE, aK, aQ, a2, a4, bd, bj, bn
	aE = 0
	aF = m.G0
	b = aF - 192
	m.G0 = b
	R = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = R + 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 72
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aw
	bz = *(*float64)(unsafe.Add(a, _consts[59]))
	c = base.I32_trunc_sat_f64_u(bz)
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(c)
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_s(R)
	ax = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ax
	bs = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bs
	Fn2586(m, b+176, c, b+80)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	ay = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ay
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ay
	Fn2586(m, b+176, c, b+64)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = 0
	e = Fn1018(m, 9, aI)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	S = *(*int32)(unsafe.Add(a, _consts[60]))
	aJ = *(*int32)(unsafe.Add(a, _consts[61]))
	if aJ <= S {
		goto c
	}
	i = S
n:
	aK = 0
	bA = *(*float64)(unsafe.Add(a, _consts[62]))
	k = d + base.I32_trunc_sat_f64_u(bA)
	aC = *(*float64)(unsafe.Add(a, _consts[63]))
	if base.F64_eq(aC, float64(0)) != 0 {
		goto o
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(k+i<<1)+4)))
	T = aL
p:
	U = T & 65535
	if U == 41 {
		goto d
	}
	if U == 124 {
		goto d
	}
	y = Fn1210(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bB = *(*float64)(unsafe.Add(a, _consts[64]))
	V = base.I32_trunc_sat_f64_u(bB)
	l = d + e*24 + V
	aO = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if aO != -1 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = y
r:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = y
	aQ = 0
	W = *(*int32)(unsafe.Add(a, _consts[60]))
	aR = *(*int32)(unsafe.Add(a, _consts[61]))
	if W < aR {
		i = W
		goto n
	}
c:
	aU = *(*int32)(unsafe.Add(a, uint32(d+c)))
	w = base.F64_add(base.F64_convert_i32_u(aU), float64(-2))
	if base.F64_gt(w, float64(-1)) == 0 {
		goto e
	}
	if base.F64_lt(w, float64(4.294967296e+09)) == 0 {
		goto e
	}
	j = base.I32_trunc_sat_f64_u(w)
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	z = n + c
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(A) <= uint32(j) {
		C = n
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(B) <= uint32(j) {
		C = n
		goto f
	}
	if uint32(A) < uint32(B) {
		goto s
	}
	Y = B
t:
	Z = (Y - j) << 3
	if Z == 0 {
		goto u
	}
	aV = *(*int32)(unsafe.Add(a, uint32(z)+4))
	base.MemoryFill(m, n+aV+j<<3, int32(0), Z)
u:
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	C = aW
f:
	*(*int32)(unsafe.Add(a, uint32(C+c))) = j
	Q = e
g:
	m.G0 = b + 192
	return Q
a:
	return 0
v:
	aZ = 0
	H = Fn1018(m, 8, aZ)
	a = m.M
	ac = d + H*24
	bC = *(*float64)(unsafe.Add(a, _consts[64]))
	ad = base.I32_trunc_sat_f64_u(bC)
	p = ac + ad
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if a0 != -1 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = e
x:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = e
	a2 = 0
	ae = *(*int32)(unsafe.Add(a, _consts[60]))
	a3 = *(*int32)(unsafe.Add(a, _consts[61]))
	if a3 <= ae {
		goto h
	}
	q = ae
	af = 0
y:
	a4 = 0
	bD = *(*float64)(unsafe.Add(a, _consts[62]))
	ag = d + base.I32_trunc_sat_f64_u(bD)
	bE = *(*float64)(unsafe.Add(a, _consts[63]))
	if base.F64_eq(bE, float64(0)) != 0 {
		goto z
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(ag+q<<1)+4)))
	ah = a5
A:
	if ah != 124 {
		goto h
	}
	a7 = 0
	*(*int32)(unsafe.Add(a, _consts[60])) = q + 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 1
	a8 = *(*int32)(unsafe.Add(a, uint32(d+c)))
	aD = float64(-1)
	h = base.F64_add(base.F64_convert_i32_u(a8), aD)
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = h
	if base.F64_gt(h, aD) == a7 {
		goto i
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto i
	}
	r = base.I32_trunc_sat_f64_u(h)
B:
	I = af + 1
	if 2147483646 < uint32(r) {
		goto j
	}
	if base.F64_ne(h, base.F64_convert_i32_u(r)) != 0 {
		goto j
	}
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(I)
	aA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aA
	bt = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = bt
	Fn2578(m, c, r, b)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
C:
	bb = 0
	s = Fn1018(m, 9, bb)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, _consts[60]))
	bc = *(*int32)(unsafe.Add(a, _consts[61]))
	if bc <= aj {
		goto b
	}
	J = aj
D:
	bd = 0
	bF = *(*float64)(unsafe.Add(a, _consts[62]))
	ak = d + base.I32_trunc_sat_f64_u(bF)
	bG = *(*float64)(unsafe.Add(a, _consts[63]))
	if base.F64_eq(bG, float64(0)) != 0 {
		goto E
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(ak+J<<1)+4)))
	al = be
F:
	am = al & 65535
	if am == 41 {
		goto b
	}
	if am == 124 {
		goto b
	}
	K = Fn1210(m)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bH = *(*float64)(unsafe.Add(a, _consts[64]))
	an = base.I32_trunc_sat_f64_u(bH)
	t = d + s*24 + an
	bh = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if bh != -1 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = K
H:
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = K
	bj = 0
	ao = *(*int32)(unsafe.Add(a, _consts[60]))
	bk = *(*int32)(unsafe.Add(a, _consts[61]))
	if ao < bk {
		J = ao
		goto D
	}
b:
	bI = *(*float64)(unsafe.Add(a, _consts[64]))
	ap = base.I32_trunc_sat_f64_u(bI)
	u = ac + ap
	bl = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if bl != -1 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = s
J:
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = s
	bn = 0
	aq = *(*int32)(unsafe.Add(a, _consts[60]))
	bo = *(*int32)(unsafe.Add(a, _consts[61]))
	if aq < bo {
		q = aq
		af = I
		goto y
	}
h:
	bp = *(*int32)(unsafe.Add(a, uint32(d+c)))
	x = base.F64_add(base.F64_convert_i32_u(bp), float64(-2))
	if base.F64_gt(x, float64(-1)) == 0 {
		goto k
	}
	if base.F64_lt(x, float64(4.294967296e+09)) == 0 {
		goto k
	}
	g = base.I32_trunc_sat_f64_u(x)
K:
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	L = v + c
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(N) <= uint32(g) {
		P = v
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if uint32(O) <= uint32(g) {
		P = v
		goto l
	}
	if uint32(N) < uint32(O) {
		goto L
	}
	as = O
M:
	at = (as - g) << 3
	if at == 0 {
		goto N
	}
	bq = *(*int32)(unsafe.Add(a, uint32(L)+4))
	base.MemoryFill(m, v+bq+g<<3, int32(0), at)
N:
	br = *(*int32)(unsafe.Add(a, _consts[0]))
	P = br
l:
	*(*int32)(unsafe.Add(a, uint32(P+c))) = g
	au = Fn1195(m, H)
	a = m.M
	if au == -1 {
		goto O
	}
	av = au
P:
	Q = av
	goto g
Q:
	if base.F64_eq(aC, float64(0)) != 0 {
		goto R
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(k+i<<1)+4)))
	X = aS
S:
	if X == 124 {
		goto v
	}
	goto c
o:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(k+i)+4)))
	T = aM
	goto p
d:
	goto Q
q:
	aP = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(d+aP*24+V)+16)) = y
	goto r
R:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(k+i)+4)))
	X = aT
	goto S
e:
	if base.F64_gt(w, float64(0)) != 0 {
		goto T
	}
	f = 0
U:
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	D = o + c
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(E) <= uint32(f) {
		G = o
		goto m
	}
	F = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(F) <= uint32(f) {
		G = o
		goto m
	}
	if uint32(E) < uint32(F) {
		goto V
	}
	aa = F
W:
	ab = (aa - f) << 3
	if ab == 0 {
		goto X
	}
	aX = *(*int32)(unsafe.Add(a, uint32(D)+4))
	base.MemoryFill(m, o+aX+f<<3, int32(0), ab)
X:
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	G = aY
m:
	*(*int32)(unsafe.Add(a, uint32(G+c))) = f
	Q = e
	goto g
s:
	Y = A
	goto t
T:
	f = -1
	goto U
V:
	aa = E
	goto W
w:
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(d+a1*24+ad)+16)) = e
	goto x
z:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(ag+q)+4)))
	ah = a6
	goto A
i:
	if base.F64_gt(h, float64(0)) != 0 {
		goto Y
	}
	ai = 0
Z:
	r = ai
	goto B
Y:
	ai = -1
	goto Z
j:
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(I)
	aB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aB
	bu = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aB
	by = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = by
	Fn1126(m, b+176, b+48, b+32, b+16)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto C
E:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ak+J)+4)))
	al = bf
	goto F
G:
	bi = *(*int32)(unsafe.Add(a, uint32(t)+20))
	*(*int32)(unsafe.Add(a, uint32(d+bi*24+an)+16)) = K
	goto H
I:
	bm = *(*int32)(unsafe.Add(a, uint32(u)+20))
	*(*int32)(unsafe.Add(a, uint32(d+bm*24+ap)+16)) = s
	goto J
k:
	if base.F64_gt(x, float64(0)) != 0 {
		goto aa
	}
	ar = 0
ab:
	g = ar
	goto K
aa:
	ar = -1
	goto ab
L:
	as = N
	goto M
O:
	av = H
	goto P
}
func Fn1210(m *base.Module) int32 {
	a := m.M
	var ec, ed, b, l, c, g, ee, ef, eg, eh, ei, ej, S, ax, be, ek int32
	var bf, el, T, em, en, eo, ep, eq, er, U, bg, bh, es, et, eu, ev int32
	var ew, ex, V, ey, ez, bi, eA, eB, bj, eC, bk, f, n, eD, bl, eE int32
	var eF, ay, W, az, eG, bm, X, eH, eI, eJ, B, eK, eL, eM, eN, eO int32
	var eP, eQ, eR, bn, bo, eS, eT, Y, eU, eV, eW, eX, eY, eZ, e0, bp int32
	var Z, bq, aA, aB, e1, br, aa, e2, e3, e4, C, e5, e6, e7, e8, e9 int32
	var fa, fb, fc, bs, bt, fd, fe, aC, ff, fg, bu, bv, aD, fh, bw, ab int32
	var fi, fj, fk, u, fl, fm, fn, fo, fp, fq, fr, fs, bx, by, ft, fu int32
	var ac, bz, i, D, E, fv, fw, ad, o, p, fx, fy, bA, bB, bC, bD int32
	var ae, j, bE, bF, bG, bH, bI, aE, fz, af, fA, fB, bJ, bK, fC, aF int32
	var fD, bL, ag, fE, F, fF, fG, fH, fI, fJ, fK, fL, fM, bM, bN, fN int32
	var fO, fP, aG, fQ, fR, fS, bO, bP, fT, fU, fV, bQ, fW, fX, fY, fZ int32
	var f0, f1, aH, f2, f3, f4, f5, f6, f7, f8, d, bR, bS, aI, f9, bT int32
	var q, ga, bU, ah, aJ, v, gb, gc, gd, ge, gf, gg, gh, G, bV, aK int32
	var gi, gj, bW, bX, gk, gl, H, gm, bY, bZ, b0, gn, b1, b2, b3, aL int32
	var gp, b4, r, gq, b5, ai, aM, w, gr, gs, gt, gu, gv, gw, gx, I int32
	var b6, aN, gy, gz, b7, b8, gA, gB, gC, b9, ca, cb, gD, cc, cd, ce int32
	var aO, gE, cf, s, gF, cg, aj, aP, x, gG, gH, gI, gJ, gK, gL, gM int32
	var J, ch, aQ, gN, gO, ci, cj, gP, gQ, gR, ck, cl, cm, gS, gT, cn int32
	var gU, aR, aS, co, y, aT, cp, gV, cq, K, cr, cs, ct, cu, cv, cw int32
	var cx, gW, cy, cz, aU, cA, cB, cC, cD, cE, aV, gX, ak, al, cF, am int32
	var z, cG, aW, aX, cH, cI, cJ, gY, cK, cL, cM, cN, cO, cP, cQ, cR int32
	var L, cS, aY, aZ, gZ, g0, an, a0, g1, cT, ao, a1, a2, cU, cV, cW int32
	var g2, g3, cX, cY, cZ, c0, c1, g4, g5, c2, ap, c3, c4, a3, aq, a4 int32
	var g6, g7, g8, c5, c6, c7, c8, g9, ha, c9, da, a5, db, dc, dd, hb int32
	var de, df, hc, hd, he, hf, hg, ar, dg, hh, hi, hj, hk, hl, hm, k int32
	var hn, ho, a6, hp, hq, hr, hs, ht, hu, a7, h, hv, hw, hx, hy, a8 int32
	var hz, hA, hB, as, at, hC, dh, di, dj, dk, hD, hE, a9, hF, dl, dm int32
	var hG, hH, hI, dn, do, dp, hJ, dq, dr, hK, hL, hM, hN, hO, hP, hQ int32
	var hR, hS, hT, hU, t, hV, au, hW, ds, dt, du, ba, hX, dv, av, hY int32
	var hZ, h0, N, h1, h2, dw, h3, h4, dx, h5, h6, e, h7 int32
	var dy, h8, h9, dz, dA, ia, ib, dB, dC, dD, dE, dF, dG, dH, dI, dJ int64
	var dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ int64
	var d0, d1, d2 int64
	var ic, id, ie, ig, ih, ii, aw, d3, d4, bb, ij, ik, il, im, in, io float64
	var ip, iq, ir, is, it, iu, iv, iw, ix, iy, A, bc, d5, d6, O, iz float64
	var iA, iB, iC, iD, P, d7, iE, Q, d8, iF, R, d9, iG, iH, iI, iJ float64
	var bd, ea, eb, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW float64
	var iX, iY, iZ, i0, i1 float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ec, ee, eh, em, ep, ez, eB, eD, eJ, eM, eP, eV, eY, e4, e7, fa
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fe, fk, fn, fq, fz, fB, fE, fH, fK, fR, fS, f8, gk, gl, gn, gA
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gB, gD, gP, gQ, gS, gU, gX, g2, g4, g6, g9, hg, hh, hk, hp, hs
	_, _, _, _ = hv, hB, h0, h2
	ec = 0
	dy = 0
	ed = m.G0
	b = ed - 464
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dy
	l = *(*int32)(unsafe.Add(a, _consts[65]))
	c = *(*int32)(unsafe.Add(a, _consts[60]))
	g = *(*int32)(unsafe.Add(a, _consts[61]))
	if g <= c {
		S = -1
		goto j
	}
	ic = *(*float64)(unsafe.Add(a, _consts[63]))
	if base.F64_eq(ic, float64(0)) != 0 {
		goto Q
	}
	ee = 0
	ef = *(*int32)(unsafe.Add(a, _consts[0]))
	id = *(*float64)(unsafe.Add(a, _consts[62]))
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(ef+base.I32_trunc_sat_f64_u(id)+c<<1)+4)))
	S = eg
j:
	ax = l & 144
	be = l << 2 & 16
	switch S + -36 {
	case 0:
		goto R
	default:
	case 4:
		goto S
	case 6, 7, 27:
		goto T
	case 10:
		goto U
	case 55:
		goto V
	case 56:
		goto W
	case 58:
		goto X
	case 87:
		goto Y
	}
	if ax == 0 {
		goto k
	}
	if S&-33 == 93 {
		goto Z
	}
k:
	hg = 0
	ar = *(*int32)(unsafe.Add(a, _consts[60]))
	dg = *(*int32)(unsafe.Add(a, _consts[61]))
	if dg <= ar {
		k = -1
		goto l
	}
	iO = *(*float64)(unsafe.Add(a, _consts[63]))
	if base.F64_eq(iO, float64(0)) != 0 {
		goto aa
	}
	hh = 0
	hi = *(*int32)(unsafe.Add(a, _consts[0]))
	iP = *(*float64)(unsafe.Add(a, _consts[62]))
	hj = int32(*(*uint16)(unsafe.Add(a, uint32(hi+base.I32_trunc_sat_f64_u(iP)+ar<<1)+4)))
	k = hj
l:
	*(*int32)(unsafe.Add(a, _consts[66])) = 1
	if k&-1024 != 55296 {
		h = k
		goto d
	}
	hn = 0
	ho = *(*int32)(unsafe.Add(a, _consts[65]))
	if ho&144 == hn {
		h = k
		goto d
	}
	a6 = ar + 1
	if dg <= a6 {
		h = k
		goto d
	}
	iR = *(*float64)(unsafe.Add(a, _consts[63]))
	if base.F64_eq(iR, float64(0)) != 0 {
		goto ab
	}
	hp = 0
	hq = *(*int32)(unsafe.Add(a, _consts[0]))
	iS = *(*float64)(unsafe.Add(a, _consts[62]))
	hr = int32(*(*uint16)(unsafe.Add(a, uint32(hq+base.I32_trunc_sat_f64_u(iS)+a6<<1)+4)))
	a7 = hr
ac:
	if a7&64512 != 56320 {
		h = k
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[66])) = 2
	h = k<<10 + a7 + -56613888
d:
	hv = 0
	hw = *(*int32)(unsafe.Add(a, _consts[66]))
	hx = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = hw + hx
	hy = m.G0
	a8 = hy - 16
	m.G0 = a8
	hz = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if hz&2 != 0 {
		goto ad
	}
	hA = *(*int32)(unsafe.Add(a, _consts[0]))
	dp = hA
ae:
	hJ = 0
	dq = Fn1018(m, 1, hJ)
	a = m.M
	iX = *(*float64)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(dp+dq*24+base.I32_trunc_sat_f64_u(iX))+4)) = h
	dr = dq
af:
	m.G0 = a8 + 16
	hK = Fn1208(m, dr)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	e = hK
b:
	m.G0 = b + 464
	return e
Q:
	eh = 0
	ei = *(*int32)(unsafe.Add(a, _consts[0]))
	ie = *(*float64)(unsafe.Add(a, _consts[62]))
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(ei+base.I32_trunc_sat_f64_u(ie)+c)+4)))
	S = ej
	goto j
m:
	d1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d1
	d2 = 4673751250792087552
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d1
	Fn1174(m, N, b+144)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hW = 0
	*(*int32)(unsafe.Add(a, _consts[60])) = V
	ds = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = ds + 1
	dt = Fn1018(m, 6, hW)
	a = m.M
	du = au + dt*24
	iY = *(*float64)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(du+base.I32_trunc_sat_f64_u(iY))+4)) = ds
	ba = Fn1019(m)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	iZ = *(*float64)(unsafe.Add(a, _consts[64]))
	dv = base.I32_trunc_sat_f64_u(iZ)
	av = du + dv
	hY = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if hY != -1 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = ba
ah:
	*(*int32)(unsafe.Add(a, uint32(av)+20)) = ba
	h0 = 0
	N = *(*int32)(unsafe.Add(a, _consts[60]))
	h1 = *(*int32)(unsafe.Add(a, _consts[61]))
	if h1 <= N {
		goto m
	}
	h2 = 0
	i0 = *(*float64)(unsafe.Add(a, _consts[62]))
	dw = au + base.I32_trunc_sat_f64_u(i0)
	i1 = *(*float64)(unsafe.Add(a, _consts[63]))
	if base.F64_eq(i1, float64(0)) != 0 {
		goto ai
	}
	h3 = int32(*(*uint16)(unsafe.Add(a, uint32(dw+N<<1)+4)))
	dx = h3
aj:
	if dx != 41 {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = N + 1
	h5 = Fn1208(m, dt)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	e = h5
	goto b
c:
	dZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dZ
	d0 = 4673771042001387520
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dZ
	Fn1174(m, t, b+16)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	dX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dX
	dY = 4673861201954865152
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dY
	*(*int64)(unsafe.Add(a, uint32(b))) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dX
	Fn1174(m, c, b)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	dV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dV
	dW = 4673850206838587392
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dV
	Fn1174(m, c, b+224)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	dT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dT
	dU = 4673861201954865152
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dT
	Fn1174(m, c, b+208)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	dR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dR
	dS = 4673751250792087552
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dR
	Fn1174(m, ag, b+32)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	dP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dP
	dQ = 4673793032233943040
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dP
	Fn1174(m, aE, b+48)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	dN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dN
	dO = 4673779838094409728
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dN
	Fn1174(m, j, b+64)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	dL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dL
	dM = 4673751250792087552
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dL
	Fn1174(m, u, b+96)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	dJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dJ
	dK = 4673751250792087552
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dJ
	Fn1174(m, aA, b+128)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	dH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dH
	dI = 4673751250792087552
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dH
	Fn1174(m, W, b+80)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	if ax != 0 {
		goto al
	}
	Fn1209(m, b+448)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	iN = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.F64_ne(iN, float64(0)) != 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = c
	goto k
T:
	dF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dF
	dG = 4673850206838587392
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dF
	Fn1174(m, c, b+192)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	f4 = 0
	*(*int32)(unsafe.Add(a, _consts[60])) = c + 1
	if l&8 == f4 {
		goto ao
	}
	f5 = Fn1018(m, 3, 0)
	a = m.M
	f6 = Fn1208(m, f5)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	e = f6
	goto b
V:
	fP = 0
	*(*int32)(unsafe.Add(a, _consts[60])) = c + 1
	if l&128 == fP {
		goto ap
	}
	aG = Fn1205(m)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	dz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dz
	dA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dA
	fR = 0
	ia = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ia
	fS = 8
	ib = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ib
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dz
	iD = *(*float64)(unsafe.Add(a, _consts[68]))
	dB = int64(*(*uint32)(unsafe.Add(a, _consts[69])))
	bO = Fn2607(m, b+176, b+160)
	a = m.M
	if bO != 2 {
		bQ = bO
		goto aq
	}
	if dB == 2 {
		goto s
	}
	if dB&4294967167 != 67 {
		goto s
	}
	bP = base.I32_trunc_sat_f64_u(iD)
	if bP == 0 {
		aH = aG
		goto f
	}
	fT = 0
	fU = *(*int32)(unsafe.Add(a, _consts[0]))
	fV = *(*int32)(unsafe.Add(a, uint32(fU+bP)))
	bQ = base.B2i32(fV == fT)
aq:
	if bQ != 0 {
		aH = aG
		goto f
	}
s:
	fW = Fn1029(m, aG)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	fY = Fn1208(m, fW)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	e = fY
	goto b
S:
	V = c + 1
	if V < g {
		goto ar
	}
	ey = *(*int32)(unsafe.Add(a, _consts[0]))
	au = ey
	goto n
W:
	T = c + 1
	if g <= T {
		U = -1
		goto t
	}
	ig = *(*float64)(unsafe.Add(a, _consts[63]))
	if base.F64_eq(ig, float64(0)) != 0 {
		goto as
	}
	em = 0
	en = *(*int32)(unsafe.Add(a, _consts[0]))
	ih = *(*float64)(unsafe.Add(a, _consts[62]))
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(en+base.I32_trunc_sat_f64_u(ih)+T<<1)+4)))
	U = eo
t:
	bg = l << 3 & 16
	if U == 66 {
		goto at
	}
	if U != 98 {
		goto au
	}
	bh = 2
	*(*int32)(unsafe.Add(a, _consts[60])) = c + bh
	es = Fn1018(m, 4, bg|bh)
	a = m.M
	e = es
	goto b
R:
	bf = 1
	*(*int32)(unsafe.Add(a, _consts[60])) = c + bf
	el = Fn1018(m, 4, be|bf)
	a = m.M
	e = el
	goto b
X:
	*(*int32)(unsafe.Add(a, _consts[60])) = c + 1
	ek = Fn1018(m, 4, be)
	a = m.M
	e = ek
	goto b
as:
	ep = 0
	eq = *(*int32)(unsafe.Add(a, _consts[0]))
	ii = *(*float64)(unsafe.Add(a, _consts[62]))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(eq+base.I32_trunc_sat_f64_u(ii)+T)+4)))
	U = er
	goto t
au:
	*(*int32)(unsafe.Add(a, _consts[60])) = T
	eu = Fn1199(m)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	ew = Fn1208(m, eu)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	e = ew
	goto b
at:
	*(*int32)(unsafe.Add(a, _consts[60])) = c + 2
	et = Fn1018(m, 4, bg|3)
	a = m.M
	e = et
	goto b
a:
	return 0
ar:
	aw = *(*float64)(unsafe.Add(a, _consts[63]))
	if base.F64_eq(aw, float64(0)) != 0 {
		goto av
	}
	ez = 0
	bi = *(*int32)(unsafe.Add(a, _consts[0]))
	d3 = *(*float64)(unsafe.Add(a, _consts[62]))
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(bi+base.I32_trunc_sat_f64_u(d3)+V<<1)+4)))
	bk = eA
	f = bi
	bb = d3
aw:
	if bk != 63 {
		au = f
		goto n
	}
	n = c + 2
	eD = base.B2i32(g <= n)
	if g <= n {
		goto ax
	}
	bl = f + base.I32_trunc_sat_f64_u(bb)
	if base.F64_eq(aw, float64(0)) != 0 {
		goto ay
	}
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(bl+n<<1)+4)))
	ay = eE
az:
	switch ay + -33 {
	case 0, 28:
		goto aA
	default:
	case 27:
		goto aB
	}
ax:
	if g <= n {
		t = c
		goto c
	}
	ac = f + base.I32_trunc_sat_f64_u(bb)
	bz = 0
	i = n
	D = bz
	E = bz
	A = float64(0)
aC:
	if base.F64_ne(aw, float64(0)) != 0 {
		goto aD
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(ac+i)+4)))
	ad = fv
aE:
	o = 8
	switch ad + -105 {
	case 0:
		bC = i
		d5 = A
		goto u
	case 1, 2, 3, 5, 6, 7, 8, 9:
		goto aF
	case 4:
		bD = i
		d6 = A
		goto v
	case 10:
		ae = i
		j = o
		O = A
		goto e
	default:
	}
	if ad == 58 {
		goto aG
	}
aF:
	if base.F64_ne(A, float64(0)) != 0 {
		t = o
		goto c
	}
	if ad != 45 {
		t = o
		goto c
	}
	p = i + 1
	if g <= p {
		t = o
		goto c
	}
	if base.F64_eq(aw, float64(0)) != 0 {
		goto aH
	}
	fx = int32(*(*uint16)(unsafe.Add(a, uint32(ac+p<<1)+4)))
	bA = fx
aI:
	bc = float64(1)
	bB = bA & 65535
	switch bB + -105 {
	case 0:
		bC = p
		d5 = bc
		goto u
	case 1, 2, 3, 5, 6, 7, 8, 9:
		t = o
		goto c
	case 4:
		bD = p
		d6 = bc
		goto v
	case 10:
		ae = p
		j = o
		O = bc
		goto e
	default:
	}
	if bB == 58 {
		goto aJ
	}
	t = o
	goto c
av:
	eB = 0
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	d4 = *(*float64)(unsafe.Add(a, _consts[62]))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(bj+base.I32_trunc_sat_f64_u(d4)+V)+4)))
	bk = eC
	f = bj
	bb = d4
	goto aw
ay:
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(bl+n)+4)))
	ay = eF
	goto az
aB:
	Y = c + 3
	if g <= Y {
		goto w
	}
	eU = *(*int32)(unsafe.Add(a, _consts[61]))
	if eU <= Y {
		bp = -1
		goto x
	}
	in = *(*float64)(unsafe.Add(a, _consts[63]))
	if base.F64_eq(in, float64(0)) != 0 {
		goto aK
	}
	eV = 0
	eW = *(*int32)(unsafe.Add(a, _consts[0]))
	io = *(*float64)(unsafe.Add(a, _consts[62]))
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(eW+base.I32_trunc_sat_f64_u(io)+Y<<1)+4)))
	Z = eX
aL:
	if Z == 61 {
		goto aM
	}
	if Z != 33 {
		goto w
	}
aM:
	*(*int32)(unsafe.Add(a, _consts[60])) = c + 4
	if Z == 33 {
		goto aN
	}
	bq = 2
aO:
	aA = Fn1018(m, 7, bq)
	a = m.M
	aB = Fn1019(m)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	iq = *(*float64)(unsafe.Add(a, _consts[64]))
	br = base.I32_trunc_sat_f64_u(iq)
	aa = f + aA*24 + br
	e2 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if e2 != -1 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aB
aQ:
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = aB
	e4 = 0
	C = *(*int32)(unsafe.Add(a, _consts[60]))
	e5 = *(*int32)(unsafe.Add(a, _consts[61]))
	if e5 <= C {
		goto q
	}
	e6 = *(*int32)(unsafe.Add(a, _consts[61]))
	if e6 <= C {
		bs = -1
		goto y
	}
	ir = *(*float64)(unsafe.Add(a, _consts[63]))
	if base.F64_eq(ir, float64(0)) != 0 {
		goto aR
	}
	e7 = 0
	e8 = *(*int32)(unsafe.Add(a, _consts[0]))
	is = *(*float64)(unsafe.Add(a, _consts[62]))
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(e8+base.I32_trunc_sat_f64_u(is)+C<<1)+4)))
	bt = e9
aS:
	if bt != 41 {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = C + 1
	e = aA
	goto b
aA:
	*(*int32)(unsafe.Add(a, _consts[60])) = c + 3
	W = Fn1018(m, 7, base.B2i32(ay == 33))
	a = m.M
	az = Fn1019(m)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	ij = *(*float64)(unsafe.Add(a, _consts[64]))
	bm = base.I32_trunc_sat_f64_u(ij)
	X = f + W*24 + bm
	eH = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if eH != -1 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = az
aU:
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = az
	eJ = 0
	B = *(*int32)(unsafe.Add(a, _consts[60]))
	eK = *(*int32)(unsafe.Add(a, _consts[61]))
	if eK <= B {
		goto r
	}
	eL = *(*int32)(unsafe.Add(a, _consts[61]))
	if eL <= B {
		bn = -1
		goto z
	}
	ik = *(*float64)(unsafe.Add(a, _consts[63]))
	if base.F64_eq(ik, float64(0)) != 0 {
		goto aV
	}
	eM = 0
	eN = *(*int32)(unsafe.Add(a, _consts[0]))
	il = *(*float64)(unsafe.Add(a, _consts[62]))
	eO = int32(*(*uint16)(unsafe.Add(a, uint32(eN+base.I32_trunc_sat_f64_u(il)+B<<1)+4)))
	bo = eO
aW:
	if bo != 41 {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = B + 1
	if ax != 0 {
		e = W
		goto b
	}
	eS = Fn1208(m, W)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	e = eS
	goto b
aT:
	eI = *(*int32)(unsafe.Add(a, uint32(X)+20))
	*(*int32)(unsafe.Add(a, uint32(f+eI*24+bm)+16)) = az
	goto aU
z:
	bo = bn
	goto aW
aV:
	eP = 0
	eQ = *(*int32)(unsafe.Add(a, _consts[0]))
	im = *(*float64)(unsafe.Add(a, _consts[62]))
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(eQ+base.I32_trunc_sat_f64_u(im)+B)+4)))
	bn = eR
	goto z
w:
	*(*int32)(unsafe.Add(a, _consts[60])) = n
	Fn1200(m, b+432)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	fe = 0
	aC = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = aC + 1
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h9
	Fn1173(m, b+448, b+112, aC)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	fg = 0
	bu = Fn1018(m, 6, fg)
	a = m.M
	bv = f + bu*24
	iu = *(*float64)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(bv+base.I32_trunc_sat_f64_u(iu))+4)) = aC
	aD = Fn1019(m)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	iv = *(*float64)(unsafe.Add(a, _consts[64]))
	bw = base.I32_trunc_sat_f64_u(iv)
	ab = bv + bw
	fi = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if fi != -1 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aD
aY:
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = aD
	fk = 0
	u = *(*int32)(unsafe.Add(a, _consts[60]))
	fl = *(*int32)(unsafe.Add(a, _consts[61]))
	if fl <= u {
		goto p
	}
	fm = *(*int32)(unsafe.Add(a, _consts[61]))
	if fm <= u {
		bx = -1
		goto A
	}
	iw = *(*float64)(unsafe.Add(a, _consts[63]))
	if base.F64_eq(iw, float64(0)) != 0 {
		goto aZ
	}
	fn = 0
	fo = *(*int32)(unsafe.Add(a, _consts[0]))
	ix = *(*float64)(unsafe.Add(a, _consts[62]))
	fp = int32(*(*uint16)(unsafe.Add(a, uint32(fo+base.I32_trunc_sat_f64_u(ix)+u<<1)+4)))
	by = fp
a0:
	if by != 41 {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = u + 1
	ft = Fn1208(m, bu)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	e = ft
	goto b
x:
	Z = bp
	goto aL
aK:
	eY = 0
	eZ = *(*int32)(unsafe.Add(a, _consts[0]))
	ip = *(*float64)(unsafe.Add(a, _consts[62]))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(eZ+base.I32_trunc_sat_f64_u(ip)+Y)+4)))
	bp = e0
	goto x
aN:
	bq = 3
	goto aO
aP:
	e3 = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	*(*int32)(unsafe.Add(a, uint32(f+e3*24+br)+16)) = aB
	goto aQ
y:
	bt = bs
	goto aS
aR:
	fa = 0
	fb = *(*int32)(unsafe.Add(a, _consts[0]))
	it = *(*float64)(unsafe.Add(a, _consts[62]))
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(fb+base.I32_trunc_sat_f64_u(it)+C)+4)))
	bs = fc
	goto y
aX:
	fj = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	*(*int32)(unsafe.Add(a, uint32(f+fj*24+bw)+16)) = aD
	goto aY
A:
	by = bx
	goto a0
aZ:
	fq = 0
	fr = *(*int32)(unsafe.Add(a, _consts[0]))
	iy = *(*float64)(unsafe.Add(a, _consts[62]))
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(fr+base.I32_trunc_sat_f64_u(iy)+u)+4)))
	bx = fs
	goto A
B:
	if aE != 0 {
		goto C
	}
	if E != 0 {
		goto C
	}
	if D == 0 {
		goto am
	}
C:
	fz = 0
	*(*int32)(unsafe.Add(a, _consts[60])) = bI + 1
	*(*int32)(unsafe.Add(a, _consts[65])) = (l | E) & (D ^ -1)
	af = Fn1019(m)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	fB = 0
	*(*int32)(unsafe.Add(a, _consts[65])) = l
	iz = *(*float64)(unsafe.Add(a, _consts[64]))
	bJ = base.I32_trunc_sat_f64_u(iz)
	bK = f + af*24 + bJ
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if fC != 9 {
		ag = af
		goto D
	}
	aF = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	if aF == -1 {
		ag = af
		goto D
	}
	fD = *(*int32)(unsafe.Add(a, uint32(f+aF*24+bJ)+16))
	if fD == -1 {
		goto a1
	}
	bL = af
a2:
	ag = bL
D:
	fE = 0
	F = *(*int32)(unsafe.Add(a, _consts[60]))
	fF = *(*int32)(unsafe.Add(a, _consts[61]))
	if fF <= F {
		goto o
	}
	fG = *(*int32)(unsafe.Add(a, _consts[61]))
	if fG <= F {
		bM = -1
		goto E
	}
	iA = *(*float64)(unsafe.Add(a, _consts[63]))
	if base.F64_eq(iA, float64(0)) != 0 {
		goto a3
	}
	fH = 0
	fI = *(*int32)(unsafe.Add(a, _consts[0]))
	iB = *(*float64)(unsafe.Add(a, _consts[62]))
	fJ = int32(*(*uint16)(unsafe.Add(a, uint32(fI+base.I32_trunc_sat_f64_u(iB)+F<<1)+4)))
	bN = fJ
a4:
	if bN != 41 {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = F + 1
	fN = Fn1208(m, ag)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	e = fN
	goto b
aJ:
	bI = p
	aE = 0
	goto B
aG:
	bI = i
	aE = base.F64_eq(A, float64(0))
	goto B
aD:
	fw = int32(*(*uint16)(unsafe.Add(a, uint32(ac+i<<1)+4)))
	ad = fw
	goto aE
e:
	if j&(D|E) != 0 {
		goto an
	}
	bE = base.F64_ne(O, float64(0))
	if bE != 0 {
		goto a5
	}
	bF = 0
a6:
	if bE != 0 {
		goto a7
	}
	bG = j
a8:
	bH = ae + 1
	if bH < g {
		i = bH
		D = bF | D
		E = bG | E
		A = O
		goto aC
	}
	t = j
	goto c
v:
	ae = bD
	j = 4
	O = d6
	goto e
u:
	ae = bC
	j = 2
	O = d5
	goto e
aH:
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(ac+p)+4)))
	bA = fy
	goto aI
a5:
	bF = j
	goto a6
a7:
	bG = 0
	goto a8
a1:
	bL = aF
	goto a2
E:
	bN = bM
	goto a4
a3:
	fK = 0
	fL = *(*int32)(unsafe.Add(a, _consts[0]))
	iC = *(*float64)(unsafe.Add(a, _consts[62]))
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(fL+base.I32_trunc_sat_f64_u(iC)+F)+4)))
	bM = fM
	goto E
f:
	f2 = Fn1208(m, aH)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	e = f2
	goto b
ap:
	f0 = Fn1201(m)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	aH = f0
	goto f
ao:
	f8 = 0
	d = *(*int32)(unsafe.Add(a, _consts[70]))
	bR = b + 448
	bS = (d + 1) << 3
	aI = *(*int32)(unsafe.Add(a, _consts[71]))
	if bS <= aI {
		goto a9
	}
	if aI != 0 {
		goto ba
	}
	P = float64(4096)
bb:
	if base.F64_gt(P, float64(-2.147483649e+09)) == 0 {
		goto F
	}
	if base.F64_lt(P, float64(2.147483648e+09)) == 0 {
		goto F
	}
	bT = base.I32_trunc_sat_f64_s(P)
bc:
	q = bT
bd:
	if q < bS {
		q = q << 1
		goto bd
	}
	if uint32(q) < 8193 {
		goto be
	}
	ga = Fn2503(m, q, 0)
	a = m.M
	G = ga
g:
	bV = 2147483647
	if uint32(G) < uint32(bV) {
		goto bf
	}
	aK = bV
bg:
	d7 = *(*float64)(unsafe.Add(a, _consts[72]))
	if base.F64_eq(d7, float64(0)) != 0 {
		goto G
	}
	gi = 0
	gj = *(*int32)(unsafe.Add(a, _consts[70]))
	bW = gj << 3
	if bW == gi {
		goto G
	}
	bX = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, bX+aK, bX+base.I32_trunc_sat_f64_u(d7), bW)
G:
	*(*int64)(unsafe.Add(a, _consts[73])) = 195
	gk = 0
	*(*float64)(unsafe.Add(a, _consts[72])) = base.F64_convert_i32_u(aK)
	*(*int32)(unsafe.Add(a, _consts[71])) = q
a9:
	dC = 0
	*(*int64)(unsafe.Add(a, uint32(bR)+8)) = dC
	*(*int64)(unsafe.Add(a, uint32(bR))) = dC
	gl = 0
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	gm = *(*int32)(unsafe.Add(a, _consts[70]))
	iE = *(*float64)(unsafe.Add(a, _consts[72]))
	bY = gm<<3 + base.I32_trunc_sat_f64_u(iE)
	bZ = 2147483647
	if uint32(bY) < uint32(bZ) {
		goto bh
	}
	b0 = bZ
bi:
	*(*int64)(unsafe.Add(a, uint32(H+b0))) = 42949672970
	gn = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, _consts[70])) = b1 + 1
	b2 = b + 448
	b3 = (b1 + 2) << 3
	aL = *(*int32)(unsafe.Add(a, _consts[71]))
	if b3 <= aL {
		goto bj
	}
	if aL != 0 {
		goto bk
	}
	Q = float64(4096)
bl:
	if base.F64_gt(Q, float64(-2.147483649e+09)) == 0 {
		goto H
	}
	if base.F64_lt(Q, float64(2.147483648e+09)) == 0 {
		goto H
	}
	b4 = base.I32_trunc_sat_f64_s(Q)
bm:
	r = b4
bn:
	if r < b3 {
		r = r << 1
		goto bn
	}
	if uint32(r) < 8193 {
		goto bo
	}
	gq = Fn2503(m, r, 0)
	a = m.M
	I = gq
h:
	b6 = 2147483647
	if uint32(I) < uint32(b6) {
		goto bp
	}
	aN = b6
bq:
	d8 = *(*float64)(unsafe.Add(a, _consts[72]))
	if base.F64_eq(d8, float64(0)) != 0 {
		goto I
	}
	gy = 0
	gz = *(*int32)(unsafe.Add(a, _consts[70]))
	b7 = gz << 3
	if b7 == gy {
		goto I
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, b8+aN, b8+base.I32_trunc_sat_f64_u(d8), b7)
I:
	*(*int64)(unsafe.Add(a, _consts[73])) = 195
	gA = 0
	*(*float64)(unsafe.Add(a, _consts[72])) = base.F64_convert_i32_u(aN)
	*(*int32)(unsafe.Add(a, _consts[71])) = r
bj:
	dD = 0
	*(*int64)(unsafe.Add(a, uint32(b2)+8)) = dD
	*(*int64)(unsafe.Add(a, uint32(b2))) = dD
	gB = 0
	gC = *(*int32)(unsafe.Add(a, _consts[70]))
	iF = *(*float64)(unsafe.Add(a, _consts[72]))
	b9 = gC<<3 + base.I32_trunc_sat_f64_u(iF)
	ca = 2147483647
	if uint32(b9) < uint32(ca) {
		goto br
	}
	cb = ca
bs:
	*(*int64)(unsafe.Add(a, uint32(H+cb))) = 55834574861
	gD = 0
	cc = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, _consts[70])) = cc + 1
	cd = b + 448
	ce = (cc + 2) << 3
	aO = *(*int32)(unsafe.Add(a, _consts[71]))
	if ce <= aO {
		goto bt
	}
	if aO != 0 {
		goto bu
	}
	R = float64(4096)
bv:
	if base.F64_gt(R, float64(-2.147483649e+09)) == 0 {
		goto J
	}
	if base.F64_lt(R, float64(2.147483648e+09)) == 0 {
		goto J
	}
	cf = base.I32_trunc_sat_f64_s(R)
bw:
	s = cf
bx:
	if s < ce {
		s = s << 1
		goto bx
	}
	if uint32(s) < 8193 {
		goto by
	}
	gF = Fn2503(m, s, 0)
	a = m.M
	J = gF
i:
	ch = 2147483647
	if uint32(J) < uint32(ch) {
		goto bz
	}
	aQ = ch
bA:
	d9 = *(*float64)(unsafe.Add(a, _consts[72]))
	if base.F64_eq(d9, float64(0)) != 0 {
		goto K
	}
	gN = 0
	gO = *(*int32)(unsafe.Add(a, _consts[70]))
	ci = gO << 3
	if ci == gN {
		goto K
	}
	cj = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, cj+aQ, cj+base.I32_trunc_sat_f64_u(d9), ci)
K:
	*(*int64)(unsafe.Add(a, _consts[73])) = 195
	gP = 0
	*(*float64)(unsafe.Add(a, _consts[72])) = base.F64_convert_i32_u(aQ)
	*(*int32)(unsafe.Add(a, _consts[71])) = s
bt:
	dE = 0
	*(*int64)(unsafe.Add(a, uint32(cd)+8)) = dE
	*(*int64)(unsafe.Add(a, uint32(cd))) = dE
	gQ = 0
	gR = *(*int32)(unsafe.Add(a, _consts[70]))
	iG = *(*float64)(unsafe.Add(a, _consts[72]))
	ck = gR<<3 + base.I32_trunc_sat_f64_u(iG)
	cl = 2147483647
	if uint32(ck) < uint32(cl) {
		goto bB
	}
	cm = cl
bC:
	*(*int64)(unsafe.Add(a, uint32(H+cm))) = 35360465756200
	gS = 0
	gT = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, _consts[70])) = gT + 1
	cn = 3 + d
	gU = 0
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	iH = *(*float64)(unsafe.Add(a, _consts[72]))
	aS = base.I32_trunc_sat_f64_u(iH)
	co = aR + aS
	y = d + 1
bD:
	aT = y << 3
	cp = co + aT
	gV = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	if y <= d {
		aU = aT
		goto L
	}
	K = aT
	cr = y + -1
bE:
	cs = co + K
	ct = *(*int32)(unsafe.Add(a, uint32(cs+-8)))
	if ct <= cq {
		aU = K
		goto L
	}
	cu = aS + K
	cv = 2147483647
	if uint32(cu) < uint32(cv) {
		goto bF
	}
	cw = cv
bG:
	cx = aR + cw
	gW = *(*int32)(unsafe.Add(a, uint32(cs+-4)))
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = gW
	*(*int32)(unsafe.Add(a, uint32(cx))) = ct
	cy = K + -8
	cz = cr + -1
	if d <= cz {
		K = cy
		cr = cz
		goto bE
	}
	aU = cy
L:
	cA = aU + aS
	cB = 2147483647
	if uint32(cA) < uint32(cB) {
		goto bH
	}
	cC = cB
bI:
	cD = aR + cC
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = gV
	*(*int32)(unsafe.Add(a, uint32(cD))) = cq
	cE = y + 1
	if cE < y {
		goto bJ
	}
	aV = cE
bK:
	if aV < cn {
		y = aV
		goto bD
	}
	gX = 0
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	iI = *(*float64)(unsafe.Add(a, _consts[72]))
	al = base.I32_trunc_sat_f64_u(iI)
	cF = ak + al
	am = ak + (al + d<<3)
	z = d
	cG = d
bL:
	aW = z << 3
	aX = *(*int32)(unsafe.Add(a, uint32(am+4)))
	cH = *(*int32)(unsafe.Add(a, uint32(am)))
	if z <= d {
		goto M
	}
	cI = *(*int32)(unsafe.Add(a, uint32(cF+aW+-4)))
	if cI+1 < cH {
		goto M
	}
	if aX <= cI {
		L = z
		goto N
	}
	cJ = aW + -8
	gY = *(*int32)(unsafe.Add(a, uint32(cF+cJ)))
	cK = cJ + al
	cL = 2147483647
	if uint32(cK) < uint32(cL) {
		goto bM
	}
	cM = cL
bN:
	cN = ak + cM
	*(*int32)(unsafe.Add(a, uint32(cN)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(cN))) = gY
	L = z
N:
	cS = cG + 1
	if cS < cn {
		am = am + 8
		z = L
		cG = cS
		goto bL
	}
	*(*int32)(unsafe.Add(a, _consts[70])) = L
	aY = L - d
	aZ = 1114111
	gZ = 0
	g0 = m.G0
	an = g0 - 16
	m.G0 = an
	a0 = *(*int32)(unsafe.Add(a, _consts[70]))
	if aY < 1 {
		aq = gZ
		a4 = a0
		goto O
	}
	g1 = 0
	cT = *(*int32)(unsafe.Add(a, _consts[0]))
	iJ = *(*float64)(unsafe.Add(a, _consts[72]))
	ao = cT + d<<3
	a1 = d + 1
	a2 = g1
	cU = a0
	bd = iJ
bO:
	cV = base.I32_trunc_sat_f64_u(bd)
	cW = *(*int32)(unsafe.Add(a, uint32(ao+cV)))
	if cW <= a2 {
		ap = cU
		eb = bd
		c3 = cV
		goto bP
	}
	Fn1020(m, an, 1)
	a = m.M
	g2 = 0
	g3 = *(*int32)(unsafe.Add(a, _consts[70]))
	ea = *(*float64)(unsafe.Add(a, _consts[72]))
	cX = base.I32_trunc_sat_f64_u(ea)
	cY = g3<<3 + cX
	cZ = 2147483647
	if uint32(cY) < uint32(cZ) {
		goto bQ
	}
	c0 = cZ
bR:
	c1 = cT + c0
	*(*int32)(unsafe.Add(a, uint32(c1)+4)) = cW + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = a2
	g4 = 0
	g5 = *(*int32)(unsafe.Add(a, _consts[70]))
	c2 = g5 + 1
	*(*int32)(unsafe.Add(a, _consts[70])) = c2
	ap = c2
	eb = ea
	c3 = cX
bP:
	c4 = *(*int32)(unsafe.Add(a, uint32(ao+c3+4)))
	a3 = c4 + 1
	if aZ <= c4 {
		aq = a3
		a4 = ap
		goto O
	}
	if a1 < aY+d {
		ao = ao + 8
		a1 = a1 + 1
		a2 = a3
		cU = ap
		bd = eb
		goto bO
	}
	aq = a3
	a4 = ap
O:
	if aZ < aq {
		da = a4
		goto bS
	}
	Fn1020(m, an, 1)
	a = m.M
	g6 = 0
	g7 = *(*int32)(unsafe.Add(a, _consts[0]))
	g8 = *(*int32)(unsafe.Add(a, _consts[70]))
	iK = *(*float64)(unsafe.Add(a, _consts[72]))
	c5 = g8<<3 + base.I32_trunc_sat_f64_u(iK)
	c6 = 2147483647
	if uint32(c5) < uint32(c6) {
		goto bT
	}
	c7 = c6
bU:
	c8 = g7 + c7
	*(*int32)(unsafe.Add(a, uint32(c8)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(c8))) = aq
	g9 = 0
	ha = *(*int32)(unsafe.Add(a, _consts[70]))
	c9 = ha + 1
	*(*int32)(unsafe.Add(a, _consts[70])) = c9
	da = c9
bS:
	m.G0 = an + 16
	a5 = da - a0
	db = a5 << 3
	if db == 0 {
		goto bV
	}
	iL = *(*float64)(unsafe.Add(a, _consts[72]))
	dc = H + base.I32_trunc_sat_f64_u(iL)
	dd = 3
	base.MemoryCopy(m, dc+d<<(uint(dd)%32), dc+(aY+d)<<(uint(dd)%32), db)
bV:
	hb = 0
	*(*int32)(unsafe.Add(a, _consts[70])) = a5 + d
	de = Fn1018(m, 2, hb)
	a = m.M
	iM = *(*float64)(unsafe.Add(a, _consts[64]))
	df = H + de*24 + base.I32_trunc_sat_f64_u(iM)
	*(*int32)(unsafe.Add(a, uint32(df)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = d
	hc = Fn1208(m, de)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	e = hc
	goto b
F:
	f9 = Fn2490(m, P)
	a = m.M
	bT = f9
	goto bc
ba:
	P = base.F64_convert_i32_s(aI)
	goto bb
be:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q+7)>>3))+uint32(_consts[74]))))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(bU<<1)+uint32(_consts[3]))))
	aJ = bU * 12
	v = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[4])))
	gb = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[5])))
	if uint32(gb) <= uint32(v) {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[4]))) = v + ah
	gc = 0
	gd = *(*int32)(unsafe.Add(a, _consts[6]))
	ge = 254
	*(*uint8)(unsafe.Add(a, uint32(gd+int32(uint32(v)>>4)))) = uint8(ge)
	if ah == gc {
		G = v
		goto g
	}
	gf = 0
	gg = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, gg+v, gf, ah)
	G = v
	goto g
bW:
	gh = Fn2503(m, ah, 0)
	a = m.M
	G = gh
	goto g
bf:
	aK = G
	goto bg
bh:
	b0 = bY
	goto bi
H:
	gp = Fn2490(m, Q)
	a = m.M
	b4 = gp
	goto bm
bk:
	Q = base.F64_convert_i32_s(aL)
	goto bl
bo:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r+7)>>3))+uint32(_consts[74]))))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(b5<<1)+uint32(_consts[3]))))
	aM = b5 * 12
	w = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[4])))
	gr = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[5])))
	if uint32(gr) <= uint32(w) {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[4]))) = w + ai
	gs = 0
	gt = *(*int32)(unsafe.Add(a, _consts[6]))
	gu = 254
	*(*uint8)(unsafe.Add(a, uint32(gt+int32(uint32(w)>>4)))) = uint8(gu)
	if ai == gs {
		I = w
		goto h
	}
	gv = 0
	gw = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, gw+w, gv, ai)
	I = w
	goto h
bX:
	gx = Fn2503(m, ai, 0)
	a = m.M
	I = gx
	goto h
bp:
	aN = I
	goto bq
br:
	cb = b9
	goto bs
J:
	gE = Fn2490(m, R)
	a = m.M
	cf = gE
	goto bw
bu:
	R = base.F64_convert_i32_s(aO)
	goto bv
by:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s+7)>>3))+uint32(_consts[74]))))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(cg<<1)+uint32(_consts[3]))))
	aP = cg * 12
	x = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[4])))
	gG = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[5])))
	if uint32(gG) <= uint32(x) {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[4]))) = x + aj
	gH = 0
	gI = *(*int32)(unsafe.Add(a, _consts[6]))
	gJ = 254
	*(*uint8)(unsafe.Add(a, uint32(gI+int32(uint32(x)>>4)))) = uint8(gJ)
	if aj == gH {
		J = x
		goto i
	}
	gK = 0
	gL = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, gL+x, gK, aj)
	J = x
	goto i
bY:
	gM = Fn2503(m, aj, 0)
	a = m.M
	J = gM
	goto i
bz:
	aQ = J
	goto bA
bB:
	cm = ck
	goto bC
bF:
	cw = cu
	goto bG
bH:
	cC = cA
	goto bI
bJ:
	aV = 2147483647
	goto bK
M:
	cO = aW + al
	cP = 2147483647
	if uint32(cO) < uint32(cP) {
		goto bZ
	}
	cQ = cP
b0:
	cR = ak + cQ
	*(*int32)(unsafe.Add(a, uint32(cR)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(cR))) = cH
	L = z + 1
	goto N
bM:
	cM = cK
	goto bN
bZ:
	cQ = cO
	goto b0
bQ:
	c0 = cY
	goto bR
bT:
	c7 = c5
	goto bU
aa:
	hk = 0
	hl = *(*int32)(unsafe.Add(a, _consts[0]))
	iQ = *(*float64)(unsafe.Add(a, _consts[62]))
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(hl+base.I32_trunc_sat_f64_u(iQ)+ar)+4)))
	k = hm
	goto l
ab:
	hs = 0
	ht = *(*int32)(unsafe.Add(a, _consts[0]))
	iT = *(*float64)(unsafe.Add(a, _consts[62]))
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(ht+base.I32_trunc_sat_f64_u(iT)+a6)+4)))
	a7 = hu
	goto ac
ad:
	hB = 0
	as = *(*int32)(unsafe.Add(a, _consts[70]))
	Fn1020(m, a8, 1)
	a = m.M
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	hC = *(*int32)(unsafe.Add(a, _consts[70]))
	iU = *(*float64)(unsafe.Add(a, _consts[72]))
	dh = hC<<3 + base.I32_trunc_sat_f64_u(iU)
	di = 2147483647
	if uint32(dh) < uint32(di) {
		goto b1
	}
	dj = di
b2:
	dk = at + dj
	*(*int32)(unsafe.Add(a, uint32(dk)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(dk))) = h
	hD = 0
	hE = *(*int32)(unsafe.Add(a, _consts[70]))
	a9 = 1
	*(*int32)(unsafe.Add(a, _consts[70])) = hE + a9
	hF = *(*int32)(unsafe.Add(a, _consts[65]))
	dl = Fn1178(m, as, a9, base.B2i32(hF&144 == hD))
	a = m.M
	if a9 < dl {
		goto P
	}
	iV = *(*float64)(unsafe.Add(a, _consts[72]))
	dm = at + base.I32_trunc_sat_f64_u(iV) + as<<3
	hG = *(*int32)(unsafe.Add(a, uint32(dm)))
	if hG != h {
		goto P
	}
	hH = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	if hH == h {
		goto b3
	}
P:
	hI = 0
	dn = Fn1018(m, 2, hI)
	a = m.M
	iW = *(*float64)(unsafe.Add(a, _consts[64]))
	do = at + dn*24 + base.I32_trunc_sat_f64_u(iW)
	*(*int32)(unsafe.Add(a, uint32(do)+8)) = dl
	*(*int32)(unsafe.Add(a, uint32(do)+4)) = as
	dr = dn
	goto af
b1:
	dj = dh
	goto b2
b3:
	*(*int32)(unsafe.Add(a, _consts[70])) = as
	dp = at
	goto ae
ag:
	hZ = *(*int32)(unsafe.Add(a, uint32(av)+20))
	*(*int32)(unsafe.Add(a, uint32(au+hZ*24+dv)+16)) = ba
	goto ah
ai:
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(dw+N)+4)))
	dx = h4
	goto aj
}
func Fn1268(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, bq, eB, eC, eD, eE, eF, eG, eH, br, e, bs, eI, eJ, eK, eL int64
	var bt, bu, eM, eN, bv, eO, eP, eQ, eR, eS, eT, bw, bx, eU, eV, eW int64
	var eX, eY, eZ, e0, av, by, e1, bz, bA, aw, e2, e3, e4, e5, bB, bC int64
	var bD, bE, bF, e6, e7, e8, e9, bG, bH, fa, fb, bI, fc, fd, bJ, fe int64
	var ff, fg, fh, A, bK, fi, fj, fk, fl, fm, fn, fo, bL, bM, fp, fq int64
	var fr, fs, B, bN, ft, fu, fv, bO, fw, fx, fy, fz, fA, bP, fB, fC int64
	var ax, fD, fE, fF, fG, bQ, fH, fI, fJ, fK, fL, fM, bR, ay, fN, fO int64
	var bS, bT, az, bU, aA, bV, bW, U, bX, bY, bZ, fP, aB, fQ, fR, fS int64
	var fT, b0, aC, fU, fV, b1, b2, aD, b3, aE, b4, b5, V, b6, b7, b8 int64
	var fW, b9, C, ca, fX, fY, fZ, f0, f1, f2, f3 int64
	var f4, b, aF, f5, cb, f6, aG, cc, f7, c, i, n, j, f8, aH, D int32
	var cd, ce, cf, cg, W, ch, f9, ga, ci, cj, E, aI, gb, ck, gc, cl int32
	var cm, gd, cn, X, ge, aJ, aK, Y, co, cp, gf, Z, aL, aa, gg, cq int32
	var F, cr, cs, gh, ct, cu, gi, cv, aM, gj, gk, cw, aN, cx, cy, G int32
	var cz, gl, gm, aO, aP, aQ, gn, cA, gp, s, gq, cB, cC, gr, gs, gt int32
	var ab, aR, gu, gv, cD, cE, cF, cG, cH, ac, gw, aS, aT, gx, cI, cJ int32
	var gy, ad, cK, gz, cL, cM, gA, cN, aU, gB, cO, gC, gD, gE, cP, gF int32
	var gG, cQ, gH, gI, gJ, gK, gL, o, cR, cS, H, d, ae, gM, aV, I int32
	var cT, af, cU, gN, gO, cV, cW, J, aW, gP, cX, gQ, cY, cZ, gR, c0 int32
	var ag, gS, aX, aY, ah, c1, c2, gT, ai, aZ, aj, gU, c3, K, c4, c5 int32
	var gV, c6, c7, gW, c8, a0, gX, gY, c9, a1, da, db, L, dc, gZ, g0 int32
	var a2, a3, a4, g1, dd, g2, t, g3, de, df, a5, dg, g4, g5, g6, ak int32
	var a6, g7, g8, dh, di, dj, dk, dl, al, g9, a7, a8, ha, dm, dn, hb int32
	var am, do, hc, dp, dq, hd, p, q, dr, a9, ba, he, hf, hg, hh, hi int32
	var hj, ds, dt, du, hk, hl, f, hm, dv, hn, dw, dx, ho, hp, bb, k int32
	var an, hq, hr, hs, dy, dz, dA, ht, dB, dC, dD, hu, dE, hv, dF, dG int32
	var dH, dI, hw, dJ, dK, dL, dM, dN, dO, N, bc, dP, dQ, dR, ao, dS int32
	var bd, be, hx, hy, hz, hA, hB, hC, dT, dU, dV, hD, hE, g, hF, dW int32
	var hG, dX, dY, dZ, hH, hI, hJ, d0, hK, d1, hL, hM, hN, d2, hO, hP int32
	var hQ, d3, hR, hS, u, O, hT, hU, hV, bf, hW, ap, bg, v, hX, hY int32
	var hZ, h0, h1, aq, h2, h3, h4, h5, h6, h7, d4, d5, d6, d7, d8, ar int32
	var bh, d9, ea, eb, bi, h8, P, l, as, h9, ec, ia, ed, ib, ee, ef int32
	var ic, id, w, Q, ie, ig, ih, bj, ii, at, bk, x, ij, ik, il, im int32
	var in, au, io, ip, iq, ir, is, it, eg, eh, ei, ej, ek, R, iu, el int32
	var em, en, eo, bl, iv, iw, ix, iy, iz, iA, ep, eq, er, iB, es, et int32
	var iC int32
	var bm, eu, ev, h, iD, S, y, iE, iF, ew, iG, bn, bo, bp, iH, T float64
	var z, ex, iI, iJ, ey, iK, iL, ez, iM, eA, iN float64
	_, _, _, _, _, _, _ = hP, hU, h2, h5, ig, io, ir
	r = 0
	f4 = m.G0
	b = f4 - 704
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = r
	bm = *(*float64)(unsafe.Add(a, uint32(l1)))
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aF = base.I32_wrap_i64(bq)
	if aF != 6 {
		goto G
	}
	eB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = eC
	Fn1129(m, b+688, b+560)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto b
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+696))
	eu = *(*float64)(unsafe.Add(a, uint32(b)+688))
	br = eD
	ev = eu
	aG = base.I32_trunc_sat_f64_u(eu)
	cc = 65536
H:
	f7 = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	i = c + aG
	n = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	j = cc | n
	e = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	h = *(*float64)(unsafe.Add(a, uint32(l2)))
	if aG == f7 {
		goto d
	}
	if n != 0 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = br
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = ev
	f8 = *(*int32)(unsafe.Add(a, uint32(i)))
	aH = f8 * 20
	D = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cd = aH + D
	if base.I32_wrap_i64(e) != 5 {
		goto J
	}
	if aH < 1 {
		goto d
	}
	ce = base.I32_trunc_sat_f64_u(h)
	cf = 2147483647
	if uint32(ce) < uint32(cf) {
		goto K
	}
	cg = cf
L:
	W = D
M:
	ch = c + W
	f9 = *(*int32)(unsafe.Add(a, uint32(ch+4)))
	if f9 != cg {
		goto N
	}
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(ch+18))))
	if ga&255 == 5 {
		s = W
		goto e
	}
N:
	ci = W + 20
	if ci < cd {
		W = ci
		goto M
	}
d:
	if n != 0 {
		goto f
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eT
	Fn1139(m, l0, b+16, b, l3)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto b
	}
a:
	m.G0 = b + 704
	return
G:
	cb = base.I32_trunc_sat_f64_u(bm)
	if cb == 0 {
		goto O
	}
	if aF == 7 {
		br = bq
		ev = bm
		aG = cb
		cc = 0
		goto H
	}
O:
	eE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eH
	Fn1139(m, l0, b+592, b+576, l3)
	a = m.M
	f6 = m.ExcPending
	if f6 == 0 {
		goto a
	}
b:
	return
g:
	l = P + -1
	as = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	if n == 0 {
		el = as
		goto l
	}
	h9 = *(*int32)(unsafe.Add(a, _consts[57]))
	if as != 0 {
		goto P
	}
	ec = i + 12
Q:
	ia = *(*int32)(unsafe.Add(a, uint32(ec)))
	if as != 0 {
		goto R
	}
	ed = 20
S:
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(c+ia+l*ed+16))))
	if ib&1 != 0 {
		ee = -2
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c+l4+n<<2&28))) = l | n<<16
	ee = -3
T:
	ef = *(*int32)(unsafe.Add(a, _consts[75]))
	if ef != 0 {
		eg = ef
		goto m
	}
	ic = 0
	id = m.G0
	w = id - 32
	m.G0 = w
	Q = 81920
n:
	ie = *(*int32)(unsafe.Add(a, _consts[12]))
	if ie != 0 {
		goto U
	}
	Fn2505(m)
	a = m.M
	goto n
f:
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bw
	if aF != 6 {
		goto V
	}
	bx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bx
	eU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eU
	cO = base.I32_wrap_i64(bx)
	if cO == 7 {
		goto o
	}
	if cO != 33 {
		goto W
	}
	eV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eW
	Fn1131(m, b+672, b+384)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto b
	}
	eX = *(*int64)(unsafe.Add(a, uint32(b)+680))
	iE = *(*float64)(unsafe.Add(a, uint32(b)+672))
	ew = iE
	av = eX
X:
	if base.I32_wrap_i64(av) == 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = av
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = ew
Y:
	by = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = by
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = e1
	iG = *(*float64)(unsafe.Add(a, uint32(b)+640))
	bo = iG
	aw = by
Z:
	if base.I32_wrap_i64(aw) != 7 {
		goto q
	}
	if base.I32_trunc_sat_f64_u(bo) != 0 {
		goto aa
	}
q:
	e2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e5
	Fn1139(m, l0, b+48, b+32, l3)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto b
	}
	goto a
r:
	if base.F64_lt(y, float64(0)) != 0 {
		goto ab
	}
	cN = 2147483647
ac:
	if base.F64_ne(y, y) != 0 {
		goto ad
	}
	aU = cN
ae:
	if aU != 0 {
		P = aU
		goto g
	}
	goto d
I:
	if base.I32_wrap_i64(e) != 5 {
		goto af
	}
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if cC == 0 {
		goto f
	}
	gr = 0
	gs = *(*int32)(unsafe.Add(a, _consts[57]))
	gt = *(*int32)(unsafe.Add(a, uint32(c+gs+n*24)+8))
	ab = gt + c + 17
	aR = gr
ag:
	gu = *(*int32)(unsafe.Add(a, uint32(ab+-5)))
	if gu != base.I32_trunc_sat_f64_u(h) {
		goto ah
	}
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if gv&255 == 5 {
		goto ai
	}
ah:
	cD = aR + 1
	if cC != cD {
		ab = ab + 12
		aR = cD
		goto ag
	}
	goto d
e:
	if s == 0 {
		goto d
	}
	gq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	y = base.F64_add(base.F64_div(base.F64_convert_i32_s(s-gq), float64(20)), float64(1))
	if base.F64_gt(y, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(y, float64(2.147483648e+09)) == 0 {
		goto r
	}
	cB = base.I32_trunc_sat_f64_s(y)
	if cB != 0 {
		P = cB
		goto g
	}
	goto d
J:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if cj&8 != 0 {
		goto aj
	}
	if aH < 1 {
		goto d
	}
	E = D
ak:
	aI = c + E
	gb = *(*int32)(unsafe.Add(a, uint32(aI)))
	if gb != l3 {
		goto al
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	if ck == base.I32_trunc_sat_f64_u(h) {
		s = E
		goto e
	}
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(aI+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(ck)
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bs
	eI = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eJ
	gc = Fn2594(m, b+464, b+448)
	a = m.M
	if gc != 0 {
		s = E
		goto e
	}
al:
	cl = E + 20
	if cl < cd {
		E = cl
		goto ak
	}
	goto d
K:
	cg = ce
	goto L
aj:
	if cj&32 == 0 {
		goto am
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eL
	cm = b + 688
	gd = 0
	cn = *(*int32)(unsafe.Add(a, _consts[0]))
	iD = *(*float64)(unsafe.Add(a, uint32(b+512)))
	X = cn + base.I32_trunc_sat_f64_u(iD)
	ge = *(*int32)(unsafe.Add(a, uint32(X)+12))
	aJ = cn + ge
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+19)))
	Y = aK & 31
	co = *(*int32)(unsafe.Add(a, uint32(X)))
	cp = int32(1) << (uint(aK) % 32)
	if cp < 16 {
		Z = gd
		goto s
	}
	if 15 < uint32(Y) {
		goto an
	}
	S = base.F64_convert_i32_u(int32(5) << (uint(Y) % 32))
ao:
	if base.F64_gt(S, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(S, float64(2.147483648e+09)) == 0 {
		goto t
	}
	Z = base.I32_trunc_sat_f64_s(S)
s:
	aL = int32(int64(aJ) + int64(int32(20)<<(uint(aK)%32)))
	if Z == 0 {
		goto ap
	}
	base.MemoryFill(m, aL, int32(0), Z)
ap:
	if co < 1 {
		goto aq
	}
	aa = 0
ar:
	gg = *(*int32)(unsafe.Add(a, uint32(aJ+aa*20)))
	cq = gg
as:
	F = cq & int32(int64(int32(2)<<(uint(Y)%32))+int64(int32(-1)))
	if cp < 32769 {
		goto at
	}
	cr = 2
	cs = aL + int32(uint32(F)>>(uint(cr)%32))*20 + F<<(uint(cr)%32)&12
	gh = *(*int32)(unsafe.Add(a, uint32(cs)))
	if gh != 0 {
		goto u
	}
	ct = aa + 1
	*(*int32)(unsafe.Add(a, uint32(cs))) = ct
	aM = ct
au:
	if aM != co {
		aa = aM
		goto ar
	}
aq:
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(cm))) = bt
	*(*int64)(unsafe.Add(a, uint32(cm)+8)) = bt
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(X)+4)))
	gk = gj & 223
	*(*uint8)(unsafe.Add(a, uint32(X)+4)) = uint8(gk)
am:
	cw = c + D
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+19)))
	cx = int32(int64(cw) + int64(int32(20)<<(uint(aN)%32)))
	cy = l3
av:
	G = cy & int32(int64(int32(2)<<(uint(aN)%32))+int64(int32(-1)))
	if int32(1)<<(uint(aN)%32) < 32769 {
		goto aw
	}
	cz = 2
	gl = *(*int32)(unsafe.Add(a, uint32(cx+int32(uint32(G)>>(uint(cz)%32))*20+G<<(uint(cz)%32)&12)))
	aO = gl
ax:
	if aO == 0 {
		goto d
	}
	aP = D + -20 + aO*20
	aQ = c + aP
	gn = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if gn != l3 {
		goto ay
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if cA == base.I32_trunc_sat_f64_u(h) {
		s = aP
		goto e
	}
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(aQ)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(cA)
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bu
	eM = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eN
	gp = Fn2594(m, b+496, b+480)
	a = m.M
	if gp != 0 {
		s = aP
		goto e
	}
ay:
	cy = G + 1
	goto av
t:
	gf = Fn2490(m, S)
	a = m.M
	Z = gf
	goto s
an:
	S = base.F64_convert_i32_s(int32(10) << (uint(Y) % 32))
	goto ao
az:
	cv = aa + 1
	*(*uint16)(unsafe.Add(a, uint32(cu))) = uint16(cv)
	aM = cv
	goto au
u:
	cq = F + 1
	goto as
at:
	cu = aL + F>>3*20 + F<<1&14
	gi = int32(*(*uint16)(unsafe.Add(a, uint32(cu))))
	if gi == 0 {
		goto az
	}
	goto u
aw:
	gm = int32(*(*uint16)(unsafe.Add(a, uint32(cx+G>>3*20+G<<1&14))))
	aO = gm
	goto ax
ai:
	P = aR + 1
	goto g
af:
	if n == 1 {
		goto f
	}
	cE = *(*int32)(unsafe.Add(a, _consts[57]))
	cF = n * 24
	cG = cE + cF
	cH = c + cG
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(cH)+6)))
	if 11 < uint32(ac) {
		goto aA
	}
	if ac == 0 {
		goto f
	}
	gw = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	aS = c + gw + 8
	aT = 0
aB:
	gx = *(*int32)(unsafe.Add(a, uint32(aS)))
	if gx == l3 {
		goto aC
	}
	cI = aT + 1
	if ac != cI {
		aS = aS + 12
		aT = cI
		goto aB
	}
	goto d
v:
	gz = *(*int32)(unsafe.Add(a, uint32(c+cK+cF)+8))
	cL = c + gz + ad*12
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	if cM == base.I32_trunc_sat_f64_u(h) {
		P = ad
		goto g
	}
	bv = int64(*(*uint8)(unsafe.Add(a, uint32(cL+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(cM)
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bv
	eO = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eP
	gA = Fn2594(m, b+544, b+528)
	a = m.M
	if gA != 0 {
		P = ad
		goto g
	}
	goto d
aC:
	ad = aT + 1
	cK = cE
	goto v
aA:
	cJ = Fn1585(m, cG, ac, l3)
	a = m.M
	if cJ == 0 {
		goto f
	}
	gy = *(*int32)(unsafe.Add(a, _consts[57]))
	ad = cJ
	cK = gy
	goto v
ab:
	cN = -2147483648
	goto ac
ad:
	aU = 0
	goto ae
aa:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bB
	o = base.I32_trunc_sat_f64_u(h)
	cR = 2147483647
	if uint32(o) < uint32(cR) {
		goto aD
	}
	cS = cR
aE:
	bD = e & 4294967295
	bp = bo
	bE = aw
aF:
	H = base.I32_trunc_sat_f64_u(bp)
	if H == 0 {
		goto c
	}
	d = c + H
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if ae != 0 {
		goto aG
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bE
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = bp
	gM = *(*int32)(unsafe.Add(a, uint32(d)))
	aV = gM * 20
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cT = aV + I
	if bD != 5 {
		goto aH
	}
	if aV < 1 {
		goto c
	}
	af = I
aI:
	cU = c + af
	gN = *(*int32)(unsafe.Add(a, uint32(cU+4)))
	if gN != cS {
		goto aJ
	}
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(cU+18))))
	if gO&255 == 5 {
		t = af
		goto h
	}
aJ:
	cV = af + 20
	if cV < cT {
		af = cV
		goto aI
	}
c:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bO
	fw = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fw
	dZ = base.I32_wrap_i64(bO)
	if dZ == 7 {
		goto w
	}
	if dZ != 33 {
		goto aK
	}
	fx = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fy
	Fn1131(m, b+672, b+144)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto b
	}
x:
	fC = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fC
	ax = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ax
	d1 = base.I32_wrap_i64(ax)
	if d1 != 0 {
		goto aL
	}
	hL = Fn1328(m)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(hL)
	bQ = 7
aM:
	ez = *(*float64)(unsafe.Add(a, uint32(b)+640))
	d2 = base.I32_trunc_sat_f64_u(ez)
	if d2 == 0 {
		goto aN
	}
	iM = *(*float64)(unsafe.Add(a, uint32(b)+608))
	if d2 != base.I32_trunc_sat_f64_u(iM) {
		goto aO
	}
aN:
	fH = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fK
	Fn1269(m, b+688, b+80, b+64)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto b
	}
	hP = 0
	hQ = *(*int32)(unsafe.Add(a, _consts[76]))
	d3 = *(*int32)(unsafe.Add(a, _consts[75]))
	if d3 != 0 {
		d4 = d3
		goto y
	}
	hR = 0
	hS = m.G0
	u = hS - 32
	m.G0 = u
	O = 81920
z:
	hT = *(*int32)(unsafe.Add(a, _consts[12]))
	if hT != 0 {
		goto aP
	}
	Fn2505(m)
	a = m.M
	goto z
V:
	cQ = c + base.I32_trunc_sat_f64_u(bm)
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+5)))
	switch gH {
	case 0:
		goto aQ
	default:
		goto q
	case 7:
		goto aR
	}
p:
	Fn1412(m, b+688, 6)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto b
	}
	goto Y
o:
	iF = *(*float64)(unsafe.Add(a, uint32(b)+688))
	cP = c + base.I32_trunc_sat_f64_u(iF)
	e0 = int64(*(*uint8)(unsafe.Add(a, uint32(cP)+5)))
	gF = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	ew = base.F64_convert_i32_s(gF)
	av = e0
	goto X
W:
	eY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eZ
	Fn1129(m, b+688, b+368)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto b
	}
	gE = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if gE != 7 {
		goto p
	}
	goto o
A:
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = bn
	bo = bn
	aw = bA
	goto Z
aR:
	bz = 7
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bz
	gK = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	bn = base.F64_convert_i32_s(gK)
	bA = bz
	goto A
aQ:
	gI = Fn1328(m)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 7
	bn = base.F64_convert_i32_u(gI)
	bA = 7
	goto A
aD:
	cS = o
	goto aE
i:
	if p < 65536 {
		goto aS
	}
	q = p + -1
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if dr != 0 {
		goto aT
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ba = q * 20
	he = int32(*(*uint8)(unsafe.Add(a, uint32(c+a9+ba+16))))
	if he&1 == 0 {
		goto aU
	}
	ds = a9
	dt = ba + 8
aV:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 6
	du = *(*int32)(unsafe.Add(a, uint32(c+dt+ds)))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(du)
	if du != 0 {
		goto aW
	}
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bJ
	*(*int64)(unsafe.Add(a, uint32(l0))) = bJ
	goto a
aG:
	if bD != 5 {
		goto aX
	}
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if dg == 0 {
		goto c
	}
	g4 = 0
	g5 = *(*int32)(unsafe.Add(a, _consts[57]))
	g6 = *(*int32)(unsafe.Add(a, uint32(c+g5+ae*24)+8))
	ak = c + 17 + g6
	a6 = g4
aY:
	g7 = *(*int32)(unsafe.Add(a, uint32(ak+-5)))
	if g7 != o {
		goto aZ
	}
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if g8&255 == 5 {
		goto a0
	}
aZ:
	dh = a6 + 1
	if dg != dh {
		ak = ak + 12
		a6 = dh
		goto aY
	}
	goto c
h:
	if t == 0 {
		goto c
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	z = base.F64_add(base.F64_div(base.F64_convert_i32_s(t-g3), float64(20)), float64(1))
	if base.F64_gt(z, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(z, float64(2.147483648e+09)) == 0 {
		goto B
	}
	de = base.I32_trunc_sat_f64_s(z)
	if de == 0 {
		goto c
	}
	p = de
	goto i
aH:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if cW&8 != 0 {
		goto a1
	}
	if aV < 1 {
		goto c
	}
	J = I
a2:
	aW = c + J
	gP = *(*int32)(unsafe.Add(a, uint32(aW)))
	if gP != l3 {
		goto a3
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aW+4)))
	if cX == o {
		t = J
		goto h
	}
	bF = int64(*(*uint8)(unsafe.Add(a, uint32(aW+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(cX)
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bF
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e7
	gQ = Fn2594(m, b+272, b+256)
	a = m.M
	if gQ != 0 {
		t = J
		goto h
	}
a3:
	cY = J + 20
	if cY < cT {
		J = cY
		goto a2
	}
	goto c
a1:
	if cW&32 == 0 {
		goto a4
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e9
	cZ = b + 688
	gR = 0
	c0 = *(*int32)(unsafe.Add(a, _consts[0]))
	iH = *(*float64)(unsafe.Add(a, uint32(b+320)))
	ag = c0 + base.I32_trunc_sat_f64_u(iH)
	gS = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	aX = c0 + gS
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+19)))
	ah = aY & 31
	c1 = *(*int32)(unsafe.Add(a, uint32(ag)))
	c2 = int32(1) << (uint(aY) % 32)
	if c2 < 16 {
		ai = gR
		goto C
	}
	if 15 < uint32(ah) {
		goto a5
	}
	T = base.F64_convert_i32_u(int32(5) << (uint(ah) % 32))
a6:
	if base.F64_gt(T, float64(-2.147483649e+09)) == 0 {
		goto D
	}
	if base.F64_lt(T, float64(2.147483648e+09)) == 0 {
		goto D
	}
	ai = base.I32_trunc_sat_f64_s(T)
C:
	aZ = int32(int64(aX) + int64(int32(20)<<(uint(aY)%32)))
	if ai == 0 {
		goto a7
	}
	base.MemoryFill(m, aZ, int32(0), ai)
a7:
	if c1 < 1 {
		goto a8
	}
	aj = 0
a9:
	gU = *(*int32)(unsafe.Add(a, uint32(aX+aj*20)))
	c3 = gU
ba:
	K = c3 & int32(int64(int32(2)<<(uint(ah)%32))+int64(int32(-1)))
	if c2 < 32769 {
		goto bb
	}
	c4 = 2
	c5 = aZ + int32(uint32(K)>>(uint(c4)%32))*20 + K<<(uint(c4)%32)&12
	gV = *(*int32)(unsafe.Add(a, uint32(c5)))
	if gV != 0 {
		goto E
	}
	c6 = aj + 1
	*(*int32)(unsafe.Add(a, uint32(c5))) = c6
	a0 = c6
bc:
	if a0 != c1 {
		aj = a0
		goto a9
	}
a8:
	bG = 0
	*(*int64)(unsafe.Add(a, uint32(cZ))) = bG
	*(*int64)(unsafe.Add(a, uint32(cZ)+8)) = bG
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+4)))
	gY = gX & 223
	*(*uint8)(unsafe.Add(a, uint32(ag)+4)) = uint8(gY)
a4:
	c9 = c + I
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c9)+19)))
	da = int32(int64(c9) + int64(int32(20)<<(uint(a1)%32)))
	db = l3
bd:
	L = db & int32(int64(int32(2)<<(uint(a1)%32))+int64(int32(-1)))
	if int32(1)<<(uint(a1)%32) < 32769 {
		goto be
	}
	dc = 2
	gZ = *(*int32)(unsafe.Add(a, uint32(da+int32(uint32(L)>>(uint(dc)%32))*20+L<<(uint(dc)%32)&12)))
	a2 = gZ
bf:
	if a2 == 0 {
		goto c
	}
	a3 = I + -20 + a2*20
	a4 = c + a3
	g1 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if g1 != l3 {
		goto bg
	}
	dd = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if dd == o {
		t = a3
		goto h
	}
	bH = int64(*(*uint8)(unsafe.Add(a, uint32(a4)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(dd)
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bH
	fa = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fb
	g2 = Fn2594(m, b+304, b+288)
	a = m.M
	if g2 != 0 {
		t = a3
		goto h
	}
bg:
	db = L + 1
	goto bd
D:
	gT = Fn2490(m, T)
	a = m.M
	ai = gT
	goto C
a5:
	T = base.F64_convert_i32_s(int32(10) << (uint(ah) % 32))
	goto a6
bh:
	c8 = aj + 1
	*(*uint16)(unsafe.Add(a, uint32(c7))) = uint16(c8)
	a0 = c8
	goto bc
E:
	c3 = K + 1
	goto ba
bb:
	c7 = aZ + K>>3*20 + K<<1&14
	gW = int32(*(*uint16)(unsafe.Add(a, uint32(c7))))
	if gW == 0 {
		goto bh
	}
	goto E
be:
	g0 = int32(*(*uint16)(unsafe.Add(a, uint32(da+L>>3*20+L<<1&14))))
	a2 = g0
	goto bf
B:
	if base.F64_lt(z, float64(0)) != 0 {
		goto bi
	}
	df = 2147483647
bj:
	if base.F64_ne(z, z) != 0 {
		goto bk
	}
	a5 = df
bl:
	if a5 == 0 {
		goto c
	}
	p = a5
	goto i
bi:
	df = -2147483648
	goto bj
bk:
	a5 = 0
	goto bl
a0:
	p = a6 + 1
	goto i
aX:
	if ae == 1 {
		goto c
	}
	di = *(*int32)(unsafe.Add(a, _consts[57]))
	dj = ae * 24
	dk = di + dj
	dl = c + dk
	al = int32(*(*uint16)(unsafe.Add(a, uint32(dl)+6)))
	if 11 < uint32(al) {
		goto bm
	}
	if al == 0 {
		goto c
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(dl)+8))
	a7 = c + g9 + 8
	a8 = 0
bn:
	ha = *(*int32)(unsafe.Add(a, uint32(a7)))
	if ha == l3 {
		goto bo
	}
	dm = a8 + 1
	if al != dm {
		a7 = a7 + 12
		a8 = dm
		goto bn
	}
	goto c
F:
	hc = *(*int32)(unsafe.Add(a, uint32(c+do+dj)+8))
	dp = c + hc + am*12
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	if dq == o {
		p = am
		goto i
	}
	bI = int64(*(*uint8)(unsafe.Add(a, uint32(dp+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(dq)
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bI
	fc = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fd
	hd = Fn2594(m, b+352, b+336)
	a = m.M
	if hd == 0 {
		goto c
	}
	p = am
	goto i
bo:
	am = a8 + 1
	do = di
	goto F
bm:
	dn = Fn1585(m, dk, al, l3)
	a = m.M
	if dn == 0 {
		goto c
	}
	hb = *(*int32)(unsafe.Add(a, _consts[57]))
	am = dn
	do = hb
	goto F
aS:
	iJ = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if H == base.I32_trunc_sat_f64_u(iJ) {
		bb = -1
		goto bp
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fo
	Fn1269(m, b+688, b+240, b+224)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto b
	}
	hp = *(*int32)(unsafe.Add(a, _consts[76]))
	bb = hp
bp:
	k = p + -1
	an = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if an != 0 {
		goto bq
	}
	hq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dy = c + hq + k*20
	dz = 0
br:
	dA = b + 688
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(dy+16))))
	if ht&1 != 0 {
		goto bs
	}
	dB = dz
bt:
	if an != 0 {
		goto bu
	}
	dC = 0
bv:
	dD = dC | k
	hu = 0
	dE = *(*int32)(unsafe.Add(a, _consts[75]))
	if dE == hu {
		goto bw
	}
	hv = *(*int32)(unsafe.Add(a, _consts[0]))
	dJ = dE
	dK = hv
bx:
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(dA))) = bL
	*(*int64)(unsafe.Add(a, uint32(dA)+8)) = bL
	dL = 15
	dM = l3 ^ j<<(uint(dL)%32)
	dN = (int32(uint32(dM)>>(uint(dL)%32)) ^ dM) * -2048144777
	dO = (int32(uint32(dN)>>13) ^ dN) * -1028477379
	N = dK + dJ + (int32(uint32(dO)>>16)^dO)&4095*20
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = dD
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(N))) = j
	bc = l4 + 32
	dP = *(*int32)(unsafe.Add(a, uint32(c+bc)))
	if dP != 0 {
		goto by
	}
	dQ = bc
bz:
	if dP != j {
		goto bA
	}
	dR = bc
bB:
	ao = c + dR
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = dD
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(ao))) = j
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if dS != 0 {
		goto bC
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	be = k * 20
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(c+bd+be+16))))
	if hx&1 == 0 {
		goto bD
	}
	dT = bd
	dU = be + 8
bE:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 6
	dV = *(*int32)(unsafe.Add(a, uint32(c+dU+dT)))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(dV)
	if dV != 0 {
		goto bF
	}
	bM = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bM
	*(*int64)(unsafe.Add(a, uint32(l0))) = bM
	goto a
bG:
	hn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dw = c + hn
	dx = q << 3
	fk = int64(*(*uint8)(unsafe.Add(a, uint32(dw+q+dx&-64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fk
	iI = *(*float64)(unsafe.Add(a, uint32(dw+dx+q&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = iI
	goto a
aU:
	hl = m.G0
	f = hl - 48
	m.G0 = f
	hm = *(*int32)(unsafe.Add(a, _consts[0]))
	dv = hm + (a9 + ba)
	ex = *(*float64)(unsafe.Add(a, uint32(dv)+8))
	A = int64(*(*uint8)(unsafe.Add(a, uint32(dv)+17)))
	if A != 58 {
		goto bH
	}
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = A
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = ex
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = A
	bK = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = bK
	*(*int64)(unsafe.Add(a, uint32(f))) = bK
	Fn2591(m, f+32, f)
	a = m.M
	fi = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fj
bI:
	m.G0 = f + 48
	goto a
aT:
	hf = 0
	hg = *(*int32)(unsafe.Add(a, _consts[57]))
	hh = *(*int32)(unsafe.Add(a, uint32(c+hg+dr*24)+8))
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(c+hh+q*12+16))))
	if hi&1 == hf {
		goto bG
	}
	hj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ds = hj
	dt = q<<3 + q&-8 + 8
	goto aV
aW:
	fe = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fh
	Fn1693(m, l0, b+176, b+160)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto b
	}
	goto a
bH:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*float64)(unsafe.Add(a, uint32(l0))) = ex
	goto bI
bq:
	hr = *(*int32)(unsafe.Add(a, _consts[57]))
	hs = *(*int32)(unsafe.Add(a, uint32(c+hr+an*24)+8))
	dy = c + hs + k*12
	dz = an << 16
	goto br
bs:
	dB = 0
	goto bt
bu:
	dC = dB
	goto bv
bw:
	dF = 0
	dG = 81920
	dH = Fn2503(m, dG, dF)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[75])) = dH
	dI = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, dH+dI, dF, dG)
	hw = *(*int32)(unsafe.Add(a, _consts[75]))
	dJ = hw
	dK = dI
	goto bx
by:
	dQ = l4 + 48
	goto bz
bA:
	dR = dQ
	goto bB
bJ:
	hG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dX = c + hG
	dY = k << 3
	fv = int64(*(*uint8)(unsafe.Add(a, uint32(dX+k+dY&-64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fv
	iK = *(*float64)(unsafe.Add(a, uint32(dX+dY+k&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = iK
	goto a
bD:
	hE = m.G0
	g = hE - 48
	m.G0 = g
	hF = *(*int32)(unsafe.Add(a, _consts[0]))
	dW = hF + (bd + be)
	ey = *(*float64)(unsafe.Add(a, uint32(dW)+8))
	B = int64(*(*uint8)(unsafe.Add(a, uint32(dW)+17)))
	if B != 58 {
		goto bK
	}
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = B
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = ey
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = B
	bN = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = bN
	*(*int64)(unsafe.Add(a, uint32(g))) = bN
	Fn2591(m, g+32, g)
	a = m.M
	ft = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fu
bL:
	m.G0 = g + 48
	goto a
bC:
	hy = 0
	hz = *(*int32)(unsafe.Add(a, _consts[57]))
	hA = *(*int32)(unsafe.Add(a, uint32(c+hz+dS*24)+8))
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(c+hA+k*12+16))))
	if hB&1 == hy {
		goto bJ
	}
	hC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dT = hC
	dU = k<<3 + k&-8 + 8
	goto bE
bF:
	fp = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fs
	Fn1693(m, l0, b+208, b+192)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto b
	}
	goto a
bK:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*float64)(unsafe.Add(a, uint32(l0))) = ey
	goto bL
w:
	iL = *(*float64)(unsafe.Add(a, uint32(b)+688))
	d0 = c + base.I32_trunc_sat_f64_u(iL)
	fB = int64(*(*uint8)(unsafe.Add(a, uint32(d0)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fB
	hK = *(*int32)(unsafe.Add(a, uint32(d0)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_s(hK)
	goto x
aK:
	fz = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fA
	Fn1129(m, b+688, b+128)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto b
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if hJ == 7 {
		goto w
	}
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bP
	goto x
aL:
	if d1 == 7 {
		bQ = ax
		goto aM
	}
	fD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fG
	Fn1139(m, l0, b+112, b+96, l3)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto b
	}
	goto a
aO:
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fR
	bp = ez
	bE = bQ
	goto aF
y:
	d5 = 15
	d6 = j<<(uint(d5)%32) ^ l3
	d7 = (int32(uint32(d6)>>(uint(d5)%32)) ^ d6) * -2048144777
	d8 = (int32(uint32(d7)>>13) ^ d7) * -1028477379
	ar = c + d4 + (int32(uint32(d8)>>16)^d8)&4095*20
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = hQ
	*(*int64)(unsafe.Add(a, uint32(ar)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(ar))) = j
	bh = l4 + 32
	d9 = *(*int32)(unsafe.Add(a, uint32(c+bh)))
	if d9 != 0 {
		goto bM
	}
	ea = bh
bN:
	if d9 != j {
		goto bO
	}
	eb = bh
bP:
	bi = c + eb
	h8 = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = h8
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(bi)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(bi))) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(l0))) = aB
	goto a
bQ:
	*(*int32)(unsafe.Add(a, _consts[75])) = aq
	h6 = 0
	base.MemoryFill(m, c+aq, h6, int32(81920))
	h7 = *(*int32)(unsafe.Add(a, _consts[75]))
	d4 = h7
	goto y
bR:
	h2 = 0
	h3 = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(u+16))) = h3
	*(*int32)(unsafe.Add(a, uint32(u))) = O
	fP = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = int64(uint64(fP) >> 20)
	h4 = *(*int32)(unsafe.Add(a, _consts[79]))
	h5 = Fn2475(m, h4, 16784746, u)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = u + 32
	goto bQ
bS:
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[4]))) = v + ap
	hY = *(*int32)(unsafe.Add(a, _consts[6]))
	hZ = -2
	*(*uint8)(unsafe.Add(a, uint32(hY+int32(uint32(v)>>4)))) = uint8(hZ)
	if ap == 0 {
		aq = v
		goto j
	}
	h0 = 0
	h1 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, h1+v, h0, ap)
	aq = v
	goto j
aP:
	hU = 0
	fL = *(*int64)(unsafe.Add(a, _consts[80]))
	fM = *(*int64)(unsafe.Add(a, _consts[81]))
	bR = fL + fM
	ay = int64(*(*uint32)(unsafe.Add(a, _consts[82])))
	fN = *(*int64)(unsafe.Add(a, _consts[83]))
	if fN < 51 {
		aA = ay
		goto bT
	}
	fO = *(*int64)(unsafe.Add(a, _consts[84]))
	bS = fO << 1
	bT = 134217728
	if bS < bT {
		goto bU
	}
	az = bT
bV:
	if ay < az {
		goto bW
	}
	bU = ay
bX:
	aA = bU
bT:
	bV = 134217728
	bW = int64(*(*uint32)(unsafe.Add(a, _consts[77])))
	if uint64(bW) < uint64(bV) {
		goto bY
	}
	U = 0
bZ:
	bX = 1048576
	if uint64(bX) < uint64(U) {
		goto b0
	}
	bY = bX
b1:
	if uint64(U) < uint64(aA) {
		goto b2
	}
	bZ = aA
b3:
	if bR < bZ {
		goto b4
	}
	*(*int64)(unsafe.Add(a, _consts[80])) = 0
	Fn2524(m, bR)
	a = m.M
b4:
	if uint32(O) < 8193 {
		goto b5
	}
	hV = Fn2525(m, O, hR)
	a = m.M
	aq = hV
	goto j
bU:
	az = bS
	goto bV
bW:
	bU = az
	goto bX
bY:
	U = int64(uint64(bV-bW) >> 2)
	goto bZ
b0:
	bY = U
	goto b1
b2:
	bZ = bY
	goto b3
b5:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(O+7)>>3))+uint32(_consts[74]))))
	hW = Fn2523(m, bf)
	a = m.M
	if hW == 0 {
		goto bR
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(bf<<1)+uint32(_consts[3]))))
	bg = bf * 12
	v = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[4])))
	hX = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[5])))
	if uint32(hX) <= uint32(v) {
		O = ap
		goto z
	}
	goto bS
bM:
	ea = l4 + 48
	goto bN
bO:
	eb = ea
	goto bP
l:
	em = el & 65535
	if em != 0 {
		goto b6
	}
	en = *(*int32)(unsafe.Add(a, uint32(i)+12))
	eo = l * 20
	bl = c + en + eo
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(bl+16))))
	if iv&1 == 0 {
		goto b7
	}
	ep = en
	eq = eo + 8
b8:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 6
	er = *(*int32)(unsafe.Add(a, uint32(c+eq+ep)))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(er)
	if er != 0 {
		goto b9
	}
	b9 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b9
	*(*int64)(unsafe.Add(a, uint32(l0))) = b9
	goto a
P:
	ec = c + h9 + as*24 + 8
	goto Q
R:
	ed = 12
	goto S
m:
	eh = 15
	ei = j<<(uint(eh)%32) ^ l3
	ej = (int32(uint32(ei)>>(uint(eh)%32)) ^ ei) * -2048144777
	ek = (int32(uint32(ej)>>13) ^ ej) * -1028477379
	R = c + eg + (int32(uint32(ek)>>16)^ek)&4095*20
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = base.I32_trunc_sat_f64_u(h)
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = ee
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(R))) = j
	iu = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	el = iu
	goto l
ca:
	*(*int32)(unsafe.Add(a, _consts[75])) = au
	is = 0
	base.MemoryFill(m, c+au, is, int32(81920))
	it = *(*int32)(unsafe.Add(a, _consts[75]))
	eg = it
	goto m
cb:
	io = 0
	ip = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(w+16))) = ip
	*(*int32)(unsafe.Add(a, uint32(w))) = Q
	fW = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = int64(uint64(fW) >> 20)
	iq = *(*int32)(unsafe.Add(a, _consts[79]))
	ir = Fn2475(m, iq, 16784746, w)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = w + 32
	goto ca
cc:
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[4]))) = x + at
	ik = *(*int32)(unsafe.Add(a, _consts[6]))
	il = -2
	*(*uint8)(unsafe.Add(a, uint32(ik+int32(uint32(x)>>4)))) = uint8(il)
	if at == 0 {
		au = x
		goto k
	}
	im = 0
	in = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, in+x, im, at)
	au = x
	goto k
U:
	ig = 0
	fS = *(*int64)(unsafe.Add(a, _consts[80]))
	fT = *(*int64)(unsafe.Add(a, _consts[81]))
	b0 = fS + fT
	aC = int64(*(*uint32)(unsafe.Add(a, _consts[82])))
	fU = *(*int64)(unsafe.Add(a, _consts[83]))
	if fU < 51 {
		aE = aC
		goto cd
	}
	fV = *(*int64)(unsafe.Add(a, _consts[84]))
	b1 = fV << 1
	b2 = 134217728
	if b1 < b2 {
		goto ce
	}
	aD = b2
cf:
	if aC < aD {
		goto cg
	}
	b3 = aC
ch:
	aE = b3
cd:
	b4 = 134217728
	b5 = int64(*(*uint32)(unsafe.Add(a, _consts[77])))
	if uint64(b5) < uint64(b4) {
		goto ci
	}
	V = 0
cj:
	b6 = 1048576
	if uint64(b6) < uint64(V) {
		goto ck
	}
	b7 = b6
cl:
	if uint64(V) < uint64(aE) {
		goto cm
	}
	b8 = aE
cn:
	if b0 < b8 {
		goto co
	}
	*(*int64)(unsafe.Add(a, _consts[80])) = 0
	Fn2524(m, b0)
	a = m.M
co:
	if uint32(Q) < 8193 {
		goto cp
	}
	ih = Fn2525(m, Q, ic)
	a = m.M
	au = ih
	goto k
ce:
	aD = b1
	goto cf
cg:
	b3 = aD
	goto ch
ci:
	V = int64(uint64(b4-b5) >> 2)
	goto cj
ck:
	b7 = V
	goto cl
cm:
	b8 = b7
	goto cn
cp:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Q+7)>>3))+uint32(_consts[74]))))
	ii = Fn2523(m, bj)
	a = m.M
	if ii == 0 {
		goto cb
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(bj<<1)+uint32(_consts[3]))))
	bk = bj * 12
	x = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[4])))
	ij = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[5])))
	if uint32(ij) <= uint32(x) {
		Q = at
		goto n
	}
	goto cc
b9:
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f3
	Fn1693(m, l0, b+432, b+416)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto b
	}
	goto a
cq:
	iB = *(*int32)(unsafe.Add(a, uint32(i)+12))
	es = c + iB
	et = l << 3
	fZ = int64(*(*uint8)(unsafe.Add(a, uint32(es+l+et&-64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fZ
	iN = *(*float64)(unsafe.Add(a, uint32(es+et+l&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = iN
	goto a
b7:
	eA = *(*float64)(unsafe.Add(a, uint32(bl)+8))
	C = int64(*(*uint8)(unsafe.Add(a, uint32(bl)+17)))
	if C != 58 {
		goto cr
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = C
	ca = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ca
	Fn2591(m, b+688, b+400)
	a = m.M
	fX = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fY
	goto a
b6:
	iw = 0
	ix = *(*int32)(unsafe.Add(a, _consts[57]))
	iy = *(*int32)(unsafe.Add(a, uint32(c+ix+em*24)+8))
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(c+iy+l*12+16))))
	if iz&1 == iw {
		goto cq
	}
	iA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ep = iA
	eq = l<<3 + l&-8 + 8
	goto b8
cr:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*float64)(unsafe.Add(a, uint32(l0))) = eA
	goto a
}
