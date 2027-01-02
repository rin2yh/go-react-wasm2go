package p154

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p153"
	"unsafe"
)

func Fn261(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bG, b, bH, bI, bJ, bK, bL, d, h, c, bM, bN, bO, i, j, bP int32
	var bQ, bR, bS, bT, bU, bV, k, l, bW, bX, bY, bZ, b0, b1, b2, b3 int32
	var n, o, b4, b5, b6, b7, b8, b9, ca, p, q, cb, cc, cd, ce, cf int32
	var cg, r, s, ch, ci, cj, ck, cl, t, u, cm, cn, co, v, w, cp int32
	var cq, cr, cs, ct, cu, cv, x, y, cw, cx, cy, cz, z, cA, cB, cC int32
	var cD, cE, A, cF, cG, cH, cI, B, C, cJ, cK, cL, cM, cN, D, cO int32
	var cP, cQ, E, cR, cS, cT, F, cU, cV, cW, G, cX, cY, cZ, H, c0 int32
	var c1, c2, I, c3, c4, c5, c6, c7, c8, c9, da, db, J, dc, dd, de int32
	var df int32
	var e, K, dg, dh, L, N, di, dj, dk, dl, O, dm, dn, P, Q, do int64
	var dp, R, S, dq, dr, T, U, ds, dt, V, W, du, dv, X, Y, dw int64
	var dx, Z, aa, dy, dz, ab, ac, dA, dB, ad, ae, dC, dD, af, ag, dE int64
	var dF, ah, ai, dG, dH, aj, ak, dI, dJ, al, am, dK, dL, an, ao, dM int64
	var dN, ap, aq, dO, dP, ar, as, dQ, dR, at, au, dS, dT, av, aw, dU int64
	var dV, ax, ay, dW, dX, az, aA, dY, dZ, aB, aC, d0, d1, aD, aE, d2 int64
	var d3, aF, aG, d4, d5, aH, aI, d6, d7, aJ, aK, d8, d9, aL, aM, ea int64
	var eb, aN, aO, ec, ed, aP, aQ, ee, ef, aR, aS, eg, eh, aT, aU, ei int64
	var ej, aV, aW, ek, el, aX, aY, em, en, aZ, a0, eo, ep, a1, a2, eq int64
	var er, a3, a4, es, et, a5, a6, eu, ev, a7, a8, ew, ex, a9, ba, ey int64
	var ez, bb, bc, eA, eB, bd, be, eC, eD, bf, bg, eE, eF, bh, bi, eG int64
	var eH, bj, bk, eI, eJ, bl, bm, eK, eL, bn, bo, eM, eN, bp, bq, eO int64
	var eP, br, eQ, eR, bs, eS, eT, eU, eV, eW, bt, bu, eX, eY, bv, eZ int64
	var e0, bw, bx, e1, e2, by, bz, bA, e3, f, e4, e5, e6, e7, e8, e9 int64
	var fa, fb, fc, fd, fe, ff, fg, fh, bB, bC, fi, fj int64
	var bD, bE, fk, fl, fm, g, bF, fn float64
	bG = m.G0
	b = bG - 4800
	m.G0 = b
	if 33030144 <= uint32(b+2752) {
		goto f
	}
	bH = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bH-(b+2752)) < 131073 {
		goto f
	}
	Fn8678(m, b+2752)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto d
	}
f:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = e
	K = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(K+-1) {
		goto g
	}
	bD = *(*float64)(unsafe.Add(a, uint32(l4)))
	bE = float64(0)
	if base.F64_gt(bD, bE)|base.F64_lt(bD, bE) != 1 {
		goto e
	}
h:
	dk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = dl
	Fn10157(m, b+2736, b+1808, 97528, 2665896)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+2744))
	if d|128 != 195 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	fk = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	c = h + base.I32_trunc_sat_f64_u(fk)
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	switch bM + -9 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	case 5:
		goto n
	case 6:
		goto o
	case 7:
		goto p
	case 8:
		goto q
	case 9:
		goto r
	case 10:
		goto s
	case 11:
		goto t
	default:
	case 13:
		goto u
	case 15:
		goto v
	case 16:
		goto w
	case 18:
		goto x
	case 19:
		goto y
	}
a:
	df = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if df == 0 {
		goto z
	}
	bB = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bB
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bB
	fi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fj
	Fn10004(m, l0, b+48, b+32)
	a = m.M
c:
	m.G0 = b + 4800
	return
d:
	return
e:
	bK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bK == 0 {
		goto A
	}
	L = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = L
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	di = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dj
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto c
g:
	if K == 0 {
		goto e
	}
	dg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = dh
	bJ = Fn10003(m, b+1824)
	a = m.M
	if bJ != 0 {
		goto h
	}
	goto e
A:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
b:
	bz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(bz == 0) == 0 {
		goto B
	}
	g = float64(1)
C:
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = g
	bF = float64(0)
	if base.F64_gt(g, bF)|base.F64_lt(g, bF) != 0 {
		goto D
	}
	J = h + l1
	fn = *(*float64)(unsafe.Add(a, uint32(J)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = fn
	bA = int64(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bA
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e3
	Fn10157(m, b+2688, b+160, 6328, 2666040)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto d
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e9
	Fn9876(m, b+1888, b+144, b+128, b+112, b+96)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto d
	}
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = fb
D:
	de = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if de == 0 {
		goto E
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ff
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto c
F:
	bx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bx
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e2
	by = 4681666635000446976
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bx
	db = Fn10130(m, b+256, b+240)
	a = m.M
	if db == 0 {
		goto a
	}
	goto b
G:
	bv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bv
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e0
	bw = 4681564380419063808
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bv
	da = Fn10130(m, b+352, b+336)
	a = m.M
	if da != 0 {
		goto b
	}
	goto a
H:
	bq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bq
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = eP
	br = 4681491262895816704
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bq
	c4 = Fn10130(m, b+1120, b+1104)
	a = m.M
	if c4 == 0 {
		goto a
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = eR
	Fn10157(m, b+1888, b+1088, 98312, 2665968)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto d
	}
	fl = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = fl
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bs
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = eS
	c6 = Fn10129(m, b+1072, 107400, 9)
	a = m.M
	if c6 != 0 {
		goto b
	}
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = eU
	c7 = Fn10129(m, b+1056, 100312, 11)
	a = m.M
	if c7 != 0 {
		goto b
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = eW
	c8 = Fn10129(m, b+1040, 98232, 14)
	a = m.M
	if c8 != 0 {
		goto b
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if c9 == 0 {
		goto I
	}
	bt = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bt
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bt
	eX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = eY
	Fn10004(m, l0, b+1024, b+1008)
	a = m.M
	goto c
y:
	if d != 195 {
		goto J
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	I = c1
K:
	if I != 84 {
		goto a
	}
	bo = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bo
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = eN
	bp = 4682114685988765696
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bo
	c3 = Fn10130(m, b+1792, b+1776)
	a = m.M
	if c3 == 0 {
		goto a
	}
	goto b
r:
	if d != 195 {
		goto L
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	H = cY
M:
	if H != 84 {
		goto a
	}
	bm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bm
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = eL
	bn = 4682113036721324032
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bm
	c0 = Fn10130(m, b+1760, b+1744)
	a = m.M
	if c0 == 0 {
		goto a
	}
	goto b
w:
	if d != 195 {
		goto N
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	G = cV
O:
	if G != 84 {
		goto a
	}
	bk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bk
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = eJ
	bl = 4681627602337660928
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bk
	cX = Fn10130(m, b+1728, b+1712)
	a = m.M
	if cX == 0 {
		goto a
	}
	goto b
i:
	if d != 195 {
		goto P
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	F = cS
Q:
	if F != 84 {
		goto a
	}
	bi = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bi
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = eH
	bj = 4681626502826033152
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bi
	cU = Fn10130(m, b+1696, b+1680)
	a = m.M
	if cU == 0 {
		goto a
	}
	goto b
j:
	if d != 195 {
		goto R
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	E = cP
S:
	if E != 79 {
		goto a
	}
	bg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bg
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = eF
	bh = 4681625403314405376
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bg
	cR = Fn10130(m, b+1664, b+1648)
	a = m.M
	if cR == 0 {
		goto a
	}
	goto b
x:
	if d != 195 {
		goto T
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	D = cM
U:
	if D != 68 {
		goto a
	}
	be = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = be
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = eD
	bf = 4681623204291149824
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = be
	cO = Fn10130(m, b+1632, b+1616)
	a = m.M
	if cO == 0 {
		goto a
	}
	goto b
u:
	if d != 195 {
		goto V
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	B = cH
W:
	C = B & 65535
	if C == 84 {
		goto X
	}
	if C != 69 {
		goto a
	}
	a8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = a8
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ex
	a9 = 4681602313570222080
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = a8
	cJ = Fn10130(m, b+1536, b+1520)
	a = m.M
	if cJ == 0 {
		goto a
	}
	goto b
v:
	if d != 195 {
		goto Y
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	A = cD
Z:
	switch A&65535 + -68 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
		goto a
	}
t:
	if d != 195 {
		goto ac
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	z = cy
ad:
	switch z&65535 + -68 {
	case 0:
		goto ae
	case 1:
		goto af
	default:
		goto a
	case 5:
		goto ag
	}
m:
	if d != 195 {
		goto ah
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	x = cu
ai:
	y = x & 65535
	if y == 68 {
		goto aj
	}
	if y != 87 {
		goto a
	}
	aU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = aU
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ej
	aV = 4682110287942254592
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aU
	cw = Fn10130(m, b+1312, b+1296)
	a = m.M
	if cw == 0 {
		goto a
	}
	goto b
o:
	if d != 195 {
		goto ak
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	v = cn
al:
	w = v & 65535
	switch w + -68 {
	case 0:
		goto am
	case 1:
		goto an
	default:
	}
	switch w + -82 {
	case 0:
		goto ao
	case 1:
		goto ap
	default:
		goto a
	}
k:
	if d != 195 {
		goto aq
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	t = ck
ar:
	u = t & 65535
	if u == 80 {
		goto H
	}
	if u != 73 {
		goto a
	}
	aI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aI
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = d7
	aJ = 4681573176512086016
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aI
	cm = Fn10130(m, b+992, b+976)
	a = m.M
	if cm == 0 {
		goto a
	}
	goto b
l:
	if d != 195 {
		goto as
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	r = cf
at:
	s = r & 65535
	switch s + -68 {
	case 0:
		goto au
	case 1:
		goto a
	case 2:
		goto av
	default:
	}
	if s != 84 {
		goto a
	}
	aE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = aE
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d3
	aF = 4682106439651557376
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aE
	ci = Fn10130(m, b+928, b+912)
	a = m.M
	if ci == 0 {
		goto a
	}
	goto b
s:
	if d != 195 {
		goto aw
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	p = b9
ax:
	q = p & 65535
	switch q + -69 {
	case 0:
		goto ay
	case 1:
		goto az
	default:
	}
	switch q + -84 {
	case 0:
		goto aA
	default:
		goto a
	case 2:
		goto aB
	}
p:
	if d != 195 {
		goto aC
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	n = b2
aD:
	o = n & 65535
	switch o + -67 {
	case 0:
		goto aE
	case 1:
		goto aF
	default:
	}
	if o != 76 {
		goto a
	}
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = ak
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dJ
	al = 4681988791907385344
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ak
	b4 = Fn10130(m, b+704, b+688)
	a = m.M
	if b4 == 0 {
		goto a
	}
	goto b
q:
	if d != 195 {
		goto aG
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	k = bU
aH:
	l = k & 65535
	switch l + -67 {
	case 0:
		goto aI
	case 1:
		goto aJ
	case 2, 3, 4, 5:
		goto a
	case 6:
		goto aK
	default:
	}
	if l != 84 {
		goto a
	}
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = ag
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dF
	ah = 4681612209174872064
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ag
	b0 = Fn10130(m, b+576, b+560)
	a = m.M
	if b0 != 0 {
		goto b
	}
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = ai
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dH
	aj = 4681613858442313728
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ai
	b1 = Fn10130(m, b+544, b+528)
	a = m.M
	if b1 == 0 {
		goto a
	}
	goto b
n:
	if d != 195 {
		goto aL
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	i = bN
aM:
	j = i & 65535
	switch j + -66 {
	case 0:
		goto aN
	case 1, 2:
		goto a
	case 3:
		goto F
	case 4:
		goto aO
	default:
	}
	switch j + -84 {
	case 0:
		goto G
	default:
		goto a
	case 3:
		goto aP
	}
aL:
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	i = bO
	goto aM
aO:
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = U
	ds = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dt
	V = 4681495111186513920
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = U
	bS = Fn10130(m, b+320, b+304)
	a = m.M
	if bS != 0 {
		goto b
	}
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = W
	du = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dv
	X = 4681498409721397248
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	bT = Fn10130(m, b+288, b+272)
	a = m.M
	if bT == 0 {
		goto a
	}
	goto b
aP:
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = S
	dq = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dr
	T = 4681496760453955584
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = S
	bR = Fn10130(m, b+384, b+368)
	a = m.M
	if bR == 0 {
		goto a
	}
	goto b
aN:
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = O
	dm = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dn
	P = 4681486864849305600
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = O
	bP = Fn10130(m, b+224, b+208)
	a = m.M
	if bP != 0 {
		goto b
	}
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = Q
	do = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dp
	R = 4681529745802788864
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Q
	bQ = Fn10130(m, b+192, b+176)
	a = m.M
	if bQ == 0 {
		goto a
	}
	goto b
aG:
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	k = bV
	goto aH
aJ:
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = ac
	dA = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dB
	ad = 4681579773581852672
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ac
	bY = Fn10130(m, b+480, b+464)
	a = m.M
	if bY != 0 {
		goto b
	}
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = ae
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dD
	af = 4681610559907430400
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ae
	bZ = Fn10130(m, b+448, b+432)
	a = m.M
	if bZ == 0 {
		goto a
	}
	goto b
aK:
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = aa
	dy = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dz
	ab = 4681608910639988736
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aa
	bX = Fn10130(m, b+512, b+496)
	a = m.M
	if bX == 0 {
		goto a
	}
	goto b
aI:
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = Y
	dw = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dx
	Z = 4681566029686505472
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Y
	bW = Fn10130(m, b+416, b+400)
	a = m.M
	if bW == 0 {
		goto a
	}
	goto b
aC:
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	n = b3
	goto aD
aF:
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = ao
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dN
	ap = 4681503357523722240
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ao
	b6 = Fn10130(m, b+672, b+656)
	a = m.M
	if b6 != 0 {
		goto b
	}
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = aq
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dP
	ar = 4681589669186502656
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aq
	b7 = Fn10130(m, b+640, b+624)
	a = m.M
	if b7 != 0 {
		goto b
	}
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = as
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dR
	at = 4681591318453944320
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = as
	b8 = Fn10130(m, b+608, b+592)
	a = m.M
	if b8 == 0 {
		goto a
	}
	goto b
aE:
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = am
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dL
	an = 4681539091651624960
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = am
	b5 = Fn10130(m, b+736, b+720)
	a = m.M
	if b5 == 0 {
		goto a
	}
	goto b
aw:
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	p = ca
	goto ax
aA:
	aA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = aA
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dZ
	aB = 4681588019919060992
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aA
	ce = Fn10130(m, b+864, b+848)
	a = m.M
	if ce == 0 {
		goto a
	}
	goto b
aB:
	ay = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = ay
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dX
	az = 4681586370651619328
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ay
	cd = Fn10130(m, b+832, b+816)
	a = m.M
	if cd == 0 {
		goto a
	}
	goto b
az:
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aw
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dV
	ax = 4681507205814419456
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aw
	cc = Fn10130(m, b+800, b+784)
	a = m.M
	if cc == 0 {
		goto a
	}
	goto b
ay:
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = au
	dS = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dT
	av = 4681793628593455104
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = au
	cb = Fn10130(m, b+768, b+752)
	a = m.M
	if cb == 0 {
		goto a
	}
	goto b
as:
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	r = cg
	goto at
au:
	aG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aG
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = d5
	aH = 4681615507709755392
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aG
	cj = Fn10130(m, b+960, b+944)
	a = m.M
	if cj == 0 {
		goto a
	}
	goto b
av:
	aC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = aC
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = d1
	aD = 4681505006791163904
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aC
	ch = Fn10130(m, b+896, b+880)
	a = m.M
	if ch == 0 {
		goto a
	}
	goto b
aq:
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	t = cl
	goto ar
ak:
	co = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	v = co
	goto al
an:
	aS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = aS
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = eh
	aT = 4681619905756266496
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aS
	ct = Fn10130(m, b+1280, b+1264)
	a = m.M
	if ct == 0 {
		goto a
	}
	goto b
am:
	aO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = aO
	ec = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ed
	aP = 4681616607221383168
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aO
	cr = Fn10130(m, b+1248, b+1232)
	a = m.M
	if cr != 0 {
		goto b
	}
	aQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aQ
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ef
	aR = 4681618256488824832
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aQ
	cs = Fn10130(m, b+1216, b+1200)
	a = m.M
	if cs == 0 {
		goto a
	}
	goto b
ap:
	aM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aM
	ea = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = eb
	aN = 4681512153616744448
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aM
	cq = Fn10130(m, b+1184, b+1168)
	a = m.M
	if cq == 0 {
		goto a
	}
	goto b
ao:
	aK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = aK
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = d9
	aL = 4681567678953947136
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aK
	cp = Fn10130(m, b+1152, b+1136)
	a = m.M
	if cp == 0 {
		goto a
	}
	goto b
ah:
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	x = cv
	goto ai
aj:
	aW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = aW
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = el
	aX = 4681621555023708160
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aW
	cx = Fn10130(m, b+1344, b+1328)
	a = m.M
	if cx == 0 {
		goto a
	}
	goto b
ac:
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	z = cz
	goto ad
ag:
	a2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = a2
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = er
	a3 = 4681596266256269312
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = a2
	cC = Fn10130(m, b+1440, b+1424)
	a = m.M
	if cC == 0 {
		goto a
	}
	goto b
ae:
	a0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = a0
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ep
	a1 = 4681594616988827648
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = a0
	cB = Fn10130(m, b+1408, b+1392)
	a = m.M
	if cB == 0 {
		goto a
	}
	goto b
af:
	aY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = aY
	em = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = en
	aZ = 4681592967721385984
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aY
	cA = Fn10130(m, b+1376, b+1360)
	a = m.M
	if cA == 0 {
		goto a
	}
	goto b
Y:
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	A = cE
	goto Z
aa:
	a6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = a6
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ev
	a7 = 4681600114546966528
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = a6
	cG = Fn10130(m, b+1504, b+1488)
	a = m.M
	if cG == 0 {
		goto a
	}
	goto b
ab:
	a4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = a4
	es = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = et
	a5 = 4681597915523710976
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = a4
	cF = Fn10130(m, b+1472, b+1456)
	a = m.M
	if cF == 0 {
		goto a
	}
	goto b
V:
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	B = cI
	goto W
X:
	ba = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ba
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ez
	bb = 4681604512593477632
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ba
	cK = Fn10130(m, b+1600, b+1584)
	a = m.M
	if cK != 0 {
		goto b
	}
	bc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bc
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = eB
	bd = 4681606711616733184
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bc
	cL = Fn10130(m, b+1568, b+1552)
	a = m.M
	if cL == 0 {
		goto a
	}
	goto b
T:
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	D = cN
	goto U
R:
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	E = cQ
	goto S
P:
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	F = cT
	goto Q
N:
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	G = cW
	goto O
L:
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	H = cZ
	goto M
J:
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	I = c2
	goto K
I:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
B:
	fm = *(*float64)(unsafe.Add(a, uint32(l5)))
	g = base.F64_convert_i32_u(base.B2i32(bz == 7) & base.B2i32(base.I32_trunc_sat_f64_u(fm) == 0))
	goto C
E:
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fh
	goto c
z:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
}
func Fn1004(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b2, b, b3, b4, Z, c, e, b5, f, F, b6, aa, ab, ac, b7, b8 int32
	var b9, ca, cb, ad, g, cc, h, G, cd, ae, af, ag, ce, cf, cg, ch int32
	var ci, ah, i, cj, j, H, ck, ai, aj, ak, cl, cm, cn, co, al, cp int32
	var cq, cr, cs, ct, cu, am, k, cv, l, I, cw, an, ao, ap, cx, cy int32
	var aq, n, cz, o, J, cA, ar, as, at, cB, cC, cD, cE, cF, au, p int32
	var cG, q, K, cH, av, aw, ax, cI, cJ, cK, ay, r, cL, s, L, cM int32
	var az, aA, aB, cN, cO, cP, aC, t, cQ, u, N, cR, aD, aE, aF, cS int32
	var cT, cU, cV, cW, aG, v, cX, w, O, cY, aH, aI, aJ, cZ, c0, c1 int32
	var aK, x, c2, y, P, c3, aL, aM, aN, c4, c5, c6, aO, z, c7, A int32
	var Q, c8, aP, aQ, aR, c9, da, db, dc, dd, aS, B, de, C, R, df int32
	var aT, aU, aV, dg, dh, di, aW, D, dj, E, S, dk, aX, aY, aZ, dl int32
	var dm, dn, a0, do, dp, dq, dr int32
	var d, ds, dt, du, dv, a1, a2, a3, a4, dw, dx, a5, dy, dz, a6, a7 int64
	var dA, dB, dC, dD, dE, dF, a8, a9, dG, dH, dI, dJ, ba, bb, dK, dL int64
	var bc, dM, dN, dO, dP, dQ, dR, dS, dT, T, U, bd, be, dU, dV, dW int64
	var dX, dY, dZ, bf, d0, d1, d2, bg, bh, d3, d4, d5, d6, d7, d8, d9 int64
	var ea, eb, ec, ed, ee, ef, eg, eh, ei, bi, bj, ej, ek, el, em, en int64
	var eo, ep, eq, er, es, V, W, bk, bl, et, eu, bm, ev, ew, bn, bo int64
	var ex, ey, ez, eA, eB, eC, bp, bq, eD, eE, eF, eG, eH, eI, eJ, eK int64
	var eL, eM, br, bs, bt, bu, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW int64
	var X, Y, bv, bw, eX, eY, bx, eZ, e0, by, bz, e1, e2, e3, e4, e5 int64
	var e6, bA, bB, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, bC, bD, fh int64
	var fi, fj, fk, fl, fm, fn, fo, bE, bF, bG, bH, fp, fq, bI, fr, fs int64
	var bJ, bK, ft, fu, fv, fw, fx, fy, bL, bM, fz, fA, fB, fC, fD, fE int64
	var fF, fG, fH, fI, bN, bO, fJ, fK, fL, fM, bP, fN, fO, fP, bQ, bR int64
	var fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ int64
	var f0, f1, bS, bT, f2, f3, bU, bV, f4, f5, f6, f7, f8, f9, ga, bW float64
	var bX, gb, gc, gd, ge, gf, gg, bY, bZ, gh, gi, gj, gk, gl, gm, b0 float64
	var b1, gn, gp, gq, gr, gs float64
	b2 = m.G0
	b = b2 - 4032
	m.G0 = b
	if 33030144 <= uint32(b+1984) {
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(b3-(b+1984)) < 131073 {
		goto c
	}
	Fn8678(m, b+1984)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = d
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
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = d
	Z = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	f0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ds = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ds == 7 {
		goto B
	}
	e = Z
C:
	if e == 0 {
		f = Z
		goto D
	}
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = b5
D:
	if f == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[2])))
	if int32(uint32(F)>>16) != f {
		goto d
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	aa = c + b6
	ab = F & 65535
	ac = ab << 3
	dt = int64(*(*uint8)(unsafe.Add(a, uint32(aa+ab+ac&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dt
	f1 = *(*float64)(unsafe.Add(a, uint32(aa+ac+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = f1
E:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = a2
	a3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = a3
	a4 = 4638813169307877376
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = a1
	dw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dw
	Fn9870(m, b+1680, b+1344, b+1328, b+1312)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	if 1 < uint64(a5+-1) {
		goto F
	}
	bS = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	bT = float64(0)
	if base.F64_gt(bS, bT)|base.F64_lt(bS, bT) == 1 {
		goto e
	}
f:
	en = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = eo
	aq = 0
	f9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ep = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ep == 7 {
		goto G
	}
	n = aq
H:
	if n == 0 {
		o = aq
		goto I
	}
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = cz
I:
	if o == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[3])))
	if int32(uint32(J)>>16) != o {
		goto g
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	ar = c + cA
	as = J & 65535
	at = as << 3
	eq = int64(*(*uint8)(unsafe.Add(a, uint32(ar+as+at&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = eq
	ga = *(*float64)(unsafe.Add(a, uint32(ar+at+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = ga
J:
	V = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = V
	bk = 4638848353679966208
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = bk
	bl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = V
	et = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = et
	Fn9870(m, b+1552, b+832, b+816, b+800)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	if 1 < uint64(bm+-1) {
		goto K
	}
	bW = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	bX = float64(0)
	if base.F64_gt(bW, bX)|base.F64_lt(bW, bX) == 1 {
		goto h
	}
i:
	eR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = eS
	aC = 0
	gf = *(*float64)(unsafe.Add(a, uint32(l2)))
	eT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eT == 7 {
		goto L
	}
	t = aC
M:
	if t == 0 {
		u = aC
		goto N
	}
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = cQ
N:
	if u == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[4])))
	if int32(uint32(N)>>16) != u {
		goto j
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	aD = c + cR
	aE = N & 65535
	aF = aE << 3
	eU = int64(*(*uint8)(unsafe.Add(a, uint32(aD+aE+aF&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = eU
	gg = *(*float64)(unsafe.Add(a, uint32(aD+aF+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = gg
O:
	X = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = X
	bv = 4638777984935788544
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bv
	bw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = X
	eX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eY
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = eX
	Fn9870(m, b+1488, b+576, b+560, b+544)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	if 1 < uint64(bx+-1) {
		goto P
	}
	bY = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	bZ = float64(0)
	if base.F64_gt(bY, bZ)|base.F64_lt(bY, bZ) == 1 {
		goto k
	}
l:
	aO = 0
	gl = *(*float64)(unsafe.Add(a, uint32(l2)))
	fl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fl == 7 {
		goto Q
	}
	z = aO
R:
	if z == 0 {
		A = aO
		goto S
	}
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = c7
S:
	if A == 0 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[5])))
	if int32(uint32(Q)>>16) != A {
		goto m
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	aP = c + c8
	aQ = Q & 65535
	aR = aQ << 3
	fm = int64(*(*uint8)(unsafe.Add(a, uint32(aP+aQ+aR&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = fm
	gm = *(*float64)(unsafe.Add(a, uint32(aP+aR+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = gm
T:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = bF
	bG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bG
	bH = 4638637247447433216
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bE
	fp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fp
	Fn9870(m, b+1440, b+336, b+320, b+304)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	if 1 < uint64(bI+-1) {
		goto U
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	b1 = float64(0)
	if base.F64_gt(b0, b1)|base.F64_lt(b0, b1) == 1 {
		goto n
	}
o:
	a0 = c + l1
	gs = *(*float64)(unsafe.Add(a, uint32(a0)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = gs
	bP = int64(*(*uint8)(unsafe.Add(a, uint32(a0)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bP
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fN
	Fn10157(m, b+1728, b+112, 376, 3194232)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fP
	Fn8763(m, b+1392, b+96)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	bQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bQ
	bR = 4688554663031603200
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bQ
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fT
	Fn9218(m, b+1712, b+80, b+64, b+48)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fZ
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
b:
	m.G0 = b + 4032
	return
a:
	return
B:
	e = base.I32_trunc_sat_f64_u(f0)
	goto C
d:
	du = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dv
	Fn9162(m, b+1696, b+1360, 267832, 3192864)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto E
e:
	ca = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ca == 0 {
		goto V
	}
	a6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = a6
	a7 = 4681438486337683456
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = a7
	dA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = a6
	Fn9166(m, b+1952, b+1280, 146680, b+1264, 3192936, 1)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	ad = 0
	f2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	dC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dC == 7 {
		goto W
	}
	g = ad
X:
	if g == 0 {
		h = ad
		goto Y
	}
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = cc
Y:
	if h == 0 {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[6])))
	if int32(uint32(G)>>16) != h {
		goto p
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	ae = c + cd
	af = G & 65535
	ag = af << 3
	dD = int64(*(*uint8)(unsafe.Add(a, uint32(ae+af+ag&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dD
	f3 = *(*float64)(unsafe.Add(a, uint32(ae+ag+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = f3
Z:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = a8
	dG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dH
	Fn9881(m, b+1936, b+1232, b+1216)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dJ
	Fn9907(m, b+1696, b+1200)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ba = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ba
	bb = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = bb
	dK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bb
	Fn9906(m, b+1632, b+1184, b+1168)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	if 1 < uint64(bc+-1) {
		goto aa
	}
	bU = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	bV = float64(0)
	if base.F64_gt(bU, bV)|base.F64_lt(bU, bV) == 1 {
		goto q
	}
r:
	ed = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ee
	am = 0
	f7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ef = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ef == 7 {
		goto ab
	}
	k = am
ac:
	if k == 0 {
		l = am
		goto ad
	}
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = cv
ad:
	if l == 0 {
		goto s
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[7])))
	if int32(uint32(I)>>16) != l {
		goto s
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	an = c + cw
	ao = I & 65535
	ap = ao << 3
	eg = int64(*(*uint8)(unsafe.Add(a, uint32(an+ao+ap&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = eg
	f8 = *(*float64)(unsafe.Add(a, uint32(an+ap+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = f8
ae:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bi
	ej = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ek = *(*int64)(unsafe.Add(a, uint32(l2)))
	el = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ej
	Fn9870(m, l0, b+896, b+880, b+864)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto b
F:
	if a5 == 0 {
		goto f
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dz
	b9 = Fn10003(m, b+1296)
	a = m.M
	if b9 == 0 {
		goto f
	}
	goto e
af:
	Fn10017(m, 42, 96824)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn10017(m, 42, 96824)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	g = base.I32_trunc_sat_f64_u(f2)
	goto X
p:
	dE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dF
	Fn9162(m, b+1696, b+1248, 244960, 3193008)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto Z
q:
	dO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = dP
	ah = 0
	f4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	dQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dQ == 7 {
		goto ag
	}
	i = ah
ah:
	if i == 0 {
		j = ah
		goto ai
	}
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = cj
ai:
	if j == 0 {
		goto t
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[8])))
	if int32(uint32(H)>>16) != j {
		goto t
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	ai = c + ck
	aj = H & 65535
	ak = aj << 3
	dR = int64(*(*uint8)(unsafe.Add(a, uint32(ai+aj+ak&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dR
	f5 = *(*float64)(unsafe.Add(a, uint32(ai+ak+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = f5
aj:
	T = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = T
	bd = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = bd
	be = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = T
	dU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dU
	Fn9870(m, b+1872, b+1120, b+1104, b+1088)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+1960))
	if cn == 0 {
		goto af
	}
	dW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dZ
	Fn9166(m, b+1856, b+1072, 146936, b+1056, 3193152, 1)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 37
	al = c + l1
	f6 = *(*float64)(unsafe.Add(a, uint32(al)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = f6
	bf = int64(*(*uint8)(unsafe.Add(a, uint32(al)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bf
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = d0
	Fn10157(m, b+1904, b+1040, 376, 3193224)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = d2
	Fn8763(m, b+1584, b+1024)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	bg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bg
	bh = 4688555762543230976
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bg
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = d6
	Fn9218(m, b+1888, b+1008, b+992, b+976)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ec
	Fn9870(m, b+1696, b+960, b+944, b+928)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
aa:
	if bc == 0 {
		goto r
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dN
	ci = Fn10003(m, b+1152)
	a = m.M
	if ci == 0 {
		goto r
	}
	goto q
ag:
	i = base.I32_trunc_sat_f64_u(f4)
	goto ah
t:
	dS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dT
	Fn9162(m, b+1696, b+1136, 280072, 3193080)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto aj
ab:
	k = base.I32_trunc_sat_f64_u(f7)
	goto ac
s:
	eh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ei
	Fn9162(m, b+1696, b+912, 277736, 3193296)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto ae
G:
	n = base.I32_trunc_sat_f64_u(f9)
	goto H
g:
	er = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = es
	Fn9162(m, b+1696, b+848, 267832, 3193368)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto J
h:
	cE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cE == 0 {
		goto ak
	}
	bn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bn
	bo = 4681438486337683456
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bo
	ex = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bn
	Fn9166(m, b+1888, b+768, 146680, b+752, 3193440, 1)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	au = 0
	gb = *(*float64)(unsafe.Add(a, uint32(l2)))
	ez = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ez == 7 {
		goto al
	}
	p = au
am:
	if p == 0 {
		q = au
		goto an
	}
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = cG
an:
	if q == 0 {
		goto u
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[9])))
	if int32(uint32(K)>>16) != q {
		goto u
	}
	cH = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	av = c + cH
	aw = K & 65535
	ax = aw << 3
	eA = int64(*(*uint8)(unsafe.Add(a, uint32(av+aw+ax&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = eA
	gc = *(*float64)(unsafe.Add(a, uint32(av+ax+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = gc
ao:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bp
	eD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eE
	Fn9881(m, b+1840, b+720, b+704)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	eF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eG
	Fn9907(m, b+1696, b+688)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = eI
	ay = 0
	gd = *(*float64)(unsafe.Add(a, uint32(l2)))
	eJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eJ == 7 {
		goto ap
	}
	r = ay
aq:
	if r == 0 {
		s = ay
		goto ar
	}
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = cL
ar:
	if s == 0 {
		goto v
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[10])))
	if int32(uint32(L)>>16) != s {
		goto v
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	az = c + cM
	aA = L & 65535
	aB = aA << 3
	eK = int64(*(*uint8)(unsafe.Add(a, uint32(az+aA+aB&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = eK
	ge = *(*float64)(unsafe.Add(a, uint32(az+aB+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = ge
as:
	br = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = bs
	bt = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bt
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = br
	eN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eO = *(*int64)(unsafe.Add(a, uint32(l2)))
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eN
	Fn9876(m, l0, b+656, b+640, b+624, b+608)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto b
K:
	if bm == 0 {
		goto i
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ew
	cD = Fn10003(m, b+784)
	a = m.M
	if cD == 0 {
		goto i
	}
	goto h
ak:
	Fn10017(m, 42, 96824)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	p = base.I32_trunc_sat_f64_u(gb)
	goto am
u:
	eB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = eC
	Fn9162(m, b+1696, b+736, 244960, 3193512)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto ao
ap:
	r = base.I32_trunc_sat_f64_u(gd)
	goto aq
v:
	eL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eM
	Fn9162(m, b+1696, b+672, 277760, 3193584)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto as
L:
	t = base.I32_trunc_sat_f64_u(gf)
	goto M
j:
	eV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eW
	Fn9162(m, b+1696, b+592, 267832, 3193656)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto O
k:
	cV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cV == 0 {
		goto at
	}
	by = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = by
	bz = 4681438486337683456
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = bz
	e1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = by
	Fn9166(m, b+1824, b+512, 146680, b+496, 3193728, 1)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	aG = 0
	gh = *(*float64)(unsafe.Add(a, uint32(l2)))
	e3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if e3 == 7 {
		goto au
	}
	v = aG
av:
	if v == 0 {
		w = aG
		goto aw
	}
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = cX
aw:
	if w == 0 {
		goto w
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[11])))
	if int32(uint32(O)>>16) != w {
		goto w
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	aH = c + cY
	aI = O & 65535
	aJ = aI << 3
	e4 = int64(*(*uint8)(unsafe.Add(a, uint32(aH+aI+aJ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = e4
	gi = *(*float64)(unsafe.Add(a, uint32(aH+aJ+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = gi
ax:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bA
	e7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e8
	Fn9881(m, b+1808, b+464, b+448)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fa
	Fn9907(m, b+1696, b+432)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	fb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = fc
	aK = 0
	gj = *(*float64)(unsafe.Add(a, uint32(l2)))
	fd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fd == 7 {
		goto ay
	}
	x = aK
az:
	if x == 0 {
		y = aK
		goto aA
	}
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = c2
aA:
	if y == 0 {
		goto x
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[12])))
	if int32(uint32(P)>>16) != y {
		goto x
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	aL = c + c3
	aM = P & 65535
	aN = aM << 3
	fe = int64(*(*uint8)(unsafe.Add(a, uint32(aL+aM+aN&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = fe
	gk = *(*float64)(unsafe.Add(a, uint32(aL+aN+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = gk
aB:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bC
	fh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fi = *(*int64)(unsafe.Add(a, uint32(l2)))
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fh
	Fn9870(m, l0, b+400, b+384, b+368)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto b
P:
	if bx == 0 {
		goto l
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e0
	cU = Fn10003(m, b+528)
	a = m.M
	if cU == 0 {
		goto l
	}
	goto k
at:
	Fn10017(m, 42, 96824)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
au:
	v = base.I32_trunc_sat_f64_u(gh)
	goto av
w:
	e5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e6
	Fn9162(m, b+1696, b+480, 244960, 3193800)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto ax
ay:
	x = base.I32_trunc_sat_f64_u(gj)
	goto az
x:
	ff = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fg
	Fn9162(m, b+1696, b+416, 278096, 3193872)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto aB
Q:
	z = base.I32_trunc_sat_f64_u(gl)
	goto R
m:
	fn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fo
	Fn9162(m, b+1696, b+352, 267832, 3193944)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto T
n:
	dc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dc == 0 {
		goto aC
	}
	bJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bJ
	bK = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bK
	ft = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bJ
	Fn9166(m, b+1776, b+272, 146680, b+256, 3194016, 1)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	aS = 0
	gn = *(*float64)(unsafe.Add(a, uint32(l2)))
	fv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fv == 7 {
		goto aD
	}
	B = aS
aE:
	if B == 0 {
		C = aS
		goto aF
	}
	de = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = de
aF:
	if C == 0 {
		goto y
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[13])))
	if int32(uint32(R)>>16) != C {
		goto y
	}
	df = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	aT = c + df
	aU = R & 65535
	aV = aU << 3
	fw = int64(*(*uint8)(unsafe.Add(a, uint32(aT+aU+aV&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = fw
	gp = *(*float64)(unsafe.Add(a, uint32(aT+aV+R&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = gp
aG:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bL
	fz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fA
	Fn9881(m, b+1760, b+224, b+208)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	fB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fC
	Fn9907(m, b+1696, b+192)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	fD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = fE
	aW = 0
	gq = *(*float64)(unsafe.Add(a, uint32(l2)))
	fF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fF == 7 {
		goto aH
	}
	D = aW
aI:
	if D == 0 {
		E = aW
		goto aJ
	}
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(c+D)+6)))
	E = dj
aJ:
	if E == 0 {
		goto z
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+E<<2&28)+uint32(_consts[14])))
	if int32(uint32(S)>>16) != E {
		goto z
	}
	dk = *(*int32)(unsafe.Add(a, uint32(c+D)+12))
	aX = c + dk
	aY = S & 65535
	aZ = aY << 3
	fG = int64(*(*uint8)(unsafe.Add(a, uint32(aX+aY+aZ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = fG
	gr = *(*float64)(unsafe.Add(a, uint32(aX+aZ+S&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = gr
A:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bN
	fJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fK = *(*int64)(unsafe.Add(a, uint32(l2)))
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fM
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fK
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fJ
	Fn9870(m, l0, b+160, b+144, b+128)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto b
U:
	if bI == 0 {
		goto o
	}
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fs
	db = Fn10003(m, b+288)
	a = m.M
	if db == 0 {
		goto o
	}
	goto n
aC:
	Fn10017(m, 42, 96824)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	B = base.I32_trunc_sat_f64_u(gn)
	goto aE
y:
	fx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fy
	Fn9162(m, b+1696, b+240, 244960, 3194088)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto aG
aH:
	D = base.I32_trunc_sat_f64_u(gq)
	goto aI
z:
	fH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fI
	Fn9162(m, b+1696, b+176, 279608, 3194160)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto A
	goto A
}
func Fn1563(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, s, cB, cC, cD, cE, cF, cG, cH, cI, Q, R, cJ, cK, cL, cM int64
	var S, cN, cO, t, cP, T, B, aF, C, aG, cQ, D, cR, cS, cT, cU int64
	var aH, aI, aJ, cV, cW, cX, n, E, cY, cZ, c0, c1, j, aK, k, aL int64
	var aM, c2, c3, c4, c5, U, c6, c7, aN, o, aO, aP, aQ, c8, V, aR int64
	var aS, aT, aU, c9, W, aV, aW, da, X, aX, aY, aZ, a0, db, Y, a1 int64
	var a2, a3, dc, Z, dd, de, df, dg, dh, di, dj, dk, a4, a5, a6, dl int64
	var dm, dn, p, F, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz int64
	var a7, dA, dB, dC, dD, dE, dF, dG, dH, a8, a9, dI, dJ, dK, dL, dM int64
	var ba, dN, dO, dP, dQ, dR, dS, bb, bc, dT, dU, bd, be, bf, dV, aa int64
	var bg, bh, dW, dX, bi, bj, G, dY, dZ, d0, d1, d2, bk, bl, d3, ab int64
	var ac, H, d4, d5, bm, d6, d7, bn, d8, bo, I, d9, ea, eb, ec, ed int64
	var ee, ef, bp, bq, br, eg, eh, ei, bs, bt, ej, ek, el, em, bu, l int64
	var bv, bw, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA int64
	var eB, eC, eD, eE, eF, eG, bx, eH, eI, eJ, by, eK, eL, eM, eN, eO int64
	var eP, eQ, eR, eS, ad, ae, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2 int64
	var e3, e4, e5, e6, bz int64
	var e7, b, bA, e8, af, e9, bB, fa, fb, J, fc, fd, ag, fe, bC, ff int32
	var ah, ai, aj, bD, bE, bF, fg, fh, fi, fj, ak, bG, fk, bH, bI, bJ int32
	var fl, al, fm, fn, am, fo, K, an, fp, fq, fr, bK, fs, ft, bL, bM int32
	var bN, u, bO, fu, fv, fw, fx, ao, bP, fy, bQ, bR, bS, fz, ap, fA int32
	var fB, aq, fC, fD, fE, fF, fG, fH, fI, fJ, fK, f, L, i, bT, bU int32
	var bV, v, N, fL, d, bW, fM, fN, fO, fP, bX, fQ, fR, fS, bY, bZ int32
	var fT, fU, b0, b1, b2, fV, fW, fX, b3, fY, b4, fZ, f0, f1, f2, f3 int32
	var f4, f5, ar, b5, f6, b6, b7, b8, f7, as, f8, f9, at, ga, au, av int32
	var gb, gc, gd, b9, ge, ca, O, q, cb, gf, gg, aw, gh, cc, cd, gi int32
	var gj, gk, gl, ax, w, gm, ce, gn, cf, cg, gp, gq int32
	var ay, az, gr, P, gs, ch, gt, ci, cj, gu, g, x, e, gv, ck, cl float64
	var cm, aA, gw, r, y, z, cn, co, gx, h, A, cp, cq, gy, gz, cr float64
	var cs, gA, gB, gC, ct, cu, gD, cv, cw, gE, cx, aB, gF, cy, cz, aC float64
	var cA, gG, gH, aD, aE float64
	_ = fd
	c = 0
	e7 = m.G0
	b = e7 - 1424
	m.G0 = b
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
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if bA != 0 {
		goto M
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if 1 <= af {
		goto N
	}
	S = -2251799813685248
O:
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = int64(uint64(S)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(base.I32_wrap_i64(S))
	ag = af
q:
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cO
	if ag < 2 {
		T = -2251799813685248
		goto r
	}
	fe = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	t = *(*int64)(unsafe.Add(a, uint32(l1+fe)+176))
	if 18444492273895866367 < uint64(t) {
		goto P
	}
	B = 1
	P = base.F64_reinterpret_i64(t)
s:
	ff = 0
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	ai = Fn10114(m, e8, 3)
	a = m.M
	aj = ah + ai
	gs = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	*(*float64)(unsafe.Add(a, uint32(aj)+40)) = gs
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*uint8)(unsafe.Add(a, uint32(aj)+48)) = uint8(aF)
	if uint32(base.I32_wrap_i64(aF)) <= 2 {
		goto Q
	}
	Fn10056(m, ai)
	a = m.M
Q:
	ch = base.F64_convert_i32_u(ai)
	bD = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = base.F64_convert_i32_u(bD)
	bE = *(*int32)(unsafe.Add(a, uint32(ah+bD)))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_u(bE)
	C = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = C
	bF = ah + bE
	gt = *(*float64)(unsafe.Add(a, uint32(bF)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = gt
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(bF)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aG
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cQ
	Fn10157(m, b+1328, b+864, 484224, 4341480)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = D
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cS
	Fn9881(m, b+1120, b+848, b+832)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cU
	Fn9115(m, b+1312, b+816)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aH
	fj = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if fj != 1 {
		am = ff
		n = B
		g = P
		x = ch
		E = C
		goto R
	}
	aI = B
	ci = P
	cj = ch
	aJ = C
S:
	ak = l1 + 64
T:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = bG
	fk = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if fk == bG {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	cV = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if cV == 38 {
		goto V
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = 1
W:
	al = ak
X:
	cW = *(*int64)(unsafe.Add(a, uint32(al)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cX
	fm = *(*int32)(unsafe.Add(a, _consts[15]))
	fn = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if fn == 1 {
		goto T
	}
	am = fm
	n = aI
	g = ci
	x = cj
	E = aJ
R:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c1
	Fn9150(m, b+1408, b+800, b+784, am)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	e = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	gv = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	an = K + base.I32_trunc_sat_f64_u(gv)
	fp = *(*int32)(unsafe.Add(a, uint32(an)))
	if uint32(fp) < 3 {
		goto Y
	}
	fq = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if 2 < uint32(fq) {
		goto Z
	}
Y:
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aK
c:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if 1 < uint64(aM+-1) {
		goto aa
	}
	ck = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	cl = float64(0)
	if base.F64_gt(ck, cl)|base.F64_lt(ck, cl) == 1 {
		goto t
	}
u:
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = j
	*(*float64)(unsafe.Add(a, uint32(l1)+64)) = e
	ax = 1
	ad = n
	aD = g
	aE = x
	ae = E
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = ax
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(l1)+168)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(l1)+176)) = eU
	*(*int64)(unsafe.Add(a, uint32(l1)+208)) = ae
	*(*float64)(unsafe.Add(a, uint32(l1)+200)) = aE
	*(*int64)(unsafe.Add(a, uint32(l1)+192)) = ad
	*(*float64)(unsafe.Add(a, uint32(l1)+184)) = aD
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(l1)+216)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(l1)+224)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(l1)+232)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(l1)+240)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(l1)+248)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(l1)+256)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(l1)+272)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(l1)+264)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(l1)+280)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(l1)+288)) = e4
	w = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if w == 0 {
		goto e
	}
	gm = 0
	ce = *(*int32)(unsafe.Add(a, _consts[16]))
	if ce == gm {
		goto e
	}
	if uint32(w) < uint32(ce) {
		goto ab
	}
	gn = *(*int32)(unsafe.Add(a, _consts[17]))
	cf = int32(uint32(w) >> 5)
	cg = gn + cf&134217472 + cf&224
	e5 = *(*int64)(unsafe.Add(a, uint32(cg)))
	e6 = *(*int64)(unsafe.Add(a, uint32(cg)+16))
	if e5&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(w)>>4)))%64))&(e6^-1) == 0 {
		goto e
	}
ab:
	gp = *(*int32)(unsafe.Add(a, _consts[18]))
	gq = 1
	*(*uint8)(unsafe.Add(a, uint32(gp+int32(uint32(w)>>9)))) = uint8(gq)
e:
	bz = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bz
	*(*int64)(unsafe.Add(a, uint32(l0))) = bz
b:
	m.G0 = b + 1424
	return
f:
	Fn10017(m, 42, 243456)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = 37
	q = O + ca
	cb = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = base.F64_convert_i32_u(cb)
	gf = *(*int32)(unsafe.Add(a, uint32(O+cb)))
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eE
	Fn1564(m, b+1408, gf, b+160, b+144, b+128, b+112)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	aC = *(*float64)(unsafe.Add(a, uint32(q)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = base.I64_extend_i32_u(aw) & 255
	if 1 < uint32((aw+-1)&255) {
		goto ac
	}
	cA = float64(0)
	if base.F64_gt(aC, cA)|base.F64_lt(aC, cA) == 1 {
		goto g
	}
h:
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eS
	goto b
i:
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ew
	ca = L
	O = f
	goto w
x:
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = em
	Fn9150(m, b+1136, b+208, b+192, at)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	gF = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	av = au + base.I32_trunc_sat_f64_u(gF)
	gb = *(*int32)(unsafe.Add(a, uint32(av)))
	if uint32(gb) < 3 {
		goto ad
	}
	gc = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if 2 < uint32(gc) {
		goto ae
	}
ad:
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bu
d:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if 1 < uint64(bw+-1) {
		goto af
	}
	cy = *(*float64)(unsafe.Add(a, uint32(b)+880))
	cz = float64(0)
	if base.F64_gt(cy, cz)|base.F64_lt(cy, cz) == 1 {
		goto y
	}
z:
	et = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = eu
	ax = 3
	ad = bs
	aD = cx
	aE = aB
	ae = bt
	goto v
A:
	ar = l1 + 64
ag:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = b5
	f6 = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if f6 == b5 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	eg = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if eg == 38 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = 1
aj:
	as = ar
ak:
	eh = *(*int64)(unsafe.Add(a, uint32(as)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(as)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ei
	f8 = *(*int32)(unsafe.Add(a, _consts[15]))
	f9 = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if f9 == 3 {
		goto ag
	}
	at = f8
	bs = bq
	cx = cv
	aB = cw
	bt = br
	goto x
B:
	do = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dr
	fC = Fn9956(m, b+688, b+672, aq)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dt
	fE = Fn9958(m, b+656)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	fG = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(fG)+148)) = fE
	du = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dv
	Fn9957(m, b+1296, b+640)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	if fC == 0 {
		goto al
	}
	if aq != 2 {
		goto am
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dx
	goto b
C:
	ao = l1 + 64
an:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = bP
	fy = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if fy == bP {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	dl = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if dl == 38 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = 1
aq:
	ap = ao
ar:
	dm = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(ap)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dn
	fA = *(*int32)(unsafe.Add(a, _consts[15]))
	fB = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if fB == 2 {
		goto an
	}
	aq = fA
	p = a5
	h = cn
	A = co
	F = a6
	goto B
M:
	cB = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l1)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l1)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l1)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l1)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l1)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l1)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l1)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cI
	ay = *(*float64)(unsafe.Add(a, uint32(l1)+184))
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+192))
	az = *(*float64)(unsafe.Add(a, uint32(l1)+200))
	R = *(*int64)(unsafe.Add(a, uint32(l1)+208))
	cJ = *(*int64)(unsafe.Add(a, uint32(l1)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l1)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l1)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l1)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cM
	switch bA + -1 {
	case 0:
		aI = Q
		ci = ay
		cj = az
		aJ = R
		goto S
	case 1:
		a5 = Q
		cn = ay
		co = az
		a6 = R
		goto C
	case 2:
		bq = Q
		cv = ay
		cw = az
		br = R
		goto A
	default:
	}
	fb = m.G0
	J = fb - 16
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = 33554495
	*(*int32)(unsafe.Add(a, uint32(J))) = 33554836
	fc = *(*int32)(unsafe.Add(a, _consts[20]))
	fd = Fn9991(m, fc, 33554854, J)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	e9 = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	s = *(*int64)(unsafe.Add(a, uint32(l1+e9)+168))
	if !(18444492273895866367 < uint64(s)) {
		*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+1408)) = s
		ag = af
		goto q
	}
	if s&4398046511104 == 0 {
		S = s
		goto O
	}
	bB = b + 1408
	*(*int64)(unsafe.Add(a, uint32(bB)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(bB))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
	fa = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	ag = fa
	goto q
r:
	B = int64(uint64(T)>>43) & 255
	P = base.F64_convert_i32_u(base.I32_wrap_i64(T))
	goto s
P:
	if t&4398046511104 == 0 {
		T = t
		goto r
	}
	bC = b + 1408
	*(*int64)(unsafe.Add(a, uint32(bC)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(bC))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	gr = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	B = cP
	P = gr
	goto s
a:
	return
U:
	fl = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = fl
	goto W
V:
	gu = *(*float64)(unsafe.Add(a, uint32(ak)))
	bH = base.I32_trunc_sat_f64_u(gu)
	if bH != 0 {
		goto as
	}
	bI = 2
at:
	*(*int32)(unsafe.Add(a, _consts[15])) = bI
	if bH != 0 {
		goto au
	}
	bJ = l1 + 48
av:
	al = bJ
	goto X
as:
	bI = 1
	goto at
au:
	bJ = ak
	goto av
Z:
	fr = *(*int32)(unsafe.Add(a, uint32(an)+4))
	k = *(*int64)(unsafe.Add(a, uint32(K+fr)+16))
	if k == 0 {
		aL = 0
		*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aL
		*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aL
		goto c
	}
	if !(18444492273895866367 < uint64(k)) {
		*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+1088)) = k
		goto c
	}
	if k&4398046511104 != 0 {
		bK = b + 1088
		*(*int64)(unsafe.Add(a, uint32(bK)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bK))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto c
t:
	if am != 2 {
		goto aw
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	goto b
aa:
	if aM == 0 {
		goto u
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c3
	fs = Fn10003(m, b+768)
	a = m.M
	if fs == 0 {
		goto u
	}
	goto t
aw:
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = j
	if 1 < uint64(j+-1) {
		goto ax
	}
	cm = float64(0)
	if base.F64_gt(e, cm)|base.F64_lt(e, cm) != 1 {
		goto j
	}
ay:
	bL = 16
	bM = 8
az:
	U = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = U
	bN = *(*int32)(unsafe.Add(a, uint32(K+base.I32_trunc_sat_f64_u(x))))
	aA = base.F64_convert_i32_u(bN)
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = aA
	u = K + bN
	c6 = int64(*(*uint8)(unsafe.Add(a, uint32(u+bL))))
	gw = *(*float64)(unsafe.Add(a, uint32(u+bM)))
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = gw
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = aA
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = c7
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(u)+48)))
	r = *(*float64)(unsafe.Add(a, uint32(u)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = r
	aN = base.I64_extend_i32_u(bO)
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aN
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = o
	fu = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = o
	aO = j + -1
	if 3 < uint64(aO) {
		goto k
	}
	switch base.I32_wrap_i64(aO) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto aA
	}
	aP = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(aP) {
		goto aB
	}
	aQ = aP
aC:
	V = aQ
D:
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = V
	y = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	aS = aR + -1
	if 3 < uint64(aS) {
		goto l
	}
	switch base.I32_wrap_i64(aS) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto aD
	}
	aT = base.I64_reinterpret_f64(y)
	if 18444492273895866367 < uint64(aT) {
		goto aE
	}
	aU = aT
aF:
	W = aU
E:
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = W
	switch bO + -1 {
	case 0:
		goto aG
	default:
	case 3:
		goto aH
	}
aI:
	X = aN<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(r)) | -2251799813685248
F:
	fv = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = X
	z = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	aY = aX + -1
	if 3 < uint64(aY) {
		goto m
	}
	switch base.I32_wrap_i64(aY) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto aJ
	}
	aZ = base.I64_reinterpret_f64(z)
	if 18444492273895866367 < uint64(aZ) {
		goto aK
	}
	a0 = aZ
aL:
	Y = a0
G:
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = Y
	a1 = n + -1
	if 3 < uint64(a1) {
		goto n
	}
	switch base.I32_wrap_i64(a1) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto aM
	}
	a2 = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(a2) {
		goto aN
	}
	a3 = a2
aO:
	Z = a3
H:
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = Z
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = di
	Fn9927(m, b+1408, 2, fv+4159, b+736, fu, b+720, b+704, 5, b+1000)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dk
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = a4
	fx = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if fx != 2 {
		aq = 0
		p = n
		h = g
		A = x
		F = E
		goto B
	}
	a5 = n
	cn = g
	co = x
	a6 = E
	goto C
j:
	bL = 32
	bM = 24
	goto az
ax:
	if j == 0 {
		goto j
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c5
	ft = Fn10003(m, b+752)
	a = m.M
	if ft != 0 {
		goto ay
	}
	goto j
k:
	V = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto D
aA:
	if base.F64_ge(e, float64(0)) == 0 {
		goto aP
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto k
	}
aP:
	c8 = Fn9997(m, e)
	a = m.M
	V = c8
	goto D
aB:
	aQ = 9221120237041090560
	goto aC
l:
	W = aR<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(y)) | -2251799813685248
	goto E
aD:
	if base.F64_ge(y, float64(0)) == 0 {
		goto aQ
	}
	if base.F64_lt(y, float64(4.294967296e+09)) != 0 {
		goto l
	}
aQ:
	c9 = Fn9997(m, y)
	a = m.M
	W = c9
	goto E
aE:
	aU = 9221120237041090560
	goto aF
aH:
	if base.F64_ge(r, float64(0)) == 0 {
		goto aR
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		goto aI
	}
aR:
	da = Fn9997(m, r)
	a = m.M
	X = da
	goto F
aG:
	aV = base.I64_reinterpret_f64(r)
	if 18444492273895866367 < uint64(aV) {
		goto aS
	}
	aW = aV
aT:
	X = aW
	goto F
aS:
	aW = 9221120237041090560
	goto aT
m:
	Y = aX<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(z)) | -2251799813685248
	goto G
aJ:
	if base.F64_ge(z, float64(0)) == 0 {
		goto aU
	}
	if base.F64_lt(z, float64(4.294967296e+09)) != 0 {
		goto m
	}
aU:
	db = Fn9997(m, z)
	a = m.M
	Y = db
	goto G
aK:
	a0 = 9221120237041090560
	goto aL
n:
	Z = n<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto H
aM:
	if base.F64_ge(g, float64(0)) == 0 {
		goto aV
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto n
	}
aV:
	dc = Fn9997(m, g)
	a = m.M
	Z = dc
	goto H
aN:
	a3 = 9221120237041090560
	goto aO
ao:
	fz = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = fz
	goto aq
ap:
	gx = *(*float64)(unsafe.Add(a, uint32(ao)))
	bQ = base.I32_trunc_sat_f64_u(gx)
	if bQ != 0 {
		goto aW
	}
	bR = 2
aX:
	*(*int32)(unsafe.Add(a, _consts[15])) = bR
	if bQ != 0 {
		goto aY
	}
	bS = l1 + 48
aZ:
	ap = bS
	goto ar
aW:
	bR = 1
	goto aX
aY:
	bS = ao
	goto aZ
o:
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	L = base.I32_trunc_sat_f64_u(A)
	i = f + L
	bT = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = base.F64_convert_i32_u(bT)
	bU = *(*int32)(unsafe.Add(a, uint32(f+bT)))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_u(bU)
	a8 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = a8
	bV = f + bU
	gy = *(*float64)(unsafe.Add(a, uint32(bV)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = gy
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(bV)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a9
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dI
	v = b + 984
	N = b + 576
	fL = m.G0
	d = fL - 48
	m.G0 = d
	bW = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if bW == 6 {
		goto a0
	}
	if bW != 33 {
		goto a1
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(N)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dK
	Fn8721(m, d+32, d+16)
	a = m.M
	dL = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = dM
	Fn8779(m, v, d)
	a = m.M
I:
	m.G0 = d + 48
	ba = *(*int64)(unsafe.Add(a, uint32(b)+992))
	if 1 < uint64(ba+-1) {
		goto a2
	}
	cr = *(*float64)(unsafe.Add(a, uint32(b)+984))
	cs = float64(0)
	if base.F64_gt(cr, cs)|base.F64_lt(cr, cs) == 1 {
		goto J
	}
	goto f
al:
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = dH
	ax = 2
	ad = p
	aD = h
	aE = A
	ae = F
	goto v
am:
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dz
	Fn10157(m, b+1376, b+624, 468040, 4342056)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	if 1 < uint64(a7+-1) {
		goto a3
	}
	cp = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	cq = float64(0)
	if base.F64_gt(cp, cq)|base.F64_lt(cp, cq) != 1 {
		goto o
	}
a4:
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dD
	Fn10157(m, b+1360, b+592, 3152, 4342128)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dF
	goto b
a3:
	if a7 == 0 {
		goto o
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dB
	fJ = Fn10003(m, b+608)
	a = m.M
	if fJ == 0 {
		goto o
	}
	goto a4
a0:
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 2
	fM = *(*int32)(unsafe.Add(a, _consts[1]))
	gz = *(*float64)(unsafe.Add(a, uint32(N)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM+base.I32_trunc_sat_f64_u(gz))))
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(fN)+uint32(_consts[22]))))
	*(*float64)(unsafe.Add(a, uint32(v))) = base.F64_convert_i32_u(int32(uint32(fO)>>4) & 1)
	goto I
a1:
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(v))) = 0
	goto I
J:
	bX = b + 1408
	Fn9120(m, bX, 4)
	a = m.M
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dS
	Fn10157(m, bX, b+544, 376, 4342200)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bc
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bb
	Fn9306(m, b+1408, b+528, b+512)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	bd = p + -1
	if 3 < uint64(bd) {
		goto p
	}
	switch base.I32_wrap_i64(bd) {
	default:
	case 1, 2:
		goto p
	case 3:
		goto a5
	}
	be = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(be) {
		goto a6
	}
	bf = be
a7:
	aa = bf
K:
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aa
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bh
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bh
	Fn9895(m, b+1264, b+496, b+480, b+464, 1, b+976)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	gA = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = gA
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*uint8)(unsafe.Add(a, uint32(i)+32)) = uint8(bi)
	if uint32(base.I32_wrap_i64(bi)) < 3 {
		goto a8
	}
	Fn10056(m, L)
	a = m.M
a8:
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = 37
	bY = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = base.F64_convert_i32_u(bY)
	bZ = f + bY
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(bZ)+64)))
	gB = *(*float64)(unsafe.Add(a, uint32(bZ)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = gB
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = G
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d2
	Fn9876(m, b+1248, b+448, b+432, b+416, b+400)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	fU = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(fU)
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = base.F64_convert_i32_u(b0)
	b1 = *(*int32)(unsafe.Add(a, uint32(f+b0)))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_u(b1)
	bk = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bk
	b2 = f + b1
	gC = *(*float64)(unsafe.Add(a, uint32(b2)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = gC
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(b2)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bl
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d3
	Fn10157(m, b+1408, b+384, 484584, 4342272)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ac
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ab
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d5
	Fn9870(m, b+944, b+368, b+352, b+336)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if 1 < uint64(bm+-1) {
		goto a9
	}
	ct = *(*float64)(unsafe.Add(a, uint32(b)+944))
	cu = float64(0)
	if base.F64_gt(ct, cu)|base.F64_lt(ct, cu) == 1 {
		goto L
	}
	goto i
a2:
	if ba == 0 {
		goto f
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dO
	fP = Fn10003(m, b+560)
	a = m.M
	if fP == 0 {
		goto f
	}
	goto J
p:
	aa = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto K
a5:
	if base.F64_ge(h, float64(0)) == 0 {
		goto ba
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto p
	}
ba:
	dV = Fn9997(m, h)
	a = m.M
	aa = dV
	goto K
a6:
	bf = 9221120237041090560
	goto a7
L:
	b3 = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(b3)
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 37
	fY = *(*int32)(unsafe.Add(a, uint32(f+b3)))
	b4 = f + fY
	gD = *(*float64)(unsafe.Add(a, uint32(b4)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = gD
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(b4)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bn
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d8
	Fn10157(m, b+1200, b+304, 484320, 4342344)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	f0 = 0
	f1 = *(*int32)(unsafe.Add(a, _consts[21]))
	f2 = Fn10113(m, f1+4157, L)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(f2)
	bo = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bo
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bo
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ed
	Fn9876(m, b+912, b+288, b+272, b+256, b+240)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ef
	Fn9115(m, b+1168, b+224)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bp
	f5 = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if f5 != 3 {
		at = f0
		bs = p
		cx = h
		aB = A
		bt = F
		goto x
	}
	bq = p
	cv = h
	cw = A
	br = F
	goto A
a9:
	if bm == 0 {
		goto i
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d7
	fX = Fn10003(m, b+320)
	a = m.M
	if fX == 0 {
		goto i
	}
	goto L
ah:
	f7 = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = f7
	goto aj
ai:
	gE = *(*float64)(unsafe.Add(a, uint32(ar)))
	b6 = base.I32_trunc_sat_f64_u(gE)
	if b6 != 0 {
		goto bb
	}
	b7 = 2
bc:
	*(*int32)(unsafe.Add(a, _consts[15])) = b7
	if b6 != 0 {
		goto bd
	}
	b8 = l1 + 48
be:
	as = b8
	goto ak
bb:
	b7 = 1
	goto bc
bd:
	b8 = ar
	goto be
ae:
	gd = *(*int32)(unsafe.Add(a, uint32(av)+4))
	l = *(*int64)(unsafe.Add(a, uint32(au+gd)+16))
	if l == 0 {
		bv = 0
		*(*int64)(unsafe.Add(a, uint32(b)+888)) = bv
		*(*int64)(unsafe.Add(a, uint32(b)+880)) = bv
		goto d
	}
	if !(18444492273895866367 < uint64(l)) {
		*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+880)) = l
		goto d
	}
	if l&4398046511104 != 0 {
		b9 = b + 880
		*(*int64)(unsafe.Add(a, uint32(b9)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(b9))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto d
y:
	if at != 2 {
		goto bf
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eq
	goto b
af:
	if bw == 0 {
		goto z
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eo
	ge = Fn10003(m, b+176)
	a = m.M
	if ge == 0 {
		goto z
	}
	goto y
bf:
	er = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = es
	ca = base.I32_trunc_sat_f64_u(aB)
	O = au
	goto w
g:
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = 37
	cc = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = base.F64_convert_i32_u(cc)
	cd = O + cc
	bx = int64(*(*uint8)(unsafe.Add(a, uint32(cd)+48)))
	gG = *(*float64)(unsafe.Add(a, uint32(cd)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = gG
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bx
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bx
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eJ
	Fn9905(m, b+1408, b+80, b+64)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	by = int64(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	gH = *(*float64)(unsafe.Add(a, uint32(q)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = gH
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = by
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eK
	Fn10157(m, b+1360, b+48, 486216, 4343064)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b))) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eQ
	Fn9870(m, b+1408, b+32, b+16, b)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	goto h
ac:
	if aw&255 == 0 {
		goto h
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eG
	gh = Fn10003(m, b+96)
	a = m.M
	if gh == 0 {
		goto h
	}
	goto g
	goto g
}
func Fn2170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b5, b, b6, b7, b8, b9, ag, c, e, ca, f, C, cb, ah, ai, aj int32
	var cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, g, D, co, cp int32
	var cq, cr, cs, ct, ak, al, am, h, cu, i, E, cv, an, ao, ap, cw int32
	var cx, cy, cz, cA, cB, aq, j, cC, k, F, cD, ar, as, at, cE, cF int32
	var cG, cH, cI, cJ, cK, cL, au, l, cM, n, G, cN, av, aw, ax, cO int32
	var cP, cQ, cR, cS, ay, o, cT, p, H, cU, az, aA, aB, cV, cW, aC int32
	var q, cX, r, I, cY, aD, aE, aF, cZ, c0, aG, s, c1, t, J, c2 int32
	var aH, aI, aJ, c3, c4, aK, u, c5, v, K, c6, aL, aM, aN, c7, c8 int32
	var c9, aO, w, da, x, L, db, aP, aQ, aR, dc, dd, aS, y, de, z int32
	var N, df, aT, aU, aV, dg, dh, di int32
	var d, aW, dj, dk, dl, dm, aX, dn, do, aY, aZ, dp, dq, dr, ds, O int64
	var dt, du, dv, dw, dx, a0, dy, dz, a1, dA, dB, dC, dD, P, dE, dF int64
	var dG, dH, dI, a2, a3, Q, dJ, dK, dL, dM, dN, dO, dP, a4, dQ, dR int64
	var dS, dT, dU, dV, R, S, T, U, a5, a6, dW, dX, dY, dZ, a7, d0 int64
	var d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, a8, a9, ba int64
	var ee, ef, bb, eg, eh, ei, ej, ek, el, em, en, eo, bc, bd, ep, eq int64
	var be, er, es, et, eu, bf, ev, ew, ex, ey, V, ez, eA, eB, W, eC int64
	var eD, eE, eF, eG, eH, eI, eJ, eK, bg, bh, eL, X, eM, eN, eO, eP int64
	var eQ, eR, eS, eT, eU, eV, eW, eX, bi, bj, eY, eZ, e0, e1, e2, e3 int64
	var e4, e5, e6, Y, Z, bk, bl, A, e7, e8, e9, fa, fb, fc, fd, fe int64
	var bm, bn, ff, fg, fh, fi, fj, fk, fl, fm, bo, bp, fn, aa, fo, fp int64
	var fq, fr, fs, ft, fu, fv, bq, br, bs, bt, fw, fx, fy, fz, fA, fB int64
	var fC, fD, fE, fF, fG, fH, fI, fJ, bu, bv, fK, fL, fM, fN, fO, fP int64
	var fQ, fR, ab, ac, bw, bx, B, fS, fT, fU, fV, fW, fX, by int64
	var fY, fZ, f0, f1, f2, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ float64
	var ad, bK, ae, bL, af, bM, bN, bO, f3, f4, bP, bQ, bR, f5, f6, bS float64
	var bT, bU, bV, f7, bW, bX, f8, f9, bY, bZ, b0, b1, b2, ga, gb, gc float64
	var gd, ge, gf, b3, b4, gg, gh, gi, gj, gk, gl float64
	b5 = m.G0
	b = b5 - 3456
	m.G0 = b
	if 33030144 <= uint32(b+1392) {
		goto o
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(b6-(b+1392)) < 131073 {
		goto o
	}
	Fn8678(m, b+1392)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
o:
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
	aW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if aW == d {
		goto p
	}
	if aW != 7 {
		goto J
	}
	fY = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(fY) == 0 {
		goto p
	}
J:
	dj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dk
	Fn10157(m, b+1360, b+1104, 146384, 3886152)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dm
	aX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if aX == 0 {
		goto q
	}
	if aX != 7 {
		goto K
	}
	fZ = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(fZ) == 0 {
		goto q
	}
K:
	dn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = do
	Fn10157(m, b+3440, b+1088, 146424, 3886224)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aY
	ag = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	f0 = *(*float64)(unsafe.Add(a, uint32(l3)))
	dp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dp == 7 {
		goto L
	}
	e = ag
M:
	if e == 0 {
		f = ag
		goto N
	}
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = ca
N:
	if f == 0 {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[23])))
	if int32(uint32(C)>>16) != f {
		goto r
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	ah = c + cb
	ai = C & 65535
	aj = ai << 3
	dq = int64(*(*uint8)(unsafe.Add(a, uint32(ah+ai+aj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = dq
	f1 = *(*float64)(unsafe.Add(a, uint32(ah+aj+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = f1
O:
	O = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = O
	dt = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dt
	if O == 0 {
		goto s
	}
	if O != 7 {
		goto P
	}
	f2 = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	if base.I32_trunc_sat_f64_u(f2) == 0 {
		goto s
	}
P:
	du = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dv
	Fn10157(m, b+1312, b+1056, 445600, 3886368)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dx
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	if 1 < uint64(a0+-1) {
		goto Q
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	bA = float64(0)
	if base.F64_gt(bz, bA)|base.F64_lt(bz, bA) == 1 {
		goto t
	}
b:
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dZ
	ct = Fn10129(m, b+784, 248272, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 2
	ae = base.F64_convert_i32_s(ct)
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = ae
	bL = float64(0)
	if base.F64_gt(ae, bL)|base.F64_lt(ae, bL) != 0 {
		goto R
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	if 1 < uint64(a7+-1) {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 2
	af = float64(0)
	bM = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	ak = base.F64_gt(bM, af) | base.F64_lt(bM, af)
	if ak != 0 {
		goto T
	}
	bN = float64(1)
U:
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = bN
	if ak == 0 {
		goto d
	}
u:
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = d5
R:
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = d9
	am = 0
	f3 = *(*float64)(unsafe.Add(a, uint32(l3)))
	ea = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ea == 7 {
		goto V
	}
	h = am
W:
	if h == 0 {
		i = am
		goto X
	}
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = cu
X:
	if i == 0 {
		goto v
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[24])))
	if int32(uint32(E)>>16) != i {
		goto v
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	an = c + cv
	ao = E & 65535
	ap = ao << 3
	eb = int64(*(*uint8)(unsafe.Add(a, uint32(an+ao+ap&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = eb
	f4 = *(*float64)(unsafe.Add(a, uint32(an+ap+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = f4
Y:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = a8
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	if 1 < uint64(ba+-1) {
		goto Z
	}
	bP = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	bQ = float64(0)
	if base.F64_gt(bP, bQ)|base.F64_lt(bP, bQ) != 1 {
		goto e
	}
aa:
	bR = float64(248272)
ab:
	bb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bb
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = bR
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ej = *(*int64)(unsafe.Add(a, uint32(l3)))
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ei
	Fn9870(m, b+3440, b+720, b+704, b+688)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	aq = 0
	f5 = *(*float64)(unsafe.Add(a, uint32(l3)))
	el = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if el == 7 {
		goto ac
	}
	j = aq
ad:
	if j == 0 {
		k = aq
		goto ae
	}
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = cC
ae:
	if k == 0 {
		goto w
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[25])))
	if int32(uint32(F)>>16) != k {
		goto w
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	ar = c + cD
	as = F & 65535
	at = as << 3
	em = int64(*(*uint8)(unsafe.Add(a, uint32(ar+as+at&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = em
	f6 = *(*float64)(unsafe.Add(a, uint32(ar+at+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = f6
af:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bc
	ep = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eq
	Fn9881(m, b+3440, b+656, b+640)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	if 1 < uint64(be+-1) {
		goto ag
	}
	bS = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	bT = float64(0)
	if base.F64_gt(bS, bT)|base.F64_lt(bS, bT) != 1 {
		goto f
	}
c:
	bj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(bj+-1) {
		goto ah
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(l5)))
	b1 = float64(0)
	if base.F64_gt(b0, b1)|base.F64_lt(b0, b1) != 1 {
		goto g
	}
ai:
	b2 = float64(1)
aj:
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 1
	e0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	e2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = e1
	ay = 0
	ga = *(*float64)(unsafe.Add(a, uint32(l3)))
	e3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if e3 == 7 {
		goto ak
	}
	o = ay
al:
	if o == 0 {
		p = ay
		goto am
	}
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = cT
am:
	if p == 0 {
		goto x
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[26])))
	if int32(uint32(H)>>16) != p {
		goto x
	}
	cU = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	az = c + cU
	aA = H & 65535
	aB = aA << 3
	e4 = int64(*(*uint8)(unsafe.Add(a, uint32(az+aA+aB&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = e4
	gb = *(*float64)(unsafe.Add(a, uint32(az+aB+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = gb
an:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = Y
	bk = 4687689759697403904
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bk
	bl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bl
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Z
	e7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = A
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fa
	Fn9933(m, b+3440, b+416, b+400, b+384, b+368, b+352)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	aC = 0
	gc = *(*float64)(unsafe.Add(a, uint32(l3)))
	fb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fb == 7 {
		goto ao
	}
	q = aC
ap:
	if q == 0 {
		r = aC
		goto aq
	}
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = cX
aq:
	if r == 0 {
		goto y
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[27])))
	if int32(uint32(I)>>16) != r {
		goto y
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	aD = c + cY
	aE = I & 65535
	aF = aE << 3
	fc = int64(*(*uint8)(unsafe.Add(a, uint32(aD+aE+aF&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = fc
	gd = *(*float64)(unsafe.Add(a, uint32(aD+aF+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = gd
ar:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bm
	ff = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fg
	Fn9881(m, b+3440, b+320, b+304)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	fh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fi
	aG = 0
	ge = *(*float64)(unsafe.Add(a, uint32(l3)))
	fj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fj == 7 {
		goto as
	}
	s = aG
at:
	if s == 0 {
		t = aG
		goto au
	}
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = c1
au:
	if t == 0 {
		goto z
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[28])))
	if int32(uint32(J)>>16) != t {
		goto z
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	aH = c + c2
	aI = J & 65535
	aJ = aI << 3
	fk = int64(*(*uint8)(unsafe.Add(a, uint32(aH+aI+aJ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = fk
	gf = *(*float64)(unsafe.Add(a, uint32(aH+aJ+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = gf
av:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bo
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fn
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aa
	if 1 < uint64(aa+-1) {
		goto aw
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	b4 = float64(0)
	if base.F64_gt(b3, b4)|base.F64_lt(b3, b4) != 1 {
		goto h
	}
A:
	aK = 0
	gg = *(*float64)(unsafe.Add(a, uint32(l3)))
	fs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fs == 7 {
		goto ax
	}
	u = aK
ay:
	if u == 0 {
		v = aK
		goto az
	}
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = c5
az:
	if v == 0 {
		goto B
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[29])))
	if int32(uint32(K)>>16) != v {
		goto B
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	aL = c + c6
	aM = K & 65535
	aN = aM << 3
	ft = int64(*(*uint8)(unsafe.Add(a, uint32(aL+aM+aN&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = ft
	gh = *(*float64)(unsafe.Add(a, uint32(aL+aN+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = gh
aA:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = br
	bs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bs
	bt = 4683344489744433152
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bq
	fw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	fx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fx
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fw
	Fn9870(m, b+1216, b+240, b+224, b+208)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	fB = *(*int64)(unsafe.Add(a, uint32(l3)))
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fB
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fA
	Fn9876(m, b+3440, b+192, b+176, b+160, b+144)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	aO = 0
	gi = *(*float64)(unsafe.Add(a, uint32(l3)))
	fG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fG == 7 {
		goto aB
	}
	w = aO
aC:
	if w == 0 {
		x = aO
		goto aD
	}
	da = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = da
aD:
	if x == 0 {
		goto C
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[30])))
	if int32(uint32(L)>>16) != x {
		goto C
	}
	db = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	aP = c + db
	aQ = L & 65535
	aR = aQ << 3
	fH = int64(*(*uint8)(unsafe.Add(a, uint32(aP+aQ+aR&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = fH
	gj = *(*float64)(unsafe.Add(a, uint32(aP+aR+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = gj
aE:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bu
	fK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fL
	Fn9881(m, b+3440, b+112, b+96)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	fM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fN
	aS = 0
	gk = *(*float64)(unsafe.Add(a, uint32(l3)))
	fO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fO == 7 {
		goto aF
	}
	y = aS
aG:
	if y == 0 {
		z = aS
		goto aH
	}
	de = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = de
aH:
	if z == 0 {
		goto D
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[31])))
	if int32(uint32(N)>>16) != z {
		goto D
	}
	df = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	aT = c + df
	aU = N & 65535
	aV = aU << 3
	fP = int64(*(*uint8)(unsafe.Add(a, uint32(aT+aU+aV&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = fP
	gl = *(*float64)(unsafe.Add(a, uint32(aT+aV+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = gl
aI:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ab
	bw = 4683344489744433152
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bw
	bx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bx
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	fS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fT
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b))) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fV
	Fn9933(m, b+3440, b+64, b+48, b+32, b+16, b)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if di == 0 {
		goto aJ
	}
	fW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fX
i:
	m.G0 = b + 3456
	return
a:
	return
s:
	Fn10017(m, 42, 96968)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn10017(m, 42, 96968)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn10017(m, 42, 96968)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	e = base.I32_trunc_sat_f64_u(f0)
	goto M
r:
	dr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ds
	Fn9162(m, b+3440, b+1072, 444352, 3886296)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto O
t:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	if 1 < uint64(a1+-1) {
		goto aK
	}
	bB = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	bC = float64(0)
	if base.F64_gt(bB, bC)|base.F64_lt(bB, bC) != 1 {
		goto j
	}
	goto b
Q:
	if a0 == 0 {
		goto b
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dz
	ce = Fn10003(m, b+1040)
	a = m.M
	if ce == 0 {
		goto b
	}
	goto t
j:
	dC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dD
	Fn10157(m, b+3440, b+1008, 207456, 3886440)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = P
	dE = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dE
	if 1 < uint64(P+-1) {
		goto aL
	}
	bD = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	bE = float64(0)
	if base.F64_gt(bD, bE)|base.F64_lt(bD, bE) == 1 {
		goto E
	}
	goto b
aK:
	if a1 == 0 {
		goto j
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dB
	cf = Fn10003(m, b+1024)
	a = m.M
	if cf != 0 {
		goto b
	}
	goto j
E:
	dH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dI
	Fn10157(m, b+3440, b+976, 207456, 3886512)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = a2
	Fn10157(m, b+3440, b+960, 296600, 3886584)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = Q
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dJ
	if 1 < uint64(Q+-1) {
		goto aM
	}
	bF = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	bG = float64(0)
	if base.F64_gt(bF, bG)|base.F64_lt(bF, bG) != 1 {
		goto k
	}
l:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 37
	bJ = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = bJ
	g = c + l1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	ad = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = base.I64_extend_i32_u(D) & 255
	if 1 < uint32((D+-1)&255) {
		goto aN
	}
	bK = float64(0)
	if base.F64_gt(ad, bK)|base.F64_lt(ad, bK) != 1 {
		goto m
	}
	goto b
aL:
	if P == 0 {
		goto b
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dG
	ch = Fn10003(m, b+992)
	a = m.M
	if ch == 0 {
		goto b
	}
	goto E
k:
	dM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dN
	Fn10157(m, b+1296, b+928, 207456, 3886656)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dP
	Fn10157(m, b+1280, b+912, 296536, 3886728)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if 1 < uint64(a4+-1) {
		goto aO
	}
	bH = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	bI = float64(0)
	if base.F64_gt(bH, bI)|base.F64_lt(bH, bI) == 1 {
		goto l
	}
	goto b
aM:
	if Q == 0 {
		goto k
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dL
	ck = Fn10003(m, b+944)
	a = m.M
	if ck != 0 {
		goto l
	}
	goto k
aO:
	if a4 == 0 {
		goto b
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dR
	cn = Fn10003(m, b+896)
	a = m.M
	if cn == 0 {
		goto b
	}
	goto l
m:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = bJ
	cp = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(cp)
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 4607182418800017408
	dU = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dU
	dV = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dV
	Fn10157(m, b+3440, b+864, 97312, 3886800)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = R
	Fn10157(m, b+3440, b+848, 97328, 3886872)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = U
	a5 = 4691399511929520128
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = a5
	a6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = T
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dX
	Fn9870(m, b+3440, b+832, b+816, b+800)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto b
aN:
	if D&255 == 0 {
		goto m
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dT
	co = Fn10003(m, b+880)
	a = m.M
	if co != 0 {
		goto b
	}
	goto m
d:
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = d3
	goto u
S:
	if a7 == 0 {
		goto d
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d1
	al = Fn10003(m, b+768)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 2
	if al != 0 {
		goto aP
	}
	bO = float64(1)
aQ:
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = bO
	if al != 0 {
		goto u
	}
	goto d
T:
	bN = af
	goto U
aP:
	bO = float64(0)
	goto aQ
V:
	h = base.I32_trunc_sat_f64_u(f3)
	goto W
v:
	ec = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ed
	Fn9162(m, b+3440, b+752, 444072, 3886944)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto Y
e:
	bR = float64(123816)
	goto ab
Z:
	if ba == 0 {
		goto e
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ef
	cx = Fn10003(m, b+736)
	a = m.M
	if cx != 0 {
		goto aa
	}
	goto e
ac:
	j = base.I32_trunc_sat_f64_u(f5)
	goto ad
w:
	en = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eo
	Fn9162(m, b+3440, b+672, 444040, 3887016)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto af
f:
	et = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eu
	cH = Fn10129(m, b+608, 446008, 11)
	a = m.M
	if cH != 0 {
		goto F
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	if 1 < uint64(bf+-1) {
		goto aR
	}
	bU = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	bV = float64(0)
	if base.F64_gt(bU, bV)|base.F64_lt(bU, bV) == 1 {
		goto c
	}
G:
	ex = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ey
	Fn10157(m, b+3440, b+576, 207456, 3887088)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = V
	ez = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ez
	if V == 0 {
		goto c
	}
	if V != 7 {
		goto aS
	}
	f7 = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	if base.I32_trunc_sat_f64_u(f7) == 0 {
		goto c
	}
aS:
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = eB
	Fn10157(m, b+3440, b+560, 296536, 3887160)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = W
	eC = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eC
	if 1 < uint64(W+-1) {
		goto aT
	}
	bW = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	bX = float64(0)
	if base.F64_gt(bW, bX)|base.F64_lt(bW, bX) != 1 {
		goto c
	}
F:
	eF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eG
	au = 0
	f8 = *(*float64)(unsafe.Add(a, uint32(l3)))
	eH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eH == 7 {
		goto aU
	}
	l = au
aV:
	if l == 0 {
		n = au
		goto aW
	}
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = cM
aW:
	if n == 0 {
		goto H
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[34])))
	if int32(uint32(G)>>16) != n {
		goto H
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	av = c + cN
	aw = G & 65535
	ax = aw << 3
	eI = int64(*(*uint8)(unsafe.Add(a, uint32(av+aw+ax&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = eI
	f9 = *(*float64)(unsafe.Add(a, uint32(av+ax+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = f9
aX:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bg
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = eL
	X = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = X
	if 1 < uint64(X+-1) {
		goto aY
	}
	bY = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	bZ = float64(0)
	if base.F64_gt(bY, bZ)|base.F64_lt(bY, bZ) != 1 {
		goto n
	}
I:
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	eT = *(*int64)(unsafe.Add(a, uint32(l3)))
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eS
	Fn9870(m, b+3440, b+496, b+480, b+464)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cR == 0 {
		goto aZ
	}
	eW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eX
	goto i
ag:
	if be == 0 {
		goto f
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = es
	cG = Fn10003(m, b+624)
	a = m.M
	if cG != 0 {
		goto c
	}
	goto f
aR:
	if bf == 0 {
		goto G
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ew
	cI = Fn10003(m, b+592)
	a = m.M
	if cI != 0 {
		goto c
	}
	goto G
aT:
	if W == 0 {
		goto c
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eE
	cL = Fn10003(m, b+544)
	a = m.M
	if cL == 0 {
		goto c
	}
	goto F
aU:
	l = base.I32_trunc_sat_f64_u(f8)
	goto aV
H:
	eJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eK
	Fn9162(m, b+3440, b+528, 444120, 3887232)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto aX
n:
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = eP
	goto I
aY:
	if X == 0 {
		goto n
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eN
	cP = Fn10003(m, b+512)
	a = m.M
	if cP != 0 {
		goto I
	}
	goto n
aZ:
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bi
	*(*int64)(unsafe.Add(a, uint32(l0))) = bi
	goto i
g:
	b2 = float64(0)
	goto aj
ah:
	if bj == 0 {
		goto g
	}
	eY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eZ
	cS = Fn10003(m, b+448)
	a = m.M
	if cS != 0 {
		goto ai
	}
	goto g
ak:
	o = base.I32_trunc_sat_f64_u(ga)
	goto al
x:
	e5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e6
	Fn9162(m, b+3440, b+432, 241168, 3887304)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto an
ao:
	q = base.I32_trunc_sat_f64_u(gc)
	goto ap
y:
	fd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fe
	Fn9162(m, b+3440, b+336, 444040, 3887376)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto ar
as:
	s = base.I32_trunc_sat_f64_u(ge)
	goto at
z:
	fl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fm
	Fn9162(m, b+3440, b+288, 444120, 3887448)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto av
h:
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fr
	goto A
aw:
	if aa == 0 {
		goto h
	}
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fp
	c4 = Fn10003(m, b+272)
	a = m.M
	if c4 != 0 {
		goto A
	}
	goto h
ax:
	u = base.I32_trunc_sat_f64_u(gg)
	goto ay
B:
	fu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fv
	Fn9162(m, b+3440, b+256, 444136, 3887520)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto aA
aB:
	w = base.I32_trunc_sat_f64_u(gi)
	goto aC
C:
	fI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fJ
	Fn9162(m, b+3440, b+128, 444040, 3887592)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto aE
aF:
	y = base.I32_trunc_sat_f64_u(gk)
	goto aG
D:
	fQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fR
	Fn9162(m, b+3440, b+80, 241168, 3887664)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto aI
aJ:
	by = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = by
	*(*int64)(unsafe.Add(a, uint32(l0))) = by
	goto i
}
func Fn2417(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ce, b, cf, cg, al, c, e, ch, f, O, ci, am, an, ao, cj, ck int32
	var cl, ap, g, cm, h, P, cn, aq, ar, as, co, cp, cq, cr, at, cs int32
	var ct, cu, au, i, cv, j, Q, cw, av, aw, ax, cx, cy, ay, k, cz int32
	var l, R, cA, az, aA, aB, cB, cC, aC, n, cD, o, S, cE, aD, aE int32
	var aF, cF, cG, aG, p, cH, q, T, cI, aH, aI, aJ, cJ, cK, cL, cM int32
	var cN, cO, aK, cP, cQ, cR, aL, r, cS, s, U, cT, aM, aN, aO, cU int32
	var cV, aP, t, cW, u, V, cX, aQ, aR, aS, cY, cZ, aT, v, c0, w int32
	var W, c1, aU, aV, aW, c2, c3, aX, x, c4, y, X, c5, aY, aZ, a0 int32
	var c6, c7, c8, c9, a1, da, db, dc, a2, z, dd, A, Y, de, a3, a4 int32
	var a5, df, dg, a6, B, dh, C, Z, di, a7, a8, a9, dj, dk, ba, D int32
	var dl, E, aa, dm, bb, bc, bd, dn, do, be, F, dp, G, ab, dq, bf int32
	var bg, bh, dr, ds, dt, bi, H, du, I, ac, dv, bj, bk, bl, dw, dx int32
	var bm, J, dy, K, ad, dz, bn, bo, bp, dA, dB, dC, dD int32
	var d, dE, dF, dG, dH, dI, dJ, bq, br, dK, dL, dM, dN, dO, dP, dQ int64
	var dR, dS, dT, dU, dV, dW, dX, bs, bt, dY, dZ, bu, bv, d0, d1, d2 int64
	var d3, d4, d5, ae, d6, d7, bw, d8, d9, ea, eb, ec, ed, bx, by, ee int64
	var ef, eg, eh, ei, ej, ek, el, af, ag, bz, bA, em, en, eo, ep, eq int64
	var er, bB, bC, es, et, eu, ev, ew, ex, ey, ez, bD, bE, eA, eB, eC int64
	var eD, eE, eF, eG, eH, eI, eJ, bF, bG, eK, eL, L, eM, eN, eO, bH int64
	var eP, eQ, eR, eS, eT, eU, bI, bJ, eV, eW, eX, eY, eZ, e0, e1, e2 int64
	var ah, ai, bK, bL, e3, e4, e5, e6, e7, e8, bM, bN, e9, fa, fb, fc int64
	var fd, fe, ff, fg, bO, bP, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq int64
	var N, fr, fs, ft, fu, fv, bQ, fw, fx, fy, fz, fA, fB, bR, bS, fC int64
	var fD, fE, fF, fG, fH, fI, fJ, aj, ak, bT, bU, fK, fL, fM, fN, fO int64
	var fP, bV, bW, fQ, fR, fS, fT, fU, fV, fW, fX, bX, bY, fY, fZ, bZ int64
	var b0, f0, f1, f2, f3, f4, f5, f6, f7, b1, b2, f8, f9, ga, gb, gc int64
	var gd, ge, gf, b3, b4, gg, gh, b5, b6, gi, gj, gk, gl, gm, gn, b7 int64
	var gp, gq, gr, gs, gt, b8, b9, gu, gv, gw, gx, gy, gz, gA, gB, gC float64
	var ca, cb, gD, gE, gF, gG, gH, gI, gJ, gK, gL, cc, cd, gM, gN, gO float64
	var gP, gQ, gR, gS, gT, gU, gV, gW, gX float64
	ce = m.G0
	b = ce - 3392
	m.G0 = b
	if 33030144 <= uint32(b+1344) {
		goto e
	}
	cf = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cf-(b+1344)) < 131073 {
		goto e
	}
	Fn8678(m, b+1344)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
e:
	d = 0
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
	dE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dF
	al = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	gp = *(*float64)(unsafe.Add(a, uint32(l2)))
	dG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dG == 7 {
		goto y
	}
	e = al
z:
	if e == 0 {
		f = al
		goto A
	}
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = ch
A:
	if f == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[35])))
	if int32(uint32(O)>>16) != f {
		goto f
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	am = c + ci
	an = O & 65535
	ao = an << 3
	dH = int64(*(*uint8)(unsafe.Add(a, uint32(am+an+ao&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dH
	gq = *(*float64)(unsafe.Add(a, uint32(am+ao+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = gq
B:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bq
	dK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dL
	Fn10157(m, b+1280, b+1152, 111736, 3919200)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dP = *(*int64)(unsafe.Add(a, uint32(l2)))
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dO
	Fn9870(m, b+1232, b+1136, b+1120, b+1104)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dT
	ap = 0
	gr = *(*float64)(unsafe.Add(a, uint32(l2)))
	dU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dU == 7 {
		goto C
	}
	g = ap
D:
	if g == 0 {
		h = ap
		goto E
	}
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = cm
E:
	if h == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[36])))
	if int32(uint32(P)>>16) != h {
		goto g
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	aq = c + cn
	ar = P & 65535
	as = ar << 3
	dV = int64(*(*uint8)(unsafe.Add(a, uint32(aq+ar+as&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dV
	gs = *(*float64)(unsafe.Add(a, uint32(aq+as+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = gs
F:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bs
	dY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dZ
	Fn10157(m, b+1232, b+1072, 127936, 3919344)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bv
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = d2
	Fn9870(m, b+1232, b+1056, b+1040, b+1024)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = d5
	Fn10157(m, b+1328, b+1008, 123848, 3919416)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	if ae == 0 {
		goto c
	}
	gt = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	at = base.I32_trunc_sat_f64_u(gt)
	if ae != 7 {
		goto G
	}
	if at == 0 {
		goto c
	}
G:
	if base.I32_wrap_i64(ae) != 72 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 1
	cs = *(*int32)(unsafe.Add(a, uint32(c+at)))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = base.F64_convert_i32_u(cs)
I:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	if 1 < uint64(bw+-1) {
		goto J
	}
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	b9 = float64(0)
	if base.F64_gt(b8, b9)|base.F64_lt(b8, b9) == 1 {
		goto h
	}
c:
	eI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = eJ
	Fn10157(m, b+1232, b+720, 97528, 3919848)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bF
	cN = Fn10129(m, b+704, 100104, 12)
	a = m.M
	if cN == 0 {
		goto b
	}
	eK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eL
	Fn10157(m, b+1232, b+688, 145384, 3919920)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = L
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = eM
	if L == 0 {
		goto d
	}
	gC = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	aK = base.I32_trunc_sat_f64_u(gC)
	if L != 7 {
		goto K
	}
	if aK == 0 {
		goto d
	}
K:
	if base.I32_wrap_i64(L) != 72 {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 1
	cP = *(*int32)(unsafe.Add(a, uint32(c+aK)))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(cP)
M:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	if 1 < uint64(bH+-1) {
		goto N
	}
	ca = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	cb = float64(0)
	if base.F64_gt(ca, cb)|base.F64_lt(ca, cb) == 1 {
		goto i
	}
d:
	fp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fq
	Fn10157(m, b+1232, b+400, 124256, 3920352)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = N
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fr
	if N == 0 {
		goto b
	}
	gL = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	a1 = base.I32_trunc_sat_f64_u(gL)
	if N != 7 {
		goto O
	}
	if a1 == 0 {
		goto b
	}
O:
	if base.I32_wrap_i64(N) != 72 {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 1
	da = *(*int32)(unsafe.Add(a, uint32(c+a1)))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(da)
Q:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	if 1 < uint64(bQ+-1) {
		goto R
	}
	cc = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	cd = float64(0)
	if base.F64_gt(cc, cd)|base.F64_lt(cc, cd) == 1 {
		goto j
	}
b:
	bi = 0
	gU = *(*float64)(unsafe.Add(a, uint32(l2)))
	f4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if f4 == 7 {
		goto S
	}
	H = bi
T:
	if H == 0 {
		I = bi
		goto U
	}
	du = int32(*(*uint16)(unsafe.Add(a, uint32(c+H)+6)))
	I = du
U:
	if I == 0 {
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+I<<2&28)+uint32(_consts[37])))
	if int32(uint32(ac)>>16) != I {
		goto k
	}
	dv = *(*int32)(unsafe.Add(a, uint32(c+H)+12))
	bj = c + dv
	bk = ac & 65535
	bl = bk << 3
	f5 = int64(*(*uint8)(unsafe.Add(a, uint32(bj+bk+bl&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = f5
	gV = *(*float64)(unsafe.Add(a, uint32(bj+bl+ac&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = gV
V:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b1
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f9
	Fn9881(m, b+1232, b+96, b+80)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	ga = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = gb
	bm = 0
	gW = *(*float64)(unsafe.Add(a, uint32(l2)))
	gc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gc == 7 {
		goto W
	}
	J = bm
X:
	if J == 0 {
		K = bm
		goto Y
	}
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(c+J)+6)))
	K = dy
Y:
	if K == 0 {
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+K<<2&28)+uint32(_consts[38])))
	if int32(uint32(ad)>>16) != K {
		goto l
	}
	dz = *(*int32)(unsafe.Add(a, uint32(c+J)+12))
	bn = c + dz
	bo = ad & 65535
	bp = bo << 3
	gd = int64(*(*uint8)(unsafe.Add(a, uint32(bn+bo+bp&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = gd
	gX = *(*float64)(unsafe.Add(a, uint32(bn+bp+ad&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = gX
Z:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = b3
	gg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gh
	Fn10157(m, b+1232, b+48, 127048, 3920928)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = b6
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gl
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gk
	Fn9870(m, b+1232, b+32, b+16, b)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if dD == 0 {
		goto aa
	}
	gm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gn
ab:
	m.G0 = b + 3392
	return
a:
	return
y:
	e = base.I32_trunc_sat_f64_u(gp)
	goto z
f:
	dI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dJ
	Fn9162(m, b+1232, b+1168, 443768, 3919128)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto B
C:
	g = base.I32_trunc_sat_f64_u(gr)
	goto D
g:
	dW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dX
	Fn9162(m, b+1232, b+1088, 443768, 3919272)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto F
H:
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = d7
	Fn9872(m, b+1312, b+992)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto I
h:
	au = 0
	gu = *(*float64)(unsafe.Add(a, uint32(l2)))
	ea = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ea == 7 {
		goto ac
	}
	i = au
ad:
	if i == 0 {
		j = au
		goto ae
	}
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = cv
ae:
	if j == 0 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[39])))
	if int32(uint32(Q)>>16) != j {
		goto m
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	av = c + cw
	aw = Q & 65535
	ax = aw << 3
	eb = int64(*(*uint8)(unsafe.Add(a, uint32(av+aw+ax&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = eb
	gv = *(*float64)(unsafe.Add(a, uint32(av+ax+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = gv
af:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bx
	ee = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ef
	Fn9881(m, b+1232, b+944, b+928)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = eh
	ay = 0
	gw = *(*float64)(unsafe.Add(a, uint32(l2)))
	ei = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ei == 7 {
		goto ag
	}
	k = ay
ah:
	if k == 0 {
		l = ay
		goto ai
	}
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = cz
ai:
	if l == 0 {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[40])))
	if int32(uint32(R)>>16) != l {
		goto n
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	az = c + cA
	aA = R & 65535
	aB = aA << 3
	ej = int64(*(*uint8)(unsafe.Add(a, uint32(az+aA+aB&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ej
	gx = *(*float64)(unsafe.Add(a, uint32(az+aB+R&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = gx
aj:
	af = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = af
	bz = 4683247182965374976
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bz
	bA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ag
	em = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bz
	Fn9870(m, b+1232, b+896, b+880, b+864)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	aC = 0
	gy = *(*float64)(unsafe.Add(a, uint32(l2)))
	eo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eo == 7 {
		goto ak
	}
	n = aC
al:
	if n == 0 {
		o = aC
		goto am
	}
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = cD
am:
	if o == 0 {
		goto o
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[41])))
	if int32(uint32(S)>>16) != o {
		goto o
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	aD = c + cE
	aE = S & 65535
	aF = aE << 3
	ep = int64(*(*uint8)(unsafe.Add(a, uint32(aD+aE+aF&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ep
	gz = *(*float64)(unsafe.Add(a, uint32(aD+aF+S&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = gz
an:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bB
	es = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = et
	Fn9881(m, b+1232, b+832, b+816)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ev
	aG = 0
	gA = *(*float64)(unsafe.Add(a, uint32(l2)))
	ew = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ew == 7 {
		goto ao
	}
	p = aG
ap:
	if p == 0 {
		q = aG
		goto aq
	}
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = cH
aq:
	if q == 0 {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[42])))
	if int32(uint32(T)>>16) != q {
		goto p
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	aH = c + cI
	aI = T & 65535
	aJ = aI << 3
	ex = int64(*(*uint8)(unsafe.Add(a, uint32(aH+aI+aJ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ex
	gB = *(*float64)(unsafe.Add(a, uint32(aH+aJ+T&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = gB
ar:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bD
	eA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = eB
	Fn10157(m, b+1264, b+784, 123848, 3919776)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eF = *(*int64)(unsafe.Add(a, uint32(l2)))
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = eE
	Fn9870(m, b+1232, b+768, b+752, b+736)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto c
J:
	if bw == 0 {
		goto c
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = d9
	cu = Fn10003(m, b+976)
	a = m.M
	if cu == 0 {
		goto c
	}
	goto h
ac:
	i = base.I32_trunc_sat_f64_u(gu)
	goto ad
m:
	ec = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ed
	Fn9162(m, b+1232, b+960, 444040, 3919488)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto af
ag:
	k = base.I32_trunc_sat_f64_u(gw)
	goto ah
n:
	ek = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = el
	Fn9162(m, b+1232, b+912, 444072, 3919560)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto aj
ak:
	n = base.I32_trunc_sat_f64_u(gy)
	goto al
o:
	eq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = er
	Fn9162(m, b+1232, b+848, 444040, 3919632)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto an
ao:
	p = base.I32_trunc_sat_f64_u(gA)
	goto ap
p:
	ey = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ez
	Fn9162(m, b+1232, b+800, 444120, 3919704)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto ar
L:
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eO
	Fn9872(m, b+1296, b+672)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto M
i:
	aL = 0
	gD = *(*float64)(unsafe.Add(a, uint32(l2)))
	eR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eR == 7 {
		goto as
	}
	r = aL
at:
	if r == 0 {
		s = aL
		goto au
	}
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = cS
au:
	if s == 0 {
		goto q
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[43])))
	if int32(uint32(U)>>16) != s {
		goto q
	}
	cT = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	aM = c + cT
	aN = U & 65535
	aO = aN << 3
	eS = int64(*(*uint8)(unsafe.Add(a, uint32(aM+aN+aO&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = eS
	gE = *(*float64)(unsafe.Add(a, uint32(aM+aO+U&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = gE
av:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bI
	eV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eW
	Fn9881(m, b+1232, b+624, b+608)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	eX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = eY
	aP = 0
	gF = *(*float64)(unsafe.Add(a, uint32(l2)))
	eZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eZ == 7 {
		goto aw
	}
	t = aP
ax:
	if t == 0 {
		u = aP
		goto ay
	}
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = cW
ay:
	if u == 0 {
		goto r
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[44])))
	if int32(uint32(V)>>16) != u {
		goto r
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	aQ = c + cX
	aR = V & 65535
	aS = aR << 3
	e0 = int64(*(*uint8)(unsafe.Add(a, uint32(aQ+aR+aS&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = e0
	gG = *(*float64)(unsafe.Add(a, uint32(aQ+aS+V&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = gG
az:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ah
	bK = 4684235369040838656
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bK
	bL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ai
	e3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bK
	Fn9870(m, b+1232, b+576, b+560, b+544)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	aT = 0
	gH = *(*float64)(unsafe.Add(a, uint32(l2)))
	e5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if e5 == 7 {
		goto aA
	}
	v = aT
aB:
	if v == 0 {
		w = aT
		goto aC
	}
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = c0
aC:
	if w == 0 {
		goto s
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[45])))
	if int32(uint32(W)>>16) != w {
		goto s
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	aU = c + c1
	aV = W & 65535
	aW = aV << 3
	e6 = int64(*(*uint8)(unsafe.Add(a, uint32(aU+aV+aW&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = e6
	gI = *(*float64)(unsafe.Add(a, uint32(aU+aW+W&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = gI
aD:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bM
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fa
	Fn9881(m, b+1232, b+512, b+496)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	fb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = fc
	aX = 0
	gJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	fd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fd == 7 {
		goto aE
	}
	x = aX
aF:
	if x == 0 {
		y = aX
		goto aG
	}
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = c4
aG:
	if y == 0 {
		goto t
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[46])))
	if int32(uint32(X)>>16) != y {
		goto t
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	aY = c + c5
	aZ = X & 65535
	a0 = aZ << 3
	fe = int64(*(*uint8)(unsafe.Add(a, uint32(aY+aZ+a0&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = fe
	gK = *(*float64)(unsafe.Add(a, uint32(aY+a0+X&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = gK
aH:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bO
	fh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fi
	Fn10157(m, b+1248, b+464, 145384, 3920280)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fm = *(*int64)(unsafe.Add(a, uint32(l2)))
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fl
	Fn9870(m, b+1232, b+448, b+432, b+416)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto d
N:
	if bH == 0 {
		goto d
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eQ
	cR = Fn10003(m, b+656)
	a = m.M
	if cR == 0 {
		goto d
	}
	goto i
as:
	r = base.I32_trunc_sat_f64_u(gD)
	goto at
q:
	eT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = eU
	Fn9162(m, b+1232, b+640, 444040, 3919992)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto av
aw:
	t = base.I32_trunc_sat_f64_u(gF)
	goto ax
r:
	e1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e2
	Fn9162(m, b+1232, b+592, 444072, 3920064)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto az
aA:
	v = base.I32_trunc_sat_f64_u(gH)
	goto aB
s:
	e7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e8
	Fn9162(m, b+1232, b+528, 444040, 3920136)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto aD
aE:
	x = base.I32_trunc_sat_f64_u(gJ)
	goto aF
t:
	ff = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fg
	Fn9162(m, b+1232, b+480, 444120, 3920208)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto aH
P:
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ft
	Fn9872(m, b+1232, b+384)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fv
	goto Q
j:
	a2 = 0
	gM = *(*float64)(unsafe.Add(a, uint32(l2)))
	fy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fy == 7 {
		goto aI
	}
	z = a2
aJ:
	if z == 0 {
		A = a2
		goto aK
	}
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = dd
aK:
	if A == 0 {
		goto u
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[47])))
	if int32(uint32(Y)>>16) != A {
		goto u
	}
	de = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	a3 = c + de
	a4 = Y & 65535
	a5 = a4 << 3
	fz = int64(*(*uint8)(unsafe.Add(a, uint32(a3+a4+a5&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = fz
	gN = *(*float64)(unsafe.Add(a, uint32(a3+a5+Y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = gN
aL:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bR
	fC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fD
	Fn9881(m, b+1232, b+336, b+320)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	fE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = fF
	a6 = 0
	gO = *(*float64)(unsafe.Add(a, uint32(l2)))
	fG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fG == 7 {
		goto aM
	}
	B = a6
aN:
	if B == 0 {
		C = a6
		goto aO
	}
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = dh
aO:
	if C == 0 {
		goto v
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[48])))
	if int32(uint32(Z)>>16) != C {
		goto v
	}
	di = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	a7 = c + di
	a8 = Z & 65535
	a9 = a8 << 3
	fH = int64(*(*uint8)(unsafe.Add(a, uint32(a7+a8+a9&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = fH
	gP = *(*float64)(unsafe.Add(a, uint32(a7+a9+Z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = gP
aP:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aj
	bT = 4683275220511883264
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bT
	bU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ak
	fK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fL
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bT
	Fn9870(m, b+1232, b+288, b+272, b+256)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	ba = 0
	gQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	fM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fM == 7 {
		goto aQ
	}
	D = ba
aR:
	if D == 0 {
		E = ba
		goto aS
	}
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(c+D)+6)))
	E = dl
aS:
	if E == 0 {
		goto w
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+E<<2&28)+uint32(_consts[49])))
	if int32(uint32(aa)>>16) != E {
		goto w
	}
	dm = *(*int32)(unsafe.Add(a, uint32(c+D)+12))
	bb = c + dm
	bc = aa & 65535
	bd = bc << 3
	fN = int64(*(*uint8)(unsafe.Add(a, uint32(bb+bc+bd&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = fN
	gR = *(*float64)(unsafe.Add(a, uint32(bb+bd+aa&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = gR
aT:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bV
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fR
	Fn9881(m, b+1232, b+224, b+208)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	fS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = fT
	be = 0
	gS = *(*float64)(unsafe.Add(a, uint32(l2)))
	fU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fU == 7 {
		goto aU
	}
	F = be
aV:
	if F == 0 {
		G = be
		goto aW
	}
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(c+F)+6)))
	G = dp
aW:
	if G == 0 {
		goto x
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+G<<2&28)+uint32(_consts[50])))
	if int32(uint32(ab)>>16) != G {
		goto x
	}
	dq = *(*int32)(unsafe.Add(a, uint32(c+F)+12))
	bf = c + dq
	bg = ab & 65535
	bh = bg << 3
	fV = int64(*(*uint8)(unsafe.Add(a, uint32(bf+bg+bh&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = fV
	gT = *(*float64)(unsafe.Add(a, uint32(bf+bh+ab&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = gT
aX:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bX
	fY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fZ
	Fn10157(m, b+1232, b+176, 124256, 3920712)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = b0
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	f3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f2
	Fn9870(m, b+1232, b+160, b+144, b+128)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto b
R:
	if bQ == 0 {
		goto b
	}
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fx
	dc = Fn10003(m, b+368)
	a = m.M
	if dc == 0 {
		goto b
	}
	goto j
aI:
	z = base.I32_trunc_sat_f64_u(gM)
	goto aJ
u:
	fA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fB
	Fn9162(m, b+1232, b+352, 444040, 3920424)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto aL
aM:
	B = base.I32_trunc_sat_f64_u(gO)
	goto aN
v:
	fI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fJ
	Fn9162(m, b+1232, b+304, 444072, 3920496)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto aP
aQ:
	D = base.I32_trunc_sat_f64_u(gQ)
	goto aR
w:
	fO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fP
	Fn9162(m, b+1232, b+240, 444040, 3920568)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto aT
aU:
	F = base.I32_trunc_sat_f64_u(gS)
	goto aV
x:
	fW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fX
	Fn9162(m, b+1232, b+192, 444120, 3920640)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto aX
S:
	H = base.I32_trunc_sat_f64_u(gU)
	goto T
k:
	f6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f7
	Fn9162(m, b+1232, b+112, 444040, 3920784)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto V
W:
	J = base.I32_trunc_sat_f64_u(gW)
	goto X
l:
	ge = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gf
	Fn9162(m, b+1232, b+64, 443768, 3920856)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto Z
aa:
	b7 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b7
	*(*int64)(unsafe.Add(a, uint32(l0))) = b7
	goto ab
}
func Fn3784(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var al, b, am, an, e, q, f, ao, g, d, h, ap, aq, ar, as, r int32
	var i, at, s, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, t, u int32
	var bH, v, w, bI, bJ, bK, bL, bM, bN, bO, x, bP, y, bQ, bR, bS int32
	var bT, bU, bV, bW, bX, bY int32
	var c, bZ, b0, z, b1, b2, b3, A, B, b4, b5, b6, b7, b8, b9, ca int64
	var cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq int64
	var cr, cs, ct, cu, cv, cw, cx, cy, cz, C, cA, cB, cC, cD, cE, cF int64
	var cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV int64
	var cW, cX, cY, cZ, c0, c1, c2, D, c3, c4, c5, c6, c7, E, c8, c9 int64
	var da, db, dc, F, dd, de, df, dg, dh, G, di, dj, dk, dl, dm, H int64
	var dn, do, dp, dq, dr, I, ds, dt, du, dv, dw, J, dx, dy, dz, dA int64
	var dB, dC, dD, dE, dF, K, dG, dH, dI, dJ, dK, L, dL, dM, dN, dO int64
	var dP, dQ, dR, dS, dT, dU, dV, N, dW, dX, dY, dZ, d0, O, d1, d2 int64
	var d3, d4, d5, P, d6, d7, d8, d9, ea, Q, eb, ec, ed, ee, ef, eg int64
	var eh, ei, ej, R, ek, el, em, en, eo, S, ep, eq, er, es, et, T int64
	var eu, ev, ew, ex, ey, U, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI int64
	var eJ, V, eK, eL, eM, eN, eO, W, eP, eQ, eR, eS, eT, X, eU, j int64
	var eV, eW, eX, eY, Y, k, eZ, Z, l, e0, aa, ab, e1, e2, n, e3 int64
	var e4, e5, o, e6, e7, e8, p, e9, fa, fb, ac, ad, ae, af, ag, ah int64
	var fc, ai, fd, fe, ff, fg, aj int64
	var fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, ak float64
	al = m.G0
	b = al - 4016
	m.G0 = b
	if 33030144 <= uint32(b+1968) {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(am-(b+1968)) < 131073 {
		goto b
	}
	Fn8678(m, b+1968)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
b:
	c = 0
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
	e = Fn10114(m, l1, 13)
	a = m.M
	q = 0
	f = *(*int32)(unsafe.Add(a, _consts[21]))
	ao = Fn10113(m, f+2963, q)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	d = e + g
	h = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+96)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(d)+88)) = base.F64_convert_i32_u(ao)
	Fn10056(m, e)
	a = m.M
	ap = Fn10113(m, f+2966, q)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(d)+72)) = base.F64_convert_i32_u(ap)
	Fn10056(m, e)
	a = m.M
	aq = Fn10113(m, f+2972, e)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(d)+144)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(d)+136)) = base.F64_convert_i32_u(aq)
	Fn10056(m, e)
	a = m.M
	ar = Fn10113(m, f+2975, e)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(d)+160)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(d)+152)) = base.F64_convert_i32_u(ar)
	Fn10056(m, e)
	a = m.M
	as = Fn10113(m, f+2978, e)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(d)+176)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(d)+168)) = base.F64_convert_i32_u(as)
	Fn10056(m, e)
	a = m.M
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = b0
	r = 2
	Fn9120(m, b+1936, r)
	a = m.M
	fh = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	i = g + base.I32_trunc_sat_f64_u(fh)
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4607182418800017408
	at = 1
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(at)
	s = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[51])))
	if s != 0 {
		goto d
	}
	au = Fn10115(m, 442336)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = base.F64_convert_i32_u(au)
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = z
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = b3
	Fn9394(m, b+1472, b+1360, 2261256, b+1344)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
e:
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = A
	B = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = B
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = A
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = b7
	Fn9304(m, b+1472, b+1328, b+1312, b+1296)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+1928))
	if ax == 6 {
		goto f
	}
	ay = Fn10113(m, f+2980, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(ay)
f:
	az = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if az == 0 {
		goto g
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cb
	Fn9166(m, b+1952, b+1280, 97848, b+1264, 3786864, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+1912))
	if aB == 6 {
		goto h
	}
	aC = Fn10113(m, f+2981, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_u(aC)
h:
	cc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cf
	Fn9166(m, b+1472, b+1248, 97912, b+1232, 3787368, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ch
	aE = *(*int32)(unsafe.Add(a, uint32(b)+1896))
	if aE == 6 {
		goto i
	}
	aF = Fn10113(m, f+2973, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = base.F64_convert_i32_u(aF)
i:
	ci = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cl
	Fn9166(m, b+1472, b+1216, 98008, b+1200, 3787584, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = cn
	aH = *(*int32)(unsafe.Add(a, uint32(b)+1880))
	if aH == 6 {
		goto j
	}
	aI = Fn10113(m, f+2969, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = base.F64_convert_i32_u(aI)
j:
	co = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cr
	Fn9166(m, b+1472, b+1184, 98096, b+1168, 3788160, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ct
	aK = *(*int32)(unsafe.Add(a, uint32(b)+1864))
	if aK == 6 {
		goto k
	}
	aL = Fn10113(m, f+2974, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_convert_i32_u(aL)
k:
	cu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cx
	Fn9166(m, b+1472, b+1152, 98968, b+1136, 3788520, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = cz
	C = int64(*(*uint8)(unsafe.Add(a, uint32(d)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = C
	fi = *(*float64)(unsafe.Add(a, uint32(d)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = fi
	cA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = C
	Fn9166(m, b+1472, b+1120, 99456, b+1104, 3788592, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = cE
	aO = *(*int32)(unsafe.Add(a, uint32(b)+1848))
	if aO == 6 {
		goto l
	}
	aP = Fn10113(m, f+2957, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = base.F64_convert_i32_u(aP)
l:
	cF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cI
	Fn9166(m, b+1472, b+1088, 100784, b+1072, 3788880, 1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = cK
	aR = *(*int32)(unsafe.Add(a, uint32(b)+1832))
	if aR == 6 {
		goto m
	}
	aS = Fn10113(m, f+2977, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = base.F64_convert_i32_u(aS)
m:
	cL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cO
	Fn9166(m, b+1472, b+1056, 98552, b+1040, 3789240, 1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = cQ
	aU = *(*int32)(unsafe.Add(a, uint32(b)+1816))
	if aU == 6 {
		goto n
	}
	aV = Fn10113(m, f+2952, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = base.F64_convert_i32_u(aV)
n:
	cR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cU
	Fn9166(m, b+1472, b+1024, 103344, b+1008, 3789456, 1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = cW
	aX = *(*int32)(unsafe.Add(a, uint32(b)+1800))
	if aX == 6 {
		goto o
	}
	aY = Fn10113(m, f+2982, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = base.F64_convert_i32_u(aY)
o:
	cX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c0
	Fn9166(m, b+1472, b+992, 102208, b+976, 3791616, 1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = c2
	a0 = Fn10113(m, f+2970, e)
	a = m.M
	D = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = base.F64_convert_i32_u(a0)
	c3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = D
	Fn9166(m, b+1472, b+960, 98120, b+944, 3791688, 1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = c7
	a2 = Fn10113(m, f+2955, e)
	a = m.M
	E = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_u(a2)
	c8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = E
	Fn9166(m, b+1472, b+928, 102008, b+912, 3791904, 1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = dc
	a4 = Fn10113(m, f+2951, 0)
	a = m.M
	F = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_u(a4)
	dd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = F
	Fn9166(m, b+1472, b+896, 103376, b+880, 3791976, 1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = dh
	a6 = Fn10113(m, f+2956, e)
	a = m.M
	G = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = base.F64_convert_i32_u(a6)
	di = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = G
	Fn9166(m, b+1472, b+864, 101912, b+848, 3792048, 1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = dm
	a8 = Fn10113(m, f+2960, 0)
	a = m.M
	H = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(a8)
	dn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = H
	Fn9166(m, b+1472, b+832, 103016, b+816, 3792192, 1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = dr
	ba = Fn10113(m, f+2971, e)
	a = m.M
	I = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_u(ba)
	ds = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = I
	Fn9166(m, b+1472, b+800, 102160, b+784, 3792480, 1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = dw
	bc = Fn10113(m, f+2961, e)
	a = m.M
	J = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_u(bc)
	dx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = J
	Fn9166(m, b+1472, b+768, 102104, b+752, 3792840, 1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = dB
	be = *(*int32)(unsafe.Add(a, uint32(b)+1960))
	if be == 0 {
		goto p
	}
	dC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dF
	Fn9166(m, b+1664, b+736, 102128, b+720, 3792912, 1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = Fn10113(m, f+2962, 0)
	a = m.M
	K = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(bg)
	dG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = K
	Fn9166(m, b+1472, b+704, 108240, b+688, 3793272, 1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = dK
	bi = Fn10113(m, f+2968, e)
	a = m.M
	L = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = base.F64_convert_i32_u(bi)
	dL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = L
	Fn9166(m, b+1472, b+672, 108800, b+656, 3793704, 1)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = dP
	bk = *(*int32)(unsafe.Add(a, uint32(b)+1960))
	if bk == 0 {
		goto q
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dT
	Fn9166(m, b+1472, b+640, 108368, b+624, 3793776, 1)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = dV
	bm = Fn10113(m, f+2965, e)
	a = m.M
	N = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(bm)
	dW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = N
	Fn9166(m, b+1472, b+608, 109024, b+592, 3794136, 1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = d0
	bo = Fn10113(m, f+2967, 0)
	a = m.M
	O = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_u(bo)
	d1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = O
	Fn9166(m, b+1472, b+576, 102592, b+560, 3794424, 1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = d5
	bq = Fn10113(m, f+2964, e)
	a = m.M
	P = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_u(bq)
	d6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = P
	Fn9166(m, b+1472, b+544, 109176, b+528, 3794568, 1)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ea
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	fj = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = Q
	eb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Q
	Fn9166(m, b+1472, b+512, 101840, b+496, 3794640, 1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ef
	bt = *(*int32)(unsafe.Add(a, uint32(b)+1960))
	if bt == 0 {
		goto r
	}
	eg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ej
	Fn9166(m, b+1472, b+480, 107128, b+464, 3794712, 1)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	R = int64(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = R
	fk = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = fk
	ek = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = R
	Fn9166(m, b+1472, b+448, 110088, b+432, 3794784, 1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = eo
	S = int64(*(*uint8)(unsafe.Add(a, uint32(d)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = S
	fl = *(*float64)(unsafe.Add(a, uint32(d)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = fl
	ep = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = S
	Fn9166(m, b+1472, b+416, 110152, b+400, 3794856, 1)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = et
	bx = Fn10113(m, f+2976, e)
	a = m.M
	T = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_u(bx)
	eu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = T
	Fn9166(m, b+1472, b+384, 101744, b+368, 3795144, 1)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	ex = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ey
	bz = Fn10113(m, f+2959, 0)
	a = m.M
	U = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u(bz)
	ez = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = U
	Fn9166(m, b+1472, b+352, 102928, b+336, 3795216, 1)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = eD
	bB = *(*int32)(unsafe.Add(a, uint32(b)+1960))
	if bB == 0 {
		goto s
	}
	eE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eH
	Fn9166(m, b+1472, b+320, 103536, b+304, 3795288, 1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = eJ
	bD = Fn10113(m, f+2953, e)
	a = m.M
	V = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(bD)
	eK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = V
	Fn9166(m, b+1472, b+288, 101936, b+272, 3795360, 1)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = eO
	W = int64(*(*uint8)(unsafe.Add(a, uint32(d)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = W
	fm = *(*float64)(unsafe.Add(a, uint32(d)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = fm
	eP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = W
	Fn9166(m, b+1472, b+256, 101792, b+240, 3795432, 1)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = eT
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = X
	eU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = eU
	if base.I32_wrap_i64(X) == 0 {
		goto t
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = j
	eV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	Fn9166(m, b+1472, b+224, 442616, b+208, 3795504, 1)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = eY
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 37
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(t)
	u = g + t
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(u)+576)))
	fn = *(*float64)(unsafe.Add(a, uint32(u)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = fn
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Y
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	Fn9881(m, b+1520, b+192, b+176)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 37
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(v)
	w = g + v
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(w)+2000)))
	fo = *(*float64)(unsafe.Add(a, uint32(w)+1992))
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = Z
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e0
	Fn9881(m, b+1472, b+160, b+144)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	fp = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aa)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = fp
	if uint32(base.I32_wrap_i64(aa)) < 3 {
		goto u
	}
	Fn10056(m, e)
	a = m.M
u:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	if ab == 0 {
		goto c
	}
	if ab != 7 {
		goto v
	}
	fq = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	if base.I32_trunc_sat_f64_u(fq) == 0 {
		goto c
	}
v:
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e2
	Fn10157(m, b+1472, b+128, 105616, 3795576)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = n
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = e3
	fr = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	*(*uint8)(unsafe.Add(a, uint32(d)+192)) = uint8(n)
	*(*float64)(unsafe.Add(a, uint32(d)+184)) = fr
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto w
	}
	Fn10056(m, e)
	a = m.M
w:
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e5
	Fn10157(m, b+1472, b+112, 106520, 3795648)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = o
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = e6
	fs = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	*(*uint8)(unsafe.Add(a, uint32(d)+208)) = uint8(o)
	*(*float64)(unsafe.Add(a, uint32(d)+200)) = fs
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto x
	}
	Fn10056(m, e)
	a = m.M
x:
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e8
	Fn10157(m, b+1472, b+96, 111512, 3795720)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = p
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = e9
	ft = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	*(*uint8)(unsafe.Add(a, uint32(d)+128)) = uint8(p)
	*(*float64)(unsafe.Add(a, uint32(d)+120)) = ft
	if uint32(base.I32_wrap_i64(p)) < 3 {
		goto y
	}
	Fn10056(m, e)
	a = m.M
y:
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fb
	Fn10157(m, b+1472, b+80, 107328, 3795792)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	fu = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*uint8)(unsafe.Add(a, uint32(d)+112)) = uint8(ac)
	*(*float64)(unsafe.Add(a, uint32(d)+104)) = fu
	if uint32(base.I32_wrap_i64(ac)) < 3 {
		goto z
	}
	Fn10056(m, e)
	a = m.M
z:
	bN = Fn10115(m, 443440)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(bN)
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ad
	ae = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ae
	af = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = af
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ag
	ah = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fc
	Fn9121(m, b+1472, b+64, b+48, b+32)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	fv = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(ai)
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = fv
	if uint32(base.I32_wrap_i64(ai)) < 3 {
		goto A
	}
	Fn10056(m, e)
	a = m.M
A:
	x = 0
	bP = Fn10113(m, f+2949, x)
	a = m.M
	y = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(y)
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = base.F64_convert_i32_u(bP)
	Fn10056(m, e)
	a = m.M
	bQ = Fn10113(m, f+2950, x)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(y)
	ak = base.F64_convert_i32_u(bQ)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = ak
	Fn10056(m, e)
	a = m.M
	fd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b))) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fg
	Fn9166(m, b+1472, b+16, 442616, b, 3796224, 1)
	a = m.M
	bR = m.ExcPending
	if bR == 0 {
		aj = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
		*(*int64)(unsafe.Add(a, uint32(l0))) = aj
		m.G0 = b + 4016
		return
	}
a:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(s)
	goto e
c:
	Fn10017(m, 42, 96968)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn10017(m, 42, 96824)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn10017(m, 42, 96824)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn10017(m, 42, 96824)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn10017(m, 42, 96824)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn10017(m, 42, 96824)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10017(m, 42, 96824)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var bT, b, bU, bV, aj, bW, bX, ak, bY, f, al, h, bZ, i, G, b0 int32
	var am, an, ao, b1, b2, c, ap, j, b3, k, H, b4, aq, ar, as, b5 int32
	var b6, I, at, b7, b8, au, b9, ca, cb, cc, av, l, cd, n, J, ce int32
	var aw, ax, ay, cf, cg, ch, ci, az, o, cj, p, K, ck, aA, aB, aC int32
	var cl, cm, cn, aD, q, co, r, L, cp, aE, aF, aG, cq, cr, aH, s int32
	var cs, t, N, ct, aI, aJ, aK, cu, cv, aL, u, cw, v, O, cx, aM int32
	var aN, aO, cy, cz, cA, aP, w, cB, x, P, cC, aQ, aR, aS, cD, cE int32
	var cF, cG, cH, aT, y, cI, z, Q, cJ, aU, aV, aW, cK, cL, cM, cN int32
	var cO, aX, A, cP, B, R, cQ, aY, aZ, a0, cR, cS, cT, cU, cV, cW int32
	var C, D, a1, a2, cX, cY, cZ, c0, c1, c2, c3, a3, E, c4, F, S int32
	var c5, a4, a5, a6, c6, c7 int32
	var d, a7, c8, c9, da, db, dc, dd, de, df, T, U, a8, a9, dg, dh int64
	var di, dj, dk, dl, ba, bb, dm, dn, do, dp, dq, dr, ds, dt, du, dv int64
	var dw, dx, dy, dz, bc, dA, dB, dC, dD, dE, dF, dG, dH, V, W, bd int64
	var be, dI, dJ, dK, dL, dM, dN, bf, dO, dP, dQ, dR, dS, dT, dU, dV int64
	var X, Y, dW, dX, dY, dZ, bg, bh, d0, d1, d2, d3, d4, d5, bi, bj int64
	var d6, d7, d8, d9, ea, eb, ec, ed, Z, aa, ee, ef, eg, eh, ei, ej int64
	var ek, el, em, en, eo, ep, ab, ac, eq, er, es, et, eu, ev, ew, ex int64
	var ey, ez, eA, eB, bk, eC, eD, eE, eF, eG, eH, eI, eJ, ad, ae, eK int64
	var eL, eM, eN, bl, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ int64
	var bm, bn, bo, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, af, fb int64
	var fc, fd, fe, ff, fg, fh, fi, fj, bp, bq, br, bs, bt, bu, fk, fl int64
	var fm, fn, fo, fp, bv, fq, fr, fs, bw, bx, ft, fu, fv, fw, fx, fy int64
	var fz, fA, by, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN int64
	var fO, fP, fQ, fR, bz, fS, fT, bA, fU, fV, fW, fX, fY, fZ, f0, f1 int64
	var ag, ah, f2, f3, f4, f5, f6, f7 int64
	var bB, bC, f8, f9, ga, gb, e, bD, bE, ai, gc, gd, bF, bG, ge, gf float64
	var g, bH, bI, gg, gh, gi, gj, gk, gl, bJ, bK, gm, gn, bL, bM, gp float64
	var gq, gr, bN, bO, gs, gt, gu, bP, bQ, bR, bS, gv, gw float64
	bT = m.G0
	b = bT - 3664
	m.G0 = b
	if 33030144 <= uint32(b+1616) {
		goto i
	}
	bU = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bU-(b+1616)) < 131073 {
		goto i
	}
	Fn8678(m, b+1616)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
i:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = d
	a7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(a7+-1) {
		goto G
	}
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	bB = *(*float64)(unsafe.Add(a, uint32(l5)))
	bC = float64(0)
	if base.F64_gt(bB, bC)|base.F64_lt(bB, bC) == 1 {
		f = aj
		goto j
	}
	c = aj
d:
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = 0
	ap = 0
	ga = *(*float64)(unsafe.Add(a, uint32(l2)))
	di = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if di == 7 {
		goto H
	}
	j = ap
I:
	if j == 0 {
		k = ap
		goto J
	}
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = b3
J:
	if k == 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[52])))
	if int32(uint32(H)>>16) != k {
		goto k
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	aq = c + b4
	ar = H & 65535
	as = ar << 3
	dj = int64(*(*uint8)(unsafe.Add(a, uint32(aq+ar+as&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dj
	gb = *(*float64)(unsafe.Add(a, uint32(aq+as+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = gb
K:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ba
	dm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dn
	Fn9881(m, b+1536, b+1200, b+1184)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dp
	I = 0
	at = Fn10106(m, I, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+at))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_u(at)
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+1608))
	if b7 == I {
		goto L
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dt
	Fn9166(m, b+1568, b+1168, 130624, b+1152, 3339672, 1)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dv
	au = c + l1
	Fn9907(m, b+1440, b+1136)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	e = float64(1)
l:
	dw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dz
	Fn9906(m, b+1408, b+1120, b+1104)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	if 1 < uint64(bc+-1) {
		goto M
	}
	bD = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	bE = float64(0)
	if base.F64_gt(bD, bE)|base.F64_lt(bD, bE) != 1 {
		goto e
	}
m:
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fR
	Fn9907(m, b+1440, b+896)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = 4681739752523694080
	bz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(bz+-1) {
		goto N
	}
	bP = *(*float64)(unsafe.Add(a, uint32(l4)))
	bQ = float64(0)
	if base.F64_gt(bP, bQ)|base.F64_lt(bP, bQ) == 1 {
		goto n
	}
o:
	bA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(bA+-1) {
		goto O
	}
	bR = *(*float64)(unsafe.Add(a, uint32(l5)))
	bS = float64(0)
	if base.F64_gt(bR, bS)|base.F64_lt(bR, bS) == 1 {
		goto p
	}
c:
	fW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fX
	a3 = 0
	gv = *(*float64)(unsafe.Add(a, uint32(l2)))
	fY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fY == 7 {
		goto P
	}
	E = a3
Q:
	if E == 0 {
		F = a3
		goto R
	}
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+E)+6)))
	F = c4
R:
	if F == 0 {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+F<<2&28)+uint32(_consts[54])))
	if int32(uint32(S)>>16) != F {
		goto q
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c+E)+12))
	a4 = c + c5
	a5 = S & 65535
	a6 = a5 << 3
	fZ = int64(*(*uint8)(unsafe.Add(a, uint32(a4+a5+a6&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fZ
	gw = *(*float64)(unsafe.Add(a, uint32(a4+a6+S&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = gw
r:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ag
	f2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = f7
	Fn9876(m, l0, b+832, b+816, b+800, b+784)
	a = m.M
	c7 = m.ExcPending
	if c7 == 0 {
		m.G0 = b + 3664
		return
	}
a:
	return
j:
	da = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = db
	al = 0
	f8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	dc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dc == 7 {
		goto S
	}
	h = al
T:
	if h == 0 {
		i = al
		goto U
	}
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(f+h)+6)))
	i = bZ
U:
	if i == 0 {
		goto s
	}
	G = *(*int32)(unsafe.Add(a, uint32(f+i<<2&28)+uint32(_consts[55])))
	if int32(uint32(G)>>16) != i {
		goto s
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(f+h)+12))
	am = f + b0
	an = G & 65535
	ao = an << 3
	dd = int64(*(*uint8)(unsafe.Add(a, uint32(am+an+ao&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dd
	f9 = *(*float64)(unsafe.Add(a, uint32(am+ao+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = f9
V:
	T = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = T
	a8 = 4688302050235121664
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = a8
	a9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = U
	dg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = a8
	Fn9870(m, b+1440, b+1264, b+1248, b+1232)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	c = f
	goto d
G:
	if a7 == 0 {
		bW = *(*int32)(unsafe.Add(a, _consts[1]))
		c = bW
		goto d
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = c9
	bX = 0
	ak = *(*int32)(unsafe.Add(a, _consts[1]))
	bY = Fn10003(m, b+1296)
	a = m.M
	if bY == bX {
		c = ak
		goto d
	}
	f = ak
	goto j
S:
	h = base.I32_trunc_sat_f64_u(f8)
	goto T
s:
	de = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = df
	Fn9162(m, b+1440, b+1280, 265360, 3339528)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto V
H:
	j = base.I32_trunc_sat_f64_u(ga)
	goto I
k:
	dk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dl
	Fn9162(m, b+1440, b+1216, 244960, 3339600)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto K
L:
	Fn10017(m, 42, 96824)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ai = float64(0)
	if base.F64_gt(e, ai)|base.F64_lt(e, ai) != 0 {
		g = ai
		goto f
	}
	dC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dD
	av = 0
	gc = *(*float64)(unsafe.Add(a, uint32(l2)))
	dE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dE == 7 {
		goto W
	}
	l = av
X:
	if l == 0 {
		n = av
		goto Y
	}
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = cd
Y:
	if n == 0 {
		goto t
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+3339744+n<<2&28)))
	if int32(uint32(J)>>16) != n {
		goto t
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	aw = c + ce
	ax = J & 65535
	ay = ax << 3
	dF = int64(*(*uint8)(unsafe.Add(a, uint32(aw+ax+ay&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dF
	gd = *(*float64)(unsafe.Add(a, uint32(aw+ay+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = gd
Z:
	V = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = V
	bd = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bd
	be = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = W
	dI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bd
	Fn9870(m, b+1440, b+1056, b+1040, b+1024)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dN
	Fn9906(m, b+1376, b+1008, b+992)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	if 1 < uint64(bf+-1) {
		goto aa
	}
	bF = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	bG = float64(0)
	if base.F64_gt(bF, bG)|base.F64_lt(bF, bG) == 1 {
		goto u
	}
	g = e
f:
	bg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(bh+-1) {
		goto ab
	}
	bH = *(*float64)(unsafe.Add(a, uint32(l4)))
	bI = float64(0)
	if base.F64_gt(bH, bI)|base.F64_lt(bH, bI) == 1 {
		goto v
	}
w:
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = d9
	aH = 0
	gi = *(*float64)(unsafe.Add(a, uint32(l2)))
	ea = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ea == 7 {
		goto ac
	}
	s = aH
ad:
	if s == 0 {
		t = aH
		goto ae
	}
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = cs
ae:
	if t == 0 {
		goto x
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+3339960+t<<2&28)))
	if int32(uint32(N)>>16) != t {
		goto x
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	aI = c + ct
	aJ = N & 65535
	aK = aJ << 3
	eb = int64(*(*uint8)(unsafe.Add(a, uint32(aI+aJ+aK&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = eb
	gj = *(*float64)(unsafe.Add(a, uint32(aI+aK+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = gj
af:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aa
	ee = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = eh
	Fn9870(m, b+1440, b+688, b+672, b+656)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = el
	aL = 0
	gk = *(*float64)(unsafe.Add(a, uint32(l2)))
	em = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if em == 7 {
		goto ag
	}
	u = aL
ah:
	if u == 0 {
		v = aL
		goto ai
	}
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = cw
ai:
	if v == 0 {
		goto y
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+3340032+v<<2&28)))
	if int32(uint32(O)>>16) != v {
		goto y
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	aM = c + cx
	aN = O & 65535
	aO = aN << 3
	en = int64(*(*uint8)(unsafe.Add(a, uint32(aM+aN+aO&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = en
	gl = *(*float64)(unsafe.Add(a, uint32(aM+aO+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = gl
aj:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ab
	eq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	er = *(*int64)(unsafe.Add(a, uint32(l2)))
	es = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eq
	eu = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ez
	Fn9924(m, b+1440, b+624, b+608, b+592, b+576, b+560, b+544)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = eB
ak:
	bk = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(bk+-1) {
		goto al
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(l5)))
	bK = float64(0)
	if base.F64_gt(bJ, bK)|base.F64_lt(bJ, bK) == 1 {
		goto z
	}
b:
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fa
	Fn10157(m, b+1440, b+304, 140296, 3340392)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = af
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fb
	if 1 < uint64(af+-1) {
		goto am
	}
	bN = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	bO = float64(0)
	if base.F64_gt(bN, bO)|base.F64_lt(bN, bO) == 1 {
		goto A
	}
g:
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fp
	Fn10157(m, b+1440, b+176, 130624, 3340536)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bv
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fq
	if base.I32_wrap_i64(bv) != 72 {
		goto an
	}
	gu = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	cU = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(gu))+12))
	if cU == 0 {
		goto ao
	}
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fs
	Fn10157(m, b+1504, b+96, 111680, 3340608)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bw
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fw
	Fn9870(m, b+1440, b+80, b+64, b+48)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = fy
ap:
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = fH
	e = g
	goto l
M:
	if bc == 0 {
		goto e
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dB
	cc = Fn10003(m, b+1088)
	a = m.M
	if cc != 0 {
		goto m
	}
	goto e
W:
	l = base.I32_trunc_sat_f64_u(gc)
	goto X
t:
	dG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dH
	Fn9162(m, b+1440, b+1072, 268080, 3339744)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto Z
u:
	dQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dR
	az = 0
	ge = *(*float64)(unsafe.Add(a, uint32(l2)))
	dS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dS == 7 {
		goto aq
	}
	o = az
ar:
	if o == 0 {
		p = az
		goto as
	}
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = cj
as:
	if p == 0 {
		goto B
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[56])))
	if int32(uint32(K)>>16) != p {
		goto B
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	aA = c + ck
	aB = K & 65535
	aC = aB << 3
	dT = int64(*(*uint8)(unsafe.Add(a, uint32(aA+aB+aC&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dT
	gf = *(*float64)(unsafe.Add(a, uint32(aA+aC+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = gf
at:
	X = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = X
	dW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dZ
	Fn9870(m, b+1440, b+944, b+928, b+912)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto m
aa:
	if base.B2i32(bf == 0) != 0 {
		g = e
		goto f
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dP
	ci = Fn10003(m, b+976)
	a = m.M
	if ci == 0 {
		g = e
		goto f
	}
	goto u
aq:
	o = base.I32_trunc_sat_f64_u(ge)
	goto ar
B:
	dU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dV
	Fn9162(m, b+1440, b+960, 290928, 3339816)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto at
v:
	aD = 0
	gg = *(*float64)(unsafe.Add(a, uint32(l2)))
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d2 == 7 {
		goto au
	}
	q = aD
av:
	if q == 0 {
		r = aD
		goto aw
	}
	co = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = co
aw:
	if r == 0 {
		goto C
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+3339888+r<<2&28)))
	if int32(uint32(L)>>16) != r {
		goto C
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	aE = c + cp
	aF = L & 65535
	aG = aF << 3
	d3 = int64(*(*uint8)(unsafe.Add(a, uint32(aE+aF+aG&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = d3
	gh = *(*float64)(unsafe.Add(a, uint32(aE+aG+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = gh
ax:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bi
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d7
	Fn9881(m, b+1520, b+736, b+720)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto ak
ab:
	if bh == 0 {
		goto w
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d1
	cn = Fn10003(m, b+768)
	a = m.M
	if cn == 0 {
		goto w
	}
	goto v
au:
	q = base.I32_trunc_sat_f64_u(gg)
	goto av
C:
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d5
	Fn9162(m, b+1440, b+752, 269912, 3339888)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto ax
ac:
	s = base.I32_trunc_sat_f64_u(gi)
	goto ad
x:
	ec = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ed
	Fn9162(m, b+1440, b+704, 292080, 3339960)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto af
ag:
	u = base.I32_trunc_sat_f64_u(gk)
	goto ah
y:
	eo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ep
	Fn9162(m, b+1440, b+640, 289680, 3340032)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto aj
z:
	eE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = eF
	aP = 0
	gm = *(*float64)(unsafe.Add(a, uint32(l2)))
	eG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eG == 7 {
		goto ay
	}
	w = aP
az:
	if w == 0 {
		x = aP
		goto aA
	}
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = cB
aA:
	if x == 0 {
		goto D
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+3340104+x<<2&28)))
	if int32(uint32(P)>>16) != x {
		goto D
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	aQ = c + cC
	aR = P & 65535
	aS = aR << 3
	eH = int64(*(*uint8)(unsafe.Add(a, uint32(aQ+aR+aS&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = eH
	gn = *(*float64)(unsafe.Add(a, uint32(aQ+aS+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = gn
aB:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ad
	eK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eN
	Fn9870(m, b+1360, b+496, b+480, b+464)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	if 1 < uint64(bl+-1) {
		goto aC
	}
	bL = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	bM = float64(0)
	if base.F64_gt(bL, bM)|base.F64_lt(bL, bM) != 1 {
		goto h
	}
	goto b
al:
	if bk == 0 {
		goto b
	}
	eC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eD
	cA = Fn10003(m, b+528)
	a = m.M
	if cA == 0 {
		goto b
	}
	goto z
ay:
	w = base.I32_trunc_sat_f64_u(gm)
	goto az
D:
	eI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eJ
	Fn9162(m, b+1440, b+512, 106240, 3340104)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto aB
h:
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eR
	Fn10157(m, b+1600, b+432, 97528, 3340176)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eT
	cH = Fn10129(m, b+416, 107128, 13)
	a = m.M
	if cH != 0 {
		goto b
	}
	eU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = eV
	aT = 0
	gp = *(*float64)(unsafe.Add(a, uint32(l2)))
	eW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eW == 7 {
		goto aD
	}
	y = aT
aE:
	if y == 0 {
		z = aT
		goto aF
	}
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = cI
aF:
	if z == 0 {
		goto E
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+3340248+z<<2&28)))
	if int32(uint32(Q)>>16) != z {
		goto E
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	aU = c + cJ
	aV = Q & 65535
	aW = aV << 3
	eX = int64(*(*uint8)(unsafe.Add(a, uint32(aU+aV+aW&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = eX
	gq = *(*float64)(unsafe.Add(a, uint32(aU+aW+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = gq
aG:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bm
	bo = int64(*(*uint8)(unsafe.Add(a, uint32(au)+144)))
	gr = *(*float64)(unsafe.Add(a, uint32(au)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bo
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e0
	Fn10157(m, b+1488, b+384, 235968, 3340320)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e3
	Fn9876(m, b+1440, b+368, b+352, b+336, b+320)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto b
aC:
	if bl == 0 {
		goto h
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eP
	cF = Fn10003(m, b+448)
	a = m.M
	if cF != 0 {
		goto b
	}
	goto h
aD:
	y = base.I32_trunc_sat_f64_u(gp)
	goto aE
E:
	eY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eZ
	Fn9162(m, b+1440, b+400, 245448, 3340248)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto aG
A:
	fe = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ff
	aX = 0
	gs = *(*float64)(unsafe.Add(a, uint32(l2)))
	fg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fg == 7 {
		goto aH
	}
	A = aX
aI:
	if A == 0 {
		B = aX
		goto aJ
	}
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = cP
aJ:
	if B == 0 {
		goto F
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+3340464+B<<2&28)))
	if int32(uint32(R)>>16) != B {
		goto F
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	aY = c + cQ
	aZ = R & 65535
	a0 = aZ << 3
	fh = int64(*(*uint8)(unsafe.Add(a, uint32(aY+aZ+a0&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fh
	gt = *(*float64)(unsafe.Add(a, uint32(aY+a0+R&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = gt
aK:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = bq
	br = 4684060546692022272
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = br
	bs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bs
	bt = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bt
	bu = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bp
	fk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bs
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bt
	Fn9933(m, b+1440, b+256, b+240, b+224, b+208, b+192)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto g
am:
	if af == 0 {
		goto g
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fd
	cO = Fn10003(m, b+288)
	a = m.M
	if cO == 0 {
		goto g
	}
	goto A
aH:
	A = base.I32_trunc_sat_f64_u(gs)
	goto aI
F:
	fi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fj
	Fn9162(m, b+1440, b+272, 267784, 3340464)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto aK
an:
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fJ
	Fn10157(m, b+1456, b+160, 111680, 6203976)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fP
	Fn9870(m, b+1584, b+144, b+128, b+112)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	e = g
	goto l
ao:
	C = Fn10049(m, ca, 72)
	a = m.M
	D = c + C
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 2
	a1 = 16
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = C + a1
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = a2
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fA
	Fn10109(m, C, a2, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = base.F64_convert_i32_u(C)
	by = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = by
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b))) = fD
	Fn9301(m, b+1440, b+a1, b)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = fF
	goto ap
n:
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = 4681885987570188288
	goto c
N:
	if bz == 0 {
		goto o
	}
	fS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fT
	c2 = Fn10003(m, b+880)
	a = m.M
	if c2 == 0 {
		goto o
	}
	goto n
p:
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = 4681744700326019072
	goto c
O:
	if bA == 0 {
		goto c
	}
	fU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fV
	c3 = Fn10003(m, b+864)
	a = m.M
	if c3 == 0 {
		goto c
	}
	goto p
P:
	E = base.I32_trunc_sat_f64_u(gv)
	goto Q
q:
	f0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = f1
	Fn9162(m, b+1440, b+848, 245008, 3340680)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto r
	goto r
}
func Fn5270(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var av, b, aw, ax, B, c, e, ay, f, r, az, C, D, E, aA, F int32
	var G, g, aB, h, s, aC, H, I, J, aD, aE, aF, K, i, aG, j int32
	var t, aH, L, N, O, aI, aJ, aK, u, P, k, aL, l, v, aM, Q int32
	var R, S, aN, aO, aP, aQ, aR, n, o, T, aS, aT, aU, U, p, aV int32
	var q, w, aW, V, W, X, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	var d, a6, a7, a8, a9, x, ba, bb, bc, bd, be, Y, Z, aa, ab, ac int64
	var bf, bg, bh, bi, bj, bk, bl, ad, ae, bm, bn, bo, bp, bq, br, bs int64
	var bt, bu, bv, af, bw, ag, ah, y, z, bx, by, bz, bA, bB, bC, ai int64
	var bD, bE, bF, aj, ak, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, al int64
	var am, an, ao, bQ, bR, A, ap, aq, bS, bT, ar, bU, bV, bW, bX, bY int64
	var bZ, b0, b1, b2, b3, as int64
	var b4, b5, at, b6, b7, b8, b9, ca, cb, cc, cd, ce, au float64
	av = m.G0
	b = av - 2736
	m.G0 = b
	if 33030144 <= uint32(b+688) {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aw-(b+688)) < 131073 {
		goto b
	}
	Fn8678(m, b+688)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	B = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	b4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a6 == 7 {
		goto i
	}
	e = B
j:
	if e == 0 {
		f = B
		goto k
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = ay
k:
	if f == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[57])))
	if int32(uint32(r)>>16) != f {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	C = c + az
	D = r & 65535
	E = D << 3
	a7 = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a7
	b5 = *(*float64)(unsafe.Add(a, uint32(C+E+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = b5
l:
	x = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = x
	ba = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ba
	at = *(*float64)(unsafe.Add(a, uint32(b)+672))
	F = base.I32_wrap_i64(x)
	if F != 72 {
		goto m
	}
	G = 0
	b6 = *(*float64)(unsafe.Add(a, uint32(l1)))
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bb == 7 {
		goto n
	}
	g = G
o:
	if g == 0 {
		h = G
		goto p
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aB
p:
	if h == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[58])))
	if int32(uint32(s)>>16) != h {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	H = c + aC
	I = s & 65535
	J = I << 3
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bc
	b7 = *(*float64)(unsafe.Add(a, uint32(H+J+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = b7
q:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Y
	Fn10157(m, b+624, b+368, 263304, 3008976)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(at))
	aa = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aa
	ab = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ab
	ac = 2
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ac
	bf = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bh
	Fn9083(m, b+544, b+352, b+336, b+320)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	u = b + 624
r:
	bq = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = br
	P = 0
	ca = *(*float64)(unsafe.Add(a, uint32(l1)))
	bs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bs == 7 {
		goto s
	}
	k = P
t:
	if k == 0 {
		l = P
		goto u
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aL
u:
	if l == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[59])))
	if int32(uint32(v)>>16) != l {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	Q = c + aM
	R = v & 65535
	S = R << 3
	bt = int64(*(*uint8)(unsafe.Add(a, uint32(Q+R+S&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bt
	cb = *(*float64)(unsafe.Add(a, uint32(Q+S+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = cb
v:
	af = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = af
	bw = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bw
	if base.I32_wrap_i64(af) != 72 {
		goto w
	}
	cc = *(*float64)(unsafe.Add(a, uint32(b)+672))
	aO = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cc))+12))
	if aO == 0 {
		goto x
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ag
	Fn10157(m, b+544, b+224, 111680, 3009336)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = z
	bx = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bA
	Fn9870(m, b+656, b+208, b+192, b+176)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
f:
	U = 0
	cd = *(*float64)(unsafe.Add(a, uint32(l1)))
	bM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bM == 7 {
		goto y
	}
	p = U
z:
	if p == 0 {
		q = U
		goto A
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = aV
A:
	if q == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[60])))
	if int32(uint32(w)>>16) != q {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	V = c + aW
	W = w & 65535
	X = W << 3
	bN = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bN
	ce = *(*float64)(unsafe.Add(a, uint32(V+X+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = ce
B:
	al = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = al
	Fn10157(m, b+544, b+96, 263304, 3009480)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = an
	Fn9067(m, b+544, b+80)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bR
	A = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = A
	au = *(*float64)(unsafe.Add(a, uint32(b)+544))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = au
	if base.I32_wrap_i64(A) != 4 {
		goto C
	}
	ap = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ap
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aq
	Fn9085(m, b+544, b+64)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bT
D:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bX
	Fn9558(m, b+544, b+48, b+32)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bZ
E:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+648))
	if a3 == 0 {
		goto F
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b))) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b3
	Fn9166(m, b+576, b+16, 263304, b, 3009552, 1)
	a = m.M
	a4 = m.ExcPending
	if a4 == 0 {
		as = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
		*(*int64)(unsafe.Add(a, uint32(l0))) = as
		m.G0 = b + 2736
		return
	}
a:
	return
i:
	e = base.I32_trunc_sat_f64_u(b4)
	goto j
c:
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a9
	Fn9162(m, b+544, b+464, 134096, 3008832)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto l
G:
	Fn10017(m, 42, 96824)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = at
	K = 0
	b8 = *(*float64)(unsafe.Add(a, uint32(l1)))
	bi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bi == 7 {
		goto H
	}
	i = K
I:
	if i == 0 {
		j = K
		goto J
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aG
J:
	if j == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[61])))
	if int32(uint32(t)>>16) != j {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	L = c + aH
	N = t & 65535
	O = N << 3
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bj
	b9 = *(*float64)(unsafe.Add(a, uint32(L+O+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = b9
K:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ad
	Fn10157(m, b+608, b+432, 263304, 3009120)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if F == 0 {
		goto G
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bp
	Fn9166(m, b+592, b+416, 352, b+400, 3009192, 1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	u = b + 592
	goto r
n:
	g = base.I32_trunc_sat_f64_u(b6)
	goto o
d:
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = be
	Fn9162(m, b+544, b+384, 245536, 3008904)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto q
H:
	i = base.I32_trunc_sat_f64_u(b8)
	goto I
h:
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bl
	Fn9162(m, b+544, b+448, 245536, 3009048)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto K
s:
	k = base.I32_trunc_sat_f64_u(ca)
	goto t
e:
	bu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bv
	Fn9162(m, b+544, b+304, 134096, 3009264)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto v
w:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aj
	Fn10157(m, b+560, b+288, 111680, 6198720)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bL
	Fn9870(m, b+544, b+272, b+256, b+240)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto f
x:
	aR = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	n = Fn10049(m, aR, 72)
	a = m.M
	o = c + n
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = n + 16
	T = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bC
	Fn10109(m, n, T, b+160)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(n)
	ai = 72
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ai
	bD = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bF
	Fn9301(m, b+656, b+144, b+128)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto f
y:
	p = base.I32_trunc_sat_f64_u(cd)
	goto z
g:
	bO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bP
	Fn9162(m, b+544, b+112, 245536, 3009408)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto B
C:
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = 4607182418800017408
	ar = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ar
	if A != ar {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_add(au, float64(1))
	goto E
F:
	Fn10017(m, 42, 96824)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8197(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aQ, b, aR, aS, o, aT, p, f, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var j, a2, a3, k, a4, a5, a6, a7, a8, a9, ba, d, bb, bc, bd, be int32
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int32
	var bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, l, bZ int32
	var b0 int32
	var c, n, q, r, s, t, u, b1, v, b2, b3, b4, b5, b6, b7, b8 int64
	var b9, ca, w, cb, cc, g, x, y, z, A, cd, ce, cf, cg, B, ch int64
	var ci, C, cj, ck, D, E, cl, cm, F, cn, co, G, cp, cq, H, cr int64
	var cs, I, ct, cu, J, cv, cw, cx, cy, cz, cA, K, cB, cC, L, cD int64
	var cE, N, O, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR int64
	var cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int64
	var c8, P, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, Q, R int64
	var S, dl, dm, T, dn, do, dp, dq, U, V, dr, ds, dt, du, dv, dw int64
	var dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, W, dL int64
	var dM, X, dN, dO, Y, dP, dQ, Z, aa, ab, ac, dR, dS, dT, dU, dV int64
	var dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, ad, d9, ea int64
	var eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, ae, h, af, ag, ah int64
	var ai, aj, em, en, ak, eo, ep, al, eq, er, am, an, ao, ap, es, et int64
	var eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ int64
	var eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ int64
	var e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, aq, ar, fc, fd int64
	var fe, ff, as, at, fg, fh, au, fi, fj, av, fk, fl, aw, fm, fn, ax int64
	var ay, fo, e, az, aA, fp, fq, aB, aC, i, fr, aD, aE, aF, aG, fs float64
	var ft, aH, aI, aJ, aK, fu, aL, aM, aN, fv, fw, aO, aP, fx float64
	aQ = m.G0
	b = aQ - 4224
	m.G0 = b
	if 33030144 <= uint32(b+2176) {
		goto l
	}
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aR-(b+2176)) < 131073 {
		goto l
	}
	Fn8678(m, b+2176)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
l:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = c
	ay = *(*float64)(unsafe.Add(a, uint32(l2)))
	n = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if n != 2 {
		goto m
	}
	o = base.I32_trunc_sat_f64_u(ay)
	if o == 1 {
		goto C
	}
	if o != 0 {
		goto m
	}
C:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = q
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	Fn9233(m, l0, b+16, b)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
b:
	m.G0 = b + 4224
	return
a:
	return
m:
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = u
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = b1
	if base.I32_wrap_i64(u) != 0 {
		goto D
	}
	fo = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	if base.I32_trunc_sat_f64_u(fo) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4647925921678884864
		goto b
	}
D:
	p = base.I32_trunc_sat_f64_u(ay)
	if n != 7 {
		goto E
	}
	if p == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4648066659167240192
		goto b
	}
E:
	f = base.I32_wrap_i64(n)
	switch f {
	case 0:
		goto F
	case 1:
		e = float64(216)
		goto c
	case 2:
		goto G
	case 3:
		goto n
	case 4:
		goto H
	case 5:
		goto I
	case 6:
		goto J
	default:
	}
	if f == 67 {
		goto K
	}
	if f != 195 {
		goto n
	}
K:
	e = float64(2856)
c:
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = e
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = v
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = b2
	aU = Fn10129(m, b+1696, 216, 6)
	a = m.M
	if aU == 0 {
		goto L
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = b4
	Fn8192(m, l0, b+1680)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
G:
	e = float64(96584)
	goto c
n:
	e = float64(111656)
	goto c
H:
	e = float64(96632)
	goto c
I:
	e = float64(96616)
	goto c
J:
	e = float64(96600)
	goto c
F:
	e = float64(536)
	goto c
L:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = b6
	aW = Fn10129(m, b+1664, 96632, 6)
	a = m.M
	if aW == 0 {
		goto M
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = b8
	Fn8193(m, l0, b+1648)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
M:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ca
	aY = Fn10129(m, b+1632, 2856, 6)
	a = m.M
	if aY == 0 {
		goto N
	}
	w = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(w+-1) {
		goto O
	}
	az = *(*float64)(unsafe.Add(a, uint32(l5)))
	aA = float64(0)
	if base.F64_gt(az, aA)|base.F64_lt(az, aA) == 1 {
		goto o
	}
p:
	if f < 6 {
		goto d
	}
	if f != 7 {
		goto P
	}
	if p == 0 {
		goto d
	}
P:
	if f|128 == 195 {
		goto d
	}
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aq
	ar = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ar
	fc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aq
	Fn9293(m, b+2160, b+1392, b+1376)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
Q:
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = as
	at = 4683926956029247488
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = as
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fh
	Fn9233(m, b+2144, b+1360, b+1344)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+2152))
	if l < 6 {
		goto e
	}
	fx = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.B2i32(l == 7)&base.B2i32(base.I32_trunc_sat_f64_u(fx) == 0) != 0 {
		goto e
	}
	if l|128 == 195 {
		goto e
	}
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = au
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fj
	av = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = au
	Fn9293(m, b+2128, b+1328, b+1312)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
R:
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = aw
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = fn
	ax = 4683926956029247488
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aw
	Fn9233(m, l0, b+1296, b+1280)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto b
N:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cu
	a6 = Fn10129(m, b+1264, 96600, 8)
	a = m.M
	if a6 == 0 {
		goto S
	}
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(J+-1) {
		goto T
	}
	aB = *(*float64)(unsafe.Add(a, uint32(l3)))
	aC = float64(0)
	if base.F64_gt(aB, aC)|base.F64_lt(aB, aC) != 1 {
		goto f
	}
U:
	e8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fb
	Fn8194(m, l0, b+1232, b+1216)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto b
o:
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = g
	x = 4686004483249930240
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = g
	y = 4693323313680744448
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = g
	Fn9329(m, b+2160, b+1600, b+1584)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = z
	A = 4692555648406126592
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = A
	cd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = z
	Fn9898(m, b+2144, b+1568, b+1552, b+1536)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+2152))
	if j < 6 {
		goto g
	}
	fp = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.B2i32(j == 7)&base.B2i32(base.I32_trunc_sat_f64_u(fp) == 0) != 0 {
		goto g
	}
	if j|128 == 195 {
		goto g
	}
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = B
	ch = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ci
	C = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = B
	Fn9293(m, b+2128, b+1520, b+1504)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
V:
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = D
	E = 4683926956029247488
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = D
	cl = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cm
	Fn9233(m, b+2112, b+1488, b+1472)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+2120))
	if k < 6 {
		goto h
	}
	fq = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	if base.B2i32(k == 7)&base.B2i32(base.I32_trunc_sat_f64_u(fq) == 0) != 0 {
		goto h
	}
	if k|128 == 195 {
		goto h
	}
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = F
	cn = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = co
	G = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = F
	Fn9293(m, b+2096, b+1456, b+1440)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
W:
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = H
	cr = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cs
	I = 4683926956029247488
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = H
	Fn9233(m, l0, b+1424, b+1408)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
O:
	if w == 0 {
		goto p
	}
	cb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = cc
	aZ = Fn10003(m, b+1616)
	a = m.M
	if aZ == 0 {
		goto p
	}
	goto o
g:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = ck
	goto V
h:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = cq
	goto W
S:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cy
	a8 = Fn10129(m, b+1200, 96616, 6)
	a = m.M
	if a8 == 0 {
		goto X
	}
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cA
	Fn8195(m, l0, l1, b+1184)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto b
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4693323382400221184
	goto b
T:
	if J == 0 {
		goto f
	}
	cv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cw
	a7 = Fn10003(m, b+1248)
	a = m.M
	if a7 != 0 {
		goto U
	}
	goto f
X:
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 37
	i = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = i
	ba = *(*int32)(unsafe.Add(a, _consts[1]))
	d = ba + l1
	K = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = K
	fr = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = fr
	if K != 6 {
		goto Y
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cC
	Fn8778(m, b+1840, b+1104)
	a = m.M
	L = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	if 1 < uint64(L+-1) {
		goto Z
	}
	aD = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	aE = float64(0)
	if base.F64_gt(aD, aE)|base.F64_lt(aD, aE) == 1 {
		goto q
	}
r:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cW
	Fn9881(m, b+1824, b+1008, b+992)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = cY
aa:
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = c0
ab:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c2
	bh = Fn10129(m, b+976, 49008, 16)
	a = m.M
	if bh == 0 {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4693323932156035072
	goto b
Y:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cM
	Fn10157(m, b+2064, b+1168, 96720, 6258768)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cS
	Fn9870(m, b+2128, b+1152, b+1136, b+1120)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto ab
q:
	N = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = N
	Fn10157(m, b+2080, b+1072, 96720, 4536312)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cK
	Fn9870(m, b+2112, b+1056, b+1040, b+1024)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto aa
Z:
	if L == 0 {
		goto r
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cE
	bb = Fn10003(m, b+1088)
	a = m.M
	if bb == 0 {
		goto r
	}
	goto q
ac:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c4
	bi = Fn10129(m, b+960, 591024, 16)
	a = m.M
	if bi != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4693324275753418752
		goto b
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = c6
	bj = Fn10129(m, b+944, 591064, 17)
	a = m.M
	if bj != 0 {
		goto ad
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = c8
	bk = Fn10129(m, b+928, 591088, 26)
	a = m.M
	if bk == 0 {
		goto ae
	}
ad:
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(P+-1) {
		goto af
	}
	aF = *(*float64)(unsafe.Add(a, uint32(l3)))
	aG = float64(0)
	if base.F64_gt(aF, aG)|base.F64_lt(aF, aG) != 1 {
		goto i
	}
ag:
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = e7
	Fn8194(m, l0, b+896, b+880)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto b
ae:
	db = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dc
	bm = Fn10129(m, b+864, 591120, 15)
	a = m.M
	if bm == 0 {
		goto ah
	}
	dd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = de
	Fn8195(m, l0, l1, b+848)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto b
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4693323382400221184
	goto b
af:
	if P == 0 {
		goto i
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = da
	bl = Fn10003(m, b+912)
	a = m.M
	if bl != 0 {
		goto ag
	}
	goto i
ah:
	df = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dg
	bo = Fn10129(m, b+832, 591144, 13)
	a = m.M
	if bo == 0 {
		goto ai
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bp != 1 {
		goto aj
	}
	dh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = di
ak:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = Q
	Fn9640(m, b+1824, b+800)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	fs = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	if base.F64_eq(fs, float64(0)) != 0 {
		goto al
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = 4693325306545569792
am:
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e3
	goto b
s:
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = e1
	goto am
t:
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = eZ
	goto s
j:
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eV
	Fn9881(m, b+1824, b+624, b+608)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = eX
	goto t
ai:
	dF = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dG
	bx = Fn10129(m, b+592, 591184, 14)
	a = m.M
	if bx == 0 {
		goto an
	}
	dH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dI
	Fn8196(m, l0, l1, b+576)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto b
aj:
	dj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dk
	Fn9062(m, b+1824, b+816)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto ak
al:
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = i
	S = int64(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = S
	ft = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = ft
	if S != 6 {
		goto ao
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dm
	Fn8778(m, b+1808, b+720)
	a = m.M
	T = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	if 1 < uint64(T+-1) {
		goto ap
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	aI = float64(0)
	if base.F64_gt(aH, aI)|base.F64_lt(aH, aI) == 1 {
		goto u
	}
	goto j
ao:
	dx = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dy
	Fn10157(m, b+2048, b+784, 96720, 6258840)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dE
	Fn9870(m, b+2096, b+768, b+752, b+736)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto s
u:
	dp = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dq
	Fn10157(m, b+1824, b+688, 96720, 4536384)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = U
	dr = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = du
	Fn9870(m, b+1824, b+672, b+656, b+640)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = dw
	goto t
ap:
	if T == 0 {
		goto j
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = do
	bs = Fn10003(m, b+704)
	a = m.M
	if bs == 0 {
		goto j
	}
	goto u
an:
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dK
	bz = Fn10129(m, b+560, 211864, 15)
	a = m.M
	if bz == 0 {
		goto aq
	}
	W = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(W+-1) {
		goto ar
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l4)))
	aK = float64(0)
	if base.F64_gt(aJ, aK)|base.F64_lt(aJ, aK) == 1 {
		goto v
	}
w:
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = i
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(d)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ak
	fw = *(*float64)(unsafe.Add(a, uint32(d)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = fw
	if ak != 6 {
		goto as
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ep
	Fn8778(m, b+1728, b+192)
	a = m.M
	al = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	if 1 < uint64(al+-1) {
		goto at
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	aP = float64(0)
	if base.F64_gt(aO, aP)|base.F64_lt(aO, aP) == 1 {
		goto x
	}
y:
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eL
	Fn9881(m, b+1824, b+96, b+80)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = eN
au:
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = eP
av:
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eR
	goto b
z:
	ae = 4693325650142953472
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ae
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = h
	af = 4686004483249930240
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h
	Fn9329(m, b+1824, b+336, b+320)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = ah
	ai = 4692555648406126592
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = ai
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aj
	em = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ag
	Fn9898(m, l0, b+304, b+288, b+272)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto b
A:
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = el
	goto z
k:
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eh
	Fn9881(m, b+1824, b+368, b+352)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = ej
	goto A
aq:
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = d8
	bG = *(*int32)(unsafe.Add(a, _consts[62]))
	if bG != 0 {
		aN = float64(87784)
		goto aw
	}
	bH = Fn9337(m)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aN = base.F64_convert_i32_u(bH)
aw:
	ad = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = aN
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	Fn9164(m, b+1824, b+64, b+48)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	fv = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	if base.F64_eq(fv, float64(0)) != 0 {
		goto ax
	}
	ec = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ed
	Fn8196(m, l0, l1, b+32)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto b
v:
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = i
	X = int64(*(*uint8)(unsafe.Add(a, uint32(d)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = X
	fu = *(*float64)(unsafe.Add(a, uint32(d)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = fu
	if X != 6 {
		goto ay
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dO
	Fn8778(m, b+1792, b+464)
	a = m.M
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	if 1 < uint64(Y+-1) {
		goto az
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	aM = float64(0)
	if base.F64_gt(aL, aM)|base.F64_lt(aL, aM) == 1 {
		goto B
	}
	goto k
ar:
	if W == 0 {
		goto w
	}
	dL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dM
	bA = Fn10003(m, b+544)
	a = m.M
	if bA == 0 {
		goto w
	}
	goto v
ay:
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dY
	Fn10157(m, b+2048, b+528, 96720, 6258984)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d4
	Fn9870(m, b+1824, b+512, b+496, b+480)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = d6
	goto z
B:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Z
	Fn10157(m, b+1824, b+432, 96720, 4536528)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ab
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dU
	Fn9870(m, b+1824, b+416, b+400, b+384)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = dW
	goto A
az:
	if Y == 0 {
		goto k
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dQ
	bB = Fn10003(m, b+448)
	a = m.M
	if bB == 0 {
		goto k
	}
	goto B
ax:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
as:
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ez
	Fn10157(m, b+2048, b+256, 96720, 6259056)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eF
	Fn9870(m, b+1824, b+240, b+224, b+208)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = eH
	goto av
x:
	am = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = am
	Fn10157(m, b+1824, b+160, 96720, 4536600)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ao
	es = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ev
	Fn9870(m, b+1824, b+144, b+128, b+112)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = ex
	goto au
at:
	if al == 0 {
		goto y
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = er
	bO = Fn10003(m, b+176)
	a = m.M
	if bO == 0 {
		goto y
	}
	goto x
d:
	fe = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = ff
	goto Q
e:
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = fl
	goto R
}
func Fn8427(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var bJ, b, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, C, bU, bV, D int32
	var bW, bX, bY, bZ, b0, E, ac, ad, b1, u, d, b2, b3, b4, b5, b6 int32
	var b7, ae, b8, h, v, af, b9, ca, cb, F, cc, cd, G, ce, cf, cg int32
	var ch, ci, cj, ck, H, cl, cm, I, cn, w, co, cp int32
	var c, cq, cr, cs, ct, J, ag, cu, cv, cw, cx, cy, ah, ai, aj, cz int64
	var cA, cB, cC, cD, cE, K, cF, cG, cH, cI, cJ, cK, cL, cM, ak, cN int64
	var cO, al, cP, cQ, am, an, cR, cS, ao, cT, cU, ap, cV, cW, aq, cX int64
	var cY, ar, cZ, c0, L, c1, c2, c3, c4, c5, c6, c7, c8, x, as, c9 int64
	var da, db, at, au, dc, dd, de, av, aw, ax, df, dg, ay, az, dh, di int64
	var dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, e int64
	var aA, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM int64
	var dN, dO, dP, N, y, aB, aC, aD, dQ, O, aE, aF, aG, aH, dR, P int64
	var aI, aJ, aK, aL, dS, Q, aM, aN, aO, aP, dT, R, aQ, aR, aS, aT int64
	var dU, S, aU, aV, aW, aX, dV, T, dW, dX, dY, dZ, d0, d1, aY, d2 int64
	var aZ, a0, d3, d4, d5, d6, d7, d8, a1, a2, d9, ea, a3, a4, eb, ec int64
	var ed, ee, ef, eg, a5, eh, ei, ej, a6, f, ek, el, em, z, a7, a8 int64
	var a9, ba, en, U, bb, bc, bd, be, eo, V, bf, bg, bh, bi, ep, W int64
	var bj, bk, bl, bm, eq, X, bn, bo, bp, bq, er, Y, br, bs, bt, bu int64
	var es, Z, et, eu, ev, ew, ex, ey, bv, ez, bw, bx, eA, eB, eC, eD int64
	var eE, eF, by, bz, eG, eH, bA, bB, eI, eJ, eK, eL, eM, eN, eO, eP int64
	var eQ, eR, eS, eT, eU, eV, eW int64
	var aa, eX, bC, eY, eZ, bD, bE, ab, bF, e0, A, B, e1, e2, e3, bG float64
	var bH, e4, e5, e6, e7, g, i, j, k, l, n, e8, e9, fa, bI, o float64
	var p, q, r, s, t, fb, fc, fd float64
	bJ = m.G0
	b = bJ - 3952
	m.G0 = b
	if 33030144 <= uint32(b+1888) {
		goto u
	}
	bK = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bK-(b+1888)) < 131073 {
		goto u
	}
	Fn8678(m, b+1888)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
u:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = c
	cq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cr
	Fn10157(m, b+1856, b+1104, 80, 4512552)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ct
	Fn10157(m, b+3936, b+1088, 368, 4512624)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = J
	aa = *(*float64)(unsafe.Add(a, uint32(b)+3936))
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = aa
	ag = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	if ag == 1 {
		ah = ag
		goto R
	}
	cu = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cv
	Fn9067(m, b+3936, b+1072)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(l5))) = cx
	cy = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	ah = cy
R:
	if base.I32_wrap_i64(ah) != 4 {
		goto S
	}
	ai = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ai
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aj
	Fn9085(m, b+1600, b+1056)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cC
	Fn9070(m, b+3936, 0, b+1040, b+1024)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(l5))) = cE
T:
	K = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = K
	cF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cH
	bC = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	Fn10157(m, b+1840, b+1008, 585704, 4512696)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+3936)) = bC
	if K != 1 {
		goto v
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	if cI != 1 {
		goto v
	}
	eY = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	if base.F64_gt(bC, eY) != 0 {
		goto w
	}
U:
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c0
	Fn10157(m, b+3936, b+960, 56584, 4512768)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = L
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = c1
	if 1 < uint64(L+-1) {
		goto V
	}
	bD = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	bE = float64(0)
	if base.F64_gt(bD, bE)|base.F64_lt(bD, bE) == 1 {
		goto x
	}
y:
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = 37
	ab = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = ab
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = E + l1
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+64)))
	bF = *(*float64)(unsafe.Add(a, uint32(ac)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = base.I64_extend_i32_u(ad) & 255
	if J != 1 {
		goto z
	}
	if ad&255 != 1 {
		goto z
	}
	x = 1
	A = base.F64_add(aa, bF)
	B = ab
	u = E
A:
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = B
	d = u + l1
	as = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	e1 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = as
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = db
	Fn9879(m, b+1792, b+896, b+880)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	if at == 1 {
		goto W
	}
	if base.I32_wrap_i64(at) != 1 {
		goto B
	}
X:
	fa = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = fa
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a5
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = eh
	Fn10157(m, b+3936, b+864, 585416, 4513272)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = ej
	cg = *(*int32)(unsafe.Add(a, _consts[63]))
	if cg != 0 {
		bI = float64(87744)
		goto Y
	}
	ch = Fn9340(m)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	bI = base.F64_convert_i32_u(ch)
Y:
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = bI
	a6 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = a6
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = a6
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	em = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = f
	Fn9128(m, b+3936, b+848, b+832, b+816, b+800)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = z
	o = *(*float64)(unsafe.Add(a, uint32(b)+3936))
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	a8 = a7 + -1
	if 3 < uint64(a8) {
		goto b
	}
	switch base.I32_wrap_i64(a8) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto Z
	}
	a9 = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(a9) {
		goto aa
	}
	ba = a9
ab:
	U = ba
C:
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = U
	p = *(*float64)(unsafe.Add(a, uint32(l3)))
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bc = bb + -1
	if 3 < uint64(bc) {
		goto c
	}
	switch base.I32_wrap_i64(bc) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto ac
	}
	bd = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(bd) {
		goto ad
	}
	be = bd
ae:
	V = be
D:
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = V
	q = *(*float64)(unsafe.Add(a, uint32(l4)))
	bf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bg = bf + -1
	if 3 < uint64(bg) {
		goto d
	}
	switch base.I32_wrap_i64(bg) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto af
	}
	bh = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(bh) {
		goto ag
	}
	bi = bh
ah:
	W = bi
E:
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = W
	r = *(*float64)(unsafe.Add(a, uint32(l5)))
	bj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	bk = bj + -1
	if 3 < uint64(bk) {
		goto e
	}
	switch base.I32_wrap_i64(bk) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto ai
	}
	bl = base.I64_reinterpret_f64(r)
	if 18444492273895866367 < uint64(bl) {
		goto aj
	}
	bm = bl
ak:
	X = bm
F:
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = X
	s = *(*float64)(unsafe.Add(a, uint32(l6)))
	bn = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	bo = bn + -1
	if 3 < uint64(bo) {
		goto f
	}
	switch base.I32_wrap_i64(bo) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto al
	}
	bp = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(bp) {
		goto am
	}
	bq = bp
an:
	Y = bq
G:
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = Y
	t = *(*float64)(unsafe.Add(a, uint32(l7)))
	br = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	bs = br + -1
	if 3 < uint64(bs) {
		goto g
	}
	switch base.I32_wrap_i64(bs) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto ao
	}
	bt = base.I64_reinterpret_f64(t)
	if 18444492273895866367 < uint64(bt) {
		goto ap
	}
	bu = bt
aq:
	Z = bu
H:
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = Z
	et = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ey
	Fn9895(m, b+3936, b+784, b+768, b+752, 6, b+1184)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bv
	ez = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ez
	H = base.I32_wrap_i64(bv)
	if H < 6 {
		goto h
	}
	fb = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	if base.B2i32(H == 7)&base.B2i32(base.I32_trunc_sat_f64_u(fb) == 0) != 0 {
		goto h
	}
	if H|128 == 195 {
		goto h
	}
	bw = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bw
	bx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bx
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bx
	Fn9293(m, b+3936, b+736, b+720)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = eD
ar:
	by = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = by
	bz = 4672772685443366912
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = by
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eH
	Fn9233(m, b+1696, b+704, b+688)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+1704))
	if I < 6 {
		goto i
	}
	fc = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	if base.B2i32(I == 7)&base.B2i32(base.I32_trunc_sat_f64_u(fc) == 0) != 0 {
		goto i
	}
	if I|128 == 195 {
		goto i
	}
	bA = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bA
	bB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bB
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bB
	Fn9293(m, b+3936, b+672, b+656)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = eL
as:
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = 4672774884466622464
	w = b + 1120
at:
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 195
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eR
	Fn9233(m, b+1776, b+176, b+160)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if x != 1 {
		goto I
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	if eS != 1 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	fd = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(A, fd)
j:
	m.G0 = b + 3952
	return
a:
	return
S:
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 1
	eX = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(l5))) = base.F64_add(eX, float64(1))
	goto T
w:
	C = base.I32_wrap_i64(J)
	if C < 6 {
		goto k
	}
	if base.B2i32(base.I32_trunc_sat_f64_u(aa) == 0)&base.B2i32(C == 7) != 0 {
		goto k
	}
	if C|128 == 195 {
		goto k
	}
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ak
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cO
	al = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ak
	Fn9293(m, b+1824, b+112, b+96)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
au:
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = am
	an = 4672772685443366912
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = am
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cS
	Fn9233(m, b+1808, b+80, b+64)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+1816))
	if D < 6 {
		goto l
	}
	eZ = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	if base.B2i32(D == 7)&base.B2i32(base.I32_trunc_sat_f64_u(eZ) == 0) != 0 {
		goto l
	}
	if D|128 == 195 {
		goto l
	}
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ao
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cU
	ap = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ao
	Fn9293(m, b+1792, b+48, b+32)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
av:
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aq
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cY
	ar = 4672774884466622464
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ar
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	Fn9233(m, l0, b+16, b)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto j
v:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cM
	bS = Fn10149(m, b+992, b+976)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if bS != 1 {
		goto U
	}
	goto w
k:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = cQ
	goto au
l:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = cW
	goto av
x:
	b0 = *(*int32)(unsafe.Add(a, _consts[1]))
	x = 195
	A = float64(0)
	B = base.F64_convert_i32_u(l1)
	u = b0
	goto A
V:
	if L == 0 {
		goto y
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = c3
	bZ = Fn10003(m, b+944)
	a = m.M
	if bZ == 0 {
		goto y
	}
	goto x
z:
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c7
	Fn9558(m, b+3936, b+928, b+912)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	e0 = *(*float64)(unsafe.Add(a, uint32(b)+3936))
	x = c8
	A = e0
	B = ab
	u = E
	goto A
B:
	e3 = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = e3
	au = int64(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = au
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dc
	Fn10157(m, b+1744, b+640, 585440, 4512840)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = de
	b4 = Fn10129(m, b+624, 586776, 12)
	a = m.M
	if b4 == 0 {
		goto aw
	}
	av = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = av
	aw = 4680795272035434496
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = av
	Fn8778(m, b+1504, b+608)
	a = m.M
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	if 1 < uint64(ax+-1) {
		goto ax
	}
	bG = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	bH = float64(0)
	if base.F64_gt(bG, bH)|base.F64_lt(bG, bH) == 1 {
		goto J
	}
K:
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 37
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dD
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = B
	dE = int64(*(*uint8)(unsafe.Add(a, uint32(d)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = dE
	e6 = *(*float64)(unsafe.Add(a, uint32(d)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = e6
	Fn9120(m, b+1648, 2)
	a = m.M
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dI = *(*int64)(unsafe.Add(a, uint32(l2)))
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dH
	Fn9876(m, b+3936, b+480, b+464, b+448, b+432)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = dO
ay:
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	e7 = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	N = dP
	g = e7
az:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = y
	aB = N + -1
	if 3 < uint64(aB) {
		goto m
	}
	switch base.I32_wrap_i64(aB) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto aA
	}
	aC = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(aC) {
		goto aB
	}
	aD = aC
aC:
	O = aD
L:
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = O
	i = *(*float64)(unsafe.Add(a, uint32(l3)))
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aF = aE + -1
	if 3 < uint64(aF) {
		goto n
	}
	switch base.I32_wrap_i64(aF) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto aD
	}
	aG = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(aG) {
		goto aE
	}
	aH = aG
aF:
	P = aH
M:
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = P
	j = *(*float64)(unsafe.Add(a, uint32(l4)))
	aI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aJ = aI + -1
	if 3 < uint64(aJ) {
		goto o
	}
	switch base.I32_wrap_i64(aJ) {
	default:
	case 1, 2:
		goto o
	case 3:
		goto aG
	}
	aK = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(aK) {
		goto aH
	}
	aL = aK
aI:
	Q = aL
N:
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = Q
	k = *(*float64)(unsafe.Add(a, uint32(l5)))
	aM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aN = aM + -1
	if 3 < uint64(aN) {
		goto p
	}
	switch base.I32_wrap_i64(aN) {
	default:
	case 1, 2:
		goto p
	case 3:
		goto aJ
	}
	aO = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(aO) {
		goto aK
	}
	aP = aO
aL:
	R = aP
O:
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = R
	l = *(*float64)(unsafe.Add(a, uint32(l6)))
	aQ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	aR = aQ + -1
	if 3 < uint64(aR) {
		goto q
	}
	switch base.I32_wrap_i64(aR) {
	default:
	case 1, 2:
		goto q
	case 3:
		goto aM
	}
	aS = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(aS) {
		goto aN
	}
	aT = aS
aO:
	S = aT
P:
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = S
	n = *(*float64)(unsafe.Add(a, uint32(l7)))
	aU = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	aV = aU + -1
	if 3 < uint64(aV) {
		goto r
	}
	switch base.I32_wrap_i64(aV) {
	default:
	case 1, 2:
		goto r
	case 3:
		goto aP
	}
	aW = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(aW) {
		goto aQ
	}
	aX = aW
aR:
	T = aX
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = T
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d1
	Fn9895(m, b+3936, b+320, b+304, b+288, 6, b+1376)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aY
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = d2
	F = base.I32_wrap_i64(aY)
	if F < 6 {
		goto s
	}
	e8 = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	if base.B2i32(F == 7)&base.B2i32(base.I32_trunc_sat_f64_u(e8) == 0) != 0 {
		goto s
	}
	if F|128 == 195 {
		goto s
	}
	aZ = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aZ
	a0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = a0
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a0
	Fn9293(m, b+3936, b+272, b+256)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = d6
aS:
	a1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = a1
	a2 = 4687689759697403904
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a1
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ea
	Fn9233(m, b+1696, b+240, b+224)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+1704))
	if G < 6 {
		goto t
	}
	e9 = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	if base.B2i32(G == 7)&base.B2i32(base.I32_trunc_sat_f64_u(e9) == 0) != 0 {
		goto t
	}
	if G|128 == 195 {
		goto t
	}
	a3 = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = a3
	a4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = a4
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a4
	Fn9293(m, b+3936, b+208, b+192)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ee
aT:
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = 4683344489744433152
	w = b + 1312
	goto at
W:
	e2 = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	if base.F64_eq(e2, float64(-1)) != 0 {
		goto X
	}
	goto B
aw:
	ae = 2
	Fn9120(m, b+1728, ae)
	a = m.M
	b8 = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	h = Fn10049(m, b8, 72)
	a = m.M
	v = u + h
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = h + 16
	af = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = af
	du = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dv
	Fn10109(m, h, af, b+416)
	a = m.M
	dw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dx
	Fn10109(m, h, 1, b+400)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v))) = ae
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = base.F64_convert_i32_u(h)
	aA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aA
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dA
	Fn8426(m, b+3936, l1, b+384, b+368, b+352, b+336)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	e5 = *(*float64)(unsafe.Add(a, uint32(b)+3936))
	N = dB
	g = e5
	goto az
J:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ay
	Fn10157(m, b+1680, b+576, 96720, 4512912)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = di
	dj = int64(*(*uint8)(unsafe.Add(a, uint32(d)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dj
	e4 = *(*float64)(unsafe.Add(a, uint32(d)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = e4
	Fn9120(m, b+1616, 2)
	a = m.M
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dp = *(*int64)(unsafe.Add(a, uint32(l2)))
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = do
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dt
	Fn9933(m, b+1712, b+560, b+544, b+528, b+512, b+496)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto ay
ax:
	if ax == 0 {
		goto K
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dg
	b5 = Fn10003(m, b+592)
	a = m.M
	if b5 == 0 {
		goto K
	}
	goto J
m:
	O = N<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto L
aA:
	if base.F64_ge(g, float64(0)) == 0 {
		goto aU
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto m
	}
aU:
	dQ = Fn9997(m, g)
	a = m.M
	O = dQ
	goto L
aB:
	aD = 9221120237041090560
	goto aC
n:
	P = aE<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto M
aD:
	if base.F64_ge(i, float64(0)) == 0 {
		goto aV
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto n
	}
aV:
	dR = Fn9997(m, i)
	a = m.M
	P = dR
	goto M
aE:
	aH = 9221120237041090560
	goto aF
o:
	Q = aI<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto N
aG:
	if base.F64_ge(j, float64(0)) == 0 {
		goto aW
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto o
	}
aW:
	dS = Fn9997(m, j)
	a = m.M
	Q = dS
	goto N
aH:
	aL = 9221120237041090560
	goto aI
p:
	R = aM<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto O
aJ:
	if base.F64_ge(k, float64(0)) == 0 {
		goto aX
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto p
	}
aX:
	dT = Fn9997(m, k)
	a = m.M
	R = dT
	goto O
aK:
	aP = 9221120237041090560
	goto aL
q:
	S = aQ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto P
aM:
	if base.F64_ge(l, float64(0)) == 0 {
		goto aY
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto q
	}
aY:
	dU = Fn9997(m, l)
	a = m.M
	S = dU
	goto P
aN:
	aT = 9221120237041090560
	goto aO
r:
	T = aU<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto Q
aP:
	if base.F64_ge(n, float64(0)) == 0 {
		goto aZ
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto r
	}
aZ:
	dV = Fn9997(m, n)
	a = m.M
	T = dV
	goto Q
aQ:
	aX = 9221120237041090560
	goto aR
s:
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = d8
	goto aS
t:
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = eg
	goto aT
b:
	U = a7<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto C
Z:
	if base.F64_ge(o, float64(0)) == 0 {
		goto a0
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto b
	}
a0:
	en = Fn9997(m, o)
	a = m.M
	U = en
	goto C
aa:
	ba = 9221120237041090560
	goto ab
c:
	V = bb<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto D
ac:
	if base.F64_ge(p, float64(0)) == 0 {
		goto a1
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto c
	}
a1:
	eo = Fn9997(m, p)
	a = m.M
	V = eo
	goto D
ad:
	be = 9221120237041090560
	goto ae
d:
	W = bf<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto E
af:
	if base.F64_ge(q, float64(0)) == 0 {
		goto a2
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto d
	}
a2:
	ep = Fn9997(m, q)
	a = m.M
	W = ep
	goto E
ag:
	bi = 9221120237041090560
	goto ah
e:
	X = bj<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(r)) | -2251799813685248
	goto F
ai:
	if base.F64_ge(r, float64(0)) == 0 {
		goto a3
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		goto e
	}
a3:
	eq = Fn9997(m, r)
	a = m.M
	X = eq
	goto F
aj:
	bm = 9221120237041090560
	goto ak
f:
	Y = bn<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(s)) | -2251799813685248
	goto G
al:
	if base.F64_ge(s, float64(0)) == 0 {
		goto a4
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto f
	}
a4:
	er = Fn9997(m, s)
	a = m.M
	Y = er
	goto G
am:
	bq = 9221120237041090560
	goto an
g:
	Z = br<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(t)) | -2251799813685248
	goto H
ao:
	if base.F64_ge(t, float64(0)) == 0 {
		goto a5
	}
	if base.F64_lt(t, float64(4.294967296e+09)) != 0 {
		goto g
	}
a5:
	es = Fn9997(m, t)
	a = m.M
	Z = es
	goto H
ap:
	bu = 9221120237041090560
	goto aq
h:
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = eF
	goto ar
i:
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = eN
	goto as
I:
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eW
	Fn9558(m, l0, b+144, b+128)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto j
	goto j
}
